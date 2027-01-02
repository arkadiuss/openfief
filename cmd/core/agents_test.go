package main

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/modelrouter"
)

// fiefKnower is an authorizer that knows agent-one's fief f1, as SpiceDB does,
// and answers with err while it is set.
type fiefKnower struct {
	grantless

	err error
}

func (f fiefKnower) AgentsEnforced(context.Context) error { return f.err }

func (f fiefKnower) AgentMayAct(_ context.Context, agent identity.AgentID, r identity.FiefRecord) (bool, error) {
	return f.err == nil && agent == "agent-one" && r.ID == "f1", f.err
}

func (f fiefKnower) MayOnFief(_ context.Context, c identity.Caller, _ identity.FiefAction, r identity.FiefRecord) (bool, error) {
	return f.err == nil && c.Holder == identity.HolderOwner && r.ID == "f1", f.err
}

// TestAgentsRunOnlyWhereTheirRightsHold checks D-212 and D-261: no agent runs
// while the one switch or the Agents toggle is off, on a core over the grants
// table, or while any of it can't be told, and each time the core says which.
func TestAgentsRunOnlyWhereTheirRightsHold(t *testing.T) {
	t.Parallel()
	toggled := func(on ...modelrouter.Feature) map[modelrouter.Feature]bool {
		out := map[modelrouter.Feature]bool{}
		for _, f := range on {
			out[f] = true
		}
		return out
	}
	policy := identityapp.NewGrantPolicy(nil, nil)
	agents := toggled(modelrouter.FeatureAgents)
	for name, tt := range map[string]struct {
		sw         fakeSwitch
		authorizer identityapp.Authorizer
		// why is the reason MayRun gives, nil when agents may run.
		why error
		// unread says that the installed plugins aren't read yet.
		unread             bool
		on, onErr          bool
		enforced, enforErr bool
	}{
		"the zero switch":          {authorizer: fiefKnower{}, why: errAgentsSwitchOff, enforced: true},
		"the switch off":           {sw: fakeSwitch{sw: modelrouter.Switch{Toggles: agents}}, authorizer: fiefKnower{}, why: errAgentsSwitchOff, enforced: true},
		"another toggle on":        {sw: fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: toggled(modelrouter.FeatureAsk, modelrouter.FeatureMaintainer, modelrouter.FeatureMCP)}}, authorizer: fiefKnower{}, why: errAgentsToggleOff, enforced: true},
		"the switch can't be read": {sw: fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: agents}, err: errMCPDown}, authorizer: fiefKnower{}, why: errMCPDown, onErr: true, enforced: true},
		"on, under SpiceDB":        {sw: fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: agents}}, authorizer: fiefKnower{}, on: true, enforced: true},
		"on, the plugins aren't read": {
			sw: fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: agents}}, authorizer: fiefKnower{}, unread: true, why: errAgentsNotKnown, on: true, enforced: true,
		},
		"on, over the grants table": {sw: fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: agents}}, authorizer: policy, why: identityapp.ErrAgentsNeedSpiceDB, on: true},
		"on, SpiceDB doesn't answer": {
			sw: fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: agents}}, authorizer: fiefKnower{err: kernel.ErrAuthzUnavailable},
			why: kernel.ErrAuthzUnavailable, on: true, enforErr: true,
		},
		"on, an authorizer that knows no fiefs": {
			sw: fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: agents}}, authorizer: grantless{},
			why: identityapp.ErrNoFiefRights, on: true, enforErr: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := newAgentGate(tt.sw, tt.authorizer, &fakePlugins{unsynced: tt.unread})
			wantAnswer(t, "MayRun", g.MayRun, tt.why)
			if !tt.unread { // Activating compares the install itself (fiefsapp.Fiefs.SameAgent).
				wantAnswer(t, "MayActivate", g.MayActivate, tt.why)
			}
			if on, err := g.AgentsOn(t.Context()); on != tt.on || (err != nil) != tt.onErr {
				t.Errorf("AgentsOn = %v, %v; want %v, error: %v", on, err, tt.on, tt.onErr)
			}
			if ok, err := g.PermissionsEnforced(t.Context()); ok != tt.enforced || (err != nil) != tt.enforErr {
				t.Errorf("PermissionsEnforced = %v, %v; want %v, error: %v", ok, err, tt.enforced, tt.enforErr)
			}
		})
	}
}

// wantAnswer checks that may answers with why, and with nil when that is nil.
func wantAnswer(t *testing.T, what string, may func(context.Context) error, why error) {
	t.Helper()
	if err := may(t.Context()); !errors.Is(err, why) || (err == nil) != (why == nil) {
		t.Errorf("%s = %v, want %v", what, err, why)
	}
}

// TestActivatingSaysThatPermissionsArentEnforced checks that a core without agents' permissions gives that as the reason,
// and not that agents are off, and that one where they are off doesn't.
func TestActivatingSaysThatPermissionsArentEnforced(t *testing.T) {
	t.Parallel()
	policy := identityapp.NewGrantPolicy(nil, nil)
	on := fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: map[modelrouter.Feature]bool{modelrouter.FeatureAgents: true}}}
	if err := newAgentGate(on, policy, nil).MayActivate(t.Context()); !errors.Is(err, fiefsapp.ErrAgentsNotEnforced) {
		t.Errorf("agents on: MayActivate = %v, want ErrAgentsNotEnforced", err)
	}
	if err := newAgentGate(fakeSwitch{}, policy, nil).MayActivate(t.Context()); err == nil || errors.Is(err, fiefsapp.ErrAgentsNotEnforced) {
		t.Errorf("agents off: MayActivate = %v, want that they are off", err)
	}
}

// TestActivatingAsksNoSpiceDB checks that a core on SpiceDB says whether a fief may
// become active without a call to it, which no change's transaction makes, and that the
// switch still decides.
func TestActivatingAsksNoSpiceDB(t *testing.T) {
	t.Parallel()
	m, log, _ := testMonitor(t, nil, time.Hour)
	var out bytes.Buffer
	on := modelrouter.Switch{Enabled: true, Toggles: map[modelrouter.Feature]bool{modelrouter.FeatureAgents: true}}
	for name, a := range map[string]identityapp.Authorizer{
		"SpiceDB down": m.watch(authorization{authorizer: fiefKnower{err: errDown}}).authorizer,
		"no key yet":   gatedAuthorization(gateFor(t, &out)).authorizer,
		// As the core has it: the gate lists accounts, so the monitor wraps it in a type of its own.
		"no key yet, watched": m.watch(gatedAuthorization(gateFor(t, &out))).authorizer,
	} {
		if err := newAgentGate(fakeSwitch{sw: on}, a, nil).MayActivate(t.Context()); err != nil {
			t.Errorf("%s: MayActivate = %v, want nil", name, err)
		}
		if err := newAgentGate(fakeSwitch{}, a, nil).MayActivate(t.Context()); !errors.Is(err, errAgentsSwitchOff) {
			t.Errorf("%s, switched off: MayActivate = %v, want errAgentsSwitchOff", name, err)
		}
	}
	if got := log.all(); len(got) != 0 {
		t.Errorf("log = %q: SpiceDB was asked", got)
	}
}

// TestWrappersPassOnFiefRights checks that what the core wraps SpiceDB in, the
// monitor and the gate that waits for its key, asks it about fiefs too, counts
// its outage, and refuses all of it before the key is there.
func TestWrappersPassOnFiefRights(t *testing.T) {
	t.Parallel()
	own := identity.FiefRecord{Kind: identity.FiefRecordFief, ID: "f1"}
	owner := identity.Caller{Holder: identity.HolderOwner, ID: "s"}
	m, log, _ := testMonitor(t, nil, time.Hour)
	up := identityapp.FiefRights(m.watch(authorization{authorizer: fiefKnower{}}).authorizer)
	if err := up.AgentsEnforced(t.Context()); err != nil {
		t.Errorf("AgentsEnforced = %v, want nil", err)
	}
	if ok, err := up.AgentMayAct(t.Context(), "agent-one", own); !ok || err != nil {
		t.Errorf("AgentMayAct = %v, %v; want the authorizer's yes", ok, err)
	}
	if ok, err := up.MayOnFief(t.Context(), owner, identity.FiefActionChange, own); !ok || err != nil {
		t.Errorf("MayOnFief = %v, %v; want the authorizer's yes", ok, err)
	}
	if got := log.all(); len(got) != 0 {
		t.Errorf("log = %q, want nothing", got)
	}
	var out bytes.Buffer
	for name, down := range map[string]identityapp.Authorizer{
		"an outage":       m.watch(authorization{authorizer: fiefKnower{err: errDown}}).authorizer,
		"no key yet":      gatedAuthorization(gateFor(t, &out)).authorizer,
		"no key, watched": m.watch(gatedAuthorization(gateFor(t, &out))).authorizer,
	} {
		wantNoRights(t, name, down)
	}
	if got := log.all(); len(got) != 1 {
		t.Errorf("log = %q, want the outage once", got)
	}
}

// TestNoFiefIsWrittenWithoutTheKey checks that a fief's relationships wait for
// SpiceDB's key with an error, so nobody takes them for written.
func TestNoFiefIsWrittenWithoutTheKey(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	sync := gatedSyncer{gateFor(t, &out)}
	if err := sync.PlaceFief(t.Context(), "f1", nil); !errors.Is(err, errSpiceDBKeyPending) {
		t.Errorf("PlaceFief = %v, want errSpiceDBKeyPending", err)
	}
	if err := sync.ReconcileFiefs(t.Context(), nil); !errors.Is(err, errSpiceDBKeyPending) {
		t.Errorf("ReconcileFiefs = %v, want errSpiceDBKeyPending", err)
	}
}

// wantNoRights checks that a refuses every question about a fief as unavailable.
func wantNoRights(t *testing.T, name string, a identityapp.Authorizer) {
	t.Helper()
	own := identity.FiefRecord{Kind: identity.FiefRecordFief, ID: "f1"}
	owner := identity.Caller{Holder: identity.HolderOwner, ID: "s"}
	rights := identityapp.FiefRights(a)
	if err := rights.AgentsEnforced(t.Context()); !errors.Is(err, kernel.ErrAuthzUnavailable) {
		t.Errorf("%s: AgentsEnforced = %v, want ErrAuthzUnavailable", name, err)
	}
	if ok, err := rights.AgentMayAct(t.Context(), "agent-one", own); ok || !errors.Is(err, kernel.ErrAuthzUnavailable) {
		t.Errorf("%s: AgentMayAct = %v, %v; want a refusal", name, ok, err)
	}
	if ok, err := rights.MayOnFief(t.Context(), owner, identity.FiefActionChange, own); ok || !errors.Is(err, kernel.ErrAuthzUnavailable) {
		t.Errorf("%s: MayOnFief = %v, %v; want a refusal", name, ok, err)
	}
}

// agentsOn is a switch for agents that is on, or says why not.
type agentsOn struct{ why error }

func (a agentsOn) MayActivate(context.Context) error { return a.why }

// everyAgent is a cluster in which every agent is installed, each once.
type everyAgent struct{}

func (everyAgent) AgentInstall(_ context.Context, agent fiefsapp.AgentID) (fiefsapp.AgentInstall, error) {
	return fiefsapp.AgentInstall{UID: "uid-of-" + string(agent), Image: "registry.example/" + string(agent) + ":1", At: time.Date(2026, time.November, 1, 9, 0, 0, 0, time.UTC)}, nil
}

// TestNoFiefBecomesActiveWhileAgentsAreOff checks D-212 on both steps that make a fief
// active, its activation and its approval again after a suspension: neither happens
// while agents are off, while nobody can tell, or with no switch to ask, and the fief,
// its approval still unused, takes the step once they are on. A fief that is active
// when they are turned off stays so.
func TestNoFiefBecomesActiveWhileAgentsAreOff(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.approved(t, "f1", "agent-1", "sleeve-1")
	intents := executionpg.New(joined(f.pool))
	bare := fiefsapp.New(f.store, fixtureSleeveCash(f.sources), f.sources, f.sources, intents, f.sources, f.outbox).WithAgentInstalls(everyAgent{}).WithAgentEvals(f.sources)
	on, off := f.fiefs, map[string]*fiefsapp.Fiefs{
		"off": bare.WithAgentSwitch(agentsOn{errAgentsToggleOff}), "not known": bare.WithAgentSwitch(agentsOn{errMCPDown}), "no switch": bare,
	}
	refused := func(step string, state fiefs.State, do func(*fiefsapp.Fiefs) error) {
		t.Helper()
		for name, s := range off {
			if err := do(s); !errors.Is(err, fiefsapp.ErrAgentsOff) {
				t.Errorf("%s with agents %s = %v, want ErrAgentsOff", step, name, err)
			}
		}
		if got := f.get(t, "f1").Fief.State; got != state {
			t.Fatalf("%s with agents off left the fief %s, want %s", step, got, state)
		}
		noErr(t, step, do(on))
		if got := f.get(t, "f1").Fief.State; got != fiefs.StateActive {
			t.Fatalf("%s with agents on left the fief %s, want active", step, got)
		}
	}
	refused("activating", fiefs.StateApproved, func(s *fiefsapp.Fiefs) error { return s.Activate(t.Context(), "f1") })
	_, err := ownerKills(t.Context(), f.ledger, fiefsapp.Scope{Agent: "agent-1"})
	noErr(t, "killing", err)
	noErr(t, "clearing", f.clear(t, fiefsapp.Scope{Agent: "agent-1"}, newApproval()))
	again := &fiefs.Reactivation{Approval: newApproval(), Mode: fiefs.ModeApproveEach}
	refused("approving again", fiefs.StateSuspended, func(s *fiefsapp.Fiefs) error {
		_, againErr := executionapp.New(f.store, intents, f.sources, s, f.sources, f.outbox).Reapprove(t.Context(), "f1", again)
		return againErr //nolint:wrapcheck // the test wants the error itself
	})
	l, err := fiefs.NewLease(zloty(t, "4000"))
	noErr(t, "the lease", err)
	noErr(t, "changing an active fief with agents off", off["off"].ChangeLease(t.Context(), "f1", l, newApproval()))
	if got := f.get(t, "f1").Fief.State; got != fiefs.StateActive {
		t.Errorf("with agents off the active fief is %s", got)
	}
}
