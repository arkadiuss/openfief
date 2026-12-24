package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// unreadable says whether err means that stored rows stand in the fill's way:
// they make no fief, intent or order, or take no more, or are gone though the
// intent named them. Such a fill is kept until they are repaired. A database
// that fails is another matter.
func unreadable(err error) bool {
	return errors.Is(err, fiefsapp.ErrCorrupt) || errors.Is(err, ErrCorrupt) ||
		errors.Is(err, fiefsapp.ErrUnknownFief) || errors.Is(err, ErrUnknownIntent)
}

// refusal returns why err says that a fill, in order by itself (unbookable), is
// none of the order it was reported for, or empty when err is something else.
func refusal(err error) Why {
	switch {
	case errors.Is(err, ErrOtherAccount):
		return WhyOtherAccount
	case errors.Is(err, execution.ErrInvalidOrder), errors.Is(err, execution.ErrInvalidFill), errors.Is(err, fiefs.ErrInvalidFill):
		return WhyInvalidOrder
	}
	return ""
}

// misreported says whether err is the report's own fault: no repair of the rows
// makes it a fill of the order it names.
func misreported(err error) bool {
	return refusal(err) != "" || errors.Is(err, fiefsapp.ErrFillElsewhere)
}

// asDamage returns err, of booking a fill to rows that were read, as ErrCorrupt
// unless the report is at fault: a fill is always booked (D-247), so rows that
// refuse one are damaged.
func asDamage(err error) error {
	if misreported(err) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrCorrupt, err)
}

// keepAfter keeps a fill that failed to be booked with cause, and returns the
// cause too when that fails.
func (l *BudgetLedger) keepAfter(
	ctx context.Context, cause error, why Why, fief fiefs.ID, id execution.IntentID, o *execution.Order, f *execution.Fill,
) (Booked, error) {
	booked, err := l.keep(ctx, why, fief, id, o, f)
	if err != nil {
		return Booked{}, errors.Join(err, cause)
	}
	return booked, nil
}

// keep keeps a fill of the intent id that wasn't booked, with its event, unless
// it is booked or kept already (Store.KeepUnbooked). It holds the fief, unless the
// intent is unknown, so that it never crosses a booking of the same fill.
func (l *BudgetLedger) keep(ctx context.Context, why Why, fief fiefs.ID, id execution.IntentID, o *execution.Order, f *execution.Fill) (Booked, error) {
	u := &UnbookedFill{Why: why, Order: *o, Fill: *f}
	u.Intent.ID = id
	var (
		kept bool
		out  Outcome
	)
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		if why != WhyUnknownIntent {
			if err := l.holdFor(ctx, u, fief); err != nil {
				return err
			}
		}
		at, err := l.now(ctx)
		if err != nil {
			return err
		}
		if kept, err = l.store.KeepUnbooked(ctx, u, at); err != nil || !kept {
			return err //nolint:wrapcheck // wrapped below
		}
		e := u.event()
		e.Fief, e.At = fief, at
		if err = l.publish(ctx, []fiefsapp.Event{e}); err != nil || why == WhyUnknownIntent {
			return err
		}
		out, err = l.stopActive(ctx, fief)
		return err
	})
	if err != nil {
		return Booked{}, fmt.Errorf("keeping a fill: %w", err)
	}
	if !kept {
		return Booked{Repeated: true}, nil
	}
	out.Unbooked = why
	return Booked{Outcome: out}, nil
}

// stopActive suspends the fief, which the caller holds, if it is active: a fill of
// its orders isn't in its books, so what they say it may spend is wrong. It returns
// an empty outcome otherwise, also for a fief whose row is gone.
func (l *BudgetLedger) stopActive(ctx context.Context, fief fiefs.ID) (Outcome, error) {
	active, err := l.fiefs.Active(ctx, fief)
	if err != nil {
		return Outcome{}, fmt.Errorf("reading the fief's state: %w", err)
	}
	if !active {
		return Outcome{}, nil
	}
	return l.Suspend(ctx, fief, fiefs.SuspensionReconciliation)
}

// holdFor locks the fief and gives u its intent, or its ID and its fief alone when
// it can't be read.
func (l *BudgetLedger) holdFor(ctx context.Context, u *UnbookedFill, fief fiefs.ID) error {
	if _, err := l.fiefs.Lock(ctx, fief); err != nil && !unreadable(err) {
		return fmt.Errorf("locking the fief: %w", err)
	}
	id := u.Intent.ID
	p, err := l.store.Intent(ctx, id)
	if err != nil && !unreadable(err) {
		return fmt.Errorf("reading the intent: %w", err)
	}
	u.Intent = p.Intent
	u.Intent.ID, u.Intent.Fief = id, fief
	return nil
}

// checkIsFill checks that the report is of a fill at all, whatever else is wrong
// with it: units at a price, under the ID that keeps it from being booked twice.
func checkIsFill(f *execution.Fill) error {
	if f.ID == "" || f.Quantity.Sign() <= 0 || f.Price.Sign() <= 0 || f.Price.Currency().IsZero() {
		return fmt.Errorf("%w: a fill needs its execution ID, units and a price", execution.ErrInvalidFill)
	}
	return nil
}

// unbookable returns why a fill of any order can't be booked by what it says
// itself, or empty when it can be. The units were traded all the same.
func unbookable(f *execution.Fill) Why {
	if f.Fee.Sign() < 0 || !f.Fee.Currency().Equal(f.Price.Currency()) {
		return WhyFee
	}
	if y := f.At.UTC().Year(); f.At.IsZero() || y < 1 || y > lastYear {
		return WhyNoTime
	}
	return ""
}

// lastYear is the last one a date is written in and read back: it has four digits.
const lastYear = 9999

// KeptFill is what BookKept did with one fill kept for unreadable rows.
type KeptFill struct {
	Booked

	Intent execution.IntentID
	Fill   fiefs.FillID
}

// BookKept books the fills that were kept because rows of the fief couldn't be
// read (WhyUnreadable), once they can be: oldest first, each as Fill books one
// and in its own transaction. One that was booked meanwhile, by another call or
// a repeated report, isn't booked again, and one that turns out to be none of its
// order's is kept for that reason instead.
//
// It stops at the first fill whose rows still can't be read (ErrCorrupt or
// fiefsapp.ErrCorrupt) or whose storage fails, so that no later fill overtakes
// it, and may be called again. One that another order has by now stays kept: the
// others are booked, and the error says so for each. The caller calls it as soon
// as the rows are repaired, before the fief's orders are settled or it is handed
// over.
func (l *BudgetLedger) BookKept(ctx context.Context, fief fiefs.ID) ([]KeptFill, error) {
	kept, err := l.store.Unreadable(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("reading the kept fills: %w", err)
	}
	var (
		out    []KeptFill
		failed []error
	)
	for i := range kept {
		u := &kept[i]
		booked, err := l.bookOrRefuse(ctx, fief, u.Intent.ID, &u.Order, &u.Fill)
		if err == nil {
			out = append(out, KeptFill{Booked: booked, Intent: u.Intent.ID, Fill: u.Fill.ID})
			continue
		}
		failed = append(failed, fmt.Errorf("booking the kept fill %s: %w", u.Fill.ID, err))
		if !misreported(err) {
			break
		}
	}
	return out, errors.Join(failed...)
}
