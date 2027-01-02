package main

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	ingestkube "github.com/arkadiuss/openfief/internal/ingest/kube"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	viewsapp "github.com/arkadiuss/openfief/internal/views/app"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
)

// TestAStartingCoreWarnsOfNoUnreadPlugins runs the checks of a core that hasn't read the
// installed plugins yet: it warns of none until it has run for pluginsWithin, and then says
// what couldn't be checked for.
func TestAStartingCoreWarnsOfNoUnreadPlugins(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dsn := emptyDatabase(t)
	cfg := defaultServe(t)
	var err error
	cfg.Auth.Pool, err = newOwnerPool(ctx, dsn)
	noErr(t, "connecting for the owner's side", err)
	t.Cleanup(cfg.Auth.Pool.Close)
	pool, err := newCorePool(ctx, dsn, len(cfg.Auth.ApprovalKinds)+1)
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	noErr(t, "migrating", migrate(ctx, pool))
	// Never started, so what is installed stays unknown.
	installed := viewskube.NewPlugins(dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{ingestkube.PluginResource(): "PluginList"}), "openfief", time.Hour)
	log := &lockedLog{}
	logger := slog.New(slog.NewTextHandler(log, nil))
	callers, err := newPluginCallers(nil, nil, time.Now, logger)
	noErr(t, "the callers", err)
	started := time.Now()
	now := started
	c, err := newCore(ctx, pool, &cfg, func() time.Time { return now }, logger, callers.views, callers.browser, installed)
	noErr(t, "the core", err)

	const failed = "an attention check failed"
	for _, after := range []time.Duration{0, pluginsWithin - time.Second} {
		now = started.Add(after)
		c.attention.tick(ctx, logger)
		if got := log.String(); strings.Contains(got, failed) {
			t.Fatalf("%s after the start: %s", after, got)
		}
	}
	now = started.Add(pluginsWithin + time.Second)
	c.attention.tick(ctx, logger)
	for _, want := range []string{failed, "plugins"} {
		if got := log.String(); !strings.Contains(got, want) {
			t.Errorf("the log doesn't say %q: %s", want, got)
		}
	}
}

// TestAwaitingPluginsLeavesOtherFailures wraps checks as the core does: one that fails for
// another reason still fails at once, and one that goes by the items it has is awaited too.
func TestAwaitingPluginsLeavesOtherFailures(t *testing.T) {
	t.Parallel()
	other := errors.New("the database is away") //nolint:err113 // any other failure
	for name, tc := range map[string]struct {
		fails, want error
	}{
		"the plugins of the views":  {viewsapp.ErrPluginsUnknown, attentionapp.ErrUndecided},
		"the plugins of the models": {modelsapp.ErrPluginsNotFound, attentionapp.ErrUndecided},
		"anything else":             {other, other},
		"nothing":                   {nil, nil},
	} {
		find := func(context.Context) ([]attentiondomain.Condition, error) { return nil, tc.fails }
		among := func(ctx context.Context, _ []attentiondomain.Item) ([]attentiondomain.Condition, error) {
			return find(ctx)
		}
		got := awaitingPlugins([]attentionapp.Check{{Find: find, Among: among}}, time.Now)[0]
		_, found := got.Find(t.Context())
		_, by := got.Among(t.Context(), nil)
		if !errors.Is(found, tc.want) || !errors.Is(by, tc.want) {
			t.Errorf("%s: %v and %v, want %v", name, found, by, tc.want)
		}
	}
}
