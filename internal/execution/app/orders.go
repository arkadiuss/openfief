package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// Approved is what the owner's approval of an intent did, and in Result what came
// of the second check (execution.ApprovalResult).
type Approved struct {
	Outcome

	Result execution.ApprovalResult
}

// Approve takes the owner's approval by of an intent that awaits them. The fief's
// rules check it once more, on the market data and the agent's intents as they
// are now (D-277, execution.Intent.Approve), and what comes of that is the domain's
// to say. ApprovalRouted routes it, and sending its order is the gateway's.
// ApprovalDenied is no error: it releases the intent and its reservation.
// ApprovalNotTaken writes nothing: the intent keeps waiting, and Result.Missing says
// what the rules lacked. When the rules or the market data can't be read at all it
// fails with ErrUnavailable, and writes nothing either (D-248).
func (l *BudgetLedger) Approve(ctx context.Context, id execution.IntentID, by fiefs.Approval) (Approved, error) {
	if by == "" {
		return Approved{}, fmt.Errorf("%w: an intent", fiefs.ErrApprovalNeeded)
	}
	// An intent never changes its fief or its instrument.
	was, err := l.store.Intent(ctx, id)
	if err != nil {
		return Approved{}, fmt.Errorf("reading the intent: %w", err)
	}
	book, err := l.rulebook(ctx, was.Intent.Fief, was.Intent.Instrument)
	if err != nil {
		return Approved{}, fmt.Errorf("approving the intent: %w", err)
	}
	var out Approved
	out.Outcome, err = l.onIntent(ctx, id, func(ctx context.Context, s *step, p *Placed) error {
		state, bad := l.state(ctx, book, s.was, l.now().UTC())
		if bad != nil {
			return bad
		}
		if out.Result, bad = p.Intent.Approve(&book.policy, state); bad != nil {
			return fmt.Errorf("approving the intent: %w", bad)
		}
		s.approval = by
		return s.approved(p, &out.Result)
	})
	if err != nil {
		return Approved{}, err
	}
	return out, nil
}

// approved does what came of the second check of p's intent.
func (s *step) approved(p *Placed, r *execution.ApprovalResult) error {
	decided := func(*execution.Intent) (execution.Intent, error) { return r.Intent, nil }
	switch r.Outcome {
	case execution.ApprovalRouted:
		return s.move(p, decided)
	case execution.ApprovalDenied:
		return s.release(p, decided)
	case execution.ApprovalNotTaken:
		s.same = true
		return nil
	}
	return fmt.Errorf("%w: an unknown outcome of the approval", execution.ErrInvalidDecision)
}

// Route routes a reserved intent of a fief in autotrade mode
// (execution.Intent.AutoApprove).
func (l *BudgetLedger) Route(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, func(_ context.Context, s *step, p *Placed) error {
		return s.move(p, func(i *execution.Intent) (execution.Intent, error) { return i.AutoApprove(&s.was.Fief) })
	})
}

// Deny ends an intent the owner denied and releases its reservation.
func (l *BudgetLedger) Deny(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, func(_ context.Context, s *step, p *Placed) error { return s.release(p, (*execution.Intent).Deny) })
}

// Expire ends an intent that expired before it was routed and releases its
// reservation. A routed one's expiry cancels its order (Cancel).
func (l *BudgetLedger) Expire(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, func(_ context.Context, s *step, p *Placed) error { return s.release(p, (*execution.Intent).Expire) })
}

// BrokerReject ends a routed intent whose order the broker refused and releases
// its reservation. It is refused once the broker has accepted the order.
func (l *BudgetLedger) BrokerReject(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, func(_ context.Context, s *step, p *Placed) error {
		if p.Order != nil {
			return &execution.OrderTransitionError{From: p.Order.State, Event: execution.EventBrokerReject}
		}
		return s.release(p, (*execution.Intent).BrokerReject)
	})
}

// Accept records the working order the broker accepted for a routed intent. The
// acceptance of an order that a fill started already (Fill), or a repeated one,
// changes nothing: the intent keeps the order it has.
func (l *BudgetLedger) Accept(ctx context.Context, id execution.IntentID, o *execution.Order) (Outcome, error) {
	return l.onIntent(ctx, id, func(ctx context.Context, s *step, p *Placed) error {
		if o.Account == "" {
			return fmt.Errorf("%w: it names no account", execution.ErrInvalidOrder)
		}
		if p.Order != nil && p.Order.BrokerID == o.BrokerID && p.Order.Account == o.Account {
			s.same = true
			return nil
		}
		if p.Order != nil {
			return &execution.OrderTransitionError{From: p.Order.State, Event: execution.EventBrokerAccept}
		}
		order, err := p.Intent.Accept(o)
		if err != nil {
			return fmt.Errorf("accepting the order: %w", err)
		}
		if err := l.checkAccount(ctx, s.was.Fief.ID, o); err != nil {
			return err
		}
		s.changed = append(s.changed, Placed{Intent: p.Intent, Order: &order})
		return nil
	})
}

// Booked is what booking a fill did. Repeated says the fill was booked before,
// so nothing changed.
type Booked struct {
	Outcome

	Booking  fiefs.Booking
	Repeated bool
}

// Fill books a fill of the intent's order (D-247): against the order, the
// fief's budget and its lots at once. A fill is the broker's fact, so it is
// booked whatever became of the fief, the intent and the order by then, also
// with the fee schedule unreadable, and one that breaches suspends the fief
// (Outcome). o is the broker's order the fill names, with its account, as Accept
// takes it: an intent with no order yet gets that one (execution.Intent.Fill).
//
// One that no fief can take, whatever the reason (Why), is kept apart, as the
// broker may never report it again (UnbookedFill, Outcome.Unbooked). One kept
// because rows can't be read or take no fill is booked once they are repaired
// (BookKept).
//
// One whose execution ID is booked to this order already changes nothing; one
// another order of the account has fails with fiefsapp.ErrFillElsewhere, as it is
// stored there. Otherwise only a report that is no fill fails, with
// execution.ErrInvalidFill, and one the database can't store. What the fill swept
// moves the fief's peak (D-272), but a fill never waits for a valuation: the sweep
// is given its value once the fill is stored, and Outcome.Unvalued says when it
// couldn't be.
func (l *BudgetLedger) Fill(ctx context.Context, id execution.IntentID, o *execution.Order, f *execution.Fill) (Booked, error) {
	if err := checkAlone(f); err != nil {
		return Booked{}, fmt.Errorf("booking a fill: %w", err)
	}
	fief, err := l.store.Fief(ctx, id)
	if errors.Is(err, ErrUnknownIntent) {
		return l.keep(ctx, WhyUnknownIntent, "", id, o, f)
	}
	if err != nil {
		return Booked{}, fmt.Errorf("booking a fill: %w", err)
	}
	booked, err := l.bookOrRefuse(ctx, fief, id, o, f)
	if err == nil || !unreadable(err) {
		return booked, err
	}
	return l.keepAfter(ctx, err, WhyUnreadable, fief, id, o, f)
}

// bookOrRefuse books a fill as Fill does, or keeps it when it is no fill of the
// intent's order, but fails when the rows it needs can't be read (unreadable).
func (l *BudgetLedger) bookOrRefuse(ctx context.Context, fief fiefs.ID, id execution.IntentID, o *execution.Order, f *execution.Fill) (Booked, error) {
	if !named(o, f) {
		return l.keep(ctx, WhyInvalidOrder, fief, id, o, f)
	}
	booked, err := l.bookFill(ctx, fief, id, o, f)
	if why := refusal(err); why != "" {
		return l.keepAfter(ctx, err, why, fief, id, o, f)
	}
	return booked, err
}

// bookFill books a fill as Fill does, but fails when it is no fill of the
// intent's order (refusal) or the rows it needs can't be read (unreadable).
func (l *BudgetLedger) bookFill(ctx context.Context, fief fiefs.ID, id execution.IntentID, o *execution.Order, f *execution.Fill) (Booked, error) {
	var (
		booked   Booked
		unbooked *UnbookedFill
		err      error
	)
	fees := l.feesOrNone(ctx, fief)
	booked.Outcome, err = l.change(ctx, fief, func(ctx context.Context, s *step) error {
		if failed := l.bookIntent(ctx, s, id, o, f, fees, &booked); failed != nil {
			return failed
		}
		unbooked = s.unbooked
		// Only a new fill of an order of the fief's has to be on its account.
		if len(s.changed) > 0 {
			if failed := l.checkAccount(ctx, fief, o); failed != nil {
				return failed
			}
		}
		return l.keepUnbooked(ctx, s, &booked)
	})
	if err != nil {
		return Booked{}, fmt.Errorf("booking a fill: %w", err)
	}
	if unbooked != nil && !booked.Repeated {
		booked.Unbooked = unbooked.Why
	}
	if booked.Booking.Swept.Sign() > 0 {
		booked.Unvalued = l.money.ValueFlows(ctx, fief) != nil
	}
	return booked, nil
}

// bookIntent reads the intent id and books the fill to it (bookOrder).
func (l *BudgetLedger) bookIntent(
	ctx context.Context, s *step, id execution.IntentID, o *execution.Order, f *execution.Fill, fees fiefs.FeeSchedule, booked *Booked,
) error {
	p, err := l.store.Intent(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the intent: %w", err)
	}
	if err := s.bookOrder(&p, o, f, fees, booked); err != nil {
		return asDamage(err)
	}
	return nil
}

// keepUnbooked stores the fill the step left unbooked, if it did.
func (l *BudgetLedger) keepUnbooked(ctx context.Context, s *step, booked *Booked) error {
	if s.unbooked == nil {
		return nil
	}
	kept, err := l.store.KeepUnbooked(ctx, s.unbooked, l.now().UTC())
	if err != nil {
		return fmt.Errorf("keeping a fill no fief takes: %w", err)
	}
	s.same, booked.Repeated = !kept, !kept
	return nil
}

// checkAccount checks that the broker's order o is on the fief's account, the
// one its orders before are on: a fief trades on one, and within it a fill is
// known by its execution ID alone.
func (l *BudgetLedger) checkAccount(ctx context.Context, fief fiefs.ID, o *execution.Order) error {
	account, err := l.store.Account(ctx, fief)
	if err != nil {
		return fmt.Errorf("reading the fief's account: %w", err)
	}
	if account != "" && account != o.Account {
		return ErrOtherAccount
	}
	return nil
}

// named says whether the report names an order: its account and broker ID, which
// key the fill, and a quantity and limit price that are none or amounts in the
// fill's currency.
func named(o *execution.Order, f *execution.Fill) bool {
	return o.Account != "" && o.BrokerID != "" && o.Quantity.Sign() >= 0 && o.Limit.Sign() >= 0 &&
		(o.Limit.IsZero() || o.Limit.Currency().Equal(f.Price.Currency()))
}

// bookOrder books the fill f of the broker's order o to p's order and to the
// fief, unless the order has it already, and says in booked what it did. One no
// fief can take is left in s.unbooked.
func (s *step) bookOrder(p *Placed, o *execution.Order, f *execution.Fill, fees fiefs.FeeSchedule, booked *Booked) error {
	order, found, err := p.fill(o, f)
	if err != nil {
		return fmt.Errorf("filling the order: %w", err)
	}
	switch {
	case found.Repeated:
		s.same, booked.Repeated = true, true
		return nil
	case found.Unexplained:
		s.unbooked = &UnbookedFill{Why: WhyUnexplained, Intent: p.Intent, Order: *o, Fill: *f}
		return nil
	}
	if booked.Booking, err = s.book(&p.Intent, f, found.Breaches, fees); err != nil {
		return err
	}
	if s.fill != nil {
		s.fill.Account = o.Account
	}
	if booked.Booking.OutsideFief {
		s.unbooked = &UnbookedFill{Why: WhyOutsideFief, Intent: p.Intent, Order: *o, Fill: *f}
	}
	s.changed = append(s.changed, Placed{Intent: p.Intent, Order: &order})
	return nil
}

// fill books the fill f of the broker's order o to p's order, or starts the
// order with it (execution.Intent.Fill). An order cancelled before the broker
// accepted it learns here which one it was.
func (p *Placed) fill(o *execution.Order, f *execution.Fill) (execution.Order, execution.FillBooking, error) {
	if p.Order == nil {
		return p.Intent.Fill(o, f) //nolint:wrapcheck // the caller says what failed
	}
	order := *p.Order
	if order.BrokerID == "" {
		order.BrokerID, order.Account = o.BrokerID, o.Account
	}
	if order.BrokerID != o.BrokerID || order.Account != o.Account {
		return execution.Order{}, execution.FillBooking{}, fmt.Errorf("%w: the fill is of another order than the intent's", execution.ErrInvalidOrder)
	}
	return order.Fill(f) //nolint:wrapcheck // the caller says what failed
}

// book books the fill f of i, with the breaches the order found, to the fief's
// budget and lots.
func (s *step) book(i *execution.Intent, f *execution.Fill, breaches []fiefs.Breach, fees fiefs.FeeSchedule) (fiefs.Booking, error) {
	var (
		booking fiefs.Booking
		err     error
	)
	if i.Side == execution.SideBuy {
		p := &fiefs.Purchase{ID: f.ID, Instrument: i.Instrument, Units: f.Quantity, Price: f.Price, Cost: f.Cost(), Fee: f.Fee, Breaches: breaches}
		day, bad := dayOf(f.At)
		if bad != nil {
			return fiefs.Booking{}, bad
		}
		s.next, booking, err = s.was.Fief.Commit(i.Decision.Reservation, p, fees)
		s.lots = fiefsapp.OpenLot(s.was.Lots, p, day)
	} else {
		lots, cost, bad := fiefsapp.ConsumeLots(s.was.Lots, i.Instrument, f.Quantity, f.Price.Currency())
		if bad != nil {
			return fiefs.Booking{}, fmt.Errorf("selling the lots: %w", bad)
		}
		s.next, booking, err = s.was.Fief.Sell(i.Decision.Reservation, &fiefs.Sale{
			ID: f.ID, Instrument: i.Instrument, Units: f.Quantity, Price: f.Price, LotsCost: cost, Proceeds: f.Cost(), Fee: f.Fee, Breaches: breaches,
		}, fees)
		s.lots = lots
	}
	switch {
	case err != nil:
		return fiefs.Booking{}, fmt.Errorf("booking to the fief: %w", err)
	case booking.Repeated:
		// The order doesn't have it, so another of the fief's orders does.
		return fiefs.Booking{}, fiefsapp.ErrFillElsewhere
	case booking.OutsideFief:
		s.lots = s.was.Lots
		return booking, nil
	}
	s.fill = &fiefsapp.Fill{ID: f.ID, Reservation: i.Decision.Reservation, Booking: booking}
	return booking, nil
}

// dayOf returns the day, in UTC, of a fill, which its lot is dated.
func dayOf(at time.Time) (kernel.Date, error) {
	at = at.UTC()
	d, err := kernel.NewDate(at.Year(), at.Month(), at.Day())
	if err != nil {
		return kernel.Date{}, fmt.Errorf("%w: the day it was made: %w", execution.ErrInvalidFill, err)
	}
	return d, nil
}

// feesOrNone returns the fief's fee schedule, or one that fails whenever it is
// asked: a fill that needs it is then booked with its fee unchecked
// (fiefs.BreachFeeNotChecked).
func (l *BudgetLedger) feesOrNone(ctx context.Context, fief fiefs.ID) fiefs.FeeSchedule { //nolint:ireturn // the port's own type
	fees, err := l.sources.Fees(ctx, fief)
	if err != nil {
		return noFees{err: err}
	}
	return fees
}

// noFees is the schedule of a broker whose fees can't be read.
type noFees struct{ err error }

// Fee fails.
func (n noFees) Fee(kernel.Quantity, kernel.Money) (kernel.Money, error) {
	return kernel.Money{}, fmt.Errorf("%w: reading the fees: %w", ErrUnavailable, n.err)
}

// onIntent runs a use case on one intent, under its fief's lock.
func (l *BudgetLedger) onIntent(ctx context.Context, id execution.IntentID, do func(context.Context, *step, *Placed) error) (Outcome, error) {
	fief, err := l.store.Fief(ctx, id)
	if err != nil {
		return Outcome{}, fmt.Errorf("finding the intent: %w", err)
	}
	return l.change(ctx, fief, func(ctx context.Context, s *step) error {
		p, err := l.store.Intent(ctx, id)
		if err != nil {
			return fmt.Errorf("reading the intent: %w", err)
		}
		return do(ctx, s, &p)
	})
}

// move moves p's intent, and leaves its reservation as it is.
func (s *step) move(p *Placed, to func(*execution.Intent) (execution.Intent, error)) error {
	next, err := to(&p.Intent)
	if err != nil {
		return fmt.Errorf("moving the intent: %w", err)
	}
	s.changed = append(s.changed, Placed{Intent: next, Order: p.Order})
	return nil
}

// intentsOf returns the intents of ps.
func intentsOf(ps []Placed) []execution.Intent {
	out := make([]execution.Intent, 0, len(ps))
	for i := range ps {
		out = append(out, ps[i].Intent)
	}
	return out
}

// ordersOf returns the orders of ps.
func ordersOf(ps []Placed) []fiefs.BrokerOrder {
	out := make([]fiefs.BrokerOrder, 0, len(ps))
	for i := range ps {
		if ps[i].Order != nil {
			out = append(out, ps[i].Order)
		}
	}
	return slices.Clip(out)
}
