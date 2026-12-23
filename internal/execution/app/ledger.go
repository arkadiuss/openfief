package app

import (
	"context"
	"fmt"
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
	outbox  fiefsapp.Outbox
	now     func() time.Time
}

// New returns the use cases over the two stores, which must join one
// transaction, with intents checked against sources, what a
// fief is worth told by money, the events put in outbox and the time taken from now.
func New(f Fiefs, store Store, sources Sources, money Money, outbox fiefsapp.Outbox, now func() time.Time) *BudgetLedger {
	return &BudgetLedger{fiefs: f, store: store, sources: sources, money: money, outbox: outbox, now: now}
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
	// event is what it does to the fief itself, if anything, and approval the
	// owner's approval of it.
	event    string
	approval fiefs.Approval
	// session is the owner's session behind a revoke or a settling.
	session fiefsapp.OwnerSessionID
	// voiding is why it voided the fief's approval, if it did.
	voiding fiefs.Voiding
	// note is an event of the order it changed besides those of the states, if
	// any, and unmoved says that no state changed.
	note    string
	unmoved bool
	// decision is the decision on the fief's mode or settings it is, if it is
	// one (decide).
	decision *fiefsapp.Decision
	// value is the fief's value around the cash flow the step is, if it is one
	// and not a fill's.
	value *fiefsapp.FlowValue
	// same says it changed nothing, so nothing is stored or published.
	same bool
}

// stepFunc fills in the step of one use case, from s.was.
type stepFunc func(ctx context.Context, s *step) error

// change runs one use case on the fief id: it locks the fief, computes the step
// and stores it with its events. A step that leaves the fief no longer active
// also releases its agent's intents that aren't orders yet, here and nowhere
// else, so no use case can suspend a fief and forget them.
func (l *BudgetLedger) change(ctx context.Context, id fiefs.ID, do stepFunc) (Outcome, error) {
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
		out.Fief = s.next.State
		if err != nil || !s.halted() {
			return err
		}
		// By the rows as the step left them.
		if out.OpenOrders, err = l.store.OpenOrders(ctx, id); err != nil {
			return fmt.Errorf("reading the fief's open orders: %w", err)
		}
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
// not yet routed are released with their reservations; a sell-all's, the owner's
// own, stay.
func (l *BudgetLedger) halt(ctx context.Context, s *step) error {
	if !s.halted() || s.was.Fief.State == s.next.State {
		return nil
	}
	open, err := l.store.Open(ctx, s.next.ID)
	if err != nil {
		return fmt.Errorf("reading the fief's open intents: %w", err)
	}
	for i := range open {
		p := &open[i]
		if at := s.find(p.Intent.ID); at != nil {
			p = at
		}
		if p.Intent.State == execution.StateRouted || p.Intent.State.Final() || p.Intent.Origin == execution.OriginSellAll {
			continue
		}
		if err := s.release(p, (*execution.Intent).Kill); err != nil {
			return err
		}
	}
	return nil
}

// decide makes the step the decision d, whose event and approval are then its
// own.
func (s *step) decide(d *fiefsapp.Decision) {
	s.decision, s.event, s.approval = d, string(d.Event), d.Approval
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

// release ends p's intent with end, and its reservation with it.
func (s *step) release(p *Placed, end func(*execution.Intent) (execution.Intent, error)) error {
	next, err := end(&p.Intent)
	if err != nil {
		return fmt.Errorf("ending the intent: %w", err)
	}
	if s.next, _, err = s.next.Release(next.Decision.Reservation); err != nil {
		return fmt.Errorf("releasing the reservation: %w", err)
	}
	s.changed = append(s.changed, Placed{Intent: next, Order: p.Order})
	return nil
}

// commit stores the step and its events.
func (l *BudgetLedger) commit(ctx context.Context, s *step, out *Outcome) error {
	at := l.now().UTC()
	c := &fiefsapp.Change{Was: s.was, Next: s.next, Lots: s.lots, Fill: s.fill, Decision: s.decision, Value: s.value, At: at}
	if err := l.fiefs.Save(ctx, c); err != nil {
		return fmt.Errorf("storing the fief: %w", err)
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
	return l.publish(ctx, s.events(at))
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
		e.Fief, e.At = s.next.ID, at
		out = append(out, e)
	}
	var fill fiefs.FillID
	if s.fill != nil {
		fill = s.fill.ID
		add(fiefsapp.Event{Kind: "fill.booked", Intent: string(s.fill.Reservation), Fill: fill})
	}
	if s.unbooked != nil {
		add(s.unbooked.event())
	}
	for i := range s.changed {
		done := s.changes(&s.changed[i])
		for j := range done {
			add(done[j])
		}
	}
	for _, b := range s.next.Breaches[len(s.was.Fief.Breaches):] {
		add(fiefsapp.Event{Kind: "breach." + string(b.Kind), Fill: fill})
	}
	if s.event != "" {
		add(fiefsapp.Event{Kind: "fief." + s.event, Approval: s.approval, Session: s.session, Voiding: s.voiding})
	}
	suspend := string(fiefs.EventSuspend)
	if s.next.State == fiefs.StateSuspended && s.was.Fief.State != fiefs.StateSuspended && s.event != suspend {
		add(fiefsapp.Event{Kind: "fief." + suspend, Fill: fill})
	}
	return out
}

// changes returns what the step did to p: its note, if it has one, and where p is
// now, if it moved.
func (s *step) changes(p *Placed) []fiefsapp.Event {
	var out []fiefsapp.Event
	if s.note != "" {
		out = append(out, fiefsapp.Event{Kind: s.note, Intent: string(p.Intent.ID), Session: s.session})
	}
	if !s.unmoved {
		out = append(out, p.event(s.approval))
	}
	return out
}

// event says that no fief took u, and why.
func (u *UnbookedFill) event() fiefsapp.Event {
	return fiefsapp.Event{Kind: "fill." + string(u.Why), Intent: string(u.Intent.ID), Fill: u.Fill.ID}
}

// event returns what p is now: the state of its order once it has one, but for
// an intent released with its order cancelled and nothing of it filled.
func (p *Placed) event(by fiefs.Approval) fiefsapp.Event {
	kind := "intent." + string(p.Intent.State)
	if p.Order != nil && (p.Intent.State != execution.StateReleased || !p.Order.Filled().IsZero()) {
		kind = "order." + string(p.Order.State)
	}
	return fiefsapp.Event{Kind: kind, Intent: string(p.Intent.ID), Approval: by}
}
