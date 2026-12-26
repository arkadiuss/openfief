//go:build spicedb

package spicedb_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"google.golang.org/grpc"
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

// countedSchemas counts the schemas written.
type countedSchemas struct {
	spicedb.Schemas

	written int
}

func (s *countedSchemas) WriteSchema(ctx context.Context, in *v1.WriteSchemaRequest, opts ...grpc.CallOption) (*v1.WriteSchemaResponse, error) {
	s.written++
	return s.Schemas.WriteSchema(ctx, in, opts...) //nolint:wrapcheck // it only counts
}

// TestContractAReplacedSchemaIsWrittenAgain checks that a reconcile leaves the schema it
// finds as the model has it alone, though SpiceDB holds it in a form of its own, and
// writes it again when an older one took its place that still takes every relationship and
// denies the owner what the model allows.
func TestContractAReplacedSchemaIsWrittenAgain(t *testing.T) {
	t.Parallel()
	c := newContract(t)
	schemas := &countedSchemas{Schemas: c.client.SchemaServiceClient}
	model, err := os.ReadFile(authzSchemaPath)
	if err != nil {
		t.Fatalf("reading the schema: %v", err)
	}
	syncer := spicedb.NewSyncer(c.client.PermissionsServiceClient, spicedb.WithSchema(schemas, string(model)))
	reconcile := func(want int) {
		t.Helper()
		if err := syncer.Reconcile(t.Context(), fixed(spicedb.Desired{Accounts: []string{"bonds"}})); err != nil || schemas.written != want {
			t.Fatalf("Reconcile = %v with the schema written %d times, want %d", err, schemas.written, want)
		}
	}
	reconcile(0) // the contract's own write of it
	owner := identity.Caller{Holder: identity.HolderOwner, ID: "s"}
	older := strings.ReplaceAll(string(model), "permission change = household->change_accounts", "permission change = nil")
	if older == string(model) {
		t.Fatal("the model has no such permission to take away; choose another")
	}
	if _, err := c.client.WriteSchema(t.Context(), &v1.WriteSchemaRequest{Schema: older}); err != nil {
		t.Fatalf("WriteSchema: %v", err)
	}
	if c.may(owner, identity.ActionChange, "bonds") {
		t.Fatal("the older schema decides as the model does")
	}
	reconcile(1)
	if !c.may(owner, identity.ActionChange, "bonds") {
		t.Error("the older schema still decides")
	}
	reconcile(1)
}

// TestContractAnEmptySpiceDBGetsTheSchema checks that a reconcile against a SpiceDB that
// holds no schema, as after an install, writes it.
func TestContractAnEmptySpiceDBGetsTheSchema(t *testing.T) {
	t.Parallel()
	client := contractClient(t)
	model, err := os.ReadFile(authzSchemaPath)
	if err != nil {
		t.Fatalf("reading the schema: %v", err)
	}
	syncer := spicedb.NewSyncer(client.PermissionsServiceClient, spicedb.WithSchema(client.SchemaServiceClient, string(model)))
	if err := syncer.Reconcile(t.Context(), fixed(spicedb.Desired{Accounts: []string{"bonds"}})); err != nil {
		t.Errorf("Reconcile: %v", err)
	}
}

// oneGrant is a grants table with one grant of a sleeve that is gone.
type oneGrant struct {
	app.GrantStore // what this test doesn't ask of it

	grant identity.Grant
}

func (s *oneGrant) Atomically(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func (s *oneGrant) AppendAudit(context.Context, *identity.AuditEntry) error { return nil }

func (s *oneGrant) Grants(_ context.Context, m identity.GrantMatch, _ bool) ([]identity.Grant, error) {
	if !s.grant.Active() || !m.Matches(&s.grant) {
		return nil, nil
	}
	return []identity.Grant{s.grant}, nil
}

func (s *oneGrant) RevokeGrants(ctx context.Context, m identity.GrantMatch, at time.Time) ([]identity.Grant, error) {
	ended, err := s.Grants(ctx, m, true)
	if len(ended) > 0 {
		s.grant = s.grant.Revoked(at)
		ended[0] = s.grant
	}
	return ended, err
}

// noTargets is a directory that knows its plugins but has no account and no sleeve.
type noTargets struct{ app.Directory }

func (noTargets) TargetExists(context.Context, identity.GrantTarget) (bool, error) { return false, nil }

func (noTargets) ViewPluginInstalled(context.Context, string) (identity.PluginInstall, bool, error) {
	return identity.PluginInstall{UID: "uid"}, true, nil
}

// TestContractASweepBeforeTheSchemaLeavesTheReconcileFree checks what a repair does against
// a SpiceDB that came back without its schema: its answer to the sweep is that it knows no
// such object, the grant ends in the table all the same, and the reconcile, which the
// sweep's error lets run, writes the schema.
func TestContractASweepBeforeTheSchemaLeavesTheReconcileFree(t *testing.T) {
	t.Parallel()
	client := contractClient(t)
	model, err := os.ReadFile(authzSchemaPath)
	if err != nil {
		t.Fatalf("reading the schema: %v", err)
	}
	syncer := spicedb.NewSyncer(client.PermissionsServiceClient, spicedb.WithSchema(client.SchemaServiceClient, string(model)))
	table := &oneGrant{grant: viewerGrant(identity.GrantHolderViewPlugin, "ui", identity.GrantTarget{Kind: identity.GrantTargetSleeve, ID: "core"})}
	table.grant.HolderUID = "uid" // the installed plugin's own, so it ends for its sleeve alone
	grants := app.NewGrants(table, nil, noTargets{}, syncer, contractAt)
	n, err := grants.Sweep(t.Context(), identity.Actor{Kind: identity.ActorSystem, ID: identity.SystemActorID})
	if n != 1 || !errors.Is(err, app.ErrGrantNotProjected) || table.grant.Active() {
		t.Fatalf("Sweep = %d, %v; want the grant ended and ErrGrantNotProjected", n, err)
	}
	load := func(ctx context.Context) (spicedb.Desired, error) {
		inForce, loadErr := grants.InForce(ctx)
		return spicedb.Desired{Accounts: []string{"bonds"}, Grants: inForce}, loadErr //nolint:wrapcheck // the test reads it as it is
	}
	if err = syncer.Reconcile(t.Context(), load); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	_, err = client.CheckPermission(t.Context(), &v1.CheckPermissionRequest{
		Consistency: &v1.Consistency{Requirement: &v1.Consistency_FullyConsistent{FullyConsistent: true}},
		Resource:    &v1.ObjectReference{ObjectType: "account", ObjectId: "bonds"}, Permission: "view",
		Subject: &v1.SubjectReference{Object: &v1.ObjectReference{ObjectType: "view_plugin", ObjectId: "ui"}},
	})
	if err != nil {
		t.Errorf("CheckPermission after the repair: %v", err)
	}
}
