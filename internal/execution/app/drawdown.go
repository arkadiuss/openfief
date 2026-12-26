package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// Looks values a fief for its drawdown limit (fiefsapp.Worth).
type Looks interface {
	// Look values the locked fief at the end of each day that has no value yet, stores
	// those, and values it now, in the transaction ctx carries.
	Look(ctx context.Context, r *fiefsapp.Record) (fiefsapp.Look, error)
}

// Drawdowns check the fiefs against their drawdown limits (D-246).
type Drawdowns struct {
	ledger *BudgetLedger
	looks  Looks
}

// NewDrawdowns returns the checks over looks, which suspend a fief as ledger does.
func NewDrawdowns(ledger *BudgetLedger, looks Looks) *Drawdowns {
	return &Drawdowns{ledger: ledger, looks: looks}
}

// Drawdown is what a check of a fief against its drawdown limit found.
type Drawdown struct {
	Outcome

	// Reached says that the fief is suspended at its limit (fiefs.Fief.SuspendedAtLimit), by
	// this check or before it. The caller makes sure then that there is an attention item that
	// offers the owner a sell-all: nothing sells by itself. Every check says it until the
	// owner acts, so an item lost in a crash is raised by the next one.
	Reached bool
	// Unknown is why the fief's value now isn't known, not even by an old price
	// (fiefs.Book.LatestValue), nil when it is. The limit isn't
	// checked against it then, and the caller has to tell the owner, since the fief keeps
	// trading.
	Unknown *fiefs.ValueUnknownError
	// Unvalued is the sweep that has no value, when that is why the fief's isn't known, with
	// the day since when. The caller raises an attention item of its own from it: waiting
	// alone may never end it.
	Unvalued *fiefsapp.UnvaluedSweep
	// Missed are the days that couldn't be valued yet, which a later check tries again. The
	// last session's is always one (Unjudged leaves it out).
	Missed []fiefsapp.MissedDay
}

// Unwatched says whether the fief trades with its drawdown limit checked against nothing
// now, for the reason in Unknown, which the owner has to be told. Unjudged are the days in
// the past for which it wasn't checked either.
func (d *Drawdown) Unwatched() bool {
	return d.Fief == fiefs.StateActive && d.Unknown != nil
}

// Unjudged returns the missed days that the owner has to be told of: a fall on one was
// never judged, and what keeps it from having a value doesn't pass by itself with the next
// close (fiefs.UnknownWhy.Passes).
func (d *Drawdown) Unjudged() []fiefsapp.MissedDay {
	var out []fiefsapp.MissedDay
	for _, m := range d.Missed {
		if !m.Why.Why.Passes() {
			out = append(out, m)
		}
	}
	return out
}

// Check looks at the fief's value and suspends an active one that is its drawdown limit or
// more below its peak, or was at the end of a day that no check had valued before. It is to
// be called once a session's closes are in, once a fill is booked, which may have lost
// money, and once the owner acknowledges a price. Calling it again changes nothing.
//
// A value that isn't known suspends nothing and moves no peak: it is told as Unknown. The
// step holds the fief as any other suspension does (Suspend), and asks for no kill, since
// it only takes authority. An error is a fief that couldn't be checked at all.
func (d *Drawdowns) Check(ctx context.Context, fief fiefs.ID) (Drawdown, error) {
	for range checkTries {
		found, settled, err := d.check(ctx, fief)
		if err != nil || settled {
			return found, err
		}
	}
	return Drawdown{}, fmt.Errorf("%w: each time the fief was checked, a gain had just been swept", ErrUnavailable)
}

// checkTries is how often Check looks at a fief that sweeps a gain each time meanwhile.
const checkTries = 5

// check is Check once. It isn't settled when a fill swept a gain after the sweeps got their
// values and before the fief was held: that one waits for nothing but the next try.
func (d *Drawdowns) check(ctx context.Context, fief fiefs.ID) (Drawdown, bool, error) {
	// A sweep that waits for its value keeps the peak from being known.
	waits, err := asUnknown(d.ledger.money.ValueFlows(ctx, fief))
	if err != nil {
		return Drawdown{}, false, fmt.Errorf("checking the drawdown limit: %w", err)
	}
	var found Drawdown
	out, err := d.ledger.change(ctx, fief, func(ctx context.Context, s *step) error {
		s.same = true
		look, bad := d.looks.Look(ctx, s.was)
		if bad != nil {
			return fmt.Errorf("valuing the fief: %w", bad)
		}
		found = Drawdown{Unknown: look.Unknown, Unvalued: look.Unvalued, Missed: look.Missed}
		now, bad := reaches(&s.was.Fief, look.Found)
		found.Reached = now || s.was.Fief.SuspendedAtLimit()
		if bad != nil || !now {
			return bad
		}
		s.same = false
		return s.suspend(fiefs.SuspensionDrawdownLimit)
	})
	if err != nil {
		return Drawdown{}, false, err
	}
	if found.Unvalued != nil {
		if waits == nil {
			return Drawdown{}, false, nil
		}
		// Why the flow has none says more.
		found.Unknown, found.Unvalued.Why = waits, waits
	}
	found.Outcome = out
	return found, true, nil
}

// reaches says whether one of the valuations suspends the fief.
func reaches(f *fiefs.Fief, found []fiefs.Valuation) (bool, error) {
	if f.State != fiefs.StateActive {
		return false, nil
	}
	for i := range found {
		_, check, err := f.CheckDrawdown(found[i].Peak, found[i].Value)
		if err != nil {
			return false, fmt.Errorf("comparing with the limit: %w", err)
		}
		if check.RaiseSellAll {
			return true, nil
		}
	}
	return false, nil
}

// asUnknown returns why a value isn't known, when that is all that err says, and err
// otherwise.
func asUnknown(err error) (*fiefs.ValueUnknownError, error) {
	if unknown, ok := errors.AsType[*fiefs.ValueUnknownError](err); ok {
		return unknown, nil
	}
	return nil, err
}
