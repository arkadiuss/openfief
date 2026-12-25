package app

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
)

// lookAhead is how far the trading calendar is read for the next wake: past a week
// and any closure of a market.
const lookAhead = 28 * 24 * time.Hour

// Plan is when a fief's agent wakes, for the owner.
type Plan struct {
	Schedule orchestration.Schedule
	// OwnerSet says that the owner set the schedule, and it isn't the default.
	OwnerSet bool
	// EventWakes is how many wakes a day events may cause.
	EventWakes int
	// Next is when the next scheduled wake is due. The agent wakes then only if it may
	// be woken.
	Next time.Time
}

// Plan returns when the fief's agent wakes.
func (s *Wakes) Plan(ctx context.Context, fief fiefs.ID) (Plan, error) {
	now := s.Now()
	view, err := s.Fiefs.View(ctx, fief)
	if err != nil {
		return Plan{}, fmt.Errorf("planning a fief's wakes: %w", err)
	}
	f, err := s.Store.Follow(ctx, fief)
	if err != nil {
		return Plan{}, fmt.Errorf("planning a fief's wakes: %w", err)
	}
	p := Plan{OwnerSet: f.Schedule != nil, EventWakes: capOf(&f)}
	if p.Schedule, err = s.scheduleOf(&f, view, now); err != nil {
		return Plan{}, fmt.Errorf("planning a fief's wakes: %w", err)
	}
	cal, err := s.Calendar.Sessions(ctx, fief, now, now.Add(lookAhead))
	if err != nil {
		return Plan{}, fmt.Errorf("planning a fief's wakes: %w: %w", ErrNoCalendar, err)
	}
	if p.Next, err = p.Schedule.Next(now, cal); err != nil {
		return Plan{}, fmt.Errorf("planning a fief's wakes: %w", err)
	}
	return p, nil
}

// SetSchedule sets the fief's schedule from now on, by the owner in session. It wakes
// nobody for a time that has passed, but for a wake that was due under the last schedule
// and still waits, as for one that runs: that one is kept. So it fails with
// ErrNoCalendar while the trading calendar can't be read. The schedule there is already changes nothing.
func (s *Wakes) SetSchedule(ctx context.Context, session fiefsapp.OwnerSessionID, fief fiefs.ID, schedule orchestration.Schedule) error {
	if err := schedule.Check(); err != nil {
		return fmt.Errorf("setting a schedule: %w", err)
	}
	return s.set(ctx, session, fief, ChangeSchedule, func(ctx context.Context, f *Followed, view FiefView, now time.Time) (bool, error) {
		if f.Schedule != nil && *f.Schedule == schedule {
			return false, nil
		}
		var owed time.Time
		if !f.Began.IsZero() {
			var err error
			if owed, err = s.due(ctx, f, view, now); err != nil {
				return false, err
			}
		}
		if err := s.Store.PassDue(ctx, fief, now); err != nil {
			return false, err //nolint:wrapcheck // set says what was being done
		}
		if err := s.Store.SetSchedule(ctx, fief, schedule, owed); err != nil {
			return false, err //nolint:wrapcheck // as above
		}
		return true, s.Queue.Consider(ctx, fief)
	})
}

// SetEventWakes sets how many wakes a day events may cause, by the owner in session.
func (s *Wakes) SetEventWakes(ctx context.Context, session fiefsapp.OwnerSessionID, fief fiefs.ID, eventWakes int) error {
	if err := orchestration.CheckCap(eventWakes); err != nil {
		return fmt.Errorf("setting the cap on event wakes: %w", err)
	}
	return s.set(ctx, session, fief, ChangeEventWakes, func(ctx context.Context, f *Followed, _ FiefView, _ time.Time) (bool, error) {
		if f.EventWakes != nil && *f.EventWakes == eventWakes {
			return false, nil
		}
		return true, s.Store.SetEventWakes(ctx, fief, eventWakes)
	})
}

// storeSetting stores a setting of a fief whose row is held, and says whether that changed
// anything.
type storeSetting func(ctx context.Context, f *Followed, view FiefView, now time.Time) (bool, error)

// set stores a setting of the owner's with its audit entry, unless it is set already.
func (s *Wakes) set(ctx context.Context, session fiefsapp.OwnerSessionID, fief fiefs.ID, kind ChangeKind, store storeSetting) error {
	owner, err := session.Actor()
	if err != nil {
		return fmt.Errorf("changing when an agent wakes: %w", err)
	}
	// An unknown fief is refused here, and not followed.
	view, err := s.Fiefs.View(ctx, fief)
	if err != nil {
		return fmt.Errorf("changing when an agent wakes: %w", err)
	}
	now := s.Now()
	return s.inTx(ctx, "changing when an agent wakes", func(ctx context.Context) error {
		held, err := s.Store.Lock(ctx, fief)
		if err != nil {
			return err //nolint:wrapcheck // inTx says what was being done
		}
		if changed, err := store(ctx, &held, view, now); err != nil || !changed {
			return err
		}
		return s.Auditor.RecordChange(ctx, &Change{Kind: kind, Fief: fief, Session: owner.Session(), At: now})
	})
}

// History returns the fief's latest wakes, newest first.
func (s *Wakes) History(ctx context.Context, fief fiefs.ID, limit int) ([]Wake, error) {
	out, err := s.Store.Wakes(ctx, fief, limit)
	if err != nil {
		return nil, fmt.Errorf("listing a fief's wakes: %w", err)
	}
	return out, nil
}
