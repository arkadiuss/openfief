package app

import (
	"context"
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
	return l.onIntent(ctx, id, func(s *step, p *Placed) error {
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
	return l.onIntent(ctx, id, func(s *step, p *Placed) error {
		return s.move(p, func(i *execution.Intent) (execution.Intent, error) { return i.AutoApprove(&s.was.Fief) })
	})
}

// Deny ends an intent the owner denied and releases its reservation.
func (l *BudgetLedger) Deny(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, func(s *step, p *Placed) error { return s.release(p, (*execution.Intent).Deny) })
}

// Expire ends an intent that expired before it was routed and releases its
// reservation. A routed one's expiry cancels its order (Cancel).
func (l *BudgetLedger) Expire(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, func(s *step, p *Placed) error { return s.release(p, (*execution.Intent).Expire) })
}

// BrokerReject ends a routed intent whose order the broker refused and releases
// its reservation. It is refused once the broker has accepted the order.
func (l *BudgetLedger) BrokerReject(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, func(s *step, p *Placed) error {
		if p.Order != nil {
			return &execution.OrderTransitionError{From: p.Order.State, Event: execution.EventBrokerReject}
		}
		return s.release(p, (*execution.Intent).BrokerReject)
	})
}

// Accept records the working order the broker accepted for a routed intent.
func (l *BudgetLedger) Accept(ctx context.Context, id execution.IntentID, o *execution.Order) (Outcome, error) {
	return l.onIntent(ctx, id, func(s *step, p *Placed) error {
		if p.Order != nil {
			return &execution.OrderTransitionError{From: p.Order.State, Event: execution.EventBrokerAccept}
		}
		order, err := p.Intent.Accept(o)
		if err != nil {
			return fmt.Errorf("accepting the order: %w", err)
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
// booked in whatever state the fief is, and one that breaches suspends the fief
// (Outcome). One whose execution ID is booked to this order already changes
// nothing; one booked to another order fails with fiefsapp.ErrFillElsewhere.
//
// It fails and stores nothing only when it can't be booked at all, so the
// gateway reports it again. The fee schedule is needed only for a fill that took
// more than its reservation held. What the fill swept moves the fief's peak
// (D-272), but a fill never waits for a valuation: the sweep is given its value
// once the fill is stored, and Outcome.Unvalued says when it couldn't be.
func (l *BudgetLedger) Fill(ctx context.Context, id execution.IntentID, f *execution.Fill) (Booked, error) {
	var booked Booked
	fief, err := l.store.Fief(ctx, id)
	if err != nil {
		return Booked{}, fmt.Errorf("booking a fill: %w", err)
	}
	fees := l.feesOrNone(ctx, fief)
	booked.Outcome, err = l.change(ctx, fief, func(ctx context.Context, s *step) error {
		p, bad := l.store.Intent(ctx, id)
		if bad != nil {
			return fmt.Errorf("reading the intent: %w", bad)
		}
		return s.bookOrder(&p, f, fees, &booked)
	})
	if err != nil {
		return Booked{}, fmt.Errorf("booking a fill: %w", err)
	}
	if booked.Booking.Swept.Sign() > 0 {
		booked.Unvalued = l.values.ValueFlows(ctx, fief) != nil
	}
	return booked, nil
}

// bookOrder books the fill f to p's order and to the fief, unless the order has
// it already, and says in booked what it did.
func (s *step) bookOrder(p *Placed, f *execution.Fill, fees fiefs.FeeSchedule, booked *Booked) error {
	if p.Order == nil {
		return ErrNoOrder
	}
	order, found, err := p.Order.Fill(f)
	if err != nil {
		return fmt.Errorf("filling the order: %w", err)
	}
	if found.Repeated {
		s.same, booked.Repeated = true, true
		return nil
	}
	if booked.Booking, err = s.book(&p.Intent, f, found.Breaches, fees); err != nil {
		return err
	}
	s.changed = append(s.changed, Placed{Intent: p.Intent, Order: &order})
	return nil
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
	}
	s.fill = &fiefsapp.Fill{ID: f.ID, Reservation: i.Decision.Reservation, Booking: booking}
	return booking, nil
}

// dayOf returns the day, in UTC, of a fill, which its lot is dated.
func dayOf(at time.Time) (kernel.Date, error) {
	at = at.UTC()
	d, err := kernel.NewDate(at.Year(), at.Month(), at.Day())
	if err != nil || at.IsZero() {
		return kernel.Date{}, fmt.Errorf("%w: a fill needs its time", execution.ErrInvalidFill)
	}
	return d, nil
}

// feesOrNone returns the fief's fee schedule, or one that fails whenever it is
// asked, so an unreadable schedule stops only a fill that needs it.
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
	return l.onIntent(ctx, id, func(s *step, p *Placed) error {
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
// is booked, and releases what its reservation still holds
// (execution.Order.Commit). No fill can be booked to the order afterwards, so
// when to settle is the caller's to decide.
func (l *BudgetLedger) Settle(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, func(s *step, p *Placed) error {
		if p.Order == nil {
			return ErrNoOrder
		}
		order, err := p.Order.Commit()
		if err != nil {
			return fmt.Errorf("settling the order: %w", err)
		}
		if s.next, _, err = s.next.Release(p.Intent.Decision.Reservation); err != nil {
			return fmt.Errorf("releasing the reservation: %w", err)
		}
		s.changed = append(s.changed, Placed{Intent: p.Intent, Order: &order})
		return nil
	})
}

// onIntent runs a use case on one intent, under its fief's lock.
func (l *BudgetLedger) onIntent(ctx context.Context, id execution.IntentID, do func(*step, *Placed) error) (Outcome, error) {
	fief, err := l.store.Fief(ctx, id)
	if err != nil {
		return Outcome{}, fmt.Errorf("finding the intent: %w", err)
	}
	return l.change(ctx, fief, func(ctx context.Context, s *step) error {
		p, err := l.store.Intent(ctx, id)
		if err != nil {
			return fmt.Errorf("reading the intent: %w", err)
		}
		return do(s, &p)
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
