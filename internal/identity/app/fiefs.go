package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/identity"
)

// Errors that say why no agent may act.
var (
	// ErrAgentsNeedSpiceDB reports a core that answers authorization from the
	// grants table, which knows no agent (D-261).
	ErrAgentsNeedSpiceDB = errors.New("agents run only on a core with --authz=spicedb: an agent's rights to its own fief and thesis exist only in SpiceDB")
	// ErrNoFiefRights reports an authorizer that knows nothing of fiefs.
	ErrNoFiefRights = errors.New("this authorizer knows no fiefs")
)

// FiefAuthorizer says who may act on a fief and its thesis: the agent the fief
// is leased to, whose rights are these and nothing else (D-261), and the owner.
// Like Authorizer it fails closed: an error is a refusal.
type FiefAuthorizer interface {
	// AgentsEnforced returns nil when agents' rights are enforced now, and
	// otherwise an error that says why no agent may be started:
	// ErrAgentsNeedSpiceDB on a core that has none to enforce, another when the
	// model can't tell now.
	AgentsEnforced(ctx context.Context) error
	// AgentMayAct reports whether agent may act on r, its own fief or thesis.
	AgentMayAct(ctx context.Context, agent identity.AgentID, r identity.FiefRecord) (bool, error)
	// MayOnFief reports whether c may do a on r.
	MayOnFief(ctx context.Context, c identity.Caller, a identity.FiefAction, r identity.FiefRecord) (bool, error)
}

// FiefProjector keeps the authorization model's copy of the fiefs, which the
// fiefs context owns. *identity/spicedb.Syncer implements it. Every call is
// idempotent, and none may run inside a change's transaction.
type FiefProjector interface {
	// PlaceFief makes the model hold what l says of its fief and nothing else of
	// it. It is called once a change of the fief has committed, and before an agent
	// may act on it.
	PlaceFief(ctx context.Context, l identity.FiefLinks) error
	// ReconcileFiefs makes the model hold exactly the fiefs load returns.
	ReconcileFiefs(ctx context.Context, load func(context.Context) ([]identity.FiefLinks, error)) error
}

// FiefRights returns what a says of fiefs. An authorizer that knows nothing of
// them refuses everything.
func FiefRights(a Authorizer) FiefAuthorizer { //nolint:ireturn // the authorizer in use is one, whichever it is
	if f, ok := a.(FiefAuthorizer); ok {
		return f
	}
	return noFiefs{}
}

// noFiefs is the FiefAuthorizer that refuses everything.
type noFiefs struct{}

func (noFiefs) AgentsEnforced(context.Context) error { return ErrNoFiefRights }

func (noFiefs) AgentMayAct(context.Context, identity.AgentID, identity.FiefRecord) (bool, error) {
	return false, ErrNoFiefRights
}

func (noFiefs) MayOnFief(context.Context, identity.Caller, identity.FiefAction, identity.FiefRecord) (bool, error) {
	return false, ErrNoFiefRights
}

var _ FiefAuthorizer = (*GrantPolicy)(nil)

// AgentsEnforced implements FiefAuthorizer: the policy has no agent's rights to
// enforce, so no agent is started under it.
func (*GrantPolicy) AgentsEnforced(context.Context) error { return ErrAgentsNeedSpiceDB }

// AgentMayAct implements FiefAuthorizer: no agent may do anything.
func (*GrantPolicy) AgentMayAct(context.Context, identity.AgentID, identity.FiefRecord) (bool, error) {
	return false, ErrAgentsNeedSpiceDB
}

// MayOnFief implements FiefAuthorizer: the owner changes every fief and thesis,
// as under SpiceDB, and nobody else changes one.
func (*GrantPolicy) MayOnFief(_ context.Context, c identity.Caller, a identity.FiefAction, r identity.FiefRecord) (bool, error) {
	if err := r.Validate(); err != nil {
		return false, fmt.Errorf("authorizing %s of a fief: %w", a, err)
	}
	return c.Holder == identity.HolderOwner && a == identity.FiefActionChange, nil
}
