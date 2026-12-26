package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// memThesisStore is an app.ThesisGrantStore over a memory of its own.
type memThesisStore struct{ *memAuthStore }

func (m memThesisStore) SaveThesisGrant(ctx context.Context, g *identity.Grant) (bool, error) {
	return m.SaveGrant(ctx, g)
}

func (m memThesisStore) RevokeThesisGrants(ctx context.Context, match identity.GrantMatch, at time.Time) ([]identity.Grant, error) {
	return m.RevokeGrants(ctx, match, at)
}

func (m memThesisStore) ThesisGrants(ctx context.Context, match identity.GrantMatch, inForceOnly bool) ([]identity.Grant, error) {
	return m.Grants(ctx, match, inForceOnly)
}

func (m memThesisStore) RevokeReplacedTheses(ctx context.Context, holder identity.GrantHolder, install identity.PluginInstall, at time.Time) ([]identity.Grant, error) {
	return m.RevokeReplaced(ctx, holder, install, at)
}

// thesisFixture is the thesis grants' use cases beside the accounts' ones, over a
// store and a model of their own.
type thesisFixture struct {
	*grantFixture

	store  memThesisStore
	passed *fakeModel
	theses *app.ThesisGrants
}

func newThesisFixture(t *testing.T) *thesisFixture {
	t.Helper()
	f := &thesisFixture{grantFixture: newGrantFixture(t, demoConfig{}), store: memThesisStore{newMemAuthStore()}, passed: &fakeModel{}}
	f.theses = app.NewThesisGrants(f.store, f.tokens, f.dir, f.grantFixture.store, f.passed, f.clock.now)
	return f
}

// give gives holder the theses of each of targets.
func (f *thesisFixture) give(t *testing.T, holder identity.GrantHolder, targets ...identity.GrantTarget) {
	t.Helper()
	for _, target := range targets {
		_, err := f.theses.Create(t.Context(), theSystem(), holder, target)
		must(t, "Create", err)
	}
}

// inForce checks how many thesis grants are in force.
func (f *thesisFixture) inForce(t *testing.T, want int) {
	t.Helper()
	if got, err := f.theses.List(t.Context(), identity.GrantMatch{}, true); err != nil || len(got) != want {
		t.Errorf("%d thesis grants in force, %v; want %d", len(got), err, want)
	}
}

// theSystem is the core as an actor.
func theSystem() identity.Actor {
	return identity.Actor{Kind: identity.ActorSystem, ID: identity.SystemActorID}
}

// TestThesisGrantsAreGivenOnTheirOwn checks that nobody holds a thesis grant at
// first, that one is given for an account, a sleeve and the household and ended
// with what it names, and that a target that isn't there is refused.
func TestThesisGrantsAreGivenOnTheirOwn(t *testing.T) {
	t.Parallel()
	f := newThesisFixture(t)
	tok := f.token(t)
	f.inForce(t, 0)
	f.give(t, tok, account(accountMain), sleeve(sleeveCore), identity.Household(), account(accountMain))
	f.inForce(t, 3)
	if _, err := f.theses.Create(t.Context(), theSystem(), tok, account("no-such-account")); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("Create for an account that isn't there = %v, want ErrNotFound", err)
	}
	f.give(t, plugin(pluginUI), sleeve(sleeveCore))
	must(t, "Revoke", f.theses.Revoke(t.Context(), theSystem(), tok, identity.Household()))
	if n, err := f.theses.RevokeTarget(t.Context(), theSystem(), sleeve(sleeveCore)); n != 2 || err != nil {
		t.Errorf("RevokeTarget = %d, %v; want 2", n, err)
	}
	if n, err := f.theses.RevokeHolder(t.Context(), theSystem(), tok); n != 1 || err != nil {
		t.Errorf("RevokeHolder = %d, %v; want 1", n, err)
	}
	f.inForce(t, 0)
}

// TestThesisGrantsAreRecordedAsTheirOwn checks that each change of a thesis grant
// is passed on and is an audit entry of its own action, never one of a grant of an
// account, and that the sweep ends the grant of a token that is gone.
func TestThesisGrantsAreRecordedAsTheirOwn(t *testing.T) {
	t.Parallel()
	f := newThesisFixture(t)
	tok := f.token(t)
	f.give(t, tok, account(accountMain), identity.Household())
	must(t, "Revoke", f.tokens.Revoke(t.Context(), identity.ScriptTokenID(tok.ID)))
	if n, err := f.theses.Sweep(t.Context(), theSystem()); n != 2 || err != nil {
		t.Errorf("Sweep = %d, %v; want the revoked token's 2", n, err)
	}
	actions := map[identity.AuditAction]int{}
	for _, e := range f.store.entries() {
		actions[e.Action]++
	}
	if diff := cmp.Diff(map[identity.AuditAction]int{identity.ActionThesisGrantCreated: 2, identity.ActionThesisGrantRevoked: 2}, actions); diff != "" {
		t.Errorf("audit actions (-want +got):\n%s", diff)
	}
	if got := f.grantTrail(); len(got) != 0 {
		t.Errorf("the accounts' trail = %q, want nothing", got)
	}
	if got := f.passed.lines(); len(got) != 4 {
		t.Errorf("passed on = %q, want two given and two ended, each after its row: what is gone ends in the table first", got)
	}
}

// TestThesisGrantsEndWithTheirHoldersAccess checks that a token and a viewer the owner
// revokes lose their thesis grants with it, and that when the model doesn't take that,
// the revocation stands and says so.
func TestThesisGrantsEndWithTheirHoldersAccess(t *testing.T) {
	t.Parallel()
	f := newThesisFixture(t)
	f.grants.WithTheses(f.theses)
	_, owner := f.enroll(t)
	_, viewer := f.enrollViewer(t, &owner, account(accountMain))
	person := identity.GrantHolder{Kind: identity.GrantHolderPerson, ID: viewer.Session.Session.Person()}
	tok, other := f.token(t), f.token(t)
	for _, h := range []identity.GrantHolder{tok, other, person} {
		f.give(t, h, account(accountMain))
	}
	must(t, "revoking the token", f.grants.RevokeToken(t.Context(), theSystem(), identity.ScriptTokenID(tok.ID)))
	f.inForce(t, 2)
	if _, err := f.auth.RevokePerson(t.Context(), local, owner.Token, person.ID); err != nil {
		t.Errorf("RevokePerson = %v", err)
	}
	f.inForce(t, 1)
	f.passed.fail = errStuck
	if err := f.grants.RevokeToken(t.Context(), theSystem(), identity.ScriptTokenID(other.ID)); !errors.Is(err, app.ErrGrantNotProjected) || !errors.Is(err, errStuck) {
		t.Errorf("RevokeToken with the model down = %v, want ErrGrantNotProjected", err)
	}
	f.inForce(t, 0) // the table ends it all the same, and the repair takes it from the model
}
