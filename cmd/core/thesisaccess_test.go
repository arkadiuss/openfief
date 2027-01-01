package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	"github.com/arkadiuss/openfief/internal/views"
)

// thesesFixture is the thesis grants of a core on a SpiceDB, with one of a plugin for an
// account, one of a token for a sleeve, and one of another plugin and of a viewer for the
// household.
type thesesFixture struct {
	*grantsFixture

	access access
	model  *heldModel
	store  *identitypg.Store
	token  string
}

// thesesViewer is the viewer the fixture's household grant is of.
const thesesViewer = "00000000000000cc"

func newThesesFixture(t *testing.T) *thesesFixture {
	t.Helper()
	f := &thesesFixture{grantsFixture: newGrantsFixture(t), model: &heldModel{}}
	f.plugins.records = []views.PluginRecord{{Instance: "ui", UID: "uid-ui", Effective: []string{"view"}}, {Instance: "ghost", UID: "uid-ghost", Effective: []string{"view"}}}
	f.store = identitypg.New(f.pool)
	az := authorization{syncer: spicedb.NewSyncer(f.model), start: &startState{behind: make(chan struct{}, 1)}}
	az.markStarted()
	f.access = access{authorization: az, grants: f.grants, swept: new(grantsSwept), theses: newThesisGrants(f.store, demoMarker{pool: f.pool}, f.dir, az, func() time.Time { return f.now })}
	noErr(t, "storing the viewer", f.store.SavePerson(t.Context(), &identity.Person{
		ID: thesesViewer, Kind: identity.PersonViewer, Name: "A viewer", Handle: make([]byte, 32), CreatedAt: f.now,
	}))
	tok, _, err := f.tokens.Issue(t.Context(), "nightly", time.Hour, false)
	noErr(t, "issuing", err)
	f.token = string(tok.ID)
	for _, g := range []struct {
		kind   identity.GrantHolderKind
		id     string
		target identity.GrantTarget
	}{
		{identity.GrantHolderViewPlugin, "ui", identity.GrantTarget{Kind: identity.GrantTargetAccount, ID: "main"}},
		{identity.GrantHolderScriptToken, f.token, identity.GrantTarget{Kind: identity.GrantTargetSleeve, ID: "core"}},
		{identity.GrantHolderViewPlugin, "ghost", identity.Household()},
		{identity.GrantHolderPerson, thesesViewer, identity.Household()},
	} {
		_, err := f.access.theses.Create(t.Context(), systemActor(), identity.GrantHolder{Kind: g.kind, ID: g.id}, g.target)
		noErr(t, "giving", err)
	}
	return f
}

// settle sweeps and reconciles once, as the start does and a repair for a marked change.
func (f *thesesFixture) settle(ctx context.Context) error {
	if err := f.access.sweepTheses(quiet())(ctx); err != nil && !errors.Is(err, identityapp.ErrGrantNotProjected) {
		return err
	}
	return f.access.reconcileTheses(ctx)
}

// wantTheses checks the thesis grants in force and what the model holds of them.
func (f *thesesFixture) wantTheses(t *testing.T, step string, held ...string) {
	t.Helper()
	if diff := cmp.Diff(slices.Sorted(slices.Values(held)), slices.Sorted(slices.Values(f.model.held))); diff != "" {
		t.Errorf("%s: the model (-want +got):\n%s", step, diff)
	}
	if got, err := f.access.theses.List(t.Context(), identity.GrantMatch{}, true); err != nil || len(got) != len(held) {
		t.Errorf("%s: %d thesis grants in force, %v; want %d", step, len(got), err, len(held))
	}
}

// TestThesisGrantsEndWithWhatTheyName checks that a thesis grant ends at once with the
// plugin, the account or the sleeve it names, whose name another may get, and at the next
// sweep with a token or a viewer whose revocation ended only itself and with a
// plugin that went while the core was down.
func TestThesisGrantsEndWithWhatTheyName(t *testing.T) {
	t.Parallel()
	f := newThesesFixture(t)
	ui, token := "account:main#thesis_viewer@view_plugin:ui", "sleeve:core#thesis_viewer@script_token:"+f.token
	ghost, viewer := "household:home#thesis_reader@view_plugin:ghost", "household:home#thesis_reader@person:"+thesesViewer
	settle := func() { t.Helper(); noErr(t, "settling", f.settle(t.Context())) }
	settle()
	f.wantTheses(t, "all there", ui, token, ghost, viewer)
	cleanup := grantCleanup{f.access.theses}
	noErr(t, "deleting the account", cleanup.AccountRemoved(t.Context(), "main"))
	f.wantTheses(t, "the account deleted", token, ghost, viewer)
	noErr(t, "deleting the sleeve", cleanup.SleeveRemoved(t.Context(), "core"))
	f.wantTheses(t, "the sleeve deleted", ghost, viewer)
	_, _, err := f.store.RevokePerson(t.Context(), thesesViewer, f.now)
	noErr(t, "revoking the viewer", err)
	settle()
	f.wantTheses(t, "the viewer revoked", ghost)
	other, _, err := f.tokens.Issue(t.Context(), "other", time.Hour, false)
	noErr(t, "issuing", err)
	_, err = f.access.theses.Create(t.Context(), systemActor(), identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: string(other.ID)}, identity.Household())
	noErr(t, "giving", err)
	noErr(t, "revoking the token", f.tokens.Revoke(t.Context(), other.ID))
	settle()
	f.wantTheses(t, "the token revoked", ghost)
	f.plugins.records = nil
	settle()
	f.wantTheses(t, "the plugin gone")
}

// TestADeletedSleevesThesisGrantStaysEnded checks that the thesis grant of a sleeve that was
// deleted while SpiceDB failed is ended by the repair that follows, and that without such a
// change a repair ends none, whatever is missing.
func TestADeletedSleevesThesisGrantStaysEnded(t *testing.T) {
	t.Parallel()
	f := newThesesFixture(t)
	none := func(context.Context) error { return nil }
	r := f.access.repairTheses(repair{start: f.access.start, sweep: none, reconcile: none}, quiet())
	whole := slices.Clone(f.model.held)
	f.dir.sleeves = fakeSleeves{}
	noErr(t, "a repair because time passed", r.run(t.Context()))
	f.wantTheses(t, "because time passed", whole...)
	f.model.err = errDown
	if err := (grantCleanup{f.access.theses}).SleeveRemoved(t.Context(), "core"); !errors.Is(err, errDown) {
		t.Fatalf("SleeveRemoved = %v, want SpiceDB's error", err)
	}
	f.model.err = nil
	if got, err := f.access.theses.List(t.Context(), identity.GrantMatch{}, true); err != nil || len(got) != len(whole)-1 {
		t.Errorf("%d thesis grants in force during the outage, %v; want the sleeve's ended", len(got), err)
	}
	r.due()
	noErr(t, "the repair", r.run(t.Context()))
	f.wantTheses(t, "repaired", slices.DeleteFunc(whole, func(r string) bool { return strings.HasPrefix(r, "sleeve:core") })...)
}

// TestBothSweepsRunWhateverTheFirstDoes checks that the sweep of the accounts' grants keeps
// that of the thesis grants from nothing, and that a grant left in the table is never
// reported as one that only SpiceDB still holds.
func TestBothSweepsRunWhateverTheFirstDoes(t *testing.T) {
	t.Parallel()
	unsettled := fmt.Errorf("%w: down", identityapp.ErrGrantNotProjected)
	for name, tt := range map[string]struct{ first, second, want error }{
		"both done": {}, "the first unsettled": {first: unsettled, want: unsettled}, "the second unsettled": {second: unsettled, want: unsettled},
		"the first left one": {first: errNoDatabase, second: unsettled, want: errNoDatabase}, "the second left one": {first: unsettled, second: errNoDatabase, want: errNoDatabase},
	} {
		ran := false
		err := sweepBoth(func(context.Context) error { return tt.first }, func(context.Context) error { ran = true; return tt.second })(t.Context())
		if !ran || !errors.Is(err, tt.want) || errors.Is(err, identityapp.ErrGrantNotProjected) != errors.Is(tt.want, identityapp.ErrGrantNotProjected) {
			t.Errorf("%s: %v with the second run %t, want %v and both run", name, err, ran, tt.want)
		}
	}
}

// TestTheStartSettlesTheThesisGrantsOnce checks that the start waits for the model, ends
// what went while the core was down, and then stops.
func TestTheStartSettlesTheThesisGrantsOnce(t *testing.T) {
	t.Parallel()
	f := newThesesFixture(t)
	f.plugins.records = nil
	stopped, stop := context.WithCancel(t.Context())
	stop()
	pending := f.access
	pending.start = new(startState)
	pending.startTheses(stopped, quiet())
	if len(f.model.held) != 4 {
		t.Errorf("before the model is written the model holds %v, want nothing touched", f.model.held)
	}
	f.access.startTheses(t.Context(), quiet())
	f.wantTheses(t, "started", "sleeve:core#thesis_viewer@script_token:"+f.token, "household:home#thesis_reader@person:"+thesesViewer)
}

// TestAnUninstalledPluginsThesisGrantEnds checks that the core ends it at once.
func TestAnUninstalledPluginsThesisGrantEnds(t *testing.T) {
	t.Parallel()
	f := newThesesFixture(t)
	f.plugins.records = f.plugins.records[1:] // the ghost plugin stays
	grantsOnUninstall(t.Context(), f.access.theses, quiet())("ui")
	f.wantTheses(t, "uninstalled", "sleeve:core#thesis_viewer@script_token:"+f.token,
		"household:home#thesis_reader@view_plugin:ghost", "household:home#thesis_reader@person:"+thesesViewer)
}

// TestThesisGrantsAreRepaired checks that a step writes what the model lacks and removes
// what is left over, touches nothing else, that it says when SpiceDB doesn't answer, and that with the policy it only sweeps.
func TestThesisGrantsAreRepaired(t *testing.T) {
	t.Parallel()
	f := newThesesFixture(t)
	whole := slices.Clone(f.model.held)
	const others = "account:main#viewer@view_plugin:ui"
	f.model.held = []string{others, "household:home#thesis_reader@demo_session:*", "sleeve:core#thesis_viewer@view_plugin:gone"}
	f.model.err = errDown
	if err := f.settle(t.Context()); !errors.Is(err, errDown) {
		t.Errorf("settling with SpiceDB down = %v, want its error", err)
	}
	f.model.err = nil
	noErr(t, "settling", f.settle(t.Context()))
	if diff := cmp.Diff(slices.Sorted(slices.Values(append(whole, others))), f.model.held); diff != "" {
		t.Errorf("repaired (-want +got):\n%s", diff)
	}
	policy := access{theses: newThesisGrants(f.store, demoMarker{pool: f.pool}, f.dir, authorization{}, time.Now)}
	f.plugins.records = nil
	noErr(t, "settling with the policy", inTurn(policy.sweepTheses(quiet()), policy.reconcileTheses)(t.Context()))
	if got, err := policy.theses.List(t.Context(), identity.GrantMatch{}, true); err != nil || len(got) != 2 {
		t.Errorf("%d thesis grants in force with the policy, %v; want the token's and the viewer's", len(got), err)
	}
}

// TestADemosVisitorsReadTheses checks the visitors' grant in the core's own wiring: it is refused
// without the demo marker, one that is stored there all the same is passed on to nobody, and on a
// demo it is passed on at once, kept by a sweep and a reconcile, and gone at once when it ends.
func TestADemosVisitorsReadTheses(t *testing.T) {
	t.Parallel()
	f := newThesesFixture(t)
	noErr(t, "settling", f.settle(t.Context()))
	others := slices.Clone(f.model.held)
	visitors, main := identity.DemoSessions(), identity.GrantTarget{Kind: identity.GrantTargetAccount, ID: "main"}
	if _, err := f.access.theses.Create(t.Context(), systemActor(), visitors, main); !errors.Is(err, identityapp.ErrNotFound) {
		t.Errorf("giving it without the marker = %v, want ErrNotFound", err)
	}
	stray, err := identity.NewGrant(visitors, main, f.now)
	noErr(t, "a stray grant", err)
	_, err = f.store.SaveThesisGrant(t.Context(), &stray)
	noErr(t, "storing it", err)
	noErr(t, "settling", f.settle(t.Context()))
	f.wantModel(t, "without the marker", others)

	markDemo(t, f.pool, "20261028", "2026-12-30")
	noErr(t, "taking the stray back", f.access.theses.Revoke(t.Context(), systemActor(), visitors, main))
	_, err = f.access.theses.Create(t.Context(), systemActor(), visitors, main)
	noErr(t, "giving it", err)
	given := append(slices.Clone(others), "account:main#thesis_viewer@demo_session:*")
	f.wantModel(t, "given", given)
	noErr(t, "settling", f.settle(t.Context()))
	f.wantModel(t, "settled", given)
	noErr(t, "taking it back", f.access.theses.Revoke(t.Context(), systemActor(), visitors, main))
	f.wantModel(t, "taken back", others)
}

// wantModel checks what the model holds.
func (f *thesesFixture) wantModel(t *testing.T, step string, held []string) {
	t.Helper()
	if diff := cmp.Diff(slices.Sorted(slices.Values(held)), slices.Sorted(slices.Values(f.model.held))); diff != "" {
		t.Errorf("%s, the model holds (-want +got):\n%s", step, diff)
	}
}

// TestAPluginReplacedWhileTheCoreWasDownStartsWithNothing checks that a view plugin that was
// uninstalled, and another installed under its name, behind the core's back gets neither the
// grants of accounts nor those of theses at the next start, and that the one that stayed does.
func TestAPluginReplacedWhileTheCoreWasDownStartsWithNothing(t *testing.T) {
	t.Parallel()
	f := newThesesFixture(t)
	for i := range f.plugins.records {
		f.plugins.records[i].UID, f.plugins.records[i].CreatedAt = "uid-"+f.plugins.records[i].Instance, f.now.Add(-time.Hour)
		_, err := f.grants.Create(t.Context(), systemActor(), identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: f.plugins.records[i].Instance}, identity.Household())
		noErr(t, "granting", err)
	}
	start := func() (int, int) {
		t.Helper()
		grantsStartup(t.Context(), f.grants, nil, quiet())
		noErr(t, "sweeping the theses", f.settle(t.Context()))
		holder := identity.GrantMatch{Holder: identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ghost"}}
		ofAccounts, err := f.grants.List(t.Context(), holder, true)
		noErr(t, "listing", err)
		ofTheses, err := f.access.theses.List(t.Context(), holder, true)
		noErr(t, "listing", err)
		return len(ofAccounts), len(ofTheses)
	}
	if grants, theses := start(); grants != 1 || theses != 1 {
		t.Fatalf("the plugin that stayed holds %d and %d, want one of each", grants, theses)
	}
	f.plugins.records[1].UID = "uid-another"
	if grants, theses := start(); grants != 0 || theses != 0 {
		t.Errorf("the plugin installed under its name holds %d and %d, want nothing", grants, theses)
	}
	if left, err := f.grants.List(t.Context(), identity.GrantMatch{Holder: identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ui"}}, true); err != nil || len(left) != 1 {
		t.Errorf("the other plugin's grants = %v, %v; want its one", left, err)
	}
}

// TestATokenRevokedOnTheCommandLineEndsItsThesisGrants checks the core's own command, which
// knows no plugins, accounts or sleeves.
func TestATokenRevokedOnTheCommandLineEndsItsThesisGrants(t *testing.T) {
	t.Parallel()
	f := newThesesFixture(t)
	tokens, closer, err := newTokens(f.pool, &authzConfig{Mode: authzPolicy}, time.Second, func() time.Time { return f.now })
	noErr(t, "wiring", err)
	defer closer.Close() //nolint:errcheck // there is nothing to close
	noErr(t, "revoking", tokens.grants.RevokeToken(t.Context(), systemActor(), identity.ScriptTokenID(f.token)))
	holder := identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: f.token}
	if got, err := f.access.theses.List(t.Context(), identity.GrantMatch{Holder: holder}, true); err != nil || len(got) != 0 {
		t.Errorf("the token's thesis grants in force = %v, %v; want none", got, err)
	}
	if got, err := f.access.theses.List(t.Context(), identity.GrantMatch{}, true); err != nil || len(got) != 3 {
		t.Errorf("%d thesis grants in force, %v; want the three others", len(got), err)
	}
}

// TestAThesisGrantWaitsForTheKey checks that a thesis grant is not taken for passed on
// before SpiceDB's key is there.
func TestAThesisGrantWaitsForTheKey(t *testing.T) {
	t.Parallel()
	f := newThesesFixture(t)
	az := gatedAuthorization(newKeyGate(&authzConfig{KeyFile: t.TempDir() + "/none"}, time.Hour, slog.New(slog.DiscardHandler)))
	theses := newThesisGrants(f.store, demoMarker{pool: f.pool}, f.dir, az, func() time.Time { return f.now })
	_, err := theses.Create(t.Context(), systemActor(), identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ui"}, identity.Household())
	if !errors.Is(err, identityapp.ErrGrantNotProjected) || !errors.Is(err, errSpiceDBKeyPending) {
		t.Errorf("Create = %v, want ErrGrantNotProjected for errSpiceDBKeyPending", err)
	}
	f.plugins.records = nil
	if _, err := theses.RevokeHolder(t.Context(), systemActor(), identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ui"}); !errors.Is(err, errSpiceDBKeyPending) {
		t.Errorf("RevokeHolder = %v, want errSpiceDBKeyPending", err)
	}
}

// TestADeletedSleeveTakesItsThesisGrants checks the core's own wiring: a sleeve deleted
// through the registry ends the thesis grants of it.
func TestADeletedSleeveTakesItsThesisGrants(t *testing.T) {
	t.Parallel()
	pool, err := newPool(t.Context(), emptyDatabase(t))
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	noErr(t, "migrating", migrate(t.Context(), pool))
	acc, err := newAccess(t.Context(), pool, &serveConfig{EnsureDefaults: true}, ledgerapp.New(ledgerpg.New(joined(pool))), nil, time.Now, quiet())
	noErr(t, "wiring", err)
	sleeves, err := acc.sleeves.Sleeves(t.Context())
	noErr(t, "listing the sleeves", err)
	tok, _, err := acc.grants.IssueToken(t.Context(), systemActor(), "nightly", time.Hour, false)
	noErr(t, "issuing", err)
	id := sleeves[0].ID
	_, err = acc.theses.Create(t.Context(), systemActor(), identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: string(tok.ID)},
		identity.GrantTarget{Kind: identity.GrantTargetSleeve, ID: string(id)})
	noErr(t, "giving", err)
	noErr(t, "deleting the sleeve", acc.sleeves.DeleteSleeve(t.Context(), id))
	if got, err := acc.theses.List(t.Context(), identity.GrantMatch{}, true); err != nil || len(got) != 0 {
		t.Errorf("thesis grants in force = %v, %v; want none", got, err)
	}
}
