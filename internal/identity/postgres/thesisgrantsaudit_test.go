package postgres_test

import (
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// TestThesisGrantAuditTrailOverPostgres checks that a thesis grant and its audit
// entry are one transaction over the real store (D-211): given and ended, each is
// an entry of its own action that names the holder, then the target; with a log
// that refuses the entry, no grant is stored; and the accounts' grants see nothing
// of it.
func TestThesisGrantAuditTrailOverPostgres(t *testing.T) {
	t.Parallel()
	c := newGrantCases(t)
	ctx := t.Context()
	clock := func() time.Time { return c.now }
	theses := app.NewThesisGrants(c.store, c.tokens, grantDirectory{}, c.store, nil, clock)
	holder := identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ui"}
	down := app.NewThesisGrants(auditDown{c.store}, c.tokens, grantDirectory{}, c.store, nil, clock)
	if _, err := down.Create(ctx, systemActor(), holder, mainAccount()); err == nil {
		t.Error("Create with the audit log down succeeded")
	}
	if got, err := theses.List(ctx, identity.GrantMatch{}, false); err != nil || len(got) != 0 {
		t.Errorf("thesis grants after the failed create = %v, %v, want none", got, err)
	}
	_, err := theses.Create(ctx, systemActor(), holder, mainAccount())
	must(t, "Create", err)
	must(t, "Revoke", theses.Revoke(ctx, systemActor(), holder, mainAccount()))
	page, err := c.store.AuditEntries(ctx, &identity.AuditFilter{})
	must(t, "AuditEntries", err)
	refs := []identity.Ref{{Kind: identity.RefViewPlugin, ID: "ui"}, {Kind: identity.RefAccount, ID: "main"}}
	var trail []identity.AuditAction
	for _, e := range slices.Backward(page.Entries) {
		trail = append(trail, e.Action)
		if !slices.Equal(e.Refs, refs) {
			t.Errorf("%s names %v, want %v", e.Action, e.Refs, refs)
		}
	}
	if diff := cmp.Diff([]identity.AuditAction{identity.ActionThesisGrantCreated, identity.ActionThesisGrantRevoked}, trail); diff != "" {
		t.Errorf("audit trail (-want +got):\n%s", diff)
	}
	if got, err := c.grants.List(ctx, identity.GrantMatch{}, false); err != nil || len(got) != 0 {
		t.Errorf("the accounts' grants = %v, %v, want none", got, err)
	}
}
