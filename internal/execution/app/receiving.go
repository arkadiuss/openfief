package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// eventNotSent is the gateway's own kind of event: it never placed the order.
const eventNotSent BrokerEventKind = "not_sent"

// ErrMalformedEvent reports events of the broker's that say nothing that can be
// stored, such as a fill of no units. They are skipped.
var ErrMalformedEvent = errors.New("the broker reported a malformed event")

// ReceiveEvents stores what the broker reported since, and books it. An event is
// stored, with the cursor that says it was read, before it is booked, and the
// ledger knows one it has, so a crash anywhere neither loses one nor books it
// twice.
func (g *Gateway) ReceiveEvents(ctx context.Context) error {
	var failed []error
	for _, account := range g.accounts.Trading() {
		if err := g.receive(ctx, account); err != nil {
			failed = append(failed, fmt.Errorf("receiving the events of an account: %w", err))
		}
	}
	return errors.Join(append(failed, g.book(ctx))...)
}

// receive stores the account's events since the last. An event of an order that
// isn't ours is the owner's own business, and isn't kept.
func (g *Gateway) receive(ctx context.Context, account ledger.AccountID) error {
	after, err := g.store.Cursor(ctx, account)
	if err != nil {
		return fmt.Errorf("reading the cursor: %w", err)
	}
	call, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	events, next, err := g.broker.Events(call, account, after)
	if err != nil {
		return fmt.Errorf("asking the broker: %w", err)
	}
	var (
		ours      []BrokerEvent
		malformed error
	)
	for i := range events {
		switch e := &events[i]; {
		case !e.Ref.Ours():
		case !e.wellFormed():
			malformed = ErrMalformedEvent
		default:
			ours = append(ours, *e)
		}
	}
	if len(ours) == 0 && next == after {
		return malformed
	}
	err = g.inTx(ctx, func(ctx context.Context) error {
		return g.store.Receive(ctx, account, ours, after, next, g.now().UTC())
	})
	if err != nil {
		return errors.Join(fmt.Errorf("storing the events: %w", err), malformed)
	}
	return malformed
}

// storable says whether the database takes the event's names and numbers.
func (e *BrokerEvent) storable() bool {
	for _, d := range []kernel.Decimal{
		e.Quantity.Decimal(), e.Limit.Amount(), e.Filled.Decimal(), e.Fill.Quantity.Decimal(), e.Fill.Price.Amount(), e.Fill.Fee.Amount(),
	} {
		if len(d.String()) > kernel.MaxDecimalBytes {
			return false
		}
	}
	for _, s := range []string{string(e.Ref), string(e.BrokerID), string(e.Fill.ID), e.Reference} {
		if !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
			return false
		}
	}
	return true
}

// wellFormed says whether e can be stored and is of an order in some currency.
func (e *BrokerEvent) wellFormed() bool {
	named := e.Quantity.Sign() >= 0 && e.Limit.Sign() >= 0 && !e.Limit.Currency().IsZero()
	return named && e.storable() && e.whole()
}

// whole says whether a fill or a cancel says what makes it one.
func (e *BrokerEvent) whole() bool {
	switch e.Kind {
	case EventAccepted, EventRejected:
		return true
	case EventFill:
		return checkAlone(&e.Fill) == nil && e.Fill.Price.Currency().Equal(e.Limit.Currency())
	case EventCancelled:
		return e.Reference != "" && e.Filled.Sign() >= 0
	case eventNotSent:
	}
	return false
}

// Key returns what makes e the event it is among those of its order: the broker
// may report it again.
func (e *BrokerEvent) Key() string {
	switch e.Kind {
	case EventFill:
		return "fill " + string(e.Fill.ID)
	case EventCancelled:
		at := ""
		if !e.At.IsZero() {
			at = e.At.UTC().Format("2006-01-02T15:04:05.000000")
		}
		return strings.Join([]string{"cancelled", e.Filled.String(), at, e.Reference}, " ")
	case EventAccepted, EventRejected, eventNotSent:
	}
	return string(e.Kind)
}

// book books every event that waits. One that can't be booked now, as while the
// database fails, waits on and keeps none of the others.
func (g *Gateway) book(ctx context.Context) error {
	waiting, err := g.store.Waiting(ctx)
	if err != nil {
		return fmt.Errorf("listing the events to book: %w", err)
	}
	var failed []error
	for i := range waiting {
		if err := g.bookOne(ctx, &waiting[i]); err != nil {
			failed = append(failed, fmt.Errorf("booking an event of intent %s: %w", waiting[i].Intent, err))
		}
	}
	return errors.Join(failed...)
}

// bookOne books one event, records what became of it, and does what follows: the
// order is settled once it can be, and a fief the event halted has its orders
// cancelled. Each step finds what is done already, so all of it can be repeated.
func (g *Gateway) bookOne(ctx context.Context, r *Received) error {
	outcome, err := g.toLedger(ctx, r)
	switch {
	case errors.Is(err, execution.ErrStaleConfirmation):
		outcome = OutcomeStale
	case refused(err):
		outcome = OutcomeRefused
	case err != nil:
		return err
	}
	var followed error
	if r.Intent != "" {
		followed = g.settle(ctx, r.Intent)
	}
	if outcome == OutcomeRefused && r.Kind == EventAccepted {
		// The ledger is done with an order the broker has just begun.
		followed = errors.Join(followed, g.stop(ctx, OrderKey{Account: r.Account, Ref: r.Ref}, execution.EventKill))
	}
	if followed != nil {
		return followed
	}
	if err := g.finish(ctx, r, outcome); err != nil {
		return err
	}
	return g.haltedBy(ctx, r)
}

// finish records the event's outcome, and announces a refused one.
func (g *Gateway) finish(ctx context.Context, r *Received, outcome EventOutcome) error {
	at := g.now().UTC()
	err := g.inTx(ctx, func(ctx context.Context) error {
		first, err := g.store.Booked(ctx, r, outcome, at)
		if err != nil || !first || outcome != OutcomeRefused {
			return err //nolint:wrapcheck // wrapped below
		}
		e := &fiefsapp.Event{Kind: "broker_event.refused", Intent: string(r.Intent), At: at}
		if r.Kind == EventFill {
			e.Fill = r.Fill.ID
		}
		if r.Intent != "" {
			if e.Fief, err = g.intents.Fief(ctx, r.Intent); err != nil {
				return fmt.Errorf("finding the intent: %w", err)
			}
		}
		return g.publish(ctx, e)
	})
	if err != nil {
		return fmt.Errorf("recording the event's outcome: %w", err)
	}
	return nil
}

// haltedBy has the orders of the event's fief cancelled if the fief is halted,
// as a fill that breaches leaves it.
func (g *Gateway) haltedBy(ctx context.Context, r *Received) error {
	if r.Intent == "" || r.Kind == eventNotSent {
		return nil
	}
	fief, err := g.intents.Fief(ctx, r.Intent)
	if err != nil {
		return fmt.Errorf("finding the intent: %w", err)
	}
	found, err := g.fiefs.Halted(ctx, fief)
	if err != nil || len(found) == 0 {
		return err //nolint:wrapcheck // the caller says what failed
	}
	return g.stopFief(ctx, fief, false)
}

// refused says whether err means that the event can't be true of the order as the
// ledger has it, and never will be, rather than that something failed.
func refused(err error) bool {
	for _, is := range []error{
		execution.ErrTransition, execution.ErrInvalidOrder, execution.ErrInvalidFill, execution.ErrInvalidConfirmation,
		execution.ErrCorrectionBounds, execution.ErrNoConfirmation, fiefs.ErrInvalidFill, fiefsapp.ErrFillElsewhere,
		ErrOtherAccount, ErrNoOrder, ErrNoPlacement,
	} {
		if errors.Is(err, is) {
			return true
		}
	}
	return false
}

// toLedger books the event to the ledger.
func (g *Gateway) toLedger(ctx context.Context, r *Received) (EventOutcome, error) {
	if r.Intent == "" && r.Kind != EventFill {
		return "", ErrNoPlacement
	}
	if err := g.bookKept(ctx, r); err != nil {
		return "", err
	}
	switch r.Kind {
	case EventAccepted:
		_, err := g.ledger.Accept(ctx, r.Intent, r.order())
		return OutcomeBooked, err
	case EventRejected:
		return g.rejected(ctx, r)
	case EventFill:
		return g.filled(ctx, r)
	case EventCancelled:
		return g.cancelled(ctx, r)
	case eventNotSent:
		return g.notPlaced(ctx, r)
	}
	return "", fmt.Errorf("%w: an unknown kind of event", execution.ErrInvalidOrder)
}

// notPlaced releases an intent whose order was never placed, unless the broker's
// rejection did.
func (g *Gateway) notPlaced(ctx context.Context, r *Received) (EventOutcome, error) {
	over, err := g.neverWas(ctx, r)
	if err != nil || over {
		return OutcomeRepeated, err
	}
	return g.cancelled(ctx, r)
}

// order is the broker's order that the event names, as the ledger takes it.
func (r *Received) order() *execution.Order {
	return &execution.Order{BrokerID: r.BrokerID, Account: r.Account, Quantity: r.Quantity, Limit: r.Limit}
}

// bookKept books the fief's fills kept while its rows couldn't be read, before
// anything else changes it (BudgetLedger.BookKept). While one still can't be
// booked only another fill goes on, to be kept behind it.
func (g *Gateway) bookKept(ctx context.Context, r *Received) error {
	if r.Intent == "" {
		return nil
	}
	fief, err := g.intents.Fief(ctx, r.Intent)
	if err != nil {
		return fmt.Errorf("finding the intent: %w", err)
	}
	if _, err := g.ledger.BookKept(ctx, fief); err != nil && !misreported(err) && r.Kind != EventFill {
		return err
	}
	return nil
}

// rejected ends the intent whose order the broker refused.
func (g *Gateway) rejected(ctx context.Context, r *Received) (EventOutcome, error) {
	_, err := g.ledger.BrokerReject(ctx, r.Intent)
	if !errors.Is(err, execution.ErrTransition) {
		return OutcomeBooked, err
	}
	over, bad := g.neverWas(ctx, r)
	if bad != nil {
		return "", bad
	}
	if over {
		return OutcomeRepeated, nil
	}
	return "", err
}

// neverWas says whether the ledger has the event's intent released without an
// order ever.
func (g *Gateway) neverWas(ctx context.Context, r *Received) (bool, error) {
	p, err := g.intents.Intent(ctx, r.Intent)
	if err != nil {
		return false, fmt.Errorf("reading the intent: %w", err)
	}
	return p.Intent.State == execution.StateReleased && p.Order == nil, nil
}

// filled books a fill. One under a reference we have no record of is kept as one
// of an intent by that name.
func (g *Gateway) filled(ctx context.Context, r *Received) (EventOutcome, error) {
	id := r.Intent
	if id == "" {
		id = execution.IntentID(r.Ref)
	}
	booked, err := g.ledger.Fill(ctx, id, r.order(), &r.Fill)
	switch {
	case err != nil:
		return "", err
	case booked.Unbooked != "":
		return OutcomeKept, nil
	case booked.Repeated:
		return OutcomeRepeated, nil
	}
	return OutcomeBooked, nil
}

// cancelled books a confirmation of a cancel, or that the order was never placed.
// The broker can only cancel an order it took, so one the ledger hasn't heard of
// is accepted first.
func (g *Gateway) cancelled(ctx context.Context, r *Received) (EventOutcome, error) {
	event, err := g.store.Requested(ctx, OrderKey{Account: r.Account, Ref: r.Ref})
	if err != nil {
		return "", fmt.Errorf("looking for the cancel asked for: %w", err)
	}
	switch {
	case r.Kind == eventNotSent && event != execution.EventExpire:
		event = execution.EventKill
	case event == "":
		event = execution.EventCancel
	}
	if r.Kind == EventCancelled {
		if bad := g.acceptFirst(ctx, r); bad != nil {
			return "", bad
		}
	}
	did, err := g.ledger.ConfirmCancel(ctx, r.Intent, &Cancellation{
		Event:        event,
		Confirmation: execution.Confirmation{Filled: r.Filled, Reference: r.Reference, At: r.At, Received: r.Received},
	})
	if err != nil {
		return "", err
	}
	if did.Repeated {
		return OutcomeRepeated, nil
	}
	return OutcomeBooked, nil
}

// acceptFirst records the order of a cancel whose acceptance hasn't come.
func (g *Gateway) acceptFirst(ctx context.Context, r *Received) error {
	p, err := g.intents.Intent(ctx, r.Intent)
	if err != nil {
		return fmt.Errorf("reading the intent: %w", err)
	}
	if p.Order != nil {
		return nil
	}
	_, err = g.ledger.Accept(ctx, r.Intent, r.order())
	return err
}

// settleTries is how often an order that changes while it is settled is read.
const settleTries = 3

// settle ends the intent's order once the broker is done with it and every fill
// it confirmed is booked, unless another replica did. What waits for fills that
// never come waits for the broker's correction or the owner (P-82).
func (g *Gateway) settle(ctx context.Context, id execution.IntentID) error {
	var last error
	for range settleTries {
		p, err := g.intents.Intent(ctx, id)
		if err != nil {
			return fmt.Errorf("reading the intent: %w", err)
		}
		if !p.settles() {
			return nil
		}
		// One that isn't in the state it was read in is read again.
		if _, last = g.ledger.Settle(ctx, id); !errors.Is(last, execution.ErrTransition) {
			return last
		}
	}
	return last
}

// settles says whether Settle has something to end: a filled order, or a
// cancelled one that awaits no fill and whose intent isn't released with nothing
// of it filled already.
func (p *Placed) settles() bool {
	switch {
	case p.Order == nil:
		return false
	case p.Order.State == execution.OrderFilled:
		return true
	}
	released := p.Intent.State == execution.StateReleased && p.Order.Filled().IsZero()
	return p.Order.State == execution.OrderCancelled && p.Order.Pending().IsZero() && !released
}
