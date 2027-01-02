package main

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/wait"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	"github.com/arkadiuss/openfief/internal/views"
	viewsapp "github.com/arkadiuss/openfief/internal/views/app"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
)

// syncingPlugins are plugins that are read at the second question, as when the core has just
// started.
type syncingPlugins struct {
	fakePlugins

	asked atomic.Int32
}

func (p *syncingPlugins) InstalledPlugins(ctx context.Context) ([]views.PluginRecord, error) {
	if p.asked.Add(1) == 1 {
		return nil, viewsapp.ErrPluginsUnknown
	}
	return p.fakePlugins.InstalledPlugins(ctx)
}

// readers are the read API's verifier of a core that keeps view plugins out until swept is
// done, over one token of the owner's and one of a view plugin's.
func readers(swept *grantsSwept) readTokens {
	return readTokens{auth: fakeOwnerTokens{owner: "own"}, plugins: swept.keepOut(fakeViewCallers{view: "view"})}
}

// wantViewPlugins checks whether r lets a view plugin in, and that it treats every other
// token as ever.
func wantViewPlugins(t *testing.T, step string, r readTokens, in bool) {
	t.Helper()
	if _, err := r.VerifyToken(t.Context(), "view"); in != (err == nil) || (!in && !errors.Is(err, kernel.ErrAuthzUnavailable)) {
		t.Errorf("%s: a view plugin's token = %v, want it accepted = %v, or else unavailable", step, err, in)
	}
	if _, err := r.VerifyToken(t.Context(), "own"); err != nil {
		t.Errorf("%s: the owner's token = %v, want it accepted", step, err)
	}
	if _, err := r.VerifyToken(t.Context(), "other"); !errors.Is(err, viewsapp.ErrInvalidToken) {
		t.Errorf("%s: nobody's token = %v, want it invalid", step, err)
	}
}

// TestNoViewPluginReadsBeforeTheStartsSweeps checks a core that starts after a view plugin
// was replaced by another of its name while it was down: the read API lets no view plugin in
// before the grants of accounts and of theses are both swept, and a sweep that ran before the
// installed plugins were read, which can't tell the two apart, doesn't count. By the time one
// is let in, the grants of the plugin that is gone have ended.
func TestNoViewPluginReadsBeforeTheStartsSweeps(t *testing.T) {
	t.Parallel()
	f := newThesesFixture(t)
	ghost := identity.GrantMatch{Holder: identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ghost"}}
	_, err := f.grants.Create(t.Context(), systemActor(), ghost.Holder, identity.Household())
	noErr(t, "granting", err)
	r := readers(f.access.swept)
	c := &core{access: f.access}
	if !grantsStartup(t.Context(), f.grants, nil, quiet()) { // an earlier start's, which made the cutover
		t.Fatal("the earlier start did not settle the grants")
	}
	f.plugins.records[1].UID = "uid-another"
	wantViewPlugins(t, "started", r, false)

	stopped, stop := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer stop()
	f.plugins.unsynced = true
	c.settleGrants(stopped, quiet())
	c.access.startTheses(stopped, quiet())
	wantViewPlugins(t, "the plugins not read", r, false)

	f.plugins.unsynced = false
	c.settleGrants(t.Context(), quiet())
	wantViewPlugins(t, "the accounts' grants swept", r, false)
	c.access.startTheses(t.Context(), quiet())
	wantViewPlugins(t, "both swept", r, true)
	ofAccounts, err := f.grants.List(t.Context(), ghost, true)
	noErr(t, "listing", err)
	ofTheses, err := f.access.theses.List(t.Context(), ghost, true)
	noErr(t, "listing", err)
	if len(ofAccounts)+len(ofTheses) != 0 {
		t.Errorf("the plugin installed under the name holds %v and %v, want nothing", ofAccounts, ofTheses)
	}
}

// TestTheStartsSweepIsTriedUntilThePluginsAreRead checks that a core whose plugins aren't
// read yet when it starts sweeps again and then lets the view plugins in.
func TestTheStartsSweepIsTriedUntilThePluginsAreRead(t *testing.T) {
	t.Parallel()
	f := newThesesFixture(t)
	plugins := &syncingPlugins{fakePlugins: *f.plugins}
	f.dir.plugins = plugins
	f.access.startTheses(t.Context(), quiet())
	(&core{access: f.access}).settleGrants(t.Context(), quiet())
	if plugins.asked.Load() < 2 || !f.access.swept.done() {
		t.Errorf("asked %d times for the plugins, swept = %v; want it tried until it was", plugins.asked.Load(), f.access.swept.done())
	}
}

// TestNobodyIsKeptOutForGood checks that the start's sweeps succeed where there are no
// installed plugins to read, outside a cluster, and with the policy.
func TestNobodyIsKeptOutForGood(t *testing.T) {
	t.Parallel()
	for name, demo := range map[string]bool{"outside a cluster": false, "a demo": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			acc := policyAccess(t, demo)
			(&core{access: acc}).settleGrants(t.Context(), quiet())
			acc.startTheses(t.Context(), quiet())
			wantViewPlugins(t, name, readers(acc.swept), true)
		})
	}
}

// policyAccess is the core's own wiring of its rights with --authz=policy outside a cluster.
func policyAccess(t *testing.T, demo bool) access {
	t.Helper()
	pool, err := newPool(t.Context(), emptyDatabase(t))
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	noErr(t, "migrating", migrate(t.Context(), pool))
	cfg := &serveConfig{EnsureDefaults: true, Authz: authzConfig{Mode: authzPolicy}}
	cfg.Auth.DemoSessions = demo
	acc, err := newAccess(t.Context(), pool, cfg, ledgerapp.New(ledgerpg.New(joined(pool))), nil, time.Now, quiet())
	noErr(t, "wiring", err)
	return acc
}

// TestACoreThatKeepsViewPluginsOutSaysSo checks the log of a start whose sweep doesn't
// succeed: one warning after a while and one line once view plugins are let in, and nothing
// when the sweeps succeeded in time.
func TestACoreThatKeepsViewPluginsOutSaysSo(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		after      time.Duration
		warn, info int
	}{"in time": {30 * time.Second, 0, 0}, "late": {5 * time.Minute, 1, 1}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				var logged lockedBuffer
				swept := new(grantsSwept)
				swept.accounts.Store(true)
				time.AfterFunc(tt.after, func() { swept.theses.Store(true) })
				swept.report(t.Context(), sweptLate, slog.New(slog.NewTextHandler(&logged, nil)))
				out := logged.String()
				if strings.Count(out, "level=WARN") != tt.warn || strings.Count(out, "level=INFO") != tt.info {
					t.Errorf("logged %q, want %d warnings and %d other lines", out, tt.warn, tt.info)
				}
			})
		})
	}
}

// failingRevokes is the grants' store, whose changes that end grants fail while down.
type failingRevokes struct {
	*identitypg.Store

	down atomic.Bool
}

func (s *failingRevokes) RevokeGrants(ctx context.Context, m identity.GrantMatch, at time.Time) ([]identity.Grant, error) {
	if s.down.Load() {
		return nil, errNoDatabase
	}
	return s.Store.RevokeGrants(ctx, m, at) //nolint:wrapcheck // the store's own error
}

// TestAFailedCleanUpIsTriedAgainWithThePolicy checks that the grants of an uninstalled plugin
// that couldn't be ended are ended once the database takes it, also without SpiceDB.
func TestAFailedCleanUpIsTriedAgainWithThePolicy(t *testing.T) {
	t.Parallel()
	f := newGrantsFixture(t)
	az, err := serveAuthorization(t.Context(), &authzConfig{Mode: authzPolicy}, quiet())
	noErr(t, "wiring", err)
	clock := func() time.Time { return f.now }
	store := &failingRevokes{Store: identitypg.New(f.pool)}
	grants := newGrants(store, identityapp.NewTokens(store, clock, nil), f.dir, az, clock)
	f.plugins.records = []views.PluginRecord{{Instance: "ui", UID: "uid-ui", Effective: []string{"view"}}}
	_, err = grants.Create(t.Context(), systemActor(), identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ui"}, identity.Household())
	noErr(t, "granting", err)
	f.plugins.records = nil
	store.down.Store(true)
	grantsOnUninstall(t.Context(), grants, quiet())("ui")
	if left, listErr := grants.InForce(t.Context()); listErr != nil || len(left) != 1 {
		t.Fatalf("grants in force after the failure = %v, %v; want the plugin's", left, listErr)
	}
	swept := make(chan error)
	sweep := sweepGone(grants, quiet())
	r := repair{start: az.start, sweep: func(ctx context.Context) error { err := sweep(ctx); swept <- err; return err }}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	go az.followTables(ctx, r, time.Hour, time.Millisecond, quiet())
	if err := <-swept; !errors.Is(err, errNoDatabase) {
		t.Errorf("the first sweep = %v, want the database's error", err)
	}
	store.down.Store(false)
	for err := range swept {
		if err == nil {
			break
		}
	}
	if left, err := grants.InForce(t.Context()); err != nil || len(left) != 0 {
		t.Errorf("grants in force = %v, %v; want none", left, err)
	}
}

// TestTheCoreFollowsCleanUpsWithThePolicy checks the core's own wiring: somebody takes the
// marks of clean-ups that failed. One mark waits at most, so a second is taken only once the
// first was.
func TestTheCoreFollowsCleanUpsWithThePolicy(t *testing.T) {
	t.Parallel()
	acc := policyAccess(t, false)
	ctx, stop := context.WithTimeout(t.Context(), 10*time.Second)
	defer stop()
	for range 2 {
		select {
		case acc.start.behind <- struct{}{}:
		case <-ctx.Done():
			t.Fatal("nobody follows a clean-up that failed")
		}
	}
}

// TestAnUninstalledPluginsTokenIsNotTheNewOnes checks that the core, which remembers a view
// plugin's token for five minutes, asks again once another plugin is installed under the
// name, so that the token of the one before it is refused at once and never counts as the
// new one's.
func TestAnUninstalledPluginsTokenIsNotTheNewOnes(t *testing.T) {
	t.Parallel()
	const account = "system:serviceaccount:openfief:plugin-ghost"
	plugin := func(uid string) *unstructured.Unstructured {
		return &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": "openfief.io/v1alpha1", "kind": "Plugin",
			"metadata": map[string]any{"name": "ghost", "namespace": "openfief", "uid": uid},
			"status":   map[string]any{"effective": map[string]any{"capabilities": []any{"view"}}},
		}}
	}
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{viewskube.PluginResource(): "PluginList"}, plugin("uid-one"))
	client, valid := fake.NewClientset(), map[string]string{jwtFor(account): account}
	client.PrependReactor("create", "tokenreviews", reviewTokens(valid))
	installed := viewskube.NewPlugins(dyn, "openfief", 0)
	removed := make(chan string, 1)
	noErr(t, "watching", installed.OnRemoved(func(instance string) { removed <- instance }))
	noErr(t, "starting", installed.Start(t.Context()))
	callers, err := newCallers(&cluster{client: client, dynamic: dyn, namespace: "openfief"}, installed, time.Now, quiet())
	noErr(t, "wiring", err)
	for range 2 {
		if name, verifyErr := callers.VerifyCaller(t.Context(), jwtFor(account)); verifyErr != nil || name != "ghost" {
			t.Fatalf("VerifyCaller = %q, %v; want ghost", name, verifyErr)
		}
	}
	if n := countReviews(client); n != 1 {
		t.Errorf("%d reviews of one token, want it remembered after the first", n)
	}
	delete(valid, jwtFor(account)) // its ServiceAccount goes with the plugin
	resource := dyn.Resource(viewskube.PluginResource()).Namespace("openfief")
	noErr(t, "uninstalling", resource.Delete(t.Context(), "ghost", metav1.DeleteOptions{}))
	_, err = resource.Create(t.Context(), plugin("uid-two"), metav1.CreateOptions{})
	noErr(t, "installing again", err)
	select {
	case <-removed:
	case <-time.After(10 * time.Second):
		t.Fatal("the removal was never heard of")
	}
	if name, err := callers.VerifyCaller(t.Context(), jwtFor(account)); !errors.Is(err, identityconnect.ErrCallerRefused) {
		t.Errorf("the token of the plugin that is gone = %q, %v; want it refused", name, err)
	}
}

// TestANarrowedGrantEndsARememberedToken checks that the core, which remembers a view plugin's
// token for five minutes, asks again once the plugin's grant is narrowed or taken back: the one
// that loses the view capability at every door, and the one that loses its browser path at the
// door of the plugin that serves browsers.
func TestANarrowedGrantEndsARememberedToken(t *testing.T) {
	t.Parallel()
	both := map[string]any{"capabilities": []any{"view"}, "browserPaths": []any{"/"}}
	for name, tt := range map[string]struct {
		effective                   map[string]any
		viewRefused, browserRefused bool
	}{
		"the grant taken back":      {effective: nil, viewRefused: true, browserRefused: true},
		"view narrowed away":        {effective: map[string]any{"capabilities": []any{"connector"}, "browserPaths": []any{"/"}}, viewRefused: true, browserRefused: true},
		"the browser path gone":     {effective: map[string]any{"capabilities": []any{"view"}}, browserRefused: true},
		"nothing it rests on moved": {effective: both},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := newGrantedPlugin(t, both)
			refused := func(door identityconnect.Callers) bool {
				_, err := door.VerifyCaller(t.Context(), jwtFor(grantedAccount))
				return errors.Is(err, identityconnect.ErrCallerRefused)
			}
			if refused(g.view) || refused(g.browser) {
				t.Fatal("refused before the grant changed")
			}
			g.regrant(t, tt.effective)
			if v, b := refused(g.view), refused(g.browser); v != tt.viewRefused || b != tt.browserRefused {
				t.Errorf("refused of view plugins = %v, of the browsers' plugin = %v; want %v, %v", v, b, tt.viewRefused, tt.browserRefused)
			}
			if n := countReviews(g.client); !tt.viewRefused && !tt.browserRefused && n != 2 {
				t.Errorf("%d reviews, want one a door: a grant that didn't move ends nothing", n)
			}
		})
	}
}

// grantedAccount is the ServiceAccount of the plugin whose grant a test changes.
const grantedAccount = "system:serviceaccount:openfief:plugin-ghost"

// grantedPlugin is an installed plugin whose grant a test changes, with the core's two doors for
// view plugins over the watch of it.
type grantedPlugin struct {
	client        *fake.Clientset
	dyn           *dynamicfake.FakeDynamicClient
	installed     *viewskube.Plugins
	plugin        *unstructured.Unstructured
	view, browser identityconnect.Callers
}

// newGrantedPlugin installs the plugin ghost, granted effective.
func newGrantedPlugin(t *testing.T, effective map[string]any) *grantedPlugin {
	t.Helper()
	g := &grantedPlugin{plugin: &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "openfief.io/v1alpha1", "kind": "Plugin",
		"metadata": map[string]any{"name": "ghost", "namespace": "openfief", "uid": "uid-one"},
		"status":   map[string]any{"effective": effective},
	}}}
	g.dyn = dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{viewskube.PluginResource(): "PluginList"}, g.plugin)
	g.client = fake.NewClientset()
	g.client.PrependReactor("create", "tokenreviews", reviewTokens(map[string]string{jwtFor(grantedAccount): grantedAccount}))
	g.installed = viewskube.NewPlugins(g.dyn, "openfief", 0)
	noErr(t, "starting", g.installed.Start(t.Context()))
	cl := &cluster{client: g.client, dynamic: g.dyn, namespace: "openfief"}
	view, err := newCallers(cl, g.installed, time.Now, quiet())
	noErr(t, "wiring", err)
	browser, err := newBrowserCallers(cl, g.installed, time.Now, quiet())
	noErr(t, "wiring", err)
	g.view, g.browser = view, browser
	return g
}

// regrant gives the plugin effective, and returns once the watch has it.
func (g *grantedPlugin) regrant(t *testing.T, effective map[string]any) {
	t.Helper()
	next := g.plugin.DeepCopy()
	next.Object["status"] = map[string]any{"effective": effective}
	_, err := g.dyn.Resource(viewskube.PluginResource()).Namespace("openfief").Update(t.Context(), next, metav1.UpdateOptions{})
	noErr(t, "changing the grant", err)
	want := viewskube.RecordOf(next)
	noErr(t, "the watch", wait.PollUntilContextTimeout(t.Context(), time.Millisecond, 10*time.Second, true, func(ctx context.Context) (bool, error) {
		records, listErr := g.installed.InstalledPlugins(ctx)
		return listErr == nil && len(records) == 1 && slices.Equal(records[0].Effective, want.Effective) && records[0].BrowserPath == want.BrowserPath, nil
	}))
}
