package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// PlaceOrders places the order of every routed intent that has none, each once.
// Every account's are placed on their own, oldest first, and none is begun later
// than one call may take: the next run goes on with what is left. So a broker
// that hangs holds up neither the other accounts nor the rest of a run for long. The audit
// log is asked before any is begun, and once it can't take an entry then, no more: one that
// hangs doesn't keep the orders behind the first from expiring. While it can it is asked again
// before each order, for no longer than the run has left to begin one, so that none is sent
// after it broke, and one that hangs then costs what is left of this run alone.
func (g *Gateway) PlaceOrders(ctx context.Context) error {
	routed, err := g.store.Unplaced(ctx)
	if err != nil {
		return fmt.Errorf("listing the routed intents: %w", err)
	}
	var failed []error
	on := map[ledger.AccountID][]execution.IntentID{}
	for _, r := range routed {
		account, bad := g.accounts.Account(ctx, r.Fief)
		if bad != nil {
			failed = append(failed, fmt.Errorf("finding the account of intent %q: %w", r.Intent, bad))
			continue
		}
		on[account] = append(on[account], r.Intent)
	}
	if len(on) == 0 {
		return errors.Join(failed...)
	}
	log := g.auditLog(ctx)
	starts, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	failed = append(failed, all(slices.Collect(maps.Values(on)), func(ids []execution.IntentID) error {
		return g.placeEach(ctx, starts, ids, log)
	}))
	return errors.Join(failed...)
}

// placeEach places the orders of the intents one after another, and begins none once
// starts is done. log is what the audit log said before the first.
func (g *Gateway) placeEach(ctx, starts context.Context, ids []execution.IntentID, log error) error {
	var failed []error
	for _, id := range ids {
		if starts.Err() != nil {
			break
		}
		now := log
		if now == nil {
			now = g.auditLog(starts)
		}
		if err := g.placeWith(ctx, id, now); err != nil {
			failed = append(failed, fmt.Errorf("placing the order of intent %q: %w", id, err))
		}
	}
	return errors.Join(failed...)
}

// attempt is one attempt at placing an intent's order, which this call alone
// makes.
type attempt struct {
	Placement

	intent execution.Intent
	// stopped says the order is to be placed no more. expired says that it was too late
	// for it, and that it is withdrawn already.
	stopped, expired bool
	// held is why the order has to wait, nil when it doesn't (Gateway.held).
	held error
}

// Place places the order of a routed intent, unless it was placed or stopped.
//
// The attempt is stored before the broker is called, under locks that a kill, a
// suspension and a revoke take too. So one that commits first is seen here, and
// no order is placed; and one that commits after finds the attempt, and has the
// order cancelled under its reference, now or when it turns up (stopper.stop).
// What commits between the attempt and the call is looked for once more just
// before the call, and again when the broker's acceptance is booked (stopHalted).
//
// An intent past its own expiry is not placed: it ends as expired, and its money is
// released, under the same locks.
//
// While what the gateway needs for a new order is unavailable or stale the intent waits
// as it is, and a later run places its order (held). Its expiry and a kill end it all the
// same, meanwhile or then.
//
// An attempt without an answer isn't repeated until the broker has shown that it
// made no order (settled). Where the order had to wait after that, the broker is asked once
// more before it goes (placeWaiting).
func (g *Gateway) Place(ctx context.Context, id execution.IntentID) error {
	return g.placeWith(ctx, id, g.auditLog(ctx))
}

// placeWith does what Place does, log being what the audit log said (auditLog).
func (g *Gateway) placeWith(ctx context.Context, id execution.IntentID, log error) error {
	was, err := g.store.Placement(ctx, id)
	if errors.Is(err, ErrNoPlacement) {
		return g.placeAfter(ctx, id, 0, g.held(ctx, id, log))
	}
	if err != nil {
		return fmt.Errorf("reading the placement: %w", err)
	}
	if was.State != PlacementSending {
		return nil
	}
	if was.idle() {
		return g.placeWaiting(ctx, &was, g.held(ctx, id, log))
	}
	if settled, err := g.settled(ctx, &was); settled || err != nil {
		return errors.Join(err, g.book(ctx))
	}
	return g.placeAfter(ctx, id, was.Attempt, g.held(ctx, id, log))
}

// placeWaiting places the order of a placement that waits, once it isn't held any more. The
// broker is asked for the order right before it goes: a request taken for lost may have
// reached the broker since, and the event that says so may be lost. One that is found is
// stored as the attempt's. The broker isn't asked whether it would remember one: it has
// shown before that there was none, and may well have forgotten that day (Placement.idle).
// While it can't be asked for the order, the order is held for that.
func (g *Gateway) placeWaiting(ctx context.Context, was *Placement, held error) error {
	if held == nil {
		found, err := g.lookUp(ctx, was)
		if found {
			return errors.Join(err, g.book(ctx))
		}
		held = err
	}
	return g.placeAfter(ctx, was.Intent, was.Attempt, held)
}

// placeAfter makes the attempt that follows the one numbered after, zero for none, unless
// the order is held.
func (g *Gateway) placeAfter(ctx context.Context, id execution.IntentID, after int, held error) error {
	ends := g.now().Add(g.params.CallTimeout)
	call, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	a, err := g.claim(ctx, id, after, ends, held)
	if errors.Is(err, ErrReferenceTaken) {
		return g.giveUp(ctx, id)
	}
	if err != nil || a == nil {
		return err
	}
	if a.expired {
		return g.book(ctx)
	}
	goes, err := g.goes(ctx, a)
	if err != nil || !goes {
		return err
	}
	if err := g.call(call, a); err != nil {
		return err
	}
	return g.book(ctx)
}

// settled says whether an attempt without an answer needs none after it, now or
// ever. It does only once the broker has shown that it made no order: the call is
// over and the broker has had the time to know the order (GatewayParams.Settle),
// what it reported until then has been read, it doesn't know the order, and it
// would still know one that is done (Broker.Remembers). An order that is found is
// stored as the attempt's.
func (g *Gateway) settled(ctx context.Context, p *Placement) (bool, error) {
	over := p.Deadline.Add(g.params.Settle)
	if g.now().Before(over) {
		return true, nil
	}
	if err := g.readUntil(ctx, p.Account, over); err != nil {
		return false, err
	}
	now, err := g.store.Placement(ctx, p.Intent)
	if err != nil {
		return false, fmt.Errorf("reading the placement: %w", err)
	}
	if now.State != PlacementSending || now.Attempt != p.Attempt {
		return true, nil
	}
	found, err := g.lookUp(ctx, p)
	if err != nil || found {
		return found, err
	}
	knows, err := g.remembers(ctx, p)
	if err != nil || knows {
		return false, err
	}
	return true, g.lose(ctx, p)
}

// remembers says whether the broker would still know an order of the attempt. It is
// asked after the look-up that found none: what it forgot before that it doesn't
// remember now. One that doesn't say for too long (givesUp) is in doubt, which is a no
// (Broker.Remembers).
func (g *Gateway) remembers(ctx context.Context, p *Placement) (bool, error) {
	call, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	knows, err := g.broker.Remembers(call, p.Account, p.Began.Add(-g.params.Settle))
	if err != nil && ctx.Err() == nil && !g.now().Before(g.givesUp(p)) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("asking the broker what it remembers: %w", err)
	}
	return knows, nil
}

// givesUp returns when an attempt without an answer has had none for too long: as long as
// something on its way explains any difference, from when the order had to be known.
func (g *Gateway) givesUp(p *Placement) time.Time {
	return p.Deadline.Add(g.params.Settle).Add(g.params.Patience.InFlight)
}

// readUntil reads the account's events unless a reading that began by then or later
// went well.
func (g *Gateway) readUntil(ctx context.Context, account ledger.AccountID, then time.Time) error {
	last, err := g.store.Reached(ctx, account)
	if err != nil {
		return fmt.Errorf("finding how far the events were read: %w", err)
	}
	if !last.Read.Before(then) {
		return nil
	}
	if err := g.receive(ctx, account); err != nil {
		return fmt.Errorf("reading the events: %w", err)
	}
	return nil
}

// lose gives up an attempt nobody can say anything of any more, and tells the
// owner, whose it is to settle (SettleOrder).
func (g *Gateway) lose(ctx context.Context, p *Placement) error {
	at := g.now().UTC()
	err := g.inTx(ctx, func(ctx context.Context) error {
		ended, err := g.store.End(ctx, p, PlacementUnknown, at)
		if err != nil || !ended {
			return err //nolint:wrapcheck // wrapped below
		}
		return g.publish(ctx, &fiefsapp.Event{Kind: "placement.unknown", Fief: p.Fief, Intent: string(p.Intent), At: at})
	})
	if err != nil {
		return fmt.Errorf("giving the attempt up: %w", err)
	}
	return nil
}

// giveUp releases a routed intent whose order can't be placed, since another's has
// its reference: it ends as one the broker rejected.
func (g *Gateway) giveUp(ctx context.Context, id execution.IntentID) error {
	if _, err := g.ledger.BrokerReject(ctx, id); err != nil {
		return fmt.Errorf("%w: %w", ErrReferenceTaken, err)
	}
	return nil
}

// goes says whether to call the broker, as things are just before. An order that
// was stopped is withdrawn.
func (g *Gateway) goes(ctx context.Context, a *attempt) (bool, error) {
	stopped, err := g.stoppedNow(ctx, a)
	if err != nil {
		return false, err
	}
	if stopped {
		return false, g.withdraw(ctx, a)
	}
	return g.stillMine(ctx, a)
}

// call places the order and stores the broker's answer. Without one the
// placement stays as it is, to be looked up.
func (g *Gateway) call(ctx context.Context, a *attempt) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("before calling the broker: %w", err)
	}
	i := &a.intent
	broker, err := g.broker.Place(ctx, &PlaceOrder{
		Ref: a.Ref, Account: a.Account, Instrument: i.Instrument, Side: i.Side, Quantity: i.Quantity, Limit: i.Limit,
	})
	switch {
	case errors.Is(err, ErrBrokerRejected):
		return g.answered(context.WithoutCancel(ctx), &a.Placement, PlacementRejected, a.event(EventRejected, ""))
	case err != nil:
		return fmt.Errorf("the broker didn't say: %w", err)
	}
	return g.answered(context.WithoutCancel(ctx), &a.Placement, PlacementPlaced, a.event(EventAccepted, broker))
}

// event is what the broker's answer to the attempt says.
func (a *attempt) event(kind BrokerEventKind, id execution.BrokerOrderID) *BrokerEvent {
	return &BrokerEvent{Kind: kind, Ref: a.Ref, BrokerID: id, Quantity: a.intent.Quantity, Limit: a.intent.Limit, Attempt: a.Attempt}
}

// answered stores the end of the attempt with e, what it means for the ledger,
// in one transaction.
func (g *Gateway) answered(ctx context.Context, p *Placement, state PlacementState, e *BrokerEvent) error {
	at := g.now().UTC()
	return g.inTx(ctx, func(ctx context.Context) error {
		ended, err := g.store.End(ctx, p, state, at)
		if err != nil {
			return fmt.Errorf("ending the attempt: %w", err)
		}
		if !ended && state != PlacementPlaced {
			// The broker's event ended it, or another replica took it over: that there
			// was no order then says nothing of now.
			return nil
		}
		if err := g.store.Receive(ctx, p.Account, &Reading{Events: []BrokerEvent{*e}}, at); err != nil {
			return fmt.Errorf("storing the answer: %w", err)
		}
		return nil
	})
}

// claim stores the next attempt at placing the intent's order, after the one
// numbered after, zero for none, which ends at ends. It returns nil when there is
// nothing to place now.
func (g *Gateway) claim(ctx context.Context, id execution.IntentID, after int, ends time.Time, held error) (*attempt, error) {
	p, err := g.intents.Intent(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("reading the intent: %w", err)
	}
	fief := p.Intent.Fief
	account, err := g.accounts.Account(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("finding the fief's account: %w", err)
	}
	var out *attempt
	err = g.inTx(ctx, func(ctx context.Context) error {
		a := &attempt{held: held, Placement: Placement{
			Intent: id, Fief: fief, Account: account, State: PlacementSending, Attempt: after + 1, Began: g.now().UTC(), Deadline: ends,
		}}
		mine, bad := g.begin(ctx, a)
		if bad == nil && (mine || a.expired) {
			out = a
		}
		return bad
	})
	if err == nil && out == nil {
		err = reported(held)
	}
	return out, err
}

// begin takes the fief's locks, and makes a the intent's placement if it has
// none, or its next attempt if it is still at the one before a, which the broker
// has shown to have made no order.
func (g *Gateway) begin(ctx context.Context, a *attempt) (bool, error) {
	kills, err := g.fiefs.KillsOver(ctx, a.Fief)
	if err != nil {
		return false, fmt.Errorf("reading the kills: %w", err)
	}
	rec, err := g.fiefs.Lock(ctx, a.Fief)
	if err != nil {
		return false, fmt.Errorf("locking the fief: %w", err)
	}
	return g.beginLocked(ctx, a, &rec, kills)
}

// beginLocked is begin once the fief's locks are taken.
func (g *Gateway) beginLocked(ctx context.Context, a *attempt, rec *fiefsapp.Record, kills fiefsapp.Standing) (bool, error) {
	p, err := g.intents.Intent(ctx, a.Intent)
	if err != nil {
		return false, fmt.Errorf("reading the intent: %w", err)
	}
	a.intent = p.Intent
	a.Ref = refOf(rec, &p.Intent)
	if a.expired, err = g.expired(ctx, &p); err != nil {
		return false, err
	}
	if a.expired {
		return false, g.expire(ctx, a)
	}
	a.stopped = p.Intent.Origin != execution.OriginSellAll && (rec.Fief.State != fiefs.StateActive || kills.Check() != nil)
	if a.Attempt > 1 {
		return g.beginNext(ctx, a)
	}
	if p.Order != nil {
		return false, nil
	}
	return g.beginFirst(ctx, a)
}

// expired says whether p's intent waits for its order though it is too late for it, by
// the clock it was submitted by.
func (g *Gateway) expired(ctx context.Context, p *Placed) (bool, error) {
	if p.ExpiresAt.IsZero() || p.Order != nil || p.Intent.State != execution.StateRouted || p.Intent.Route != execution.RouteBroker {
		return false, nil
	}
	at, err := g.fiefs.Now(ctx)
	if err != nil {
		return false, fmt.Errorf("reading the time: %w", err)
	}
	return !at.Before(p.ExpiresAt), nil
}

// expire withdraws the order of a's intent for its expiry in place of the attempt a, the
// first or one after another that made no order. The event that says so, stored with it,
// releases the intent.
func (g *Gateway) expire(ctx context.Context, a *attempt) error {
	if a.Attempt == 1 {
		_, err := g.withdrawFirst(ctx, &a.intent, a.Ref, a.Account, execution.EventExpire)
		return err
	}
	was, err := g.store.Placement(ctx, a.Intent)
	if err != nil {
		return fmt.Errorf("reading the placement: %w", err)
	}
	if was.Attempt != a.Attempt-1 || was.State != PlacementSending {
		return nil
	}
	if err := g.store.Request(ctx, was.order(), execution.EventExpire, a.Began); err != nil {
		return fmt.Errorf("asking for the cancel: %w", err)
	}
	return g.answered(ctx, &was, PlacementWithdrawn, notSent(was.Ref, &a.intent))
}

// beginNext stores an attempt after the first, if the placement is still at the
// one before it. While the order is held it makes none, and stores only that the one before
// made no order: the broker may have forgotten by the time the order can go out, and would
// then no longer say so (Placement.idle).
func (g *Gateway) beginNext(ctx context.Context, a *attempt) (bool, error) {
	was, err := g.store.Placement(ctx, a.Intent)
	if err != nil {
		return false, fmt.Errorf("reading the placement: %w", err)
	}
	if was.Attempt != a.Attempt-1 {
		return false, nil
	}
	a.stopped, a.Account = a.stopped || a.intent.State != execution.StateRouted, was.Account
	waits, err := g.waits(ctx, a, &was)
	if err != nil || (waits && was.idle()) {
		return false, err
	}
	ends := a.Deadline
	if waits {
		ends = a.Began
	}
	mine, err := g.store.Retry(ctx, &was, ends, a.Began)
	if err != nil {
		return false, fmt.Errorf("taking the attempt over: %w", err)
	}
	return mine && !waits, nil
}

// waits says whether the attempt a after was has to wait: it is held, and nothing ends the
// order meanwhile, as a cancel asked for does.
func (g *Gateway) waits(ctx context.Context, a *attempt, was *Placement) (bool, error) {
	if a.held == nil || a.stopped {
		return false, nil
	}
	event, err := g.store.Requested(ctx, was.order())
	if err != nil {
		return false, fmt.Errorf("looking for a cancel: %w", err)
	}
	a.stopped = event != ""
	return !a.stopped, nil
}

// refOf is the client reference of the order of the intent i, of the fief of rec.
func refOf(rec *fiefsapp.Record, i *execution.Intent) execution.ClientRef {
	if i.Origin == execution.OriginSellAll {
		return execution.NewSaleRef(string(rec.Agent), string(rec.Sleeve), i.Fief, i.ID)
	}
	return execution.NewClientRef(string(rec.Agent), string(rec.Sleeve), i.Fief, i.ID)
}

// beginFirst stores the first attempt, unless the order has to wait or has
// nothing to wait for.
func (g *Gateway) beginFirst(ctx context.Context, a *attempt) (bool, error) {
	if a.intent.State != execution.StateRouted || a.intent.Route != execution.RouteBroker {
		return false, nil
	}
	if a.held != nil && !a.stopped {
		return false, nil
	}
	mine, err := g.store.Begin(ctx, &a.Placement, g.now().UTC())
	if err != nil {
		return false, fmt.Errorf("storing the attempt: %w", err)
	}
	return mine, nil
}

// held returns why the intent's order has to wait, nil when it doesn't. One the ledger
// can't read waits. Every order waits while the audit log can take no entry of it, which
// log says (auditLog), as it does while the ledger can't store the attempt.
// An agent's waits as well while its fief's account isn't reconciled: the intent was
// routed, and what it was checked against may not hold any more (D-248). The owner's own
// sale doesn't: it only sheds risk. A cancel waits for none of this.
func (g *Gateway) held(ctx context.Context, id execution.IntentID, log error) error {
	p, err := g.intents.Intent(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the intent: %w", err)
	}
	if log != nil || p.Intent.Origin == execution.OriginSellAll {
		return log
	}
	ctx, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	if err := g.ledger.sources.Reconciled(ctx, p.Intent.Fief); err != nil {
		return fmt.Errorf("%w: the reconciliation: %w", ErrUnavailable, err)
	}
	return nil
}

// auditLog returns why the audit log can take no entry, nil when it can. One that doesn't
// answer within a call's time can't.
func (g *Gateway) auditLog(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	if err := g.ledger.sources.AuditLog(ctx); err != nil {
		return fmt.Errorf("%w: the audit log: %w", ErrUnavailable, err)
	}
	return nil
}

// reported returns what a run says of an order that is held: nothing when only a
// comparison is missing, which the run makes and reports on its own.
func reported(held error) error {
	if errors.Is(held, ErrNotReconciled) {
		return nil
	}
	return held
}

// lookUp asks the broker for the order of an earlier attempt, and stores that it
// is there if it is.
func (g *Gateway) lookUp(ctx context.Context, p *Placement) (bool, error) {
	call, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	orders, err := g.broker.Orders(call, p.Account, []execution.ClientRef{p.Ref})
	if err != nil {
		return false, fmt.Errorf("looking the order up: %w", err)
	}
	if len(orders) == 0 {
		return false, nil
	}
	// One the broker rejected is what became of the attempt only if it has no other.
	o, state, kind := &orders[0], PlacementRejected, EventRejected
	for i := range orders {
		if orders[i].State != execution.ReportedRejected {
			o, state, kind = &orders[i], PlacementPlaced, EventAccepted
			break
		}
	}
	i, err := g.intents.Intent(ctx, p.Intent)
	if err != nil {
		return false, fmt.Errorf("reading the intent: %w", err)
	}
	a := &attempt{Placement: *p, intent: i.Intent}
	return true, g.answered(ctx, p, state, a.event(kind, o.BrokerID))
}

// stoppedNow says whether the order is to be placed no more, as things are just
// before the call.
func (g *Gateway) stoppedNow(ctx context.Context, a *attempt) (bool, error) {
	if a.stopped {
		return true, nil
	}
	event, err := g.store.Requested(ctx, a.order())
	if err != nil {
		return false, fmt.Errorf("looking for a cancel: %w", err)
	}
	if event != "" {
		return true, nil
	}
	return g.halted(ctx, &a.intent)
}

// stillMine says whether no other replica took the attempt over: this one may
// have stood still for longer than it had.
func (g *Gateway) stillMine(ctx context.Context, a *attempt) (bool, error) {
	p, err := g.store.Placement(ctx, a.Intent)
	if err != nil {
		return false, fmt.Errorf("reading the placement: %w", err)
	}
	return p.State == PlacementSending && p.Attempt == a.Attempt, nil
}

// halted says whether the intent's fief has to have its orders cancelled now. The
// owner's sale isn't one of them.
func (g *Gateway) halted(ctx context.Context, i *execution.Intent) (bool, error) {
	if i.Origin == execution.OriginSellAll {
		return false, nil
	}
	found, err := g.fiefs.Halted(ctx, i.Fief)
	if err != nil {
		return false, fmt.Errorf("looking for a kill: %w", err)
	}
	return len(found) > 0, nil
}

// withdraw ends the attempt without an order: none was placed, and none will be.
func (g *Gateway) withdraw(ctx context.Context, a *attempt) error {
	if err := g.answered(ctx, &a.Placement, PlacementWithdrawn, notSent(a.Ref, &a.intent)); err != nil {
		return err
	}
	return g.book(ctx)
}

// notSent is the event that the intent's order was never placed.
func notSent(ref execution.ClientRef, i *execution.Intent) *BrokerEvent {
	return &BrokerEvent{Kind: eventNotSent, Ref: ref, Quantity: i.Quantity, Limit: i.Limit, Reference: "openfief:not-sent"}
}

// inTx runs fn in one transaction.
func (g *Gateway) inTx(ctx context.Context, fn func(context.Context) error) error {
	return g.fiefs.InTx(ctx, fn) //nolint:wrapcheck // the caller says what failed
}

// publish puts e in the outbox, in the transaction ctx carries.
func (g *Gateway) publish(ctx context.Context, e *fiefsapp.Event) error {
	if err := g.outbox.Enqueue(ctx, []fiefsapp.Event{*e}); err != nil {
		return fmt.Errorf("enqueuing the event: %w", err)
	}
	return nil
}
