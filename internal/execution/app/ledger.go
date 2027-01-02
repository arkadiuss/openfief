package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// BudgetLedger are the use cases of a fief's intents (D-241). Each changes the
// fief, its intents, their orders and the outbox in one transaction, so a
// failure anywhere changes nothing (D-248), and holds the fief's lock while it
// does, so the changes of one fief happen one after another.
type BudgetLedger struct {
	fiefs   Fiefs
	store   Store
	sources Sources
	money   Money
	// requests are what waits for the owner, which ends with what it is about.
	requests Requests
	outbox   fiefsapp.Outbox
	// runs are the kills this process is at work on.
	runs killRuns
}

// New returns the use cases over the two stores, which must join one
// transaction and tell the time, with intents checked against sources, what a
// fief is worth told by money, what waits for the owner ended by requests and the
// events put in outbox.
func New(f Fiefs, store Store, sources Sources, money Money, requests Requests, outbox fiefsapp.Outbox) *BudgetLedger {
	return &BudgetLedger{fiefs: f, store: store, sources: sources, money: money, requests: requests, outbox: outbox}
}

// now returns the database's time, the one every replica shares: a rate limit
// counted by the replicas' own clocks would let more through.
func (l *BudgetLedger) now(ctx context.Context) (time.Time, error) {
	at, err := l.fiefs.Now(ctx)
	if err != nil {
		return time.Time{}, fmt.Errorf("reading the time: %w", err)
	}
	return at.UTC(), nil
}

// step is what one use case does to a locked fief.
type step struct {
	was  *fiefsapp.Record
	next fiefs.Fief
	lots []ledger.Lot
	fill *fiefsapp.Fill
	// unbooked is the fill the step couldn't book to the fief, if any.
	unbooked *UnbookedFill
	// changed are the intents it moved, their orders with them.
	changed []Placed
	// sales are the owner's new sale intents, on the sale they signed (SellAll).
	sales []execution.Intent
	sale  *SignedSale
	// ends are when the sales of each instrument do.
	ends map[ledger.Instrument]time.Time
	// event is what it does to the fief itself, if anything, and approval the
	// owner's approval of it.
	event    fiefsapp.EventKind
	approval fiefs.Approval
	// session is the owner's session behind a revoke, a settling, or a change of the fief that
	// needs no approval.
	session fiefsapp.OwnerSessionID
	// by is who made the change, when no session of the owner's did, and swept are the
	// intents that stopping the fief released, which the core did.
	by fiefsapp.Party
	// judged says that the rules decided anew on the intents it moved.
	judged bool
	swept  []execution.IntentID
	// voiding is why it voided the fief's approval, if it did.
	voiding fiefs.Voiding
	// why is the cause of what became of the intents it moved, where their state doesn't say
	// it.
	why string
	// note is an event of the order it changed besides those of the states, if
	// any, and unmoved says that no state changed.
	note    fiefsapp.EventKind
	unmoved bool
	// revocation is the owner's signature of a revoke.
	revocation *fiefsapp.SignedRevocation
	// decision is the decision on the fief's mode or settings it is, if it is
	// one (decide).
	decision *fiefsapp.Decision
	// rules says that it gave the fief another rule set besides.
	rules bool
	// value is the fief's value around the cash flow the step is, if it is one
	// and not a fill's.
	value *fiefsapp.FlowValue
	// sweeps says that the step stops the fief, so it releases the agent's intents
	// not yet routed also when the fief was stopped before, and unreleased are those
	// whose rows didn't let it.
	sweeps     bool
	unreleased []execution.IntentID
	// placed are intents that wait on, and that no approval is asked for any more: the owner
	// places their orders by hand now.
	placed []execution.IntentID
	// taking is the intent whose approval is being taken, if any. What becomes of its request
	// is the approvals' part, also when a rule denies the order and releases the intent.
	taking execution.IntentID
	// answers says that the step is the owner's answer to the intent it moves: their approval,
	// which its routing is decided on, their denial, or their word that they placed its order.
	answers bool
	// same says it changed nothing, so nothing is stored or published.
	same bool
}

// stepFunc fills in the step of one use case, from s.was.
type stepFunc func(ctx context.Context, s *step) error

// change runs one use case on the fief id that gives no authority: it locks the
// fief, computes the step and stores it with its events. A step that leaves the
// fief no longer active also releases its agent's intents that aren't orders yet,
// here and nowhere else, so no use case can suspend a fief and forget them.
//
// It asks for no kill, so it never waits for one that begins: a fill, a confirmed
// cancel and the kill's own steps go through meanwhile. A step that would give
// authority all the same is refused (fiefsapp.Unasked).
func (l *BudgetLedger) change(ctx context.Context, id fiefs.ID, do stepFunc) (Outcome, error) {
	unasked := func(context.Context, fiefs.ID) (fiefsapp.Standing, error) { return fiefsapp.Unasked(), nil }
	return l.changeUnder(ctx, id, unasked, do)
}

// authorize is change for a use case that may activate the fief or route an
// intent: it holds the kills over the fief first.
func (l *BudgetLedger) authorize(ctx context.Context, id fiefs.ID, do stepFunc) (Outcome, error) {
	return l.changeUnder(ctx, id, l.fiefs.KillsOver, do)
}

// killsFunc returns the kills that stand over a fief, held until the transaction
// ends.
type killsFunc func(ctx context.Context, fief fiefs.ID) (fiefsapp.Standing, error)

// changeUnder is change with the kills over the fief told by over.
func (l *BudgetLedger) changeUnder(ctx context.Context, id fiefs.ID, over killsFunc, do stepFunc) (Outcome, error) {
	var out Outcome
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		s, err := l.take(ctx, id, over, do)
		if err != nil {
			return err
		}
		if !s.same {
			err = l.commit(ctx, s, &out)
		}
		out.Fief, out.Unreleased = s.next.State, s.unreleased
		if err != nil || !s.halted() {
			return err
		}
		// By the rows as the step left them.
		out.OpenOrders = l.openOrders(ctx, id)
		return nil
	})
	if err != nil {
		return Outcome{}, fmt.Errorf("changing the budget ledger: %w", err)
	}
	return out, nil
}

// take locks the fief id and returns the step do makes of it, checked against
// the kills over it and with what halting it releases.
func (l *BudgetLedger) take(ctx context.Context, id fiefs.ID, over killsFunc, do stepFunc) (*step, error) {
	kills, err := over(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("reading the kills: %w", err)
	}
	r, err := l.fiefs.Lock(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("locking the fief: %w", err)
	}
	s := &step{was: &r, next: r.Fief, lots: r.Lots}
	if err := do(ctx, s); err != nil {
		return nil, err
	}
	if err := s.checkKills(kills); err != nil {
		return nil, err
	}
	return s, l.halt(ctx, s)
}

// checkKills refuses a step that activates the fief or routes its agent's intent
// while a kill stands over the fief, here for every use case. The owner's own sale, a
// sell-all's, is what D-245 offers after a kill, so it is routed all the same.
func (s *step) checkKills(kills fiefsapp.Standing) error {
	if err := fiefsapp.CheckAuthority(kills, &s.was.Fief, &s.next); err != nil {
		return err //nolint:wrapcheck // it says what was refused
	}
	for i := range s.changed {
		p := &s.changed[i]
		if !p.routes() || p.Intent.Origin == execution.OriginSellAll {
			continue
		}
		if err := kills.Check(); err != nil {
			return fmt.Errorf("routing the intent: %w", err)
		}
	}
	return nil
}

// routes says whether the intent, as a step moved it, is one just routed: a
// step that finds it routed already gives it an order or changes that.
func (p *Placed) routes() bool { return p.Intent.State == execution.StateRouted && p.Order == nil }

// halted says whether the step leaves the fief suspended or revoked, whose open
// orders the caller has to cancel.
func (s *step) halted() bool {
	return s.next.State == fiefs.StateSuspended || s.next.State == fiefs.StateRevoked
}

// halt completes a step that suspends or revokes the fief: its agent's intents
// not yet routed are released with their reservations, one by one; a sell-all's,
// the owner's own, stay. One whose rows can't be read or that has no reservation
// to release keeps neither the others nor the suspension: it is told as
// unreleased, and none of a fief that isn't active is ever routed.
func (l *BudgetLedger) halt(ctx context.Context, s *step) error {
	if !s.halted() || (s.was.Fief.State == s.next.State && !s.sweeps) {
		return nil
	}
	ids, err := l.store.Unrouted(ctx, s.next.ID)
	if err != nil {
		return fmt.Errorf("listing the fief's intents not yet routed: %w", err)
	}
	for _, id := range ids {
		if at := s.find(id); at != nil && (at.Intent.State == execution.StateRouted || at.Intent.State.Final()) {
			continue
		}
		if failed := l.sweep(ctx, s, id); failed != nil {
			return failed
		}
	}
	return nil
}

// sweep releases the intent id of a fief that is stopped, or tells it as
// unreleased.
func (l *BudgetLedger) sweep(ctx context.Context, s *step, id execution.IntentID) error {
	p, err := l.store.Intent(ctx, id)
	switch {
	case err != nil && !unreadable(err):
		return fmt.Errorf("reading an intent to release: %w", err)
	case err != nil || s.release(&p, (*execution.Intent).Kill) != nil:
		s.unreleased = append(s.unreleased, id)
	default:
		s.same, s.swept = false, append(s.swept, id)
	}
	return nil
}

// decide makes the step the decision d, whose event and approval are then its
// own.
func (s *step) decide(d *fiefsapp.Decision) {
	s.decision, s.event, s.approval = d, fiefsapp.KindOfFiefEvent(d.Event), d.Approval
}

// find returns the intent id as the step changed it, or nil.
func (s *step) find(id execution.IntentID) *Placed {
	for i := range s.changed {
		if s.changed[i].Intent.ID == id {
			return &s.changed[i]
		}
	}
	return nil
}

// release ends p's intent with end, and its reservation with it, or fails and
// leaves the step as it was.
func (s *step) release(p *Placed, end func(*execution.Intent) (execution.Intent, error)) error {
	next, err := end(&p.Intent)
	if err != nil {
		return fmt.Errorf("ending the intent: %w", err)
	}
	fief, _, err := s.next.Release(next.Decision.Reservation)
	if err != nil {
		return fmt.Errorf("releasing the reservation: %w", err)
	}
	s.next = fief
	s.changed = append(s.changed, p.as(&next))
	return nil
}

// as returns p with its intent as next.
func (p *Placed) as(next *execution.Intent) Placed {
	out := *p
	out.Intent = *next
	return out
}

// with returns p with its order as order.
func (p *Placed) with(order *execution.Order) Placed {
	out := *p
	out.Order = order
	return out
}

// commit stores the step and its events, and ends the requests of the orders that wait for
// no approval any more, last, since their locks come after the fief's. So none of them takes
// up room among those the owner is asked, and none releases an intent the owner has placed.
func (l *BudgetLedger) commit(ctx context.Context, s *step, out *Outcome) error {
	at, err := l.now(ctx)
	if err != nil {
		return err
	}
	c := &fiefsapp.Change{Was: s.was, Next: s.next, Lots: s.lots, Fill: s.fill, Decision: s.decision, Value: s.value, Revocation: s.revocation, At: at}
	if err := l.fiefs.Save(ctx, c); err != nil {
		return fmt.Errorf("storing the fief: %w", err)
	}
	if err := l.insertSales(ctx, s, at); err != nil {
		return err
	}
	for i := range s.changed {
		p := &s.changed[i]
		if err := l.store.Save(ctx, p, at); err != nil {
			return fmt.Errorf("storing the intent: %w", err)
		}
		if p.Intent.State == execution.StateReleased && p.Order == nil {
			out.Released = append(out.Released, p.Intent.ID)
		}
	}
	if err := l.publish(ctx, s.events(at)); err != nil {
		return err
	}
	return l.endOrderRequests(ctx, s, out.Released)
}

// endOrderRequests ends the requests to approve an order of the intents released by s, and
// of those the owner places by hand now.
func (l *BudgetLedger) endOrderRequests(ctx context.Context, s *step, released []execution.IntentID) error {
	ids := slices.Concat(released, s.placed)
	ids = slices.DeleteFunc(ids, func(id execution.IntentID) bool { return id == s.taking })
	if len(ids) == 0 {
		return nil
	}
	if err := l.requests.VoidOrders(ctx, ids); err != nil {
		return fmt.Errorf("ending the requests to approve an order: %w", err)
	}
	return nil
}

// publish puts events in the outbox.
func (l *BudgetLedger) publish(ctx context.Context, events []fiefsapp.Event) error {
	if err := l.outbox.Enqueue(ctx, events); err != nil {
		return fmt.Errorf("enqueuing the events: %w", err)
	}
	return nil
}

// events returns what the step changed: the fief, its intents and orders, a
// fill, its breaches, and the suspension they or a setting led to.
func (s *step) events(at time.Time) []fiefsapp.Event {
	var out []fiefsapp.Event
	add := func(e fiefsapp.Event) {
		e.Fief, e.At, e.Thesis = s.next.ID, at, s.was.Thesis
		out = append(out, e)
	}
	var fill fiefs.FillID
	if s.fill != nil {
		fill = s.fill.ID
		add(fiefsapp.Event{Kind: fiefsapp.KindFillBooked, Intent: string(s.fill.Reservation), Fill: fill, By: s.by})
	}
	if s.unbooked != nil {
		kept := s.unbooked.event()
		kept.By = s.by
		add(kept)
	}
	moved := s.moved()
	for i := range moved {
		add(moved[i])
	}
	for _, b := range s.next.Breaches[len(s.was.Fief.Breaches):] {
		add(fiefsapp.Event{Kind: breachKind(b.Kind), Fill: b.Fill})
	}
	told := s.told()
	for i := range told {
		add(told[i])
	}
	suspend := fiefsapp.KindFiefSuspend
	if s.next.State == fiefs.StateSuspended && s.was.Fief.State != fiefs.StateSuspended && s.event != suspend {
		add(fiefsapp.Event{Kind: suspend, Fill: fill, Cause: s.cause()})
	}
	return out
}

// moved returns the step's new sales, and where the intents it changed are now.
func (s *step) moved() []fiefsapp.Event {
	out := make([]fiefsapp.Event, 0, len(s.sales)+len(s.changed))
	for i := range s.sales {
		e := (&Placed{Intent: s.sales[i]}).event("")
		e.Session = s.session
		out = append(out, e)
	}
	for i := range s.changed {
		out = append(out, s.changes(&s.changed[i])...)
	}
	return out
}

// cause returns why the step suspended the fief, empty when it didn't.
func (s *step) cause() string {
	if s.next.State == fiefs.StateSuspended && s.was.Fief.State != fiefs.StateSuspended {
		return string(s.next.Suspension)
	}
	return ""
}

// told returns what the step says of the fief itself: its own event, and that it brought
// another rule set.
func (s *step) told() []fiefsapp.Event {
	var out []fiefsapp.Event
	if s.event != "" {
		out = append(out, fiefsapp.Event{Kind: s.event, Approval: s.approval, Session: s.session, Voiding: s.voiding, Cause: s.cause()})
	}
	if s.rules {
		out = append(out, fiefsapp.Event{Kind: fiefsapp.KindFiefChangeRules, Approval: s.approval})
	}
	return out
}

// changes returns what the step did to p: its note, if it has one, and where p is
// now, if it moved.
func (s *step) changes(p *Placed) []fiefsapp.Event {
	if slices.Contains(s.swept, p.Intent.ID) {
		return []fiefsapp.Event{p.event("")}
	}
	var out []fiefsapp.Event
	if s.note != "" {
		out = append(out, fiefsapp.Event{Kind: s.note, Intent: string(p.Intent.ID), Session: s.session, By: s.by})
	}
	if !s.unmoved {
		e := p.event(s.approval)
		e.Session, e.By, e.Cause = s.session, s.by, s.why
		if s.judged {
			judged(&e, &p.Intent.RoutingDecision)
		}
		e.OwnersAnswer = s.answers && p.Intent.Origin == execution.OriginAgent
		out = append(out, e)
	}
	return out
}

// event says that no fief took u, and why.
func (u *UnbookedFill) event() fiefsapp.Event {
	return fiefsapp.Event{Kind: unbookedKind(u.Why), Intent: string(u.Intent.ID), Fill: u.Fill.ID}
}

// judged says in e with which rules d was made, and which of them denied.
func judged(e *fiefsapp.Event, d *execution.PolicyDecision) {
	e.Policy = d.PolicyVersion
	if d.Outcome != execution.OutcomeDeny {
		return
	}
	for _, r := range d.Rules {
		e.Rules = append(e.Rules, string(r))
	}
}

// event returns what p is now: the state of its order once it has one, but for
// an intent released with its order cancelled and nothing of it filled.
func (p *Placed) event(by fiefs.Approval) fiefsapp.Event {
	kind := intentKind(p.Intent.State)
	if p.Order != nil && (p.Intent.State != execution.StateReleased || !p.Order.Filled().IsZero()) {
		kind = orderKind(p.Order.State)
	}
	return fiefsapp.Event{Kind: kind, Intent: string(p.Intent.ID), Approval: by}
}
