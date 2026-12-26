package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/views"
	viewsapp "github.com/arkadiuss/openfief/internal/views/app"
)

// activationFixture is the activation over a fixture's fiefs, with the installed plugins a
// test sets.
type activationFixture struct {
	*ledgerFixture

	// agents are the plugins as the core's watch has them, and live as the API server does, the
	// same unless a test says otherwise.
	agents, live *fakePlugins
	// stops is why no agent may run, nil when agents may.
	stops error
	a     *fiefActivation
}

// liveOf are the plugins that it returns at each look.
type liveOf func() installedPlugins

func (l liveOf) InstalledPlugins(ctx context.Context) ([]views.PluginRecord, error) {
	return l().InstalledPlugins(ctx) //nolint:wrapcheck // the plugins it stands for say what failed
}

func newActivationFixture(t *testing.T) *activationFixture {
	t.Helper()
	f := &activationFixture{ledgerFixture: newLedgerFixture(t)}
	f.agents = &fakePlugins{records: []views.PluginRecord{{Instance: "agent-1", UID: "uid-one", Running: "made-up/agent:1"}}}
	f.live = f.agents
	installed := fiefAccess{store: f.store, agents: f.agents, live: liveOf(func() installedPlugins { return f.live }), log: quiet()}
	f.fiefs = f.fiefs.WithAgentInstalls(installed)
	f.a = &fiefActivation{
		fiefs: f.fiefs, leased: f.store, live: installed.now(), mayRun: func(context.Context) error { return f.stops }, log: newQuietFailures(quiet(), func() time.Time { return f.at }),
	}
	return f
}

// round makes a round, and checks what state the fiefs are in after it.
func (f *activationFixture) round(t *testing.T, when string, want map[fiefs.ID]fiefs.State) {
	t.Helper()
	f.a.round(t.Context())
	for id, state := range want {
		if got := f.get(t, id).Fief.State; got != state {
			t.Errorf("%s: %s is %s, want %s", when, id, got, state)
		}
	}
}

// TestApprovedFiefsBecomeActive checks that a round makes the approved fiefs active and leaves
// a proposed one, that they wait while no agent may run or a kill stands over their agent, and
// that one that waited for seven days is closed.
func TestApprovedFiefsBecomeActive(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	f.approves(t, "fief-1")
	f.propose(t, "proposed", "1000")
	f.stops = errAgentsToggleOff
	f.round(t, "while agents are off", map[fiefs.ID]fiefs.State{"fief-1": fiefs.StateApproved})
	f.stops = nil
	f.round(t, "once they are on", map[fiefs.ID]fiefs.State{"fief-1": fiefs.StateActive, "proposed": fiefs.StateProposed})
	f.approves(t, "late")
	f.stops = errAgentsToggleOff
	f.at = f.at.Add(approvedFor)
	f.round(t, "seven days later", map[fiefs.ID]fiefs.State{"late": fiefs.StateClosed, "fief-1": fiefs.StateActive})
}

// TestAFiefOfAnotherInstallIsToldOf installs a fief's agent again: an approved fief of the
// first install never becomes active, and the owner is told of it and of the active one, until
// it is known no more which agents are installed.
func TestAFiefOfAnotherInstallIsToldOf(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	f.approves(t, "active")
	f.round(t, "with its agent", map[fiefs.ID]fiefs.State{"active": fiefs.StateActive})
	f.approves(t, "waiting")
	f.tells(t, "with their agent", nil)
	f.agents.records[0].UID = "uid-two"
	f.round(t, "with another install", map[fiefs.ID]fiefs.State{"waiting": fiefs.StateApproved})
	account, _, err := f.store.Account(t.Context(), "active")
	noErr(t, "the account", err)
	lost := func(gone bool) []attentionapp.LostAgent {
		return []attentionapp.LostAgent{{Account: account, Fief: "active", Agent: "agent-1", Gone: gone, Active: true}, {Account: account, Fief: "waiting", Agent: "agent-1", Gone: gone}}
	}
	f.tells(t, "with another install", lost(false))
	if err := f.fiefs.Activate(t.Context(), "waiting"); !errors.Is(err, fiefsapp.ErrAgentReplaced) {
		t.Errorf("activating it for another install: %v, want ErrAgentReplaced", err)
	}
	f.agents.records = nil
	f.tells(t, "with none", lost(true))
	f.agents.unsynced = true
	if err := f.fiefs.Activate(t.Context(), "waiting"); !errors.Is(err, fiefsapp.ErrAgentUnknown) {
		t.Errorf("activating it while the plugins aren't known: %v, want ErrAgentUnknown", err)
	}
	if got, err := f.a.strangers(t.Context()); !errors.Is(err, fiefsapp.ErrAgentUnknown) || !errors.Is(err, viewsapp.ErrPluginsUnknown) {
		t.Errorf("while the plugins aren't known: %v, %v; want ErrAgentUnknown", got, err)
	}
}

// tells checks which fiefs the owner is told have no agent.
func (f *activationFixture) tells(t *testing.T, when string, want []attentionapp.LostAgent) {
	t.Helper()
	got, err := f.a.strangers(t.Context())
	noErr(t, when, err)
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("%s, told of (-want +got):\n%s", when, d)
	}
}

// TestTheOwnerLearnsThatAFiefDidNotStart has approved fiefs wait while agents are off: the
// owner is told after a quarter of an hour, also with trading off, that they didn't start, and
// that they were closed. One that starts is told of no more, and one whose agent is lost has the
// item for that alone.
func TestTheOwnerLearnsThatAFiefDidNotStart(t *testing.T) {
	t.Parallel()
	const idle, closed, lost = "fief-not-started account-1/fief-1", "fief-not-started account-1/fief-2", "fief-agent-lost account-1/fief-1"
	f := newActivationFixture(t)
	now := func() time.Time { return f.at }
	off := noticesOf(t, f.ledgerFixture, nil, noTroubles{}, now, attentiondomain.KindFiefNotStarted, attentiondomain.KindFiefAgentLost)
	on := notices{items: attentionapp.New(attentionpg.New(joined(f.pool)), anOwner{}, now, slices.DeleteFunc(
		attentionapp.TradingChecks(&fiefAttention{fiefs: f.store, activation: f.a, now: now}), func(c attentionapp.Check) bool {
			return c.Kind != attentiondomain.KindFiefNotStarted && c.Kind != attentiondomain.KindFiefAgentLost
		})...)}
	f.stops = errAgentsToggleOff
	f.approves(t, "fief-1")
	f.approves(t, "fief-2")
	f.at = f.at.Add(idleAfter - time.Second)
	on.wantOpen(t)
	f.at = f.at.Add(time.Second)
	on.wantOpen(t, idle, closed)
	says(t, off.wantOpen(t, idle, closed), idle, "hasn't started yet")
	f.agents.records[0].UID = "uid-two"
	on.wantOpen(t, lost, "fief-agent-lost account-1/fief-2")
	f.agents.records[0].UID = "uid-one"
	on.wantOpen(t, idle, closed)
	noErr(t, "activating", f.fiefs.Activate(t.Context(), "fief-1"))
	f.at = f.at.Add(approvedFor)
	f.round(t, "seven days later", map[fiefs.ID]fiefs.State{"fief-1": fiefs.StateActive, "fief-2": fiefs.StateClosed})
	says(t, on.wantOpen(t, closed), closed, "OpenFief closed it")
	off.wantOpen(t, closed)
}

// TestALostAgentStaysToldOfWithTradingOff switches trading off while a fief has lost its agent.
func TestALostAgentStaysToldOfWithTradingOff(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	off := &fiefAttention{fiefs: f.store}
	if got, err := off.LostAgents(t.Context()); err != nil || len(got) > 0 {
		t.Errorf("without a fief: %v, %v; want none", got, err)
	}
	f.approves(t, "fief-1")
	if got, err := off.LostAgents(t.Context()); !errors.Is(err, attentionapp.ErrUndecided) {
		t.Errorf("with an approved fief: %v, %v; want ErrUndecided", got, err)
	}
}
