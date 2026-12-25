package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/postgres"
)

// grantTable is one of the two tables of grants.
type grantTable struct {
	save   func(context.Context, *identity.Grant) (bool, error)
	revoke func(context.Context, identity.GrantHolder, identity.PluginInstall, time.Time) ([]identity.Grant, error)
	list   func(context.Context, identity.GrantMatch, bool) ([]identity.Grant, error)
}

func (g grantTable) saveAll(t *testing.T, made []identity.Grant) {
	t.Helper()
	for i := range made {
		_, err := g.save(t.Context(), &made[i])
		must(t, "saving", err)
	}
}

// TestBothTablesTellInstallsApart checks, for the accounts' grants and the theses', that the
// install is kept, that another install's grants end with those too old that name none, and
// that any other that names none names the install then, of this holder alone.
func TestBothTablesTellInstallsApart(t *testing.T) {
	t.Parallel()
	s := postgres.New(newPool(t))
	for name, table := range map[string]grantTable{
		"grants":        {s.SaveGrant, s.RevokeReplaced, s.Grants},
		"thesis_grants": {s.SaveThesisGrant, s.RevokeReplacedTheses, s.ThesisGrants},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			ghost := identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ghost"}
			other := identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "other"}
			install := identity.PluginInstall{UID: "uid-two", At: grantTime()}
			made := []identity.Grant{
				{Holder: ghost, Target: mainAccount(), CreatedAt: grantTime(), HolderUID: "uid-one"},
				{Holder: ghost, Target: slv("early"), CreatedAt: install.OldestGrant().Add(-time.Microsecond)},
				{Holder: ghost, Target: slv("core"), CreatedAt: install.OldestGrant()},
				{Holder: other, Target: slv("core"), CreatedAt: grantTime()},
			}
			table.saveAll(t, made)
			ended, err := table.revoke(ctx, ghost, install, grantTime())
			must(t, "ending", err)
			if len(ended) != 2 || ended[0].Target != slv("early") || ended[1].HolderUID != "uid-one" || ended[1].Active() {
				t.Errorf("ended %v; want the early one and that of uid-one", ended)
			}
			left, err := table.list(ctx, identity.GrantMatch{}, true)
			must(t, "listing", err)
			if len(left) != 2 || left[0].HolderUID != "uid-two" || left[1].Holder != other || left[1].HolderUID != "" {
				t.Errorf("left in force %+v; want uid-two's and the other plugin's, untouched", left)
			}
		})
	}
}
