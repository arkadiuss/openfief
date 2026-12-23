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

// misreported says whether err is the report's own fault: no repair of the rows
// makes it a fill of the order it names.
func misreported(err error) bool {
	for _, fault := range []error{execution.ErrInvalidFill, execution.ErrInvalidOrder, fiefs.ErrInvalidFill, fiefsapp.ErrFillElsewhere, ErrOtherAccount} {
		if errors.Is(err, fault) {
			return true
		}
	}
	return false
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

// keepUnreadable keeps a fill of the intent id that unreadable rows kept from
// being booked (WhyUnreadable), with its event, unless it is booked or kept
// already. It holds the fief, so that it never crosses a booking of the same
// fill.
func (l *BudgetLedger) keepUnreadable(ctx context.Context, fief fiefs.ID, id execution.IntentID, o *execution.Order, f *execution.Fill) (Booked, error) {
	if err := checkAlone(o, f); err != nil {
		return Booked{}, err
	}
	u := &UnbookedFill{Why: WhyUnreadable, Order: *o, Fill: *f}
	var kept bool
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		if _, err := l.fiefs.Lock(ctx, fief); err != nil && !unreadable(err) {
			return fmt.Errorf("locking the fief: %w", err)
		}
		p, err := l.store.Intent(ctx, id)
		if err != nil && !unreadable(err) {
			return fmt.Errorf("reading the intent: %w", err)
		}
		// Of an intent that can't be read, its ID and its fief are known.
		u.Intent = p.Intent
		u.Intent.ID, u.Intent.Fief = id, fief
		at := l.now().UTC()
		if kept, err = l.store.KeepUnbooked(ctx, u, at); err != nil || !kept {
			return err //nolint:wrapcheck // wrapped below
		}
		e := u.event()
		e.Fief, e.At = fief, at
		return l.publish(ctx, []fiefsapp.Event{e})
	})
	if err != nil {
		return Booked{}, fmt.Errorf("keeping a fill for unreadable rows: %w", err)
	}
	return Booked{Outcome: Outcome{Unreadable: kept}, Repeated: !kept}, nil
}

// checkAlone checks of a report what can be checked without its intent.
func checkAlone(o *execution.Order, f *execution.Fill) error {
	if err := checkReport(o, f); err != nil {
		return err
	}
	if _, err := dayOf(f.At); err != nil {
		return err
	}
	// An intent never routed checks a fill and books nothing.
	alone := &execution.Intent{Request: execution.Request{Limit: f.Price}}
	_, _, err := alone.Fill(o, f)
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
// a repeated report, isn't booked again.
//
// It stops at the first fill whose rows still can't be read (ErrCorrupt or
// fiefsapp.ErrCorrupt) or whose storage fails, so that no later fill overtakes
// it, and may be called again. A fill whose report turns out not to be of its
// order stays kept: the others are booked, and the error says so for each. The
// caller calls it as soon as the rows are repaired, before the fief's orders are
// settled or it is handed over.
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
		booked, err := l.bookFill(ctx, fief, u.Intent.ID, &u.Order, &u.Fill)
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
