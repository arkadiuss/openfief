package main

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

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
		why                error
		on, onErr          bool
		enforced, enforErr bool
	}{
		"the zero switch":           {authorizer: fiefKnower{}, why: errAgentsSwitchOff, enforced: true},
		"the switch off":            {sw: fakeSwitch{sw: modelrouter.Switch{Toggles: agents}}, authorizer: fiefKnower{}, why: errAgentsSwitchOff, enforced: true},
		"another toggle on":         {sw: fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: toggled(modelrouter.FeatureAsk, modelrouter.FeatureMaintainer, modelrouter.FeatureMCP)}}, authorizer: fiefKnower{}, why: errAgentsToggleOff, enforced: true},
		"the switch can't be read":  {sw: fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: agents}, err: errMCPDown}, authorizer: fiefKnower{}, why: errMCPDown, onErr: true, enforced: true},
		"on, under SpiceDB":         {sw: fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: agents}}, authorizer: fiefKnower{}, on: true, enforced: true},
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
			g := newAgentGate(tt.sw, tt.authorizer)
			if err := g.MayRun(t.Context()); !errors.Is(err, tt.why) || (err == nil) != (tt.why == nil) {
				t.Errorf("MayRun = %v, want %v", err, tt.why)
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
	if err := sync.PlaceFief(t.Context(), identity.FiefLinks{ID: "f1", Thesis: "t1"}); !errors.Is(err, errSpiceDBKeyPending) {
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
