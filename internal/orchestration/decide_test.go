package orchestration_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/orchestration"
)

// ready is the only authority an agent is woken under.
func ready() orchestration.Authority {
	return orchestration.Authority{AgentsOn: orchestration.Yes, Permitted: orchestration.Yes, Killed: orchestration.No, State: fiefs.StateActive}
}

func TestReadiness(t *testing.T) {
	t.Parallel()
	with := func(set func(*orchestration.Authority)) orchestration.Authority {
		a := ready()
		set(&a)
		return a
	}
	tests := []struct {
		name string
		a    orchestration.Authority
		want orchestration.Block
	}{
		{"everything allows it", ready(), orchestration.BlockNone},
		{"nothing is known", orchestration.Authority{}, orchestration.BlockUnknown},
		{"agents are off", with(func(a *orchestration.Authority) { a.AgentsOn = orchestration.No }), orchestration.BlockAgentsOff},
		{"the switch isn't known", with(func(a *orchestration.Authority) { a.AgentsOn = orchestration.Unknown }), orchestration.BlockUnknown},
		{"the grants table's policy", with(func(a *orchestration.Authority) { a.Permitted = orchestration.No }), orchestration.BlockNoPermissions},
		{"the policy isn't known", with(func(a *orchestration.Authority) { a.Permitted = orchestration.Unknown }), orchestration.BlockUnknown},
		{"a kill stands", with(func(a *orchestration.Authority) { a.Killed = orchestration.Yes }), orchestration.BlockKill},
		{"the kills aren't known", with(func(a *orchestration.Authority) { a.Killed = orchestration.Unknown }), orchestration.BlockUnknown},
		{"the fief's state isn't known", with(func(a *orchestration.Authority) { a.State = "" }), orchestration.BlockUnknown},
		{"agents are off and the rest isn't known", orchestration.Authority{AgentsOn: orchestration.No}, orchestration.BlockAgentsOff},
	}
	for _, s := range fiefs.States() {
		if s != fiefs.StateActive {
			tests = append(tests, struct {
				name string
				a    orchestration.Authority
				want orchestration.Block
			}{"a " + string(s) + " fief", with(func(a *orchestration.Authority) { a.State = s }), orchestration.BlockFiefNotActive})
		}
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.a.Readiness(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDecide(t *testing.T) {
	t.Parallel()
	killed, unknown := ready(), ready()
	killed.Killed, unknown.AgentsOn = orchestration.Yes, orchestration.Unknown
	due := time.Date(2026, 11, 9, 16, 0, 0, 0, time.UTC)
	fill, feedback, breach := orchestration.EventFill, orchestration.EventOwnerFeedback, orchestration.EventLeaseBreach
	type (
		situation = orchestration.Situation
		decision  = orchestration.Decision
		kinds     = []orchestration.EventKind
	)
	tests := []struct {
		name string
		s    situation
		want decision
	}{
		{"nothing happened", situation{Authority: ready(), Cap: 3}, decision{}},
		{"the schedule is due", situation{Authority: ready(), Cap: 3, Due: due}, decision{Wake: orchestration.CauseSchedule, PassDue: true}},
		{"the schedule takes the events, whatever the cap", situation{Authority: ready(), Cap: 3, EventWakes: 3, Due: due, Waiting: kinds{fill}}, decision{Wake: orchestration.CauseSchedule, PassDue: true}},
		{"an event", situation{Authority: ready(), Cap: 3, EventWakes: 2, Waiting: kinds{fill}}, decision{Wake: orchestration.CauseEvent}},
		{"several events are one wake", situation{Authority: ready(), Cap: 1, Waiting: kinds{fill, fill, breach}}, decision{Wake: orchestration.CauseEvent}},
		{"an event over the cap", situation{Authority: ready(), Cap: 3, EventWakes: 3, Waiting: kinds{fill}}, decision{Hold: true}},
		{"a cap of none", situation{Authority: ready(), Waiting: kinds{fill}}, decision{Hold: true}},
		{"the owner's feedback over the cap", situation{Authority: ready(), Cap: 3, EventWakes: 3, Waiting: kinds{fill, feedback}}, decision{Wake: orchestration.CauseFeedback}},
		{"an event that wakes nobody", situation{Authority: ready(), Cap: 3, Waiting: kinds{breach}}, decision{Hold: true}},
		{"while the agent runs", situation{Authority: ready(), Cap: 3, Running: true, Due: due, Waiting: kinds{fill, feedback}}, decision{}},
		{"under a kill", situation{Authority: killed, Cap: 3, Waiting: kinds{fill, feedback}}, decision{Hold: true, PassDue: true}},
		{"under a kill while the agent runs", situation{Authority: killed, Cap: 3, Running: true, Waiting: kinds{fill}}, decision{Hold: true, PassDue: true}},
		{"while the switch isn't known", situation{Authority: unknown, Cap: 3, Due: due, Waiting: kinds{feedback}}, decision{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := orchestration.Decide(&tt.s)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
	if _, err := orchestration.Decide(&situation{Authority: ready(), Cap: -1}); !errors.Is(err, orchestration.ErrInvalidCap) {
		t.Errorf("a cap below zero: %v, want ErrInvalidCap", err)
	}
}

func TestEventCheck(t *testing.T) {
	t.Parallel()
	for name, e := range map[string]orchestration.Event{
		"no fief":      {Kind: orchestration.EventFill, Ref: "exec-1"},
		"no such kind": {Fief: "fief-1", Kind: "rumor", Ref: "exec-1"},
		"no reference": {Fief: "fief-1", Kind: orchestration.EventFill, Ref: " "},
	} {
		if err := e.Check(); !errors.Is(err, orchestration.ErrInvalidEvent) {
			t.Errorf("%s: %v, want ErrInvalidEvent", name, err)
		}
	}
	for _, k := range []orchestration.EventKind{orchestration.EventFill, orchestration.EventKill, orchestration.EventLeaseBreach} {
		if err := (orchestration.Event{Fief: "fief-1", Kind: k, Ref: "1"}).Check(); err != nil {
			t.Errorf("%s: %v", k, err)
		}
	}
}

func TestWakeTransitions(t *testing.T) {
	t.Parallel()
	allowed := map[[2]orchestration.WakeState]bool{
		{orchestration.WakeRecorded, orchestration.WakeRunning}: true,
		{orchestration.WakeRecorded, orchestration.WakeFailed}:  true,
		{orchestration.WakeRunning, orchestration.WakeDone}:     true,
		{orchestration.WakeRunning, orchestration.WakeFailed}:   true,
		{orchestration.WakeRunning, orchestration.WakeTimedOut}: true,
	}
	states := []orchestration.WakeState{orchestration.WakeRecorded, orchestration.WakeRunning, orchestration.WakeDone, orchestration.WakeFailed, orchestration.WakeTimedOut}
	for _, from := range states {
		for _, to := range states {
			err := orchestration.CheckTransition(from, to)
			if (err == nil) != allowed[[2]orchestration.WakeState{from, to}] || (err != nil && !errors.Is(err, orchestration.ErrWakeTransition)) {
				t.Errorf("from %s to %s: %v", from, to, err)
			}
		}
	}
}

func TestLimits(t *testing.T) {
	t.Parallel()
	l := orchestration.Limits{Start: time.Minute, Run: time.Hour, Stop: 2 * time.Minute}
	now := time.Date(2026, 11, 9, 16, 0, 0, 0, time.UTC)
	if got := l.Overdue(orchestration.WakeRecorded, now); !got.Equal(now.Add(time.Minute)) {
		t.Errorf("a recorded wake is overdue at %s", got)
	}
	if got := l.Overdue(orchestration.WakeRunning, now); !got.Equal(now.Add(time.Hour + 2*time.Minute)) {
		t.Errorf("a running wake is overdue at %s, want its time and the time to stop it", got)
	}
	for _, bad := range []orchestration.Limits{{}, {Start: 1, Run: 1}, {Run: 1, Stop: 1}, {Start: 1, Stop: 1}} {
		if err := bad.Check(); !errors.Is(err, orchestration.ErrInvalidLimits) {
			t.Errorf("%+v: %v, want ErrInvalidLimits", bad, err)
		}
	}
}
