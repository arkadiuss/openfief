package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
)

// Setup is what Wakes is built from. Every field is needed.
type Setup struct {
	Store    Store
	Fiefs    Fiefs
	Kills    Kills
	Switches Switches
	Calendar TradingCalendar
	Runner   Runner
	Queue    Queue
	Auditor  Auditor
	Limits   orchestration.Limits
	// Location is the owner's time zone, whose days the cap on event wakes counts.
	Location *time.Location
	Now      func() time.Time
}

// Wakes are the use cases of waking agents.
type Wakes struct {
	Setup
}

// New returns the use cases, or fails with ErrInvalidSetup.
func New(s *Setup) (*Wakes, error) {
	missing := []bool{
		s.Store == nil, s.Fiefs == nil, s.Kills == nil, s.Switches == nil, s.Calendar == nil,
		s.Runner == nil, s.Queue == nil, s.Auditor == nil, s.Location == nil, s.Now == nil,
	}
	if slices.Contains(missing, true) {
		return nil, fmt.Errorf("%w: every port, a time zone and a clock", ErrInvalidSetup)
	}
	if err := s.Limits.Check(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidSetup, err)
	}
	return &Wakes{Setup: *s}, nil
}

// Receive takes in an event, in the transaction ctx carries if it does, so that an
// event is kept exactly when what it tells of is. One that was taken in before
// changes nothing.
func (s *Wakes) Receive(ctx context.Context, e orchestration.Event) error {
	if err := e.Check(); err != nil {
		return fmt.Errorf("receiving an event: %w", err)
	}
	now := s.Now()
	return s.inTx(ctx, "receiving an event", func(ctx context.Context) error {
		if _, err := s.Store.Follow(ctx, e.Fief); err != nil {
			return err //nolint:wrapcheck // inTx says what was being done
		}
		added, err := s.Store.AddEvent(ctx, e, now)
		if err != nil || !added {
			return err //nolint:wrapcheck // as above
		}
		return s.Queue.Consider(ctx, e.Fief)
	})
}

// Tick considers every fief whose agent may have to wake, and every one with a wake
// that hasn't ended. It is run every minute or so, on any number of replicas. A fief
// that fails keeps none of the others back.
func (s *Wakes) Tick(ctx context.Context) error {
	open, openErr := s.Store.WithOpenWake(ctx)
	followable, listErr := s.Fiefs.Followable(ctx)
	ids := append(open, followable...) //nolint:gocritic // open is used no more
	slices.Sort(ids)
	ids = slices.Compact(ids)
	errs := append(make([]error, 0, len(ids)+2), openErr, listErr) //nolint:mnd // the two lists' errors
	for _, id := range ids {
		errs = append(errs, s.Consider(ctx, id))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("looking for agents to wake: %w", err)
	}
	return nil
}

// Consider looks at one fief: it ends a wake whose core crashed, then records a wake
// if one is called for (orchestration.Decide), which Run then starts. While something
// isn't known it wakes nobody, changes nothing and fails with what it was.
func (s *Wakes) Consider(ctx context.Context, fief fiefs.ID) error {
	if err := s.recover(ctx, fief); err != nil {
		return err
	}
	now := s.Now()
	view, authority, unknown := s.authority(ctx, fief)
	if authority.Readiness() == orchestration.BlockUnknown {
		return fmt.Errorf("considering a fief: %w", errors.Join(ErrNotKnown, unknown))
	}
	seen, err := s.Store.Follow(ctx, fief)
	if err != nil {
		return fmt.Errorf("considering a fief: %w", err)
	}
	situation := orchestration.Situation{Authority: authority, Cap: capOf(&seen)}
	var calendarErr error
	if authority.Readiness() == orchestration.BlockNone && !seen.Began.IsZero() {
		// Events still wake the agent while the calendar can't be read.
		situation.Due, calendarErr = s.due(ctx, &seen, view, now)
	}
	err = s.inTx(ctx, "considering a fief", func(ctx context.Context) error {
		return s.decide(ctx, &seen, view.Agent, &situation, now)
	})
	return errors.Join(err, calendarErr)
}

// Run runs a recorded wake to its end, and returns it as it ended. A wake that
// another caller runs, or that has ended, is left alone. The error of an agent that
// failed comes back beside the wake it ended: only an error with no ended wake is one
// to try again.
func (s *Wakes) Run(ctx context.Context, id WakeID) (Wake, error) {
	w, err := s.Store.Wake(ctx, id)
	if err != nil {
		return Wake{}, fmt.Errorf("running a wake: %w", err)
	}
	if w.State != orchestration.WakeRecorded {
		return w, nil
	}
	// Asked again: a kill may have begun since the wake was recorded (D-275).
	_, authority, unknown := s.authority(ctx, w.Fief)
	switch block := authority.Readiness(); block {
	case orchestration.BlockUnknown:
		return w, fmt.Errorf("running a wake: %w", errors.Join(ErrNotKnown, unknown))
	case orchestration.BlockNone:
	case orchestration.BlockAgentsOff, orchestration.BlockNoPermissions, orchestration.BlockKill, orchestration.BlockFiefNotActive:
		return s.reread(ctx, id, s.end(ctx, &w, End{State: orchestration.WakeFailed, Failure: orchestration.FailureBlocked, Block: block}))
	}
	// The agent's time counts from before the wake is running, so that it is over by
	// the time another replica takes the wake for lost.
	running, cancel := context.WithTimeout(ctx, s.Limits.Run)
	defer cancel()
	started, err := s.start(ctx, &w)
	if err != nil || !started {
		return s.reread(ctx, id, err)
	}
	ranErr := s.Runner.Run(running, &w)
	return s.finish(ctx, running, &w, ranErr)
}

// decide decides on the situation, completed with what the store holds of the fief,
// and stores the outcome.
func (s *Wakes) decide(ctx context.Context, seen *Followed, agent fiefsapp.AgentID, situation *orchestration.Situation, now time.Time) error {
	fief := seen.Fief
	held, err := s.Store.Lock(ctx, fief)
	if err != nil {
		return err //nolint:wrapcheck // inTx says what was being done
	}
	if !same(&held, seen) {
		// Another replica was here, or the owner changed the schedule, since what is due
		// was worked out.
		return s.Queue.Consider(ctx, fief) //nolint:wrapcheck // as above
	}
	events, err := s.complete(ctx, fief, situation, now)
	if err != nil {
		return err
	}
	d, err := orchestration.Decide(situation)
	if err != nil {
		return err //nolint:wrapcheck // as above
	}
	if err := s.keepDue(ctx, &held, situation, d, now); err != nil {
		return err
	}
	switch {
	case d.Hold:
		return s.Store.Hold(ctx, idsOf(events, func(e *StoredEvent) bool { return !e.Held })) //nolint:wrapcheck // as above
	case d.Wake == "":
		return nil
	}
	w := &Wake{Fief: fief, Agent: agent, Cause: d.Wake, State: orchestration.WakeRecorded, Recorded: now, Overdue: s.Limits.Overdue(orchestration.WakeRecorded, now)}
	if d.Wake == orchestration.CauseSchedule {
		w.Due = situation.Due
	}
	return s.record(ctx, w, idsOf(events, func(*StoredEvent) bool { return true }))
}

// keepDue stores until when the fief's scheduled wakes are dealt with: from now on for one
// whose agent can be woken for the first time.
func (s *Wakes) keepDue(ctx context.Context, held *Followed, situation *orchestration.Situation, d orchestration.Decision, now time.Time) error {
	if situation.Authority.Readiness() == orchestration.BlockNone && held.Began.IsZero() {
		return s.Store.Begin(ctx, held.Fief, now) //nolint:wrapcheck // inTx says what was being done
	}
	if d.PassDue {
		return s.Store.PassDue(ctx, held.Fief, now) //nolint:wrapcheck // as above
	}
	return nil
}

// complete adds what the store holds of the fief to the situation, and returns the
// events no wake has taken.
func (s *Wakes) complete(ctx context.Context, fief fiefs.ID, situation *orchestration.Situation, now time.Time) ([]StoredEvent, error) {
	open, err := s.Store.OpenWake(ctx, fief)
	if err != nil {
		return nil, err //nolint:wrapcheck // the caller's inTx says what was being done
	}
	situation.Running = open != nil
	day := orchestration.DayOf(now, s.Location)
	if situation.EventWakes, err = s.Store.CappedWakes(ctx, fief, day); err != nil {
		return nil, err //nolint:wrapcheck // as above
	}
	events, err := s.Store.Untaken(ctx, fief)
	if err != nil {
		return nil, err //nolint:wrapcheck // as above
	}
	for i := range events {
		if !events[i].Held {
			situation.Waiting = append(situation.Waiting, events[i].Event.Kind)
		}
	}
	return events, nil
}

// record stores the wake with the events it takes and asks for it to be run.
func (s *Wakes) record(ctx context.Context, w *Wake, events []EventID) error {
	id, err := s.Store.Record(ctx, w, events)
	if err != nil {
		return err //nolint:wrapcheck // the caller's inTx says what was being done
	}
	w.ID = id
	if err := s.audit(ctx, w, End{State: orchestration.WakeRecorded}, w.Recorded); err != nil {
		return err
	}
	return s.Queue.Run(ctx, id) //nolint:wrapcheck // as above
}

// recover goes on with a wake of the fief that is overdue: it asks again for one that
// never started, and stops and ends one still running after its time, whose core
// crashed.
func (s *Wakes) recover(ctx context.Context, fief fiefs.ID) error {
	w, err := s.Store.OpenWake(ctx, fief)
	if err != nil {
		return fmt.Errorf("looking for an overdue wake: %w", err)
	}
	now := s.Now()
	if w == nil || !now.After(w.Overdue) {
		return nil
	}
	if w.State == orchestration.WakeRecorded {
		return s.inTx(ctx, "asking for a wake again", func(ctx context.Context) error {
			moved, postponeErr := s.Store.Postpone(ctx, w.ID, s.Limits.Overdue(w.State, now))
			if postponeErr != nil || !moved {
				return postponeErr //nolint:wrapcheck // inTx says what was being done
			}
			return s.Queue.Run(ctx, w.ID)
		})
	}
	return s.stop(ctx, w, End{State: orchestration.WakeTimedOut})
}

// start moves the wake to running, unless another caller did.
func (s *Wakes) start(ctx context.Context, w *Wake) (bool, error) {
	now, started := s.Now(), false
	overdue := s.Limits.Overdue(orchestration.WakeRunning, now)
	err := s.inTx(ctx, "starting a wake", func(ctx context.Context) error {
		var err error
		if started, err = s.Store.Start(ctx, w.ID, now, overdue); err != nil || !started {
			return err //nolint:wrapcheck // inTx says what was being done
		}
		return s.audit(ctx, w, End{State: orchestration.WakeRunning}, now)
	})
	if err != nil || !started {
		return false, err
	}
	w.State, w.Started, w.Overdue = orchestration.WakeRunning, now, overdue
	return true, nil
}

// finish ends a wake whose runner returned, also while the core shuts down.
func (s *Wakes) finish(ctx, running context.Context, w *Wake, ranErr error) (Wake, error) {
	after := context.WithoutCancel(ctx)
	if ranErr == nil {
		return s.reread(after, w.ID, s.end(after, w, End{State: orchestration.WakeDone}))
	}
	how := End{State: orchestration.WakeFailed, Failure: orchestration.FailureAgent}
	switch {
	case ctx.Err() != nil:
		how.Failure = orchestration.FailureCoreStopped
	case running.Err() != nil:
		how = End{State: orchestration.WakeTimedOut}
	}
	if err := s.stop(after, w, how); err != nil {
		return *w, err
	}
	ended, err := s.Store.Wake(after, w.ID)
	return ended, errors.Join(err, fmt.Errorf("the agent's wake: %w", ranErr))
}

// stop makes sure that nothing of the running wake runs any more, and then ends it.
// While that fails the wake stays open, so no second one starts beside it, and it is
// tried again once it is overdue.
func (s *Wakes) stop(ctx context.Context, w *Wake, how End) error {
	stopping, cancel := context.WithTimeout(ctx, s.Limits.Stop)
	defer cancel()
	if err := s.Runner.Stop(stopping, w); err != nil {
		return fmt.Errorf("stopping an agent: %w", err)
	}
	return s.end(ctx, w, how)
}

// end ends the wake, unless it isn't in w's state any more, and has the fief looked at
// again for what happened meanwhile.
func (s *Wakes) end(ctx context.Context, w *Wake, how End) error {
	if err := orchestration.CheckTransition(w.State, how.State); err != nil {
		return fmt.Errorf("ending a wake: %w", err)
	}
	now := s.Now()
	return s.inTx(ctx, "ending a wake", func(ctx context.Context) error {
		if _, err := s.Store.Lock(ctx, w.Fief); err != nil {
			return err //nolint:wrapcheck // inTx says what was being done
		}
		ended, err := s.Store.EndWake(ctx, w.ID, w.State, how, now)
		if err != nil || !ended {
			return err //nolint:wrapcheck // as above
		}
		if err := s.audit(ctx, w, how, now); err != nil {
			return err
		}
		return s.Queue.Consider(ctx, w.Fief)
	})
}

// reread returns the wake as it is stored now, or err.
func (s *Wakes) reread(ctx context.Context, id WakeID, err error) (Wake, error) {
	if err != nil {
		return Wake{}, err
	}
	w, err := s.Store.Wake(ctx, id)
	if err != nil {
		return Wake{}, fmt.Errorf("reading a wake: %w", err)
	}
	return w, nil
}

// authority reads what decides whether the fief's agent may be woken, as far as it can
// be read, and why it couldn't be. It stops at the first answer that keeps the agent
// asleep.
func (s *Wakes) authority(ctx context.Context, fief fiefs.ID) (FiefView, orchestration.Authority, error) {
	var (
		a    orchestration.Authority
		errs []error
	)
	ask := func(what string, read func(context.Context) (bool, error)) orchestration.Answer {
		yes, err := read(ctx)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", what, err))
			return orchestration.Unknown
		}
		if yes {
			return orchestration.Yes
		}
		return orchestration.No
	}
	if a.AgentsOn = ask("whether agents are on", s.Switches.AgentsOn); a.AgentsOn == orchestration.No {
		return FiefView{}, a, nil
	}
	if a.Permitted = ask("whether permissions are enforced", s.Switches.PermissionsEnforced); a.Permitted == orchestration.No {
		return FiefView{}, a, nil
	}
	view, err := s.Fiefs.View(ctx, fief)
	if err != nil {
		return FiefView{}, a, errors.Join(append(errs, fmt.Errorf("the fief: %w", err))...)
	}
	a.State = view.State
	a.Killed = ask("the kills", func(ctx context.Context) (bool, error) {
		err := s.Kills.CheckWake(ctx, view.Agent)
		if errors.Is(err, fiefsapp.ErrKilled) {
			return true, nil
		}
		return false, err //nolint:wrapcheck // ask says what was read
	})
	return view, a, errors.Join(errs...)
}

// due returns when the latest scheduled wake that isn't dealt with was due, zero when
// none is.
func (s *Wakes) due(ctx context.Context, f *Followed, view FiefView, now time.Time) (time.Time, error) {
	schedule, err := s.scheduleOf(f, view, now)
	if err != nil {
		return time.Time{}, fmt.Errorf("whether a scheduled wake is due: %w", err)
	}
	cal, err := s.Calendar.Sessions(ctx, f.Fief, f.Through, now)
	if err != nil {
		return time.Time{}, fmt.Errorf("whether a scheduled wake is due: %w", err)
	}
	at, _, err := schedule.LastDue(f.Through, now, cal)
	if err != nil {
		return time.Time{}, fmt.Errorf("whether a scheduled wake is due: %w", err)
	}
	return at, nil
}

// scheduleOf returns the fief's schedule: the owner's, or its thesis's default. One
// that hasn't begun gets the default it would have if it began now.
func (s *Wakes) scheduleOf(f *Followed, view FiefView, now time.Time) (orchestration.Schedule, error) {
	if f.Schedule != nil {
		return *f.Schedule, nil
	}
	t := f.Began
	if t.IsZero() {
		t = now
	}
	t = t.In(s.Location)
	began, err := kernel.NewDate(t.Year(), t.Month(), t.Day())
	if err != nil {
		return orchestration.Schedule{}, fmt.Errorf("the fief's first day: %w", err)
	}
	return orchestration.DefaultSchedule(view.Horizon, began) //nolint:wrapcheck // it says what is missing
}

// audit records that the wake got to how.
func (s *Wakes) audit(ctx context.Context, w *Wake, how End, at time.Time) error {
	c := &Change{Kind: ChangeWake, Fief: w.Fief, Wake: w.ID, Cause: w.Cause, State: how.State, Failure: how.Failure, Block: how.Block, At: at}
	if err := s.Auditor.RecordChange(ctx, c); err != nil {
		return fmt.Errorf("recording it in the audit log: %w", err)
	}
	return nil
}

// inTx runs fn in one transaction and says what was being done when it fails.
func (s *Wakes) inTx(ctx context.Context, doing string, fn func(ctx context.Context) error) error {
	if err := s.Store.InTx(ctx, fn); err != nil {
		return fmt.Errorf("%s: %w", doing, err)
	}
	return nil
}

// capOf returns the fief's cap on the day's event wakes.
func capOf(f *Followed) int {
	if f.EventWakes != nil {
		return *f.EventWakes
	}
	return orchestration.DefaultEventWakes
}

// same says whether what decides on a wake is the same in both.
func same(a, b *Followed) bool {
	if (a.Schedule == nil) != (b.Schedule == nil) || (a.Schedule != nil && *a.Schedule != *b.Schedule) {
		return false
	}
	return a.Through.Equal(b.Through) && capOf(a) == capOf(b)
}

// idsOf returns the IDs of the events that pick picks.
func idsOf(events []StoredEvent, pick func(*StoredEvent) bool) []EventID {
	var out []EventID
	for i := range events {
		if pick(&events[i]) {
			out = append(out, events[i].ID)
		}
	}
	return out
}
