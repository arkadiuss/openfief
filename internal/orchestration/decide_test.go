package orchestration_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/orchestration"
)

// ready is the only authority an agent is woken under.
func ready() orchestration.Authority {
	return orchestration.Authority{AgentsOn: orchestration.Yes, Permitted: orchestration.Yes, Killed: orchestration.No, State: fiefs.StateActive, Leased: orchestration.Yes, Granted: orchestration.Yes}
}

// blockOf is why the agent of a fief that isn't active can't be woken.
func blockOf(s fiefs.State) orchestration.Block {
	if s == fiefs.StateRevoked || s == fiefs.StateClosed {
		return orchestration.BlockFiefOver
	}
	return orchestration.BlockFiefNotActive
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
		{"another agent has its name", with(func(a *orchestration.Authority) { a.Leased, a.Granted = orchestration.No, orchestration.Unknown }), orchestration.BlockAgentLost},
		{"whose agent it is isn't known", with(func(a *orchestration.Authority) { a.Leased = orchestration.Unknown }), orchestration.BlockUnknown},
		{"SpiceDB doesn't give it the fief", with(func(a *orchestration.Authority) { a.Granted = orchestration.No }), orchestration.BlockNotGranted},
		{"what SpiceDB says isn't known", with(func(a *orchestration.Authority) { a.Granted = orchestration.Unknown }), orchestration.BlockUnknown},
		{"another agent has its name, under a kill", with(func(a *orchestration.Authority) { a.Leased, a.Killed = orchestration.No, orchestration.Yes }), orchestration.BlockKill},
		{"agents are off and the rest isn't known", orchestration.Authority{AgentsOn: orchestration.No}, orchestration.BlockAgentsOff},
	}
	for _, s := range fiefs.States() {
		if s != fiefs.StateActive {
			tests = append(tests, struct {
				name string
				a    orchestration.Authority
				want orchestration.Block
			}{"a " + string(s) + " fief", with(func(a *orchestration.Authority) { a.State = s }), blockOf(s)})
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
	killed, unknown, off, grants := ready(), ready(), ready(), ready()
	off.AgentsOn, grants.Permitted = orchestration.No, orchestration.No
	killed.Killed, unknown.AgentsOn = orchestration.Yes, orchestration.Unknown
	suspended, kill := ready(), orchestration.EventKill
	suspended.State = fiefs.StateSuspended
	lost, early := ready(), ready()
	lost.Leased, early.Granted = orchestration.No, orchestration.No
	revoked := ready()
	revoked.State = fiefs.StateRevoked
	due := time.Date(2026, 11, 9, 16, 0, 0, 0, time.UTC)
	fill, active, breach := orchestration.EventFill, orchestration.EventActivated, orchestration.EventLeaseBreach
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
		{"the schedule is due", situation{Authority: ready(), Cap: 3, Due: due, Prices: orchestration.Yes}, decision{Wake: orchestration.CauseSchedule, PassDue: true}},
		{"the schedule is due without prices", situation{Authority: ready(), Cap: 3, Due: due, Prices: orchestration.No}, decision{}},
		{"an event while the prices are waited for", situation{Authority: ready(), Cap: 3, Due: due, Waiting: kinds{fill}}, decision{Wake: orchestration.CauseEvent}},
		{"the prices were waited for long enough", situation{Authority: ready(), Cap: 3, Due: due, Prices: orchestration.No, WaitedEnough: true}, decision{Wake: orchestration.CauseSchedule, PassDue: true, NoPrices: true}},
		{"the prices came late", situation{Authority: ready(), Cap: 3, Due: due, Prices: orchestration.Yes, WaitedEnough: true}, decision{Wake: orchestration.CauseSchedule, PassDue: true}},
		{"the schedule takes the events, whatever the cap", situation{Authority: ready(), Cap: 3, EventWakes: 3, Due: due, Prices: orchestration.Yes, Waiting: kinds{fill}}, decision{Wake: orchestration.CauseSchedule, PassDue: true}},
		{"an event", situation{Authority: ready(), Cap: 3, EventWakes: 2, Waiting: kinds{fill}}, decision{Wake: orchestration.CauseEvent}},
		{"several events are one wake", situation{Authority: ready(), Cap: 1, Waiting: kinds{fill, fill, breach}}, decision{Wake: orchestration.CauseEvent}},
		{"an event over the cap", situation{Authority: ready(), Cap: 3, EventWakes: 3, Waiting: kinds{fill}}, decision{Hold: true}},
		{"a cap of none", situation{Authority: ready(), Waiting: kinds{fill}}, decision{Hold: true}},
		{"the fief became active, over the cap", situation{Authority: ready(), Cap: 3, EventWakes: 3, Waiting: kinds{fill, active}}, decision{Wake: orchestration.CauseActivation}},
		{"the fief became active and is suspended", situation{Authority: suspended, Cap: 3, Waiting: kinds{active, breach}}, decision{Hold: true, PassDue: true}},
		{"an event that wakes nobody", situation{Authority: ready(), Cap: 3, Waiting: kinds{breach}}, decision{Hold: true}},
		{"while the agent runs", situation{Authority: ready(), Cap: 3, Running: true, Due: due, Waiting: kinds{fill, active}}, decision{}},
		{"under a kill", situation{Authority: killed, Cap: 3, Waiting: kinds{fill, active}}, decision{Hold: true, PassDue: true}},
		{"under a kill while the agent runs", situation{Authority: killed, Cap: 3, Running: true, Waiting: kinds{fill}}, decision{Hold: true, PassDue: true, Stop: orchestration.BlockKill}},
		{"suspended while the agent runs", situation{Authority: suspended, Cap: 3, Running: true, Waiting: kinds{breach}}, decision{Hold: true, PassDue: true}},
		{"killed and cleared while the agent runs", situation{Authority: suspended, Cap: 3, Running: true, Waiting: kinds{kill}}, decision{Hold: true, PassDue: true, Stop: orchestration.BlockKill}},
		{"killed, cleared and approved again while the agent runs", situation{Authority: ready(), Cap: 3, Running: true, Waiting: kinds{kill}}, decision{Stop: orchestration.BlockKill}},
		{"a kill long over", situation{Authority: ready(), Cap: 3, Waiting: kinds{kill}}, decision{Hold: true}},
		{"switched off while the agent runs", situation{Authority: off, Cap: 3, Running: true, Waiting: kinds{fill}}, decision{Hold: true, PassLate: true, Stop: orchestration.BlockAgentsOff}},
		{"without SpiceDB while the agent runs", situation{Authority: grants, Cap: 3, Running: true}, decision{PassLate: true, Stop: orchestration.BlockNoPermissions}},
		{"active while switched off", situation{Authority: off, Cap: 3, Waiting: kinds{active}}, decision{PassLate: true}},
		{"active and filled without SpiceDB", situation{Authority: grants, Cap: 3, Waiting: kinds{active, fill}}, decision{Hold: true, PassLate: true}},
		{"switched off while no agent runs", situation{Authority: off, Cap: 3}, decision{PassLate: true}},
		{"revoked while the agent runs", situation{Authority: revoked, Cap: 3, Running: true}, decision{PassDue: true, Stop: orchestration.BlockFiefOver}},
		{"active and filled, its agent lost", situation{Authority: lost, Cap: 3, Waiting: kinds{active, fill}}, decision{Hold: true, PassDue: true}},
		{"its agent lost while it runs", situation{Authority: lost, Cap: 3, Running: true}, decision{PassDue: true, Stop: orchestration.BlockAgentLost}},
		{"active before SpiceDB has the fief", situation{Authority: early, Cap: 3, Waiting: kinds{active}}, decision{PassLate: true}},
		{"while the switch isn't known and the agent runs", situation{Authority: unknown, Cap: 3, Running: true}, decision{}},
		{"a repeat is due", situation{Authority: ready(), Cap: 3, Repeat: orchestration.CauseSchedule, Waiting: kinds{fill, active}}, decision{Wake: orchestration.CauseSchedule, Repeat: true}},
		{"events in the pause before a repeat", situation{Authority: ready(), Cap: 3, Repeat: orchestration.CauseEvent, Paused: true, Waiting: kinds{fill, active}}, decision{}},
		{"a close in the pause before a repeat", situation{Authority: ready(), Cap: 3, Repeat: orchestration.CauseEvent, Paused: true, Due: due, Prices: orchestration.Yes}, decision{Wake: orchestration.CauseSchedule, PassDue: true}},
		{"a repeat while the next close's prices are waited for", situation{Authority: ready(), Cap: 3, Repeat: orchestration.CauseSchedule, Due: due, Prices: orchestration.No}, decision{Wake: orchestration.CauseSchedule, Repeat: true}},
		{"a repeat of events over the cap", situation{Authority: ready(), Cap: 0, Repeat: orchestration.CauseEvent, Waiting: kinds{fill}}, decision{Hold: true, GiveUp: true}},
		{"a repeat of the schedule over the cap", situation{Authority: ready(), Cap: 0, Repeat: orchestration.CauseSchedule}, decision{Wake: orchestration.CauseSchedule, Repeat: true}},
		{"a repeat after a kill long over", situation{Authority: ready(), Cap: 3, Repeat: orchestration.CauseSchedule, Paused: true, Waiting: kinds{kill}}, decision{Hold: true, GiveUp: true}},
		{"a repeat after a breach, and active again", situation{Authority: ready(), Cap: 3, Repeat: orchestration.CauseSchedule, Waiting: kinds{breach, active}}, decision{Wake: orchestration.CauseActivation, GiveUp: true}},
		{"a repeat under a kill", situation{Authority: killed, Cap: 3, Repeat: orchestration.CauseSchedule}, decision{PassDue: true, GiveUp: true}},
		{"a repeat while agents are off", situation{Authority: off, Cap: 3, Repeat: orchestration.CauseSchedule}, decision{PassLate: true, GiveUp: true}},
		{"a repeat while the switch isn't known", situation{Authority: unknown, Cap: 3, Repeat: orchestration.CauseSchedule}, decision{}},
		{"while the switch isn't known", situation{Authority: unknown, Cap: 3, Due: due, Waiting: kinds{active}}, decision{}},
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
		"no fief":            {Kind: orchestration.EventFill, Ref: "exec-1"},
		"no such kind":       {Fief: "fief-1", Kind: "rumor", Ref: "exec-1"},
		"a long reference":   {Fief: "fief-1", Kind: orchestration.EventFill, Ref: strings.Repeat("x", orchestration.MaxRefLen+1)},
		"a zero byte in it":  {Fief: "fief-1", Kind: orchestration.EventFill, Ref: "exec\x001"},
		"a space in it":      {Fief: "fief-1", Kind: orchestration.EventFill, Ref: "exec 1"},
		"a letter not ASCII": {Fief: "fief-1", Kind: orchestration.EventFill, Ref: "exec-ż"},
		"no reference":       {Fief: "fief-1", Kind: orchestration.EventFill, Ref: " "},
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

// TestRefOfAlwaysPasses checks that whatever ID a broker makes up has a reference, its own
// if it can, and another for another ID.
func TestRefOfAlwaysPasses(t *testing.T) {
	t.Parallel()
	longest := strings.Repeat("x", orchestration.MaxRefLen)
	seen := map[string]bool{}
	for _, id := range []string{"exec-1", longest, longest + "x", longest + "y", "exec 1", "exec\x001", "\xff", " "} {
		ref := orchestration.RefOf(id)
		if err := (orchestration.Event{Fief: "fief-1", Kind: orchestration.EventFill, Ref: ref}).Check(); err != nil {
			t.Errorf("%q: %v", id, err)
		}
		if seen[ref] || ref != orchestration.RefOf(id) {
			t.Errorf("%q has the reference of another ID, or not always the same", id)
		}
		seen[ref] = true
	}
	if orchestration.RefOf("exec-1") != "exec-1" || orchestration.RefOf(longest) != longest {
		t.Error("an ID that is a reference itself was changed")
	}
}

func TestBlamesEvents(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		state   orchestration.WakeState
		failure orchestration.Failure
		want    bool
	}{
		{orchestration.WakeFailed, orchestration.FailureAgent, true},
		{orchestration.WakeTimedOut, "", true},
		{orchestration.WakeFailed, orchestration.FailureBlocked, false},
		{orchestration.WakeFailed, orchestration.FailureCoreStopped, false},
		{orchestration.WakeFailed, orchestration.FailureCoreLost, false},
		{orchestration.WakeFailed, orchestration.FailureNotStarted, false},
		{orchestration.WakeDone, "", false},
	} {
		if got := orchestration.BlamesEvents(tt.state, tt.failure); got != tt.want {
			t.Errorf("%s %s: %t", tt.state, tt.failure, got)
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
	if got := l.Overdue(orchestration.WakeRunning, now); !got.Equal(now.Add(time.Hour + 3*time.Minute)) {
		t.Errorf("a running wake is overdue at %s, want its time, the time to stop it and a minute", got)
	}
	if err := orchestration.DefaultLimits().Check(); err != nil {
		t.Errorf("the defaults: %v", err)
	}
	for name, spoil := range map[string]func(*orchestration.Limits){
		"no time to start":                  func(l *orchestration.Limits) { l.Start = 0 },
		"no time to run":                    func(l *orchestration.Limits) { l.Run = 0 },
		"no time to stop":                   func(l *orchestration.Limits) { l.Stop = -1 },
		"no time for the prices":            func(l *orchestration.Limits) { l.Prices = 0 },
		"prices waited for until the close": func(l *orchestration.Limits) { l.Prices = 24 * time.Hour },
		"no number of failures":             func(l *orchestration.Limits) { l.Failures = 0 },
		"events not kept":                   func(l *orchestration.Limits) { l.KeepEvents = 0 },
		"wakes kept shorter than events":    func(l *orchestration.Limits) { l.KeepWakes = l.KeepEvents - time.Hour },
	} {
		bad := orchestration.DefaultLimits()
		spoil(&bad)
		if err := bad.Check(); !errors.Is(err, orchestration.ErrInvalidLimits) {
			t.Errorf("%s: %v, want ErrInvalidLimits", name, err)
		}
	}
}

// TestHolds checks which waiting events a block holds: that a fief became active waits for the
// switch and for SpiceDB, and for nothing else.
func TestHolds(t *testing.T) {
	t.Parallel()
	for block, want := range map[orchestration.Block][2]bool{
		orchestration.BlockNone: {false, false}, orchestration.BlockUnknown: {false, false},
		orchestration.BlockAgentsOff: {false, true}, orchestration.BlockNoPermissions: {false, true},
		orchestration.BlockKill: {true, true}, orchestration.BlockFiefNotActive: {true, true}, orchestration.BlockFiefOver: {true, true},
		orchestration.BlockAgentLost: {true, true}, orchestration.BlockNotGranted: {false, true},
	} {
		if got := [2]bool{block.Holds(orchestration.EventActivated), block.Holds(orchestration.EventFill)}; got != want {
			t.Errorf("block %q holds an activation and a fill: %v, want %v", block, got, want)
		}
	}
}
