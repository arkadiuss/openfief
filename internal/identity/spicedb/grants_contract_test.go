//go:build spicedb

package spicedb_test

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
)

// endedGrants is a grants table with ended grants only.
type endedGrants struct {
	app.GrantStore // what these tests don't ask of it

	ended []identity.Grant
}

func (s endedGrants) Grants(_ context.Context, _ identity.GrantMatch, inForceOnly bool) ([]identity.Grant, error) {
	if inForceOnly {
		return nil, nil
	}
	return s.ended, nil
}

// TestContractOneCallNamesARelationshipOnce checks what the fakes here and of the grants'
// use cases stand for: SpiceDB refuses a call that names a relationship twice.
func TestContractOneCallNamesARelationshipOnce(t *testing.T) {
	t.Parallel()
	c := newContract(t)
	g := viewerGrant(identity.GrantHolderViewPlugin, "ui", accountTarget("bonds"))
	for name, call := range map[string]func(context.Context, []identity.Grant) error{
		"ProjectGrants": c.syncer.ProjectGrants, "UnprojectGrants": c.syncer.UnprojectGrants,
	} {
		if err := call(t.Context(), []identity.Grant{g, g}); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%s of one grant twice = %v, want it refused as invalid", name, err)
		}
	}
}

// TestContractAGrantThatEndedTwiceIsRevokedAgain checks that revoking a grant whose history
// names it more than once removes a relationship still held, and succeeds.
func TestContractAGrantThatEndedTwiceIsRevokedAgain(t *testing.T) {
	t.Parallel()
	c := newContract(t)
	g := viewerGrant(identity.GrantHolderScriptToken, "00000000000000aa", accountTarget("bonds"))
	c.reconcile(spicedb.Desired{Accounts: []string{"bonds"}})
	c.project(g)
	caller := identity.Caller{Holder: identity.HolderScriptToken, ID: g.Holder.ID}
	if !c.may(caller, identity.ActionView, "bonds") {
		t.Fatal("the grant isn't there to be removed")
	}
	grants := app.NewGrants(endedGrants{ended: []identity.Grant{g, g}}, nil, nil, c.syncer, contractAt)
	actor := identity.Actor{Kind: identity.ActorSystem, ID: identity.SystemActorID}
	if err := grants.Revoke(t.Context(), actor, g.Holder, g.Target); err != nil {
		t.Errorf("Revoke = %v, want it done", err)
	}
	if c.may(caller, identity.ActionView, "bonds") {
		t.Error("the holder still views the account")
	}
}
