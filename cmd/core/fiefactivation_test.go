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

// idleAfter and pluginsWithin are attention's times for a fief that doesn't start.
const idleAfter, pluginsWithin = attentionapp.IdleAfter, attentionapp.PluginsWithin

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
		attentionapp.TradingChecks(fiefAttention{fiefs: f.store, activation: f.a, now: now}.records()), func(c attentionapp.Check) bool {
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

// TestARestartChangesNoItemOfAnApprovedFief starts a core that hasn't read the installed plugins
// yet, over a fief whose agent is lost and one that only waits: neither item changes. Once
// it should have read them, not knowing is a failure for the one, and the other tells of both.
func TestARestartChangesNoItemOfAnApprovedFief(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	f.stops = errAgentsToggleOff
	f.approves(t, "fief-1")
	f.at = f.at.Add(idleAfter)
	f.agents.unsynced = true
	core := fiefAttention{fiefs: f.store, activation: f.a, now: func() time.Time { return f.at }, started: f.at}.records()
	lost, lostErr := core.LostAgents(t.Context())
	idle, idleErr := core.IdleFiefs(t.Context())
	if !errors.Is(lostErr, attentionapp.ErrUndecided) || !errors.Is(idleErr, attentionapp.ErrUndecided) {
		t.Errorf("as it starts: %v, %v and %v, %v; want ErrUndecided from both", lost, lostErr, idle, idleErr)
	}
	f.at = f.at.Add(pluginsWithin)
	if lost, lostErr = core.LostAgents(t.Context()); lostErr == nil || errors.Is(lostErr, attentionapp.ErrUndecided) {
		t.Errorf("minutes later: %v, %v; want a failure", lost, lostErr)
	}
	if idle, idleErr = core.IdleFiefs(t.Context()); idleErr != nil || len(idle) != 1 {
		t.Errorf("minutes later: %v, %v; want the fief that didn't start", idle, idleErr)
	}
}

// TestALostAgentStaysToldOfWithTradingOff switches trading off while a fief has lost its agent.
func TestALostAgentStaysToldOfWithTradingOff(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	off := fiefAttention{fiefs: f.store}.records()
	if got, err := off.LostAgents(t.Context()); err != nil || len(got) > 0 {
		t.Errorf("without a fief: %v, %v; want none", got, err)
	}
	f.approves(t, "fief-1")
	if got, err := off.LostAgents(t.Context()); !errors.Is(err, attentionapp.ErrUndecided) {
		t.Errorf("with an approved fief: %v, %v; want ErrUndecided", got, err)
	}
}

// TestNoApprovalLapsesWhileThePastIsPlayed starts a demo's core with trading off over a fief
// approved long ago by today's clock, as each of the demo's past is: it stays approved while the
// past is played, and a core that starts once it is complete closes it.
func TestNoApprovalLapsesWhileThePastIsPlayed(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	f.approves(t, "fief-1")
	starts := func(complete bool, until func()) {
		changes, err := newOutbox(f.pool, time.Now)
		noErr(t, "the outbox", err)
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		c := &core{deps: &connectorDeps{outbox: changes, now: time.Now}}
		c.kills, err = newKillSwitch(f.pool, &serveConfig{}, nil, changes, &c.access, nil, time.Now, quiet())
		noErr(t, "the kills", err)
		asked := make(chan struct{}, 1)
		c.startTrading(ctx, f.pool, func(context.Context) (bool, error) {
			select {
			case asked <- struct{}{}:
			default:
			}
			return complete, nil
		}, quiet())
		select {
		case <-asked:
		case <-time.After(10 * time.Second):
			t.Error("the core didn't ask whether the past is complete")
		}
		until()
		stop()
		<-c.tradingDone
	}
	starts(false, func() {})
	var state string
	noErr(t, "the fief", f.pool.QueryRow(t.Context(), "SELECT state FROM fiefs.fief").Scan(&state))
	if state != "approved" {
		t.Errorf("the fief is %s while the past is played, want it approved", state)
	}
	starts(true, func() { f.until(t, "SELECT count(*) = 0 FROM fiefs.fief WHERE state = 'approved'") })
}

// TestALapsedApprovalIsClosedWithTradingOff starts a core with trading off over three fiefs
// approved long ago, one of which has records that make no sense: the others are closed, each with
// an audit entry, and the owner is told that the third one's lease is still taken.
func TestALapsedApprovalIsClosedWithTradingOff(t *testing.T) {
	t.Parallel()
	const kept = "fief-not-started account-1/fief-2"
	f := newActivationFixture(t)
	for _, id := range []fiefs.ID{"fief-1", "fief-2", "fief-3"} {
		f.approves(t, id)
	}
	f.byHand = true
	f.exec(t, "UPDATE fiefs.fief SET shortfall = repeat('9', 500)::numeric WHERE fief_id = 'fief-2'")
	changes, err := newOutbox(f.pool, time.Now)
	noErr(t, "the outbox", err)
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	c := &core{deps: &connectorDeps{outbox: changes, now: time.Now}}
	c.kills, err = newKillSwitch(f.pool, &serveConfig{}, nil, changes, &c.access, nil, time.Now, quiet())
	noErr(t, "the kills", err)
	c.startTrading(ctx, f.pool, nil, quiet())
	f.until(t, "SELECT count(*) < 2 FROM fiefs.fief WHERE state = 'approved'")
	stop()
	<-c.tradingDone
	var open, entries int
	noErr(t, "counting", f.pool.QueryRow(t.Context(), "SELECT count(*) FROM fiefs.fief WHERE state = 'approved'").Scan(&open))
	noErr(t, "counting the entries", f.pool.QueryRow(t.Context(), "SELECT count(*) FROM river.river_job WHERE args::text LIKE '%fief%expire%'").Scan(&entries))
	if open != 1 || entries != 2 {
		t.Errorf("%d fiefs are still approved and %d audit entries were made, want 1 and 2", open, entries)
	}
	f.at = f.at.Add(approvedFor + idleAfter + time.Second)
	now := func() time.Time { return f.at }
	items := noticesOf(t, f.ledgerFixture, nil, noTroubles{}, now, attentiondomain.KindFiefNotStarted).wantOpen(t, "fief-not-started account-1/fief-1", kept, "fief-not-started account-1/fief-3")
	says(t, items, kept, "its lease is still taken from the sleeve")
}
