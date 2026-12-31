package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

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
	// PlaceFief makes the model hold what load says of the fief id and nothing else of
	// it. It is called once a change of the fief has committed, and before an agent
	// may act on it. load reads the fief as it is committed by then, and is called
	// again until nothing changed meanwhile, so a call that comes late never puts back
	// what a later change ended.
	PlaceFief(ctx context.Context, id string, load func(context.Context) (identity.FiefLinks, error)) error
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

// FiefReader reads what the fiefs context holds of the fiefs, for the policy.
type FiefReader interface {
	// FiefsHolding returns the fiefs that r is, or that are for the thesis r is or is
	// a version of; none when there is no such record.
	FiefsHolding(ctx context.Context, r identity.FiefRecord) ([]identity.FiefLinks, error)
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

// WithFiefs returns p saying who sees and changes the fiefs that fiefs reads,
// with the thesis grants read from theses. Without it nobody does either.
func (p *GrantPolicy) WithFiefs(fiefs FiefReader, theses GrantReader) *GrantPolicy {
	out := *p
	out.fiefs, out.theses = fiefs, theses
	return &out
}

// MayOnFief implements FiefAuthorizer, as identity.FiefLinks.MayOnFief says and
// SpiceDB answers.
func (p *GrantPolicy) MayOnFief(ctx context.Context, c identity.Caller, a identity.FiefAction, r identity.FiefRecord) (bool, error) {
	if err := r.Validate(); err != nil {
		return false, fmt.Errorf("authorizing %s of a fief: %w", a, err)
	}
	if p.fiefs == nil || p.theses == nil {
		return false, ErrNoFiefRights
	}
	sight, err := p.sight(ctx, c, a, r)
	if err != nil {
		return false, err
	}
	links, err := p.fiefs.FiefsHolding(ctx, r)
	if err != nil {
		return false, fmt.Errorf("reading the fief to authorize: %w", err)
	}
	return slices.ContainsFunc(links, func(l identity.FiefLinks) bool { return l.MayOnFief(c, sight, a, r) }), nil
}

// sight returns the accounts the grants that a on r follows cover for c. The
// owner needs none. A demo's sessions see every account, and the theses that a grant to
// them all covers.
func (p *GrantPolicy) sight(ctx context.Context, c identity.Caller, a identity.FiefAction, r identity.FiefRecord) (identity.FiefSight, error) {
	if a == identity.FiefActionChange || c.Holder == identity.HolderOwner {
		return identity.FiefSight{}, nil
	}
	grants := p.grants
	if a.NeedsThesisGrant(r) {
		if c.Holder == identity.HolderDemoSession {
			theses, err := NewGrantPolicy(p.theses, p.cover).holderAccounts(ctx, identity.DemoSessions())
			return identity.FiefSight{Theses: theses}, err
		}
		grants = p.theses
	}
	accounts, err := NewGrantPolicy(grants, p.cover).ActableAccounts(ctx, c, identity.ActionView)
	if err != nil {
		return identity.FiefSight{}, err
	}
	if a.NeedsThesisGrant(r) {
		return identity.FiefSight{Theses: accounts}, nil
	}
	return identity.FiefSight{Accounts: accounts}, nil
}
