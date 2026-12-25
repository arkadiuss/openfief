package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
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
	Prices   Prices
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
		s.Store == nil, s.Fiefs == nil, s.Kills == nil, s.Switches == nil, s.Calendar == nil, s.Prices == nil,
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
//
// It fails with orchestration.ErrInvalidEvent before it touches the database, so the
// sender's transaction is still good: the sender logs the error and goes on with its own
// change, which matters more than the agent being told of it. A sender names what has an
// ID from outside with orchestration.RefOf, and then that error is only ever a bug of its
// own. Any other error means that the event isn't stored, and the sender fails with it.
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

// Tick asks for a look (Consider) at every fief whose agent may have to wake, and at every
// one with a wake that hasn't ended. It is run every minute or so, on any number of
// replicas. Each look is a job of its own, so a fief that fails, or takes long, keeps none
// of the others back.
func (s *Wakes) Tick(ctx context.Context) error {
	open, openErr := s.Store.WithOpenWake(ctx)
	followable, listErr := s.Fiefs.Followable(ctx)
	ids := append(open, followable...) //nolint:gocritic // open is used no more
	slices.Sort(ids)
	ids = slices.Compact(ids)
	errs := append(make([]error, 0, len(ids)+2), openErr, listErr) //nolint:mnd // the two lists' errors
	for _, id := range ids {
		errs = append(errs, s.inTx(ctx, "asking for a look at a fief", func(ctx context.Context) error { return s.Queue.Consider(ctx, id) }))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("looking for agents to wake: %w", err)
	}
	return nil
}

// Consider looks at one fief: it has a wake stopped whose core crashed, then records a
// wake if one is called for (orchestration.Decide), which Run then starts, or has the one
// that runs stopped. While something isn't known it wakes nobody, changes nothing and
// fails with what it was.
func (s *Wakes) Consider(ctx context.Context, fief fiefs.ID) error {
	if err := s.recover(ctx, fief); err != nil {
		return err
	}
	now := s.Now()
	// What came before the question: an event that comes after the answer isn't held for it,
	// since the switch may be on again by then.
	before, err := s.Store.Untaken(ctx, fief)
	if err != nil {
		return fmt.Errorf("considering a fief: %w", err)
	}
	view, authority, unknown := s.authority(ctx, fief)
	if authority.Readiness() == orchestration.BlockUnknown {
		return fmt.Errorf("considering a fief: %w", errors.Join(ErrNotKnown, unknown))
	}
	seen, err := s.Store.Follow(ctx, fief)
	if err != nil {
		return fmt.Errorf("considering a fief: %w", err)
	}
	last, err := s.lastWake(ctx, fief)
	if err != nil {
		return fmt.Errorf("considering a fief: %w", err)
	}
	situation := orchestration.Situation{Authority: authority, Cap: capOf(&seen)}
	var (
		scheduleErr error
		planned     time.Time
	)
	if authority.Readiness() == orchestration.BlockNone && !seen.Began.IsZero() {
		// Events still wake the agent while the calendar or the prices can't be read.
		scheduleErr = errors.Join(s.scheduled(ctx, &seen, view, now, &situation), s.pricesSince(ctx, last, now))
		var planErr error
		planned, planErr = s.planned(ctx, &seen, view, now, situation.Due)
		scheduleErr = errors.Join(scheduleErr, planErr)
	}
	err = s.inTx(ctx, "considering a fief", func(ctx context.Context) error {
		return s.decide(ctx, &look{seen: &seen, before: before, agent: view.Agent, situation: &situation, planned: planned, last: last, now: now})
	})
	return errors.Join(err, scheduleErr)
}

// Run runs a recorded wake to its end, and returns it as it ended. A wake that
// another caller runs, or that has ended or is overdue, is left alone. The error of an agent that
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
	case orchestration.BlockAgentsOff, orchestration.BlockNoPermissions, orchestration.BlockKill, orchestration.BlockFiefNotActive, orchestration.BlockFiefOver:
		return s.reread(ctx, id, s.end(ctx, &w, blockedBy(block)))
	}
	// The agent's time counts from before the wake is running, so that it is over by
	// the time another replica takes the wake for lost.
	running, cancel := context.WithTimeout(ctx, s.Limits.Run)
	defer cancel()
	started, err := s.start(ctx, &w)
	if err != nil || !started {
		return s.reread(ctx, id, err)
	}
	// Asked once more: hours may lie between the answer above and here, as on a core that
	// was paused. An answer that isn't known now ends the wake too, since it runs already.
	if _, authority, unknown = s.authority(ctx, w.Fief); authority.Readiness() != orchestration.BlockNone {
		return s.refuse(ctx, &w, authority.Readiness(), unknown)
	}
	ranErr := s.wakeAgent(ctx, running, &w)
	if ranErr == nil {
		after := context.WithoutCancel(ctx)
		return s.reread(after, w.ID, s.end(after, &w, End{State: orchestration.WakeDone}))
	}
	return s.finish(ctx, &w, howFailed(ctx, running, !w.Awake.IsZero()), ranErr)
}

// Stop stops a running wake that is to be stopped (Wake.StopSince), and ends it. One that
// has ended is left alone. While stopping it fails, each look asks for it again.
func (s *Wakes) Stop(ctx context.Context, id WakeID) error {
	w, err := s.Store.Wake(ctx, id)
	if err != nil {
		return fmt.Errorf("stopping a wake: %w", err)
	}
	if w.State != orchestration.WakeRunning || w.StopSince.IsZero() {
		return nil
	}
	return s.halt(ctx, &w, w.StopFor)
}

// scheduled adds to the situation the scheduled wake that is due and whether its day's
// prices are there. Prices that can't be asked for haven't arrived: the wake starts without
// them once it has waited long enough.
func (s *Wakes) scheduled(ctx context.Context, f *Followed, view FiefView, now time.Time, situation *orchestration.Situation) error {
	due, err := s.due(ctx, f, view, now)
	if err != nil || due.IsZero() {
		return err
	}
	situation.Due, situation.Prices = due, orchestration.No
	situation.WaitedEnough = !now.Before(due.Add(s.Limits.Prices))
	arrived, err := s.Prices.Arrived(ctx, f.Fief, due)
	if err != nil {
		return fmt.Errorf("whether the day's prices have arrived: %w", err)
	}
	if arrived {
		situation.Prices = orchestration.Yes
	}
	return nil
}

// wakeAgent has the runner wake the agent, under running within ctx, and sets when the agent
// was awake, if it was.
func (s *Wakes) wakeAgent(ctx, running context.Context, w *Wake) error {
	var awake atomic.Bool
	err := s.Runner.Run(running, w, func() {
		if !awake.Swap(true) {
			s.heard(ctx, w.ID)
		}
	})
	if awake.Load() || err == nil {
		w.Awake = s.Now()
	}
	return err //nolint:wrapcheck // finish says what ran
}

// heard stores that the wake's agent is awake, so that the wake isn't tried again should this
// core be gone before it ends it. When that can't be stored the end stores it.
func (s *Wakes) heard(ctx context.Context, id WakeID) {
	const soon = 5 * time.Second
	storing, cancel := context.WithTimeout(context.WithoutCancel(ctx), soon)
	defer cancel()
	_ = s.Store.Heard(storing, id, s.Now()) //nolint:errcheck // the comment says what follows
}

// keepHeard stores that the agent of a wake that ends was awake, if it was.
func (s *Wakes) keepHeard(ctx context.Context, w *Wake) error {
	if w.Awake.IsZero() {
		return nil
	}
	return s.Store.Heard(ctx, w.ID, w.Awake) //nolint:wrapcheck // the caller's inTx says what was being done
}

// lastWake returns the fief's latest wake, nil when it has none.
func (s *Wakes) lastWake(ctx context.Context, fief fiefs.ID) (*Wake, error) {
	latest, err := s.Store.Wakes(ctx, fief, 1)
	if err != nil || len(latest) == 0 {
		return nil, err //nolint:wrapcheck // the callers say what was being done
	}
	return &latest[0], nil
}

// pricesSince clears that the wake started without its day's prices if it is tried again and
// they have arrived by now.
func (s *Wakes) pricesSince(ctx context.Context, w *Wake, now time.Time) error {
	if last := attempt(w); !last.Pending(now) || !w.NoPrices {
		return nil
	}
	arrived, err := s.Prices.Arrived(ctx, w.Fief, w.Due)
	if err != nil {
		return fmt.Errorf("whether the day's prices have arrived: %w", err)
	}
	w.NoPrices = !arrived
	return nil
}

// attempt returns the wake as what may be tried again, nil for none.
func attempt(w *Wake) orchestration.Attempt {
	if w == nil {
		return orchestration.Attempt{}
	}
	return orchestration.Attempt{
		Cause: w.Cause, Try: w.Try, For: w.For, Ended: w.Ended, GivenUp: w.GivenUp,
		Unheard: orchestration.Unheard(w.State, w.Failure, w.Block, !w.Awake.IsZero()),
	}
}

// refuse ends a wake that is running and whose agent wasn't woken yet, for the block, or
// because the core shuts down, which is why the block isn't known then.
func (s *Wakes) refuse(ctx context.Context, w *Wake, block orchestration.Block, unknown error) (Wake, error) {
	how := blockedBy(block)
	if ctx.Err() != nil {
		how = End{State: orchestration.WakeFailed, Failure: orchestration.FailureCoreStopped}
	}
	after := context.WithoutCancel(ctx)
	ended, err := s.reread(after, w.ID, s.end(after, w, how))
	return ended, errors.Join(err, unknown)
}

// look is one look at a fief: what was read of it before its row is held.
type look struct {
	seen *Followed
	// before are the events there were before the authority was asked about.
	before    []StoredEvent
	agent     fiefsapp.AgentID
	situation *orchestration.Situation
	// planned is what is planned next, zero while that isn't known.
	planned time.Time
	// last is the fief's latest wake, nil for none, and clock the time by the store's clock.
	last  *Wake
	clock time.Time
	now   time.Time
}

// decide decides on the situation, completed with what the store holds of the fief,
// and stores the outcome.
func (s *Wakes) decide(ctx context.Context, l *look) error {
	fief := l.seen.Fief
	held, err := s.Store.Lock(ctx, fief)
	if err != nil {
		return err //nolint:wrapcheck // inTx says what was being done
	}
	last, err := s.lastWake(ctx, fief)
	if err != nil {
		return err
	}
	if !same(&held, l.seen) || idOf(last) != idOf(l.last) || attempt(last) != attempt(l.last) {
		// Another replica was here, or the owner changed the schedule, since what is due
		// was worked out.
		return s.Queue.Consider(ctx, fief) //nolint:wrapcheck // as above
	}
	events, open, err := s.complete(ctx, l)
	if err != nil {
		return err
	}
	d, err := orchestration.Decide(l.situation)
	if err != nil {
		return err //nolint:wrapcheck // as above
	}
	if err := s.keepDue(ctx, &held, l, d); err != nil {
		return err
	}
	return s.act(ctx, l, d, events, open)
}

// act has the open wake stopped, gives up the last one, holds the events or wakes the agent,
// as was decided.
func (s *Wakes) act(ctx context.Context, l *look, d orchestration.Decision, events []StoredEvent, open *Wake) error {
	if d.Stop != orchestration.BlockNone && open.State == orchestration.WakeRunning {
		if err := s.askStop(ctx, open, blockedBy(d.Stop)); err != nil {
			return err
		}
	}
	if d.GiveUp {
		if err := s.Store.GiveUp(ctx, l.last.ID); err != nil {
			return err //nolint:wrapcheck // the caller's inTx says what was being done
		}
	}
	switch {
	case d.Hold:
		return s.Store.Hold(ctx, l.toHold(events)) //nolint:wrapcheck // the caller's inTx says what was being done
	case d.Wake != "":
		return s.wake(ctx, l, d, events)
	}
	return nil
}

// wake records the wake that was decided on with the events it takes, and holds the others.
func (s *Wakes) wake(ctx context.Context, l *look, d orchestration.Decision, events []StoredEvent) error {
	w := &Wake{
		Fief: l.seen.Fief, Agent: l.agent, Cause: d.Wake, NoPrices: d.NoPrices, State: orchestration.WakeRecorded,
		Recorded: l.clock, Overdue: s.Limits.Overdue(orchestration.WakeRecorded, l.now), Try: 1, For: l.clock,
	}
	switch {
	case d.Repeat:
		w.Due, w.For, w.Try, w.NoPrices = l.last.Due, l.last.For, l.last.Try+1, l.last.NoPrices
	case d.Wake == orchestration.CauseSchedule:
		w.Due, w.For = l.situation.Due, l.situation.Due
	}
	told, rest := takenBy(events)
	if err := s.record(ctx, w, told); err != nil {
		return err
	}
	return s.Store.Hold(ctx, rest) //nolint:wrapcheck // the caller's inTx says what was being done
}

// toHold returns the waiting events that are held. While the agent can't be woken those
// are the ones there were before that was asked: a later one waits for the next look.
func (l *look) toHold(events []StoredEvent) []EventID {
	blocked := l.situation.Authority.Readiness() != orchestration.BlockNone
	return idsOf(events, func(e *StoredEvent) bool {
		return !e.Held && (!blocked || slices.ContainsFunc(l.before, func(b StoredEvent) bool { return b.ID == e.ID }))
	})
}

// takenBy returns the events the next wake takes and those it leaves to be held. It takes up
// to orchestration.MaxEventsPerWake: the owner's feedback first, then those that wait, then
// the held ones, each from the oldest. However much feedback there is, it leaves places for
// the others (orchestration.FeedbackRoom). The rest is held, so that a flood is one wake and not
// several, but for feedback, which has its own wake.
func takenBy(events []StoredEvent) ([]EventID, []EventID) { //nolint:gocritic // the comment names them
	rank := func(e *StoredEvent) int {
		switch {
		case e.Event.Kind == orchestration.EventOwnerFeedback:
			return 0
		case !e.Held:
			return 1
		}
		return 2 //nolint:mnd // the last rank
	}
	ordered := slices.Clone(events)
	slices.SortStableFunc(ordered, func(a, b StoredEvent) int { return rank(&a) - rank(&b) })
	split := len(ordered)
	if i := slices.IndexFunc(ordered, func(e StoredEvent) bool { return rank(&e) > 0 }); i >= 0 {
		split = i
	}
	feedback, others := ordered[:split], ordered[split:]
	fed := orchestration.FeedbackRoom(len(feedback), len(others))
	told := min(len(others), orchestration.MaxEventsPerWake-fed)
	all := func(*StoredEvent) bool { return true }
	return append(idsOf(feedback[:fed], all), idsOf(others[:told], all)...),
		idsOf(others[told:], func(e *StoredEvent) bool { return rank(e) == 1 })
}

// idOf returns the wake's ID, zero for none.
func idOf(w *Wake) WakeID {
	if w == nil {
		return 0
	}
	return w.ID
}

// keepDue stores until when the fief's scheduled wakes are dealt with: from now on for one
// whose agent can be woken for the first time.
func (s *Wakes) keepDue(ctx context.Context, held *Followed, l *look, d orchestration.Decision) error {
	blocked := l.situation.Authority.Readiness() != orchestration.BlockNone
	if !blocked && held.Began.IsZero() {
		return s.Store.Begin(ctx, held.Fief, l.now) //nolint:wrapcheck // inTx says what was being done
	}
	if err := s.keepPlanned(ctx, held, l); err != nil {
		return err
	}
	through := l.now
	if d.PassLate {
		through = l.now.Add(-s.Limits.Prices)
	} else if !d.PassDue {
		return nil
	}
	if err := s.Store.PassDue(ctx, held.Fief, through); err != nil || !blocked {
		return err //nolint:wrapcheck // as above
	}
	return s.Store.Reached(ctx, held.Fief, through) //nolint:wrapcheck // as above
}

// keepPlanned stores what is planned next, unless that changed since the look read it.
func (s *Wakes) keepPlanned(ctx context.Context, held *Followed, l *look) error {
	if l.planned.IsZero() || l.planned.Equal(held.Planned) || !held.Planned.Equal(l.seen.Planned) {
		return nil
	}
	return s.Store.Plan(ctx, held.Fief, l.planned) //nolint:wrapcheck // the caller's inTx says what was being done
}

// complete adds what the store holds of the fief to the look, and returns the events no wake
// has taken and the wake that hasn't ended, nil for none.
func (s *Wakes) complete(ctx context.Context, l *look) ([]StoredEvent, *Wake, error) {
	fief, situation := l.seen.Fief, l.situation
	open, err := s.Store.OpenWake(ctx, fief)
	if err != nil {
		return nil, nil, err //nolint:wrapcheck // the caller's inTx says what was being done
	}
	situation.Running = open != nil
	if last := attempt(l.last); last.Pending(l.now) {
		at, _ := last.Again() // Pending says that it is
		situation.Repeat, situation.Paused = last.Cause, l.now.Before(at)
	}
	if l.clock, err = s.Store.Now(ctx); err != nil {
		return nil, nil, err //nolint:wrapcheck // as above
	}
	day := orchestration.DayOf(l.clock, s.Location)
	if situation.EventWakes, err = s.Store.CappedWakes(ctx, fief, day); err != nil {
		return nil, nil, err //nolint:wrapcheck // as above
	}
	events, err := s.Store.Untaken(ctx, fief)
	if err != nil {
		return nil, nil, err //nolint:wrapcheck // as above
	}
	for i := range events {
		if !events[i].Held {
			situation.Waiting = append(situation.Waiting, events[i].Event.Kind)
		}
	}
	return events, open, nil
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
// never started, and has one stopped that still runs after its time, whose core
// crashed. It also asks again for a stop that hasn't ended its wake yet.
func (s *Wakes) recover(ctx context.Context, fief fiefs.ID) error {
	w, err := s.Store.OpenWake(ctx, fief)
	if err != nil {
		return fmt.Errorf("looking for an overdue wake: %w", err)
	}
	now := s.Now()
	if w == nil || (!now.After(w.Overdue) && w.StopSince.IsZero()) {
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
	return s.inTx(ctx, "having a wake stopped", func(ctx context.Context) error {
		return s.askStop(ctx, w, End{State: orchestration.WakeFailed, Failure: orchestration.FailureCoreLost})
	})
}

// askStop has the running wake stopped, to end as how unless it was asked for before, in a
// job of its own: one that hangs keeps no other fief waiting. A stop that was asked for
// lately is left to finish.
func (s *Wakes) askStop(ctx context.Context, w *Wake, how End) error {
	now := s.Now()
	asked, err := s.Store.AskStop(ctx, w.ID, how, now, now.Add(-s.Limits.Stop))
	if err != nil || !asked {
		return err //nolint:wrapcheck // the caller's inTx says what was being done
	}
	return s.Queue.Stop(ctx, w.ID) //nolint:wrapcheck // as above
}

// blockedBy returns how a wake ends that the block was in the way of.
func blockedBy(block orchestration.Block) End {
	return End{State: orchestration.WakeFailed, Failure: orchestration.FailureBlocked, Block: block}
}

// howFailed returns how a wake ends whose runner returned an error: running is the context it
// ran under within ctx, and awake says that the agent had started.
func howFailed(ctx, running context.Context, awake bool) End {
	switch {
	case ctx.Err() != nil:
		return End{State: orchestration.WakeFailed, Failure: orchestration.FailureCoreStopped}
	case !awake:
		return End{State: orchestration.WakeFailed, Failure: orchestration.FailureNotStarted}
	case running.Err() != nil:
		return End{State: orchestration.WakeTimedOut}
	}
	return End{State: orchestration.WakeFailed, Failure: orchestration.FailureAgent}
}

// start moves the wake to running, unless another caller did or it is overdue. It holds the
// kills there are, in the same transaction, so one that waits after it came later.
func (s *Wakes) start(ctx context.Context, w *Wake) (bool, error) {
	now, started := s.Now(), false
	overdue := s.Limits.Overdue(orchestration.WakeRunning, now)
	err := s.inTx(ctx, "starting a wake", func(ctx context.Context) error {
		var err error
		if started, err = s.Store.Start(ctx, w.ID, now, overdue); err != nil || !started {
			return err //nolint:wrapcheck // inTx says what was being done
		}
		events, err := s.Store.Untaken(ctx, w.Fief)
		if err != nil {
			return err //nolint:wrapcheck // as above
		}
		if err := s.Store.Hold(ctx, idsOf(events, func(e *StoredEvent) bool { return waitingKill(*e) })); err != nil {
			return err //nolint:wrapcheck // as above
		}
		return s.audit(ctx, w, End{State: orchestration.WakeRunning}, now)
	})
	if err != nil || !started {
		return false, err
	}
	w.State, w.Started, w.Overdue = orchestration.WakeRunning, now, overdue
	return true, nil
}

// finish ends a wake whose runner failed, also while the core shuts down.
func (s *Wakes) finish(ctx context.Context, w *Wake, how End, ranErr error) (Wake, error) {
	after := context.WithoutCancel(ctx)
	// Another replica may have had it stopped, and even ended it.
	now, readErr := s.Store.Wake(after, w.ID)
	if readErr != nil || now.State.Ended() {
		return now, errors.Join(readErr, fmt.Errorf("the agent's wake: %w", ranErr))
	}
	if err := s.halt(after, w, how); err != nil {
		// It is asked for again at each look, and ends as this one would have.
		return *w, errors.Join(err, s.inTx(after, "having a wake stopped", func(ctx context.Context) error { return s.askStop(ctx, w, how) }))
	}
	ended, err := s.Store.Wake(after, w.ID)
	return ended, errors.Join(err, fmt.Errorf("the agent's wake: %w", ranErr))
}

// halt makes sure that nothing of the running wake runs any more, and then ends it.
// While that fails the wake stays open, so no second one starts beside it, and it is
// tried again: once it is overdue, or at the next look if it was asked for.
func (s *Wakes) halt(ctx context.Context, w *Wake, how End) error {
	stopping, cancel := context.WithTimeout(ctx, s.Limits.Stop)
	defer cancel()
	if err := s.Runner.Stop(stopping, w); err != nil {
		return fmt.Errorf("stopping an agent: %w", err)
	}
	return s.end(ctx, w, how)
}

// end ends the wake, unless it isn't in w's state any more, and has the fief looked at
// again for what happened meanwhile. One that was to be stopped ends as that says, also if
// the agent ended it first: what it was stopped for reached it.
func (s *Wakes) end(ctx context.Context, w *Wake, how End) error {
	if err := orchestration.CheckTransition(w.State, how.State); err != nil {
		return fmt.Errorf("ending a wake: %w", err)
	}
	now := s.Now()
	return s.inTx(ctx, "ending a wake", func(ctx context.Context) error {
		if _, err := s.Store.Lock(ctx, w.Fief); err != nil {
			return err //nolint:wrapcheck // inTx says what was being done
		}
		stored, err := s.Store.Wake(ctx, w.ID)
		if err != nil {
			return err //nolint:wrapcheck // as above
		}
		if !stored.StopSince.IsZero() {
			how = stored.StopFor
		}
		if heardErr := s.keepHeard(ctx, w); heardErr != nil {
			return heardErr
		}
		ended, err := s.Store.EndWake(ctx, w.ID, w.State, how, now)
		if err != nil || !ended {
			return err //nolint:wrapcheck // as above
		}
		if stored.Awake.IsZero() {
			stored.Awake = w.Awake
		}
		return s.ended(ctx, &stored, how, now)
	})
}

// ended does what follows a wake that was ended just now.
func (s *Wakes) ended(ctx context.Context, w *Wake, how End, now time.Time) error {
	if err := s.keepReached(ctx, w, how); err != nil {
		return err
	}
	if err := s.audit(ctx, w, how, now); err != nil {
		return err
	}
	return s.Queue.Consider(ctx, w.Fief) //nolint:wrapcheck // the caller's inTx says what was being done
}

// keepReached stores that what was planned until the wake is done with, if the wake was: until
// it was recorded, which the store's clock tells, or what it was due for if that is later.
func (s *Wakes) keepReached(ctx context.Context, w *Wake, how End) error {
	if !orchestration.Reached(how.State, how.Failure, how.Block, !w.Awake.IsZero()) {
		return nil
	}
	until := w.Recorded
	if w.For.After(until) {
		until = w.For
	}
	return s.Store.Reached(ctx, w.Fief, until) //nolint:wrapcheck // the caller's inTx says what was being done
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

// due returns when the latest scheduled wake that isn't dealt with was due, also under the
// schedule before the owner's last change, zero when none is.
func (s *Wakes) due(ctx context.Context, f *Followed, view FiefView, now time.Time) (time.Time, error) {
	schedule, err := s.scheduleOf(f, view, now)
	if err != nil {
		return time.Time{}, fmt.Errorf("whether a scheduled wake is due: %w", err)
	}
	cal, err := s.Calendar.Sessions(ctx, f.Fief, f.Through, now)
	if err != nil {
		return time.Time{}, fmt.Errorf("whether a scheduled wake is due: %w: %w", ErrNoCalendar, err)
	}
	at, found, err := schedule.LastDue(f.Through, now, cal)
	if err != nil {
		return time.Time{}, fmt.Errorf("whether a scheduled wake is due: %w", err)
	}
	if !found {
		return f.Owed, nil
	}
	return at, nil
}

// planned returns when the fief's next scheduled wake is due, or the one that is due now, but
// for the one planned before that no agent was reached for yet: that one stands, unless the
// calendar has no close then any more.
func (s *Wakes) planned(ctx context.Context, f *Followed, view FiefView, now, due time.Time) (time.Time, error) {
	switch {
	case !f.Planned.IsZero() && !f.Planned.After(now) && !s.unplanned(ctx, f):
		return f.Planned, nil
	case !due.IsZero():
		return due, nil
	}
	schedule, err := s.scheduleOf(f, view, now)
	if err != nil {
		return time.Time{}, fmt.Errorf("planning a fief's next wake: %w", err)
	}
	return s.next(ctx, f.Fief, schedule, now)
}

// unplanned says whether the calendar has no close any more at the time that was planned, as when
// a holiday was added to it. While it can't be read, or knows no session, that isn't said.
func (s *Wakes) unplanned(ctx context.Context, f *Followed) bool {
	cal, err := s.Calendar.Sessions(ctx, f.Fief, f.Planned, f.Planned)
	if err != nil || len(cal.Sessions) == 0 || cal.Through.Before(f.Planned) {
		return false
	}
	return !slices.ContainsFunc(cal.Sessions, func(d orchestration.TradingSession) bool { return d.Close.Equal(f.Planned) })
}

// next returns when the schedule next has a wake due after now.
func (s *Wakes) next(ctx context.Context, fief fiefs.ID, schedule orchestration.Schedule, now time.Time) (time.Time, error) {
	cal, err := s.Calendar.Sessions(ctx, fief, now, now.Add(lookAhead))
	if err != nil {
		return time.Time{}, fmt.Errorf("planning a fief's next wake: %w: %w", ErrNoCalendar, err)
	}
	at, err := schedule.Next(now, cal)
	if err != nil {
		return time.Time{}, fmt.Errorf("planning a fief's next wake: %w", err)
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
	return a.Through.Equal(b.Through) && a.Owed.Equal(b.Owed) && capOf(a) == capOf(b)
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
