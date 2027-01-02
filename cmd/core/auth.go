package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/dynamic"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	ingestkube "github.com/arkadiuss/openfief/internal/ingest/kube"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/plugins"
	pluginsapp "github.com/arkadiuss/openfief/internal/plugins/app"
	pluginskube "github.com/arkadiuss/openfief/internal/plugins/kube"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
)

// rpName is the relying party name browsers show in passkey prompts.
const rpName = "OpenFief"

// authConfig is serve's authentication configuration.
type authConfig struct {
	// Origins is the allow-list of origins the owner's browser may use;
	// each one's host is a passkey host (D-60).
	Origins identity.Origins
	// Sessions is how long sessions last.
	Sessions identity.SessionPolicy
	// DemoSessions turns the demo authenticator on; it also needs the demo
	// marker in the database.
	DemoSessions bool
	// ApprovalKinds are the kinds of approval the core serves (D-244): those of agent
	// trading, which serve sets unless that is off (offerApprovals), and no other yet.
	ApprovalKinds identityapp.ApprovalKinds
	// ApprovalCallbacks bounds the calls of their takers and enders, over the
	// owner's side and the job of expired approvals: newAuthWithOutbox makes it
	// for its pool.
	ApprovalCallbacks *identityapp.Callbacks
	// Unaudited hears why a refused kill has no audit entry: newAuthWithOutbox
	// makes it.
	Unaudited func(error)
	// Pool holds the connections of the owner's side alone (newOwnerPool), which
	// serve sets; nil shares the core's.
	Pool *pgxpool.Pool
}

// newAuthWithOutbox returns the auth use cases over pool, as newAuth makes
// them, and the audit outbox they and the other contexts' changes enqueue their
// entries in (D-211). It sets the bound of the approvals' calls in cfg.
func newAuthWithOutbox(pool *pgxpool.Pool, cfg *authConfig, now func() time.Time, grants *identityapp.Grants, log *slog.Logger) (*identityapp.Auth, *outbox, error) {
	changes, err := newOutbox(pool, now)
	if err != nil {
		return nil, nil, err
	}
	cfg.Unaudited = logUnaudited(log)
	if cfg.ApprovalCallbacks, err = identityapp.CallbacksOf(int(pool.Config().MaxConns), len(cfg.ApprovalKinds), logFull(log)); err != nil {
		return nil, nil, fmt.Errorf("serving approvals: %w", err)
	}
	auth, err := newAuth(pool, cfg, now, grants, changes)
	if err != nil {
		return nil, nil, err
	}
	return auth, changes, nil
}

// logUnaudited returns what logs that a refused kill has no audit entry.
func logUnaudited(log *slog.Logger) func(error) {
	return func(err error) {
		log.Error("a refused kill signature could not be written to the audit log",
			"error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded))
	}
}

// logFull returns what logs that a kind of approval has no room left, which takes a
// person: a call that hangs is only over when it returns or the core restarts.
func logFull(log *slog.Logger) func(identityapp.FullCallbacks) {
	return func(c identityapp.FullCallbacks) {
		log.Error("calls of the contexts that asked for approvals hang and leave no room for more of this kind; none is approved and nothing held for one is let go until they return or the core restarts",
			slog.String("kind", string(c.Kind)), slog.Int("hung", c.Hung), slog.Int("limit", c.Limit))
	}
}

// newAuth returns the auth use cases over cfg's own pool, as cfg configures them,
// with the owner's grants (D-209). What the contexts do in approvals runs on pool,
// the core's.
func newAuth(pool *pgxpool.Pool, cfg *authConfig, now func() time.Time, grants *identityapp.Grants, outbox *outbox) (*identityapp.Auth, error) {
	store := identitypg.New(cmp.Or(cfg.Pool, pool))
	auth, err := identityapp.NewAuth(store, webauthn.New(rpName), identityapp.NewTokens(store, now, nil), demoMarker{pool: pool},
		identityapp.AuthConfig{Origins: cfg.Origins, Sessions: cfg.Sessions, DemoSessions: cfg.DemoSessions}, now, nil,
		identityapp.WithGrants(grants), identityapp.WithChangeOutbox(outbox), identityapp.WithUnaudited(cfg.Unaudited),
		identityapp.WithApprovalKinds(identitypg.JoinedKinds(joined(pool), cfg.ApprovalKinds), cfg.ApprovalCallbacks),
		identityapp.WithContextStore(identitypg.New(pool)))
	if err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	return auth, nil
}

// withAuthService returns api with the AuthService mounted next to it:
// AuthService calls go to the auth handler, every other path to api.
// Responses carry session tokens and secrets, so nothing may store them.
func withAuthService(api http.Handler, auth *identityapp.Auth, callers identityconnect.Callers, log *slog.Logger) http.Handler {
	path, handler := identityconnect.New(auth, callers, log)
	mux := http.NewServeMux()
	mux.Handle(path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		handler.ServeHTTP(w, r)
	}))
	mux.Handle("/", api)
	return mux
}

// withApprovalService returns h with the ApprovalService mounted next to it
// (D-244), admitted for the plugin that serves browsers alone
// (newBrowserCallers): the built-in UI. Nothing may store its responses, which
// carry what the owner is asked to approve. With no kind of approval nothing can
// wait, so there is no service, which is how the UI knows to show nothing of
// approvals.
func withApprovalService(h http.Handler, auth *identityapp.Auth, browser identityconnect.Callers, log *slog.Logger) http.Handler {
	if !auth.ServesApprovals() {
		return h
	}
	path, handler := identityconnect.NewApprovals(auth, browser, log)
	mux := http.NewServeMux()
	mux.Handle(path, noStore(handler))
	mux.Handle("/", h)
	return mux
}

// callers is who may call the AuthService: view plugins whose token the
// reviewer accepts. Without a reviewer, outside a cluster, it refuses every
// caller: no build has a fixed token or another way around authentication
// (D-84).
type callers struct {
	reviewer pluginsapp.TokenReviewer
}

// VerifyCaller implements identityconnect.Callers.
func (c callers) VerifyCaller(ctx context.Context, token string) (string, error) {
	if c.reviewer == nil {
		return "", fmt.Errorf("%w: not in a Kubernetes cluster", identityconnect.ErrCallerRefused)
	}
	return kubeCallers(c).VerifyCaller(ctx, token)
}

// newCallers returns who may call the AuthService: in cluster cl, view
// plugins proven by their projected ServiceAccount token (audience
// openfief-core, D-27) through TokenReview, cached (cachedCallers); outside one,
// no one (D-84).
func newCallers(cl *cluster, installed *viewskube.Plugins, now func() time.Time, log *slog.Logger) (callers, error) {
	if cl == nil {
		log.Info("not in a Kubernetes cluster: the AuthService refuses every caller")
		return callers{}, nil
	}
	view := &viewReviewer{
		next:    pluginskube.NewTokenReviewer(cl.client, plugins.CoreAudience),
		plugins: cl.dynamic.Resource(ingestkube.PluginResource()).Namespace(cl.namespace),
		log:     log,
	}
	return cachedCallers(view, installed, now)
}

// cachedCallers are the callers next accepts, each remembered for as long as the plugin
// installed under its name is the one it was reviewed for, with the grant it had then: a token
// of one that was uninstalled never counts as that of another with its name, and one whose
// grant was narrowed or taken back is reviewed again at its next call.
func cachedCallers(next pluginsapp.TokenReviewer, installed *viewskube.Plugins, now func() time.Time) (callers, error) {
	cached, err := pluginsapp.NewCachingTokenReviewer(next, pluginsapp.DefaultTokenCacheTTL, now)
	if err != nil {
		return callers{}, fmt.Errorf("the plugins that may call: %w", err)
	}
	if installed != nil {
		cached.WithInstalls(func(username string) string {
			name, ok := plugins.PluginForServiceAccount(username)
			if !ok {
				return ""
			}
			return installed.InstallGrant(name)
		})
	}
	return callers{reviewer: cached}, nil
}

// pluginCallers are who may call the core's plugin port: views, newCallers'
// callers, for the services served to view plugins, and browser,
// newBrowserCallers', for the Ask box's door and the owner's approvals (D-244).
type pluginCallers struct {
	views, browser callers
}

// newPluginCallers returns both callers in cluster cl, or none outside one.
func newPluginCallers(cl *cluster, installed *viewskube.Plugins, now func() time.Time, log *slog.Logger) (pluginCallers, error) {
	views, err := newCallers(cl, installed, now, log)
	if err != nil {
		return pluginCallers{}, err
	}
	browser, err := newBrowserCallers(cl, installed, now, log)
	if err != nil {
		return pluginCallers{}, err
	}
	return pluginCallers{views: views, browser: browser}, nil
}

// newBrowserCallers returns who may call the Ask box's door to the model
// router (D-203): in cluster cl, only the view plugin that serves browsers,
// the built-in UI, which its grant's browser path tells apart (as the check of
// view plugins without a grant exempts it), proven like newCallers' callers;
// any other view plugin is refused; outside a cluster, no one.
func newBrowserCallers(cl *cluster, installed *viewskube.Plugins, now func() time.Time, log *slog.Logger) (callers, error) {
	if cl == nil {
		log.Info("not in a Kubernetes cluster: the Ask box's door refuses every caller")
		return callers{}, nil
	}
	browser := &viewReviewer{
		next:    pluginskube.NewTokenReviewer(cl.client, plugins.CoreAudience),
		plugins: cl.dynamic.Resource(ingestkube.PluginResource()).Namespace(cl.namespace),
		browser: true,
		log:     log,
	}
	return cachedCallers(browser, installed, now)
}

// kubeCallers accepts view plugins whose token the reviewer accepts.
type kubeCallers struct {
	reviewer pluginsapp.TokenReviewer
}

// VerifyCaller implements identityconnect.Callers.
func (k kubeCallers) VerifyCaller(ctx context.Context, token string) (string, error) {
	username, err := k.reviewer.ReviewToken(ctx, token)
	if errors.Is(err, pluginsapp.ErrUnauthenticated) {
		return "", fmt.Errorf("%w: %w", identityconnect.ErrCallerRefused, err)
	}
	if err != nil {
		return "", fmt.Errorf("reviewing a caller token: %w", err)
	}
	name, ok := plugins.PluginForServiceAccount(username)
	if !ok {
		return "", fmt.Errorf("%w: not a plugin", identityconnect.ErrCallerRefused)
	}
	return name, nil
}

// viewReviewer reviews a projected token with audience openfief-core and
// accepts it only when it is a plugin's whose Plugin resource is not being
// deleted and has view among its effective capabilities, and, with browser
// set, a browser path its grant approves: the plugin the core proxies
// browsers to. It refuses a token issued before that Plugin resource was
// created, which is one of an earlier install under the same name.
type viewReviewer struct {
	next    pluginsapp.TokenReviewer
	plugins dynamic.ResourceInterface
	browser bool
	log     *slog.Logger
}

// ReviewToken implements pluginsapp.TokenReviewer.
func (v *viewReviewer) ReviewToken(ctx context.Context, token string) (string, error) {
	username, err := v.next.ReviewToken(ctx, token)
	if err != nil {
		return "", fmt.Errorf("reviewing: %w", err)
	}
	name, ok := plugins.PluginForServiceAccount(username)
	if !ok {
		return "", fmt.Errorf("%w: not a plugin", pluginsapp.ErrUnauthenticated)
	}
	u, err := v.plugins.Get(ctx, name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return "", fmt.Errorf("%w: plugin %s is not installed", pluginsapp.ErrUnauthenticated, name)
	}
	if err != nil {
		return "", fmt.Errorf("reading plugin %s: %w", name, err)
	}
	if v.ofAnEarlierInstall(ctx, token, u) {
		return "", fmt.Errorf("%w: the token was issued before plugin %s was installed", pluginsapp.ErrUnauthenticated, name)
	}
	if !isView(u) {
		return "", fmt.Errorf("%w: plugin %s is not a view plugin", pluginsapp.ErrUnauthenticated, name)
	}
	if v.browser && !servesBrowsers(u) {
		return "", fmt.Errorf("%w: plugin %s does not serve browsers", pluginsapp.ErrUnauthenticated, name)
	}
	return username, nil
}

// ofAnEarlierInstall reports whether token was issued before the Plugin resource u was created,
// and logs it: also a clock that was ahead then shuts a plugin out this way. The API server
// itself accepts a token for about ten seconds more after its ServiceAccount is gone, since it
// remembers its answers.
//
// Both times are in whole seconds, and a token issued in that very second passes: a plugin's
// own may be as young as it is, and the kubelet gives it no other because one was refused, only
// once this one is old.
func (v *viewReviewer) ofAnEarlierInstall(ctx context.Context, token string, u *unstructured.Unstructured) bool {
	created := u.GetCreationTimestamp().Time
	if created.IsZero() || !pluginsapp.IssuedBefore(token, created) {
		return false
	}
	v.log.WarnContext(ctx, "a plugin's token is refused: it was issued before the plugin was installed, so it is an earlier install's, or the cluster's clock was ahead at the install",
		slog.String("plugin", u.GetName()), slog.Time("installed", created))
	return true
}

// servesBrowsers reports whether a Plugin resource's grant approves a browser
// path (status.effective.browserPaths, D-81): the view plugin the core proxies
// browsers to, which reads with the signed-in person's session.
func servesBrowsers(u *unstructured.Unstructured) bool {
	paths, _, err := unstructured.NestedStringSlice(u.Object, "status", "effective", "browserPaths")
	return err == nil && slices.ContainsFunc(paths, func(p string) bool { return p != "" })
}

// isView reports whether a Plugin resource runs a version that may act as
// a view: not being deleted, with view among its effective capabilities.
func isView(u *unstructured.Unstructured) bool {
	if u.GetDeletionTimestamp() != nil {
		return false
	}
	caps, _, err := unstructured.NestedStringSlice(u.Object, "status", "effective", "capabilities")
	return err == nil && slices.Contains(caps, string(plugins.CapabilityView))
}

// demoMarker reads the demo marker that cmd/demo-seed writes: a row
// demo = true in demo.marker. A database without the table is no demo.
type demoMarker struct {
	pool *pgxpool.Pool
}

// DemoMarked implements identityapp.DemoMarker.
func (d demoMarker) DemoMarked(ctx context.Context) (bool, error) {
	var marked bool
	err := d.pool.QueryRow(ctx, `SELECT to_regclass('demo.marker') IS NOT NULL`).Scan(&marked)
	if err != nil {
		return false, fmt.Errorf("looking for the demo marker: %w", err)
	}
	if !marked {
		return false, nil
	}
	if err := d.pool.QueryRow(ctx, `SELECT EXISTS (SELECT FROM demo.marker WHERE demo)`).Scan(&marked); err != nil {
		return false, fmt.Errorf("reading the demo marker: %w", err)
	}
	return marked, nil
}

// enrollLink runs core enroll-link: it stores a one-time enrollment code
// for e.Origin, lasting e.TTL, and writes the link and its expiry to out.
// The link is the only place the code is shown. An origin not in
// e.Origins, the setting serve reads too, is refused (D-126).
func enrollLink(ctx context.Context, pool *pgxpool.Pool, e *enrollArgs, out io.Writer, now time.Time) error {
	origin, ttl := e.Origin, e.TTL
	link, err := identityapp.IssueEnrollmentLink(ctx, identitypg.New(pool), nil, now, e.Origins, origin, ttl, adminActor())
	if errors.Is(err, identity.ErrOriginNotAllowed) {
		return fmt.Errorf("enroll-link: %w: add it to %s (docs/guides/expose.md)", err, authOriginsEnv)
	}
	if err != nil {
		return fmt.Errorf("enroll-link: %w", err)
	}
	_, err = fmt.Fprintf(out, "%s\nopen it within %s (until %s) to create a passkey on %s; it works once\n",
		link.URL, ttl, link.ExpiresAt.Format(time.RFC3339), origin.RPID())
	return writeErr(err)
}

// originForHost returns the origin the enroll-link host means: an origin
// as given when it has a scheme, else http:// for localhost and https://
// for any other host.
func originForHost(host string) (identity.Origin, error) {
	text := host
	if !strings.Contains(host, "://") {
		scheme := "https://"
		if host == "localhost" || strings.HasPrefix(host, "localhost:") {
			scheme = "http://"
		}
		text = scheme + host
	}
	o, err := identity.ParseOrigin(text)
	if err != nil {
		return identity.Origin{}, fmt.Errorf("--host: %w", err)
	}
	return o, nil
}
