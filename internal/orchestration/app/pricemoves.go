package app

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
)

// Lists tell what is on each fief's list.
type Lists interface {
	// List returns the instruments the fief's rules name.
	List(ctx context.Context, fief fiefs.ID) ([]Instrument, error)
}

// Closes tell the stored closes of an instrument.
type Closes interface {
	// Closes returns those from the day from on, with the latest ones before it, the oldest
	// first: at least the newest two there are.
	Closes(ctx context.Context, in Instrument, from kernel.Date) ([]orchestration.DayClose, error)
}

// PriceMoves takes in an event for each instrument on the fief's list that closed further
// than the owner's percentage from its previous close (D-304, orchestration.PriceMove), so
// that an active fief's agent is woken. It does nothing for a fief whose owner set none, or
// whose market has no calendar. The events of one look are stored together, so they are one
// wake where they wait together.
func (s *Wakes) PriceMoves(ctx context.Context, fief fiefs.ID) error {
	f, err := s.Store.Follow(ctx, fief)
	if err != nil {
		return fmt.Errorf("looking for price moves: %w", err)
	}
	if f.PriceMove == nil {
		return nil
	}
	view, err := s.Fiefs.View(ctx, fief)
	if err != nil {
		return fmt.Errorf("looking for price moves: %w", err)
	}
	if view.State != fiefs.StateActive {
		return nil
	}
	now := s.Now()
	cal, err := s.Calendar.Sessions(ctx, fief, now, now)
	if err != nil {
		return fmt.Errorf("looking for price moves: %w: %w", ErrNoCalendar, err)
	}
	if len(cal.Sessions) == 0 {
		return nil
	}
	completed := cal.Sessions[len(cal.Sessions)-1].Date
	return s.inTx(ctx, "looking for price moves", func(ctx context.Context) error {
		// Held, so that the percentage and what it passes over are of one moment.
		held, err := s.Store.Lock(ctx, fief)
		if err != nil || held.PriceMove == nil {
			return err //nolint:wrapcheck // inTx says what was being done
		}
		return s.receiveMoves(ctx, fief, completed, *held.PriceMove)
	})
}

// receiveMoves takes in the moves of the completed day.
func (s *Wakes) receiveMoves(ctx context.Context, fief fiefs.ID, completed kernel.Date, percent kernel.Decimal) error {
	passed, err := s.Store.Passed(ctx, fief)
	if err != nil {
		return err //nolint:wrapcheck // the caller's inTx says what was being done
	}
	list, err := s.Lists.List(ctx, fief)
	if err != nil {
		return err //nolint:wrapcheck // as above
	}
	for _, in := range list {
		closes, err := s.Closes.Closes(ctx, in, completed)
		if err != nil {
			return err //nolint:wrapcheck // as above
		}
		if orchestration.PriceMove(closes, completed, passed[in], percent) != orchestration.Yes {
			continue
		}
		// Once per instrument and day, so a close corrected later that day is no new event.
		e := orchestration.Event{Fief: fief, Kind: orchestration.EventPriceTrigger, Ref: "move/" + in.ISIN + "/" + completed.String()}
		if err := s.Receive(ctx, e); err != nil {
			return err
		}
	}
	return nil
}

// SetPriceMove sets how far a close has to move, in percent, to wake the fief's agent, nil
// for not at all, by the owner in session. It wakes for no close that is stored already.
func (s *Wakes) SetPriceMove(ctx context.Context, session fiefsapp.OwnerSessionID, fief fiefs.ID, percent *kernel.Decimal) error {
	if percent != nil {
		if err := orchestration.CheckPriceMove(*percent); err != nil {
			return fmt.Errorf("setting a price move: %w", err)
		}
	}
	return s.set(ctx, session, fief, s.priceMoveSetting(fief, percent))
}

// priceMoveSetting stores the fief's price move, and the closes it passes over.
func (s *Wakes) priceMoveSetting(fief fiefs.ID, percent *kernel.Decimal) setting {
	return setting{ChangePriceMove, func(ctx context.Context, f *Followed, _ *FiefView, now time.Time) (bool, error) {
		if samePercent(f.PriceMove, percent) {
			return false, nil
		}
		var passed map[Instrument]kernel.Date
		if percent != nil {
			var err error
			if passed, err = s.stored(ctx, fief, now); err != nil {
				return false, err
			}
		}
		return true, s.Store.SetPriceMove(ctx, fief, percent, passed)
	}}
}

// stored returns the day of the newest close there is of each instrument on the fief's list.
func (s *Wakes) stored(ctx context.Context, fief fiefs.ID, now time.Time) (map[Instrument]kernel.Date, error) {
	t := now.In(s.Location)
	today, err := kernel.NewDate(t.Year(), t.Month(), t.Day())
	if err != nil {
		return nil, fmt.Errorf("the day it is: %w", err)
	}
	list, err := s.Lists.List(ctx, fief)
	if err != nil {
		return nil, err //nolint:wrapcheck // set says what was being done
	}
	out := map[Instrument]kernel.Date{}
	for _, in := range list {
		closes, err := s.Closes.Closes(ctx, in, today)
		if err != nil {
			return nil, err //nolint:wrapcheck // as above
		}
		if len(closes) > 0 {
			out[in] = closes[len(closes)-1].Day
		}
	}
	return out, nil
}

func samePercent(a, b *kernel.Decimal) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}
