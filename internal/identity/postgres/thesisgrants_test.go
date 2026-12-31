package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/postgres"
)

// TestThesisGrantsAreKeptApart checks that a thesis grant is stored once while in
// force, ended by what it names, kept as history and given again, and that no
// grant of an account is one, nor the other way round.
func TestThesisGrantsAreKeptApart(t *testing.T) {
	t.Parallel()
	store := postgres.New(newPool(t))
	ctx := t.Context()
	token := newGrant(t, identity.GrantHolderScriptToken, grantTokenID, mainAccount(), grantTime())
	plugin := newGrant(t, identity.GrantHolderViewPlugin, "ui", identity.Household(), grantTime().Add(time.Minute))
	person := newGrant(t, identity.GrantHolderPerson, grantPersonID, slv("core"), grantTime().Add(2*time.Minute))
	if ok, err := store.SaveGrant(ctx, &token); err != nil || !ok {
		t.Fatalf("SaveGrant = %v, %v", ok, err)
	}
	wantTheses(t, store, identity.GrantMatch{}, false)
	for _, g := range []identity.Grant{token, plugin, person} {
		saveThesis(t, store, &g, true)
		saveThesis(t, store, &g, false)
	}
	wantTheses(t, store, identity.GrantMatch{}, true, token, plugin, person)
	wantTheses(t, store, identity.GrantMatch{Holder: person.Holder}, true, person)
	wantTheses(t, store, identity.GrantMatch{Target: mainAccount()}, true, token)

	// An ending before the grant's own time is the grant's time.
	ended, err := store.RevokeThesisGrants(ctx, identity.GrantMatch{Target: mainAccount()}, grantTime().Add(-time.Hour))
	if diff := cmp.Diff([]identity.Grant{token.Revoked(grantTime())}, ended); err != nil || diff != "" {
		t.Errorf("RevokeThesisGrants: %v (-want +got):\n%s", err, diff)
	}
	wantTheses(t, store, identity.GrantMatch{}, true, plugin, person)
	wantTheses(t, store, identity.GrantMatch{Holder: token.Holder}, false, token.Revoked(grantTime()))
	again := token
	again.CreatedAt = grantTime().Add(time.Hour)
	saveThesis(t, store, &again, true)
	wantTheses(t, store, identity.GrantMatch{Holder: token.Holder}, true, again)
	if ended, err = store.RevokeThesisGrants(ctx, identity.GrantMatch{}, grantTime().Add(2*time.Hour)); err != nil || len(ended) != 3 {
		t.Errorf("ending all = %d, %v; want 3", len(ended), err)
	}
	accounts, err := store.Grants(ctx, identity.GrantMatch{}, true)
	if diff := cmp.Diff([]identity.Grant{token}, accounts); err != nil || diff != "" {
		t.Errorf("the account's grant changed with the theses': %v (-want +got):\n%s", err, diff)
	}
}

// TestTheVisitorsOfADemoAreOneHolder checks what the table takes of them: the theses of an account
// as the holder '*', and neither those of a sleeve or the household nor another ID, whatever the
// domain says; and that the accounts' grants take none of them.
func TestTheVisitorsOfADemoAreOneHolder(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	store := postgres.New(pool)
	visitors := newGrant(t, identity.GrantHolderDemoSession, "*", mainAccount(), grantTime())
	saveThesis(t, store, &visitors, true)
	wantTheses(t, store, identity.GrantMatch{Holder: identity.DemoSessions()}, true, visitors)
	for _, row := range []string{
		"thesis_grants (holder_kind, holder_id, target_kind, target_id, created_at) VALUES ('demo_session', '*', 'household', 'home', now())",
		"thesis_grants (holder_kind, holder_id, target_kind, target_id, created_at) VALUES ('demo_session', '*', 'sleeve', 'core', now())",
		"thesis_grants (holder_kind, holder_id, target_kind, target_id, created_at) VALUES ('demo_session', 'd1', 'account', 'main', now())",
		"thesis_grants (holder_kind, holder_id, target_kind, target_id, created_at) VALUES ('person', '*', 'account', 'main', now())",
		"grants (holder_kind, holder_id, target_kind, target_id, created_at) VALUES ('demo_session', '*', 'account', 'main', now())",
	} {
		if _, err := pool.Exec(t.Context(), "INSERT INTO identity."+row); sqlState(err) != "23514" {
			t.Errorf("INSERT INTO identity.%s = %v, want a check violation", row, err)
		}
	}
}

// TestAThesisGrantOfNothingIsRefused checks that what the domain calls no grant is
// not stored.
func TestAThesisGrantOfNothingIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := postgres.New(newPool(t)).SaveThesisGrant(t.Context(), &identity.Grant{}); !errors.Is(err, identity.ErrInvalidGrant) {
		t.Errorf("SaveThesisGrant = %v, want ErrInvalidGrant", err)
	}
}

// saveThesis stores the thesis grant g and checks whether it was new.
func saveThesis(t *testing.T, store *postgres.Store, g *identity.Grant, want bool) {
	t.Helper()
	if ok, err := store.SaveThesisGrant(t.Context(), g); err != nil || ok != want {
		t.Fatalf("SaveThesisGrant = %v, %v; want %v", ok, err, want)
	}
}

// wantTheses checks the thesis grants m selects.
func wantTheses(t *testing.T, store *postgres.Store, m identity.GrantMatch, inForceOnly bool, want ...identity.Grant) {
	t.Helper()
	got, err := store.ThesisGrants(t.Context(), m, inForceOnly)
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); err != nil || diff != "" {
		t.Errorf("ThesisGrants(%+v): %v (-want +got):\n%s", m, err, diff)
	}
}
