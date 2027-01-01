package app

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// ThesisGrants are the use cases of the thesis grants. A thesis grant is given,
// ended and recorded as an account's is (Grants), under audit actions of its own.
// Nothing gives one but the owner: no cutover does, and a new token starts with
// none.
//
// It doesn't check who asks, as Grants doesn't: the service that gives and ends them
// admits only the owner's own session, before it calls this.
type ThesisGrants struct{ grants *Grants }

// NewThesisGrants returns the use cases over store, with the holders and targets
// checked as NewGrants checks them; proj is nil with the policy.
func NewThesisGrants(store ThesisGrantStore, tokens *Tokens, dir Directory, people PersonReader, proj GrantProjector, now func() time.Time) *ThesisGrants {
	return &ThesisGrants{grants: NewGrants(thesisStore{store}, tokens, dir, proj, now).WithPeople(people)}
}

// WithDemo returns g giving theses to a demo's visitors too (identity.DemoSessions), where demo
// says that the database is a demo's (D-300). Without it, and on any other database, no such
// holder exists.
func (g *ThesisGrants) WithDemo(demo DemoMarker) *ThesisGrants {
	g.grants.demo = demo
	return g
}

// WithRepair returns g telling behind what Grants.WithRepair does, of the thesis grants.
func (g *ThesisGrants) WithRepair(behind func()) *ThesisGrants {
	g.grants.WithRepair(behind)
	return g
}

// Create gives holder the theses of target's fiefs on behalf of actor, as
// Grants.Create gives an account.
func (g *ThesisGrants) Create(ctx context.Context, actor identity.Actor, holder identity.GrantHolder, target identity.GrantTarget) (identity.Grant, error) {
	return g.grants.Create(ctx, actor, holder, target)
}

// Revoke ends the grant of target to holder, as Grants.Revoke does.
func (g *ThesisGrants) Revoke(ctx context.Context, actor identity.Actor, holder identity.GrantHolder, target identity.GrantTarget) error {
	return g.grants.Revoke(ctx, actor, holder, target)
}

// RevokeHolder ends every thesis grant of holder and returns how many: those of a
// person or token that was revoked, or of a plugin that was removed.
func (g *ThesisGrants) RevokeHolder(ctx context.Context, actor identity.Actor, holder identity.GrantHolder) (int, error) {
	return g.grants.RevokeHolder(ctx, actor, holder)
}

// RevokeTarget ends every thesis grant of target and returns how many: those of an
// account or a sleeve that was deleted, whose ID another may get later.
func (g *ThesisGrants) RevokeTarget(ctx context.Context, actor identity.Actor, target identity.GrantTarget) (int, error) {
	return g.grants.RevokeTarget(ctx, actor, target)
}

// List returns the thesis grants m selects, as Grants.List does.
func (g *ThesisGrants) List(ctx context.Context, m identity.GrantMatch, inForceOnly bool) ([]identity.Grant, error) {
	return g.grants.List(ctx, m, inForceOnly)
}

// Sweep ends the thesis grants that outlived their holder or target, as
// Grants.Sweep does, and returns how many it ended.
func (g *ThesisGrants) Sweep(ctx context.Context, actor identity.Actor) (int, error) {
	return g.grants.Sweep(ctx, actor)
}

// InForce returns every thesis grant in force, which the authorization model's
// reconcile writes: without a demo's visitors' on a database that isn't a demo's.
func (g *ThesisGrants) InForce(ctx context.Context) ([]identity.Grant, error) {
	return g.grants.InForce(ctx)
}

// thesisStore is a GrantStore over the thesis grants, for Grants.
type thesisStore struct{ ThesisGrantStore }

var _ GrantStore = thesisStore{}

// SaveGrant implements GrantStore.
func (s thesisStore) SaveGrant(ctx context.Context, g *identity.Grant) (bool, error) {
	return s.SaveThesisGrant(ctx, g)
}

// RevokeGrants implements GrantStore.
func (s thesisStore) RevokeGrants(ctx context.Context, m identity.GrantMatch, at time.Time) ([]identity.Grant, error) {
	return s.RevokeThesisGrants(ctx, m, at)
}

// Grants implements GrantStore.
func (s thesisStore) Grants(ctx context.Context, m identity.GrantMatch, inForceOnly bool) ([]identity.Grant, error) {
	return s.ThesisGrants(ctx, m, inForceOnly)
}

// RevokeReplaced implements GrantStore.
func (s thesisStore) RevokeReplaced(ctx context.Context, holder identity.GrantHolder, install identity.PluginInstall, at time.Time) ([]identity.Grant, error) {
	return s.RevokeReplacedTheses(ctx, holder, install, at)
}

// AppendAudit records a change of a grant as one of a thesis grant, so the log
// never shows it as access to an account.
func (s thesisStore) AppendAudit(ctx context.Context, e *identity.AuditEntry) error {
	out := *e
	switch e.Action { //nolint:exhaustive // the two actions Grants records here; any other is an error
	case identity.ActionGrantCreated:
		out.Action = identity.ActionThesisGrantCreated
	case identity.ActionGrantRevoked:
		out.Action = identity.ActionThesisGrantRevoked
	default:
		return fmt.Errorf("%w: %s is no change of a thesis grant", identity.ErrInvalidAuditEntry, e.Action)
	}
	return s.ThesisGrantStore.AppendAudit(ctx, &out) //nolint:wrapcheck // the store's error, unchanged, is what the use case wraps
}

// GrantCutoverDone implements GrantStore: there is no cutover, since nobody holds
// a thesis grant the owner didn't give.
func (thesisStore) GrantCutoverDone(context.Context) (bool, error) { return true, nil }

// MarkGrantCutover implements GrantStore.
func (thesisStore) MarkGrantCutover(context.Context, time.Time) (bool, error) { return false, nil }
