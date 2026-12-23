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

// Approve routes an intent that awaits the owner, on their approval by
// (execution.Intent.Approve). Sending its order is the gateway's.
func (l *BudgetLedger) Approve(ctx context.Context, id execution.IntentID, by fiefs.Approval) (Outcome, error) {
	return l.onIntent(ctx, id, func(_ context.Context, s *step, p *Placed) error {
		if by == "" {
			return fmt.Errorf("%w: an intent", fiefs.ErrApprovalNeeded)
		}
		s.approval = by
		return s.move(p, func(i *execution.Intent) (execution.Intent, error) { return i.Approve(&s.was.Fief) })
	})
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
// Two kinds of fill no fief can take are kept apart (UnbookedFill): one of a
// fief handed over or closed (Outcome.OutsideFief), and one of an intent that
// was never routed (Outcome.Unexplained).
//
// A third is kept until it can be booked (Outcome.Unreadable, BookKept): one for
// a fief, an intent or an order whose rows can't be read or take no fill, as the
// broker may never report it again.
//
// One whose execution ID is booked to this order already changes nothing; one
// booked to another order of the account fails with fiefsapp.ErrFillElsewhere.
// Only what is no fill of this order fails otherwise, with
// execution.ErrInvalidFill, execution.ErrInvalidOrder or ErrOtherAccount, and one
// the database fails to store. What the fill swept moves the fief's peak
// (D-272), but a fill never waits for a valuation: the sweep is given its value
// once the fill is stored, and Outcome.Unvalued says when it couldn't be.
func (l *BudgetLedger) Fill(ctx context.Context, id execution.IntentID, o *execution.Order, f *execution.Fill) (Booked, error) {
	fief, err := l.store.Fief(ctx, id)
	if err != nil {
		return Booked{}, fmt.Errorf("booking a fill: %w", err)
	}
	booked, err := l.bookFill(ctx, fief, id, o, f)
	if err == nil || !unreadable(err) {
		return booked, err
	}
	booked, failed := l.keepUnreadable(ctx, fief, id, o, f)
	if failed != nil {
		return Booked{}, errors.Join(failed, err)
	}
	return booked, nil
}

// bookFill books a fill as Fill does, but fails when the rows it needs can't be
// read (unreadable).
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
		booked.OutsideFief, booked.Unexplained = unbooked.Why == WhyOutsideFief, unbooked.Why == WhyUnexplained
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

// checkReport checks what a report of a fill has to say besides what the domain
// checks: the account and the broker's order, which key it, and its time, which
// dates its lot. What it says of the order's quantity and limit is kept, so it
// has to be an amount in the fill's currency.
func checkReport(o *execution.Order, f *execution.Fill) error {
	switch {
	case o.Account == "" || o.BrokerID == "":
		return fmt.Errorf("%w: a fill names its account and the broker's order", execution.ErrInvalidOrder)
	case f.At.IsZero():
		return fmt.Errorf("%w: a fill needs its time", execution.ErrInvalidFill)
	case o.Quantity.Sign() < 0 || o.Limit.Sign() < 0 || (!o.Limit.IsZero() && !o.Limit.Currency().Equal(f.Price.Currency())):
		return fmt.Errorf("%w: its quantity or limit price is none", execution.ErrInvalidOrder)
	}
	return nil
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
	if err := checkReport(o, f); err != nil {
		return execution.Order{}, execution.FillBooking{}, err
	}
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

// Cancellation is the broker's confirmation that the rest of an order is
// cancelled: on the agent's request, a kill or its expiry (Event), and how many
// units it had filled in all by then.
type Cancellation struct {
	Event  execution.Event
	Filled kernel.Quantity
}

// ConfirmCancel records the broker's confirmation of a cancel (D-249). Only
// what it confirms unfilled is released: units it says are filled and hasn't
// reported yet stay reserved for their fills. It asks no rule, no market data
// and no fees, so it goes through whatever else is down (D-248). The same
// confirmation again changes nothing, as does one of an order that was filled
// in full first.
func (l *BudgetLedger) ConfirmCancel(ctx context.Context, id execution.IntentID, c Cancellation) (Outcome, error) {
	return l.onIntent(ctx, id, func(_ context.Context, s *step, p *Placed) error {
		if p.Order != nil && confirmed(p.Order, c.Filled) {
			s.same = true
			return nil
		}
		order, breaches, err := c.apply(p)
		if err != nil {
			return fmt.Errorf("cancelling the order: %w", err)
		}
		if s.next, err = s.next.Raise(breaches); err != nil {
			return fmt.Errorf("raising the breach: %w", err)
		}
		left := order.Unfilled()
		if s.next, _, err = s.next.ReleaseUnfilled(p.Intent.Decision.Reservation, &left); err != nil {
			return fmt.Errorf("releasing the unfilled part: %w", err)
		}
		s.changed = append(s.changed, Placed{Intent: p.Intent, Order: &order})
		return nil
	})
}

// confirmed says whether the order is done already as the broker says, with
// filled units filled in all. A second cancel that says otherwise is no repeat.
func confirmed(o *execution.Order, filled kernel.Quantity) bool {
	switch o.State {
	case execution.OrderCancelled:
		return o.ConfirmedFilled.Equal(filled)
	case execution.OrderFilled, execution.OrderCommitted, execution.OrderReconciled:
		return o.Filled().Equal(filled)
	case execution.OrderWorking, execution.OrderPartiallyFilled:
	}
	return false
}

// apply returns p's order, cancelled.
func (c *Cancellation) apply(p *Placed) (execution.Order, []fiefs.Breach, error) {
	if p.Order == nil {
		if c.Filled.Sign() != 0 {
			return execution.Order{}, nil, ErrNoOrder
		}
		o, err := p.Intent.CancelBeforeAccept(c.Event)
		return o, nil, err //nolint:wrapcheck // the caller says what failed
	}
	switch c.Event { //nolint:exhaustive // the three cancels; anything else is refused
	case execution.EventCancel:
		return p.Order.Cancel(c.Filled) //nolint:wrapcheck // the caller says what failed
	case execution.EventKill:
		return p.Order.Kill(c.Filled) //nolint:wrapcheck // the caller says what failed
	case execution.EventExpire:
		return p.Order.Expire(c.Filled) //nolint:wrapcheck // the caller says what failed
	default:
		return execution.Order{}, nil, &execution.OrderTransitionError{From: p.Order.State, Event: c.Event}
	}
}

// Settle ends a filled or cancelled order once every fill the broker confirmed
// is booked, and releases what its reservation still holds, if the fief has it
// still: a rejection or an earlier settlement released it already. The order is
// committed (execution.Order.Commit), but for one cancelled with nothing filled,
// which stays as it is while its intent is released
// (execution.Intent.ReleaseCancelled); a late fill of it can be settled in turn.
// A fill reported afterwards is still booked, but as
// one the order had no room and the fief no reservation for, so it suspends the
// fief (D-247): when to settle is the caller's to decide.
func (l *BudgetLedger) Settle(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, func(_ context.Context, s *step, p *Placed) error {
		if p.Order == nil {
			return ErrNoOrder
		}
		next, err := p.settle()
		if err != nil {
			return fmt.Errorf("settling the order: %w", err)
		}
		if _, held := s.next.Budget.Reservation(p.Intent.Decision.Reservation); held {
			if s.next, _, err = s.next.Release(p.Intent.Decision.Reservation); err != nil {
				return fmt.Errorf("releasing the reservation: %w", err)
			}
		}
		s.changed = append(s.changed, next)
		return nil
	})
}

// settle returns p with its order committed, or its intent released when the
// order is cancelled with nothing filled and nothing to come.
func (p *Placed) settle() (Placed, error) {
	next := *p
	if p.Order.State == execution.OrderCancelled && p.Order.Filled().IsZero() && p.Order.Pending().IsZero() {
		intent, err := p.Intent.ReleaseCancelled(p.Order)
		next.Intent = intent
		return next, err //nolint:wrapcheck // the caller says what failed
	}
	order, err := p.Order.Commit()
	next.Order = &order
	return next, err //nolint:wrapcheck // the caller says what failed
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
