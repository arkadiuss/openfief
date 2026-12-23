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

// refusal returns why err says that a fill, in order by itself (checkAlone), is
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
	var kept bool
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		if why != WhyUnknownIntent {
			if err := l.holdFor(ctx, u, fief); err != nil {
				return err
			}
		}
		var err error
		at := l.now().UTC()
		if kept, err = l.store.KeepUnbooked(ctx, u, at); err != nil || !kept {
			return err //nolint:wrapcheck // wrapped below
		}
		e := u.event()
		e.Fief, e.At = fief, at
		return l.publish(ctx, []fiefsapp.Event{e})
	})
	if err != nil {
		return Booked{}, fmt.Errorf("keeping a fill: %w", err)
	}
	if !kept {
		return Booked{Repeated: true}, nil
	}
	return Booked{Outcome: Outcome{Unbooked: why}}, nil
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

// checkAlone checks of a fill what can be checked without its order, its time
// included, which dates its lot.
func checkAlone(f *execution.Fill) error {
	if f.At.IsZero() {
		return fmt.Errorf("%w: a fill needs its time", execution.ErrInvalidFill)
	}
	if _, err := dayOf(f.At); err != nil {
		return err
	}
	// An intent never routed checks a fill and books nothing.
	alone := &execution.Intent{Request: execution.Request{Limit: f.Price}}
	_, _, err := alone.Fill(&execution.Order{}, f)
	return err //nolint:wrapcheck // it says what is wrong with the fill
}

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
