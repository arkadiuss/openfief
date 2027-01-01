package main

import (
	"context"
	"errors"
	"fmt"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
	"github.com/arkadiuss/openfief/internal/modelrouter"
)

// Errors that say why no agent runs, besides the authorizer's own.
var (
	// errAgentsSwitchOff reports the one switch for agents and models off.
	errAgentsSwitchOff = errors.New("agents and models are switched off in Settings")
	// errAgentsToggleOff reports the Agents toggle under it off.
	errAgentsToggleOff = errors.New("the Agents toggle in Settings is off")
	// errAgentsNotKnown reports that the installed plugins aren't read yet, or can't be, so
	// that nobody knows which agent is the one a fief is leased to.
	errAgentsNotKnown = errors.New("the installed agents aren't known")
)

// agentGate says whether agents may run at all, and if not, why (D-212, D-261).
// Whoever wakes an agent, starts its pod or activates a fief asks it first, each
// time, since the owner can turn the toggle off at any moment. What it can't tell
// is a no.
type agentGate struct {
	settings mcpSettings
	rights   identityapp.FiefAuthorizer
	// agents are the installed plugins, nil outside a cluster, where no agent runs.
	agents installedPlugins
}

var _ fiefsapp.AgentSwitch = agentGate{}

// newAgentGate returns the gate over the owner's settings, the authorizer
// every read path asks and the installed plugins.
func newAgentGate(settings mcpSettings, a identityapp.Authorizer, agents installedPlugins) agentGate {
	return agentGate{settings: settings, rights: identityapp.FiefRights(a), agents: agents}
}

// MayRun returns nil when agents may run now. Otherwise the error says why not:
// errAgentsSwitchOff or errAgentsToggleOff, identityapp.ErrAgentsNeedSpiceDB on
// a core over the grants table, errAgentsNotKnown while the installed plugins aren't
// read, or what kept it from telling.
func (g agentGate) MayRun(ctx context.Context) error {
	if err := g.toggled(ctx); err != nil {
		return err
	}
	if g.agents == nil {
		return errAgentsNotKnown
	}
	if _, err := g.agents.InstalledPlugins(ctx); err != nil {
		return fmt.Errorf("%w: %w", errAgentsNotKnown, err)
	}
	return g.enforced(ctx)
}

// MayActivate implements fiefsapp.AgentSwitch: a fief may become active while the
// switch and the Agents toggle are on and this core enforces agents' rights at all. It
// is asked inside a change's transaction, where nothing calls SpiceDB, so whether
// SpiceDB answers right now is not part of it: activating starts nothing, and whoever
// starts the agent asks MayRun first.
func (g agentGate) MayActivate(ctx context.Context) error {
	if err := g.toggled(ctx); err != nil {
		return err
	}
	switch g.rights.(type) {
	case monitored, monitoredLister, gatedAuthorizer, *spicedb.Authorizer:
		return nil
	}
	err := g.enforced(ctx) // the others answer without a call
	if errors.Is(err, identityapp.ErrAgentsNeedSpiceDB) {
		return fmt.Errorf("%w: %w", fiefsapp.ErrAgentsNotEnforced, err)
	}
	return err
}

// agentsToggled reports whether the one switch and the Agents toggle are on. The
// zero switch, and one without the toggle, are off.
func agentsToggled(s modelrouter.Switch) bool {
	return s.Enabled && s.Toggles[modelrouter.FeatureAgents]
}

// AgentsOn reports whether the one switch and the Agents toggle under it are
// both on. With an error it isn't known, which counts as off.
func (g agentGate) AgentsOn(ctx context.Context) (bool, error) {
	s, err := g.settings.Switch(ctx)
	if err != nil {
		return false, fmt.Errorf("whether agents are switched on isn't known: %w", err)
	}
	return agentsToggled(s), nil
}

// PermissionsEnforced reports whether this core enforces agents' rights: false on
// one over the grants table, for good. With an error it isn't known now, as while
// SpiceDB doesn't answer.
func (g agentGate) PermissionsEnforced(ctx context.Context) (bool, error) {
	err := g.enforced(ctx)
	if errors.Is(err, identityapp.ErrAgentsNeedSpiceDB) {
		return false, nil
	}
	return err == nil, err
}

// toggled returns nil while the switch and the Agents toggle are on, and otherwise
// which is off, or what kept it from telling.
func (g agentGate) toggled(ctx context.Context) error {
	s, err := g.settings.Switch(ctx)
	switch {
	case err != nil:
		return fmt.Errorf("whether agents are switched on isn't known: %w", err)
	case !s.Enabled:
		return errAgentsSwitchOff
	case !agentsToggled(s):
		return errAgentsToggleOff
	}
	return nil
}

// enforced returns why agents' rights aren't enforced now, nil when they are.
func (g agentGate) enforced(ctx context.Context) error {
	if err := g.rights.AgentsEnforced(ctx); err != nil {
		return fmt.Errorf("agents' rights can't be enforced: %w", err)
	}
	return nil
}

// What the monitor and the key's gate wrap says of fiefs is passed on: a wrapper
// that hid it would have a core on SpiceDB start no agent.
var (
	_ identityapp.FiefAuthorizer = monitored{}
	_ identityapp.FiefAuthorizer = gatedAuthorizer{}
)

// AgentsEnforced asks the watched authorizer and tells the monitor.
func (a monitored) AgentsEnforced(ctx context.Context) error {
	err := identityapp.FiefRights(a.inner).AgentsEnforced(ctx)
	a.m.observe(err)
	return err //nolint:wrapcheck // the wrapped authorizer's error, unchanged, is what callers match
}

// AgentMayAct asks the watched authorizer and tells the monitor.
func (a monitored) AgentMayAct(ctx context.Context, agent identity.AgentID, r identity.FiefRecord) (bool, error) {
	ok, err := identityapp.FiefRights(a.inner).AgentMayAct(ctx, agent, r)
	a.m.observe(err)
	return ok, err //nolint:wrapcheck // the wrapped authorizer's error, unchanged, is what callers match
}

// MayOnFief asks the watched authorizer and tells the monitor.
func (a monitored) MayOnFief(ctx context.Context, c identity.Caller, act identity.FiefAction, r identity.FiefRecord) (bool, error) {
	ok, err := identityapp.FiefRights(a.inner).MayOnFief(ctx, c, act, r)
	a.m.observe(err)
	return ok, err //nolint:wrapcheck // the wrapped authorizer's error, unchanged, is what callers match
}

// rights returns SpiceDB's authorizer, or an error while the key is to come.
func (a gatedAuthorizer) rights() (*spicedb.Authorizer, error) {
	conn := a.g.conn.Load()
	if conn == nil {
		return nil, errSpiceDBKeyPending
	}
	return conn.authorizer, nil
}

// AgentsEnforced asks SpiceDB once the key is there.
func (a gatedAuthorizer) AgentsEnforced(ctx context.Context) error {
	z, err := a.rights()
	if err != nil {
		return err
	}
	return z.AgentsEnforced(ctx) //nolint:wrapcheck // SpiceDB's error, unchanged, is what callers match
}

// AgentMayAct asks SpiceDB once the key is there.
func (a gatedAuthorizer) AgentMayAct(ctx context.Context, agent identity.AgentID, r identity.FiefRecord) (bool, error) {
	z, err := a.rights()
	if err != nil {
		return false, err
	}
	return z.AgentMayAct(ctx, agent, r) //nolint:wrapcheck // SpiceDB's error, unchanged, is what callers match
}

// MayOnFief asks SpiceDB once the key is there.
func (a gatedAuthorizer) MayOnFief(ctx context.Context, c identity.Caller, act identity.FiefAction, r identity.FiefRecord) (bool, error) {
	z, err := a.rights()
	if err != nil {
		return false, err
	}
	return z.MayOnFief(ctx, c, act, r) //nolint:wrapcheck // SpiceDB's error, unchanged, is what callers match
}

var _ identityapp.FiefProjector = gatedSyncer{}

// PlaceFief passes the fief on once the gate has connected.
func (s gatedSyncer) PlaceFief(ctx context.Context, id string, load func(context.Context) (identity.FiefLinks, error)) error {
	z, err := s.syncer()
	if err != nil {
		return err
	}
	return z.PlaceFief(ctx, id, load) //nolint:wrapcheck // the Syncer says which write failed
}

// ReconcileFiefs reconciles the fiefs once the gate has connected.
func (s gatedSyncer) ReconcileFiefs(ctx context.Context, load func(context.Context) ([]identity.FiefLinks, error)) error {
	z, err := s.syncer()
	if err != nil {
		return err
	}
	return z.ReconcileFiefs(ctx, load) //nolint:wrapcheck // the Syncer says which write failed
}
