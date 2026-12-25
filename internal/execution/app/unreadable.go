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
	case errors.Is(err, fiefsapp.ErrFillElsewhere):
		return WhyTaken
	case errors.Is(err, errOthersOrder):
		return WhyUnexplained
	case errors.Is(err, ErrOtherAccount):
		return WhyOtherAccount
	case errors.Is(err, execution.ErrInvalidOrder), errors.Is(err, execution.ErrInvalidFill), errors.Is(err, fiefs.ErrInvalidFill):
		return WhyInvalidOrder
	}
	return ""
}

// errOthersOrder reports that a fill of an intent never routed names the order of
// another fief.
var errOthersOrder = errors.New("the order is another fief's")

// misreported says whether err is the report's own fault: no repair of the rows
// makes it a fill of the order it names.
func misreported(err error) bool { return refusal(err) != "" }

// asDamage returns err, of booking a fill to rows that were read, as ErrCorrupt
// unless the report is at fault: a fill is always booked (D-247), so rows that
// refuse one are damaged.
func asDamage(err error) error {
	if misreported(err) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrCorrupt, err)
}

// keepAfter keeps a fill that failed to be booked with cause. When that fails the
// error is of the keeping alone, with the cause in its text: nothing is stored then,
// so nobody may take the fill for one that was refused and is done with.
func (l *BudgetLedger) keepAfter(
	ctx context.Context, cause error, why Why, fief fiefs.ID, id execution.IntentID, o *execution.Order, f *execution.Fill,
) (Booked, error) {
	booked, err := l.keep(ctx, why, fief, id, o, f)
	if err != nil {
		return Booked{}, fmt.Errorf("%w (it wasn't booked: %s)", err, cause.Error())
	}
	return booked, nil
}

// keep keeps a fill of the intent id that wasn't booked, with its event, unless
// it is booked or kept already (Store.KeepUnbooked). One whose execution ID another
// order has is kept for that, whatever else is wrong with it.
//
// It suspends the fief, which is empty when the intent is unknown, and every other that
// has the order the report names, unless its books have the fill. It holds them all
// first, so that it never crosses a booking of the same fill.
func (l *BudgetLedger) keep(ctx context.Context, why Why, fief fiefs.ID, id execution.IntentID, o *execution.Order, f *execution.Fill) (Booked, error) {
	u := &UnbookedFill{Why: why, Order: *o, Fill: *f}
	u.Intent.ID = id
	var (
		kept bool
		out  Outcome
	)
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		held, err := l.holdAll(ctx, u, fief)
		if err != nil {
			return err
		}
		at, err := l.now(ctx)
		if err != nil {
			return err
		}
		if kept, err = l.storeKept(ctx, u, at); err != nil || !kept {
			return err
		}
		e := u.event()
		e.Fief, e.At, e.By = fief, at, fiefsapp.PartyBroker
		if failed := l.publish(ctx, []fiefsapp.Event{e}); failed != nil {
			return failed
		}
		out, err = l.stopMissing(ctx, u, fief, held)
		return err
	})
	if err != nil {
		return Booked{}, fmt.Errorf("keeping a fill: %w", err)
	}
	if !kept {
		return Booked{Repeated: true}, nil
	}
	out.Unbooked = u.Why
	return Booked{Outcome: out}, nil
}

// storeKept stores the kept fill u, as WhyTaken when another order has its execution
// ID, and says whether it did (Store.KeepUnbooked).
func (l *BudgetLedger) storeKept(ctx context.Context, u *UnbookedFill, at time.Time) (bool, error) {
	kept, err := l.store.KeepUnbooked(ctx, u, at)
	if errors.Is(err, fiefsapp.ErrFillElsewhere) {
		u.Why = WhyTaken
		kept, err = l.store.KeepUnbooked(ctx, u, at)
	}
	return kept, err //nolint:wrapcheck // the caller says what failed
}

// stopMissing suspends the fief of the intent of the kept fill u, and those of the held
// ones whose order it names and whose books lack it. The outcome is the first's, with
// what the others' orders and intents need added.
func (l *BudgetLedger) stopMissing(ctx context.Context, u *UnbookedFill, fief fiefs.ID, held []fiefs.ID) (Outcome, error) {
	var out Outcome
	for _, id := range held {
		if id != fief {
			lacks, err := l.lacks(ctx, id, u)
			if err != nil {
				return Outcome{}, err
			}
			if !lacks {
				continue
			}
		}
		stopped, err := l.stopActive(ctx, id)
		if err != nil {
			return Outcome{}, err
		}
		if id == fief {
			out.Fief = stopped.Fief
		}
		out.Cancel = append(out.Cancel, stopped.Cancel...)
		out.NotListed = append(out.NotListed, stopped.NotListed...)
		out.Released = append(out.Released, stopped.Released...)
		out.Unreleased = append(out.Unreleased, stopped.Unreleased...)
	}
	return out, nil
}

// lacks says whether the kept fill u may be of an order of the fief that doesn't have
// it.
func (l *BudgetLedger) lacks(ctx context.Context, fief fiefs.ID, u *UnbookedFill) (bool, error) {
	kept, err := l.store.Unresolved(ctx, fief)
	if err != nil {
		return false, fmt.Errorf("reading the kept fills: %w", err)
	}
	return slices.Contains(kept, u.name()), nil
}

// name returns the name that the fill is kept under.
func (u *UnbookedFill) name() KeptName {
	return KeptName{Fill: u.Fill.ID, Intent: u.Intent.ID, Order: u.Order.BrokerID, Account: u.Order.Account}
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

// holdAll locks the fief, unless it is empty, and every fief that has the order u names,
// and returns them. It takes them in the order of their IDs, as whoever locks several
// does, so that two reports that cross never wait for each other. It gives u its intent
// (readIntent).
func (l *BudgetLedger) holdAll(ctx context.Context, u *UnbookedFill, fief fiefs.ID) ([]fiefs.ID, error) {
	ids, err := l.store.Owners(ctx, &u.Order)
	if err != nil {
		return nil, fmt.Errorf("finding the order's fief: %w", err)
	}
	if fief != "" {
		ids = append(ids, fief)
	}
	if ids, err = l.hold(ctx, ids); err != nil {
		return nil, err
	}
	if fief == "" {
		return ids, nil
	}
	return ids, l.readIntent(ctx, u, fief)
}

// hold locks the fiefs in the order of their IDs, each once, and returns them so.
func (l *BudgetLedger) hold(ctx context.Context, ids []fiefs.ID) ([]fiefs.ID, error) {
	slices.Sort(ids)
	ids = slices.Compact(ids)
	for _, id := range ids {
		if _, err := l.fiefs.Lock(ctx, id); err != nil && !unreadable(err) {
			return nil, fmt.Errorf("locking the fief: %w", err)
		}
	}
	return ids, nil
}

// checkOwner fails with errOthersOrder when another fief than the one held has the order
// o: that one can only be held before it (holdAll).
func (l *BudgetLedger) checkOwner(ctx context.Context, held fiefs.ID, o *execution.Order) error {
	owners, err := l.store.Owners(ctx, o)
	if err != nil {
		return fmt.Errorf("finding the order's fief: %w", err)
	}
	if slices.ContainsFunc(owners, func(id fiefs.ID) bool { return id != held }) {
		return errOthersOrder
	}
	return nil
}

// readIntent gives u its intent, of the fief, or its ID and its fief alone when it can't
// be read.
func (l *BudgetLedger) readIntent(ctx context.Context, u *UnbookedFill, fief fiefs.ID) error {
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
	if !dated(f.At) {
		return WhyNoTime
	}
	return ""
}

// dated says whether at is a time with a day that can be written.
func dated(at time.Time) bool {
	y := at.UTC().Year()
	return !at.IsZero() && y >= 1 && y <= lastYear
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
// it, and may be called again. The caller calls it as soon as the rows are repaired:
// until then the fief's orders aren't settled, nor is it approved again or handed
// over (ErrFillKept).
func (l *BudgetLedger) BookKept(ctx context.Context, fief fiefs.ID) ([]KeptFill, error) {
	kept, err := l.store.Unreadable(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("reading the kept fills: %w", err)
	}
	var out []KeptFill
	for i := range kept {
		u := &kept[i]
		booked, err := l.bookOrRefuse(ctx, fief, u.Intent.ID, &u.Order, &u.Fill)
		if err != nil {
			return out, fmt.Errorf("booking the kept fill %s: %w", u.Fill.ID, err)
		}
		out = append(out, KeptFill{Booked: booked, Intent: u.Intent.ID, Fill: u.Fill.ID})
	}
	return out, nil
}

// noneKept fails with ErrFillKept while a fill of the fief's orders is kept that
// isn't in its books and concerns says matters. The caller holds the fief.
func (l *BudgetLedger) noneKept(ctx context.Context, fief fiefs.ID, concerns func(*KeptName) bool) error {
	kept, err := l.store.Unresolved(ctx, fief)
	if err != nil {
		return fmt.Errorf("reading the kept fills: %w", err)
	}
	for i := range kept {
		if concerns(&kept[i]) {
			return fmt.Errorf("%w: %s", ErrFillKept, kept[i].Fill)
		}
	}
	return nil
}

// anyKept has every kept fill matter: which holding or cost of the fief is wrong
// isn't known.
func anyKept(*KeptName) bool { return true }

// names says whether the report of the kept fill k named p's intent or its order. One
// that named no account may be of any.
func (p *Placed) names(k *KeptName) bool {
	return k.Intent == p.Intent.ID ||
		(k.Order != "" && p.Order != nil && k.Order == p.Order.BrokerID && (k.Account == "" || k.Account == p.Order.Account))
}
