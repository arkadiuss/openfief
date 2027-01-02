package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/views/connectapi"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1/ingestv1connect"
	"github.com/arkadiuss/openfief/sdk/go/telemetry"
)

const (
	// readHeaderTimeout bounds how long a client may take to send headers.
	readHeaderTimeout = 10 * time.Second
	// readTimeout bounds how long a client may take to send a whole
	// request: the built-in UI gives a statement upload of 64 MiB five
	// minutes.
	readTimeout = 5 * time.Minute
	// idleTimeout closes keep-alive connections idle this long.
	idleTimeout = 2 * time.Minute
	// maxAPIBodyBytes caps the body of a request to the core's own APIs:
	// one message of at most 1 MiB, its envelope and room to spare (D-184).
	maxAPIBodyBytes = 2 << 20
	// maxUploadBodyBytes caps the body of a statement upload: on the
	// browser port the form the front door passes to the view plugin, 64
	// MiB of file plus its fields, and on the plugin port the stream of
	// 64 KiB chunks the view plugin sends on, with their envelopes.
	maxUploadBodyBytes = 65 << 20
	// pingTimeout bounds the readiness check's database ping.
	pingTimeout = 2 * time.Second
	// retryEvery is how often start retries a database that is not reachable
	// yet, such as one still starting next to the core.
	retryEvery = 5 * time.Second
	// portCount is how many ports the core listens on: the browser port and
	// the plugin port (D-115).
	portCount = 2
)

// server answers the health endpoints at once and its two ports' APIs from
// when the core is ready until it starts shutting down (D-115): the browser
// port, which the Service's http port targets and a route points at, and
// the plugin port, which the Service's connect port targets and only plugin
// pods may reach.
type server struct {
	pool *pgxpool.Pool
	// browser is what the browser port serves past the health endpoints:
	// the front door and the read API.
	browser atomic.Pointer[http.Handler]
	// plugin is what the plugin port serves: the read API, the AuthService
	// and the owner services.
	plugin   atomic.Pointer[http.Handler]
	draining atomic.Bool
	// authzWaiting says what the authorizer still lacks before the core is
	// ready, "" when nothing, once the core is wired: nil when it always can
	// answer, with the policy. With SpiceDB it is its key, if still to come,
	// then an answer with the schema written (D-164), so the Service sends no
	// read to a core that refuses them all. It gates the start only: once
	// "" it stays "", and a SpiceDB outage later never makes the core not
	// ready; checks fail closed and the requests that need one answer 503.
	authzWaiting atomic.Pointer[func() string]
	// dbPing asks the database whether it answers; nil is the pool's Ping,
	// which a test replaces.
	dbPing func(context.Context) error
}

// ready stores the handlers c serves on each port; s then reports ready.
func (s *server) ready(c *core) {
	if c.access.syncer != nil {
		waiting := c.access.waiting
		s.authzWaiting.Store(&waiting)
	}
	s.plugin.Store(&c.pluginPort)
	s.browser.Store(&c.browserPort)
}

// browserHandler returns the browser port's mux: GET /healthz and GET
// /readyz, unauthenticated and never returning data, and the front door
// with the read API at every other path.
func (s *server) browserHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /readyz", s.readyz)
	mux.Handle("/", serveWhenReady(&s.browser))
	return boundBodies(mux, browserBodyLimit)
}

// pluginHandler returns the plugin port's handler: the read API and the
// services only plugins call, with no health endpoint and no front door.
func (s *server) pluginHandler() http.Handler {
	return boundBodies(serveWhenReady(&s.plugin), pluginBodyLimit)
}

// boundBodies refuses a compressed request body with 415 and caps every
// other at the bytes limit returns for its path, answering 413 at once when
// the declared length is over it, before next authenticates or decodes
// anything (D-184).
func boundBodies(next http.Handler, limit func(path string) int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if connectapi.Compressed(r.Header) {
			plain(w, http.StatusUnsupportedMediaType, "compressed requests are not accepted")
			return
		}
		n := limit(r.URL.Path)
		if r.ContentLength > n {
			plain(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, n)
		next.ServeHTTP(w, r)
	})
}

// browserBodyLimit is the browser port's cap for path: the core's own
// paths, the read API among them, take maxAPIBodyBytes, and the paths the
// front door proxies to the view plugin maxUploadBodyBytes, for the
// statement upload form.
func browserBodyLimit(path string) int64 {
	if plugins.CoreServesPath(path) {
		return maxAPIBodyBytes
	}
	return maxUploadBodyBytes
}

// pluginBodyLimit is the plugin port's cap for path: the statement upload
// stream takes maxUploadBodyBytes, every other call maxAPIBodyBytes.
func pluginBodyLimit(path string) int64 {
	if path == ingestv1connect.StatementServiceUploadStatementProcedure {
		return maxUploadBodyBytes
	}
	return maxAPIBodyBytes
}

// healthz reports that the process serves HTTP: liveness.
func (*server) healthz(w http.ResponseWriter, _ *http.Request) {
	plain(w, http.StatusOK, "ok")
}

// readyz reports whether the core is ready: migrated and wired, not shutting
// down, with SpiceDB's key there when it is to be waited for and SpiceDB
// answered once with its schema written (the start's alone: a later outage of
// SpiceDB does not flip it), and with the database reachable now.
func (s *server) readyz(w http.ResponseWriter, r *http.Request) {
	switch {
	case s.draining.Load():
		plain(w, http.StatusServiceUnavailable, "shutting down")
		return
	case s.browser.Load() == nil:
		plain(w, http.StatusServiceUnavailable, "starting")
		return
	}
	if waiting := s.authzWaiting.Load(); waiting != nil {
		if what := (*waiting)(); what != "" {
			plain(w, http.StatusServiceUnavailable, what)
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), pingTimeout)
	defer cancel()
	ping := s.dbPing
	if ping == nil {
		ping = s.pool.Ping
	}
	if err := ping(ctx); err != nil {
		plain(w, http.StatusServiceUnavailable, "database unreachable")
		return
	}
	plain(w, http.StatusOK, "ok")
}

// serveWhenReady hands each request to the handler h holds, or answers 503
// until the core stored it.
func serveWhenReady(h *atomic.Pointer[http.Handler]) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api := h.Load()
		if api == nil {
			w.Header().Set("Retry-After", "5")
			plain(w, http.StatusServiceUnavailable, "starting")
			return
		}
		(*api).ServeHTTP(w, r)
	})
}

// plain writes a short plain-text answer that nothing may cache.
func plain(w http.ResponseWriter, status int, body string) {
	h := w.Header()
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if _, err := fmt.Fprintln(w, body); err != nil {
		return // the client went away
	}
}

// serve runs the core until ctx ends: it listens on both ports at once, so
// the health endpoints answer while it starts, then migrates, wires and
// starts the revaluation workers, and serves both ports' APIs. On shutdown
// it stops reporting ready, drains requests and running revaluations for up
// to the shutdown timeout, and cancels what is left.
func serve(ctx context.Context, cmd *command, log *slog.Logger, now func() time.Time) error {
	cfg := &cmd.Serve
	pool, closePools, err := openServePools(ctx, cmd.DSN, cfg)
	if err != nil {
		return err
	}
	defer closePools()
	s := &server{pool: pool}
	served := make(chan error, portCount)
	servers, err := listen(ctx, s, cfg, served, log)
	if err != nil {
		return err
	}
	// A port that fails stops the core's loops as the end of ctx does.
	running, stop := context.WithCancel(ctx)
	defer stop()
	c, startErr := startOnDatabase(running, pool, cfg, now, log)
	if startErr == nil {
		s.ready(c)
		log.Info("ready")
	}
	var serveErr error
	if startErr == nil {
		select {
		case <-ctx.Done():
		case serveErr = <-served:
		}
	}
	log.Info("shutting down")
	stop()
	stopErr := shutdown(ctx, s, c, cfg.ShutdownTimeout, servers...)
	if errors.Is(startErr, context.Canceled) && ctx.Err() != nil {
		startErr = nil // stopped while starting
	}
	if errors.Is(serveErr, http.ErrServerClosed) {
		serveErr = nil
	}
	return errors.Join(startErr, serveErr, stopErr)
}

// openPools opens the core's pool over dsn, and the owner's side's own, which it sets
// in auth, and returns the core's and what closes both. The database needn't be there yet.
func openPools(ctx context.Context, dsn string, auth *authConfig) (*pgxpool.Pool, func(), error) {
	pool, err := newCorePool(ctx, dsn, len(auth.ApprovalKinds))
	if err != nil {
		return nil, nil, err
	}
	owner, err := newOwnerPool(ctx, dsn)
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	closeBoth := func() { owner.Close(); pool.Close() }
	auth.Pool = owner
	return pool, closeBoth, nil
}

// listen starts serving s's browser port on cfg.Listen and its plugin port
// on cfg.PluginListen (D-115), sending what each server's Serve returns to
// served. Every request but the health probes runs in a server span: on the
// browser port a new trace, whatever the caller sent; on the plugin port the
// trace the plugin propagated. When a port can't listen, it closes what it
// started.
func listen(ctx context.Context, s *server, cfg *serveConfig, served chan<- error, log *slog.Logger) ([]*http.Server, error) {
	ports := []struct {
		name, address string
		handler       http.Handler
	}{
		{"browser", cfg.Listen, telemetry.PublicHandler(s.browserHandler())},
		{"plugin", cfg.PluginListen, telemetry.ServerHandler(s.pluginHandler())},
	}
	servers := make([]*http.Server, 0, len(ports))
	for _, port := range ports {
		ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", port.address)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("listening on %s: %w", port.address, err), closeAll(servers))
		}
		httpSrv := &http.Server{
			Handler: port.handler, ReadHeaderTimeout: readHeaderTimeout,
			ReadTimeout: readTimeout, IdleTimeout: idleTimeout,
		}
		servers = append(servers, httpSrv)
		go func() { served <- httpSrv.Serve(ln) }()
		log.Info("listening", "port", port.name, "address", ln.Addr().String())
	}
	return servers, nil
}

// closeAll closes servers at once, for a start that failed.
func closeAll(servers []*http.Server) error {
	var errs []error
	for _, srv := range servers {
		if err := srv.Close(); err != nil {
			errs = append(errs, fmt.Errorf("closing an HTTP server: %w", err))
		}
	}
	return errors.Join(errs...)
}

// startOnDatabase starts the core once its database is there and can serve the approvals that
// cfg asks for.
func startOnDatabase(ctx context.Context, pool *pgxpool.Pool, cfg *serveConfig, now func() time.Time, log *slog.Logger) (*core, error) {
	err := untilReady(ctx, log, func(ctx context.Context) error {
		return checkApprovalsDatabase(ctx, pool, len(cfg.Auth.ApprovalKinds))
	})
	if err != nil {
		return nil, err
	}
	return start(ctx, pool, cfg, now, log, clusterOrNil(log))
}

// untilReady does what needs the database, again and again until it succeeds or ctx ends: the
// database may start after the core. One that is too old stays so, and isn't asked again.
func untilReady(ctx context.Context, log *slog.Logger, do func(context.Context) error) error {
	for {
		err := do(ctx)
		if err == nil || errors.Is(err, errOldDatabase) {
			return err
		}
		log.Warn("database not ready; retrying", "error", kernel.LogSafe(err, syscall.ECONNREFUSED, context.DeadlineExceeded), "sqlstate", sqlState(err), "migration", failedMigration(err))
		select {
		case <-ctx.Done():
			return fmt.Errorf("starting: %w", ctx.Err())
		case <-time.After(retryEvery):
		}
	}
}

// sqlState returns the code PostgreSQL answered with, such as 28P01 for a wrong password, and
// nothing when the failure isn't an answer of its.
func sqlState(err error) string {
	if answer, ok := errors.AsType[*pgconn.PgError](err); ok {
		return answer.Code
	}
	return ""
}

// migrating finds which of OpenFief's own files a store's Migrate says it failed at. It matches
// nothing but a schema's and a file's name, so nothing the database quoted can get into the log.
var migrating = regexp.MustCompile(`^migrating: migrating the ([a-z]+) schema: (?:applying|recording) ([0-9]{4}_[a-z0-9_]+\.sql): `)

// failedMigration returns the migration that err failed at, such as
// ledger/0007_payout_history.sql, and nothing for any other failure.
func failedMigration(err error) string {
	at := migrating.FindStringSubmatch(err.Error())
	if at == nil {
		return ""
	}
	return at[1] + "/" + at[2]
}

// start migrates the database, retrying until it is reachable or ctx ends,
// wires the core and starts its revaluation workers and, in the
// background, the attention checks and outbox relay (D-130) and the sweep of
// the Ask box's expired admission tickets. In cluster cl it puts
// the front door before the browser port's read API, which proxies browsers
// to the view plugin that serves them (D-81, D-114), and, as cfg asks, starts the connector
// scheduler in the background, which can't fail the start, so the read API
// serves whatever the cluster does.
func start(ctx context.Context, pool *pgxpool.Pool, cfg *serveConfig, now func() time.Time, log *slog.Logger, cl *cluster) (*core, error) {
	if err := untilReady(ctx, log, func(ctx context.Context) error { return migrate(ctx, pool) }); err != nil {
		return nil, err
	}
	if err := cfg.stopsAgentsInTime(); err != nil {
		return nil, err
	}
	var installed *viewskube.Plugins
	if cl != nil {
		cfg.Trading.Runner = newAgentRunner(cl, cfg.Sync.ServiceAccount, now)
		installed = viewskube.NewPlugins(cl.dynamic, cl.namespace, discoveryResync)
	}
	callers, err := newPluginCallers(cl, installed, now, log)
	if err != nil {
		return nil, err
	}
	c, err := newCore(ctx, pool, cfg, now, log, callers.views, callers.browser, installed)
	if err != nil {
		return nil, err
	}
	agents, err := newAgentCallers(cl, installed, now, log)
	if err != nil {
		return nil, err
	}
	c.pluginPort = withAgentTools(c.pluginPort, c.trading, agents, log)
	if err := c.mountBrowserPort(pool, cl, cfg, now, log); err != nil {
		return nil, err
	}
	// The workers outlive ctx: shutdown stops them gracefully.
	if err := c.river.Start(context.WithoutCancel(ctx)); err != nil {
		return nil, fmt.Errorf("starting the revaluation workers: %w", err)
	}
	c.startTrading(ctx, pool, demoHistory(pool, &cfg.Auth), log)
	go c.audit.run(ctx)
	go c.attention.run(ctx, attentionEvery, log)
	// The cutover waits for the installed plugins to be read, so it runs in the background: until it has,
	// a holder that is to be given the household grant views nothing under SpiceDB.
	go c.settleGrants(ctx, log)
	go c.access.startTheses(ctx, log)
	go c.access.swept.report(ctx, sweptLate, log)
	startCluster(ctx, c, cfg, cl, log)
	startPluginAudit(ctx, pool, installed, now, log)
	return c, nil
}

// settleGrants runs grantsStartup, once SpiceDB has its key when that is still
// to come: until then every change is refused, and the cutover would only
// retry.
func (c *core) settleGrants(ctx context.Context, log *slog.Logger) {
	if g := c.access.gate; g != nil && !g.wait(ctx) {
		return // stopped while waiting for SpiceDB's key
	}
	if grantsStartup(ctx, c.access.grants, c.access.reconcile, log) {
		c.access.swept.accounts.Store(true)
	}
}

// startCluster starts, when the core runs in cluster cl, the watch of the
// installed plugins the read API lists (D-46), the watch of the view
// plugins that serve browsers (D-81), and the connector scheduler as cfg
// asks. None can fail the core.
func startCluster(ctx context.Context, c *core, cfg *serveConfig, cl *cluster, log *slog.Logger) {
	if c.browser != nil {
		go func() {
			if err := c.browser.Start(ctx); err != nil {
				log.Warn("the view plugins could not be read; browsers get 503", "error", err)
			}
		}()
	}
	if cl != nil && c.plugins != nil {
		go func() {
			if err := c.plugins.Start(ctx); err != nil {
				log.Warn("the installed plugins could not be read; the read API can't list them", "error", err)
			}
		}()
	}
	if cl == nil {
		if cfg.Connectors {
			log.Info("not in a Kubernetes cluster: no connector syncs")
		}
		return
	}
	if cfg.Connectors {
		c.connectors = make(chan struct{})
		go func() {
			defer close(c.connectors)
			runConnectors(ctx, c.deps, cl, &cfg.Sync)
		}()
	}
}

// closeAuthz closes the connection to SpiceDB, when there is one.
func (c *core) closeAuthz() error {
	if c.authz == nil {
		return nil
	}
	if err := c.authz.Close(); err != nil {
		return fmt.Errorf("closing the connection to SpiceDB: %w", err)
	}
	return nil
}

// shutdown marks s as draining, then stops the HTTP servers and c's
// workers, each letting in-flight work finish until timeout; workers still
// running then are cancelled, and River retries their jobs on the next start.
func shutdown(ctx context.Context, s *server, c *core, timeout time.Duration, servers ...*http.Server) error {
	s.draining.Store(true)
	sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	var errs []error
	for _, httpSrv := range servers {
		if err := httpSrv.Shutdown(sctx); err != nil {
			errs = append(errs, fmt.Errorf("stopping an HTTP server: %w", err))
		}
	}
	if c == nil {
		return errors.Join(errs...)
	}
	// Both stop with ctx: the scheduler records its attempts, and the trading what its calls came to.
	for _, stopped := range []chan struct{}{c.connectors, c.tradingDone} {
		if stopped == nil {
			continue
		}
		select {
		case <-stopped:
		case <-sctx.Done():
		}
	}
	errs = append(errs, c.drainAudit(sctx))
	if err := c.river.Stop(sctx); err != nil {
		if cancelErr := c.river.StopAndCancel(context.WithoutCancel(ctx)); cancelErr != nil {
			errs = append(errs, fmt.Errorf("stopping the revaluation workers: %w", cancelErr))
		}
	}
	errs = append(errs, c.closeAuthz())
	return errors.Join(errs...)
}

// drainAudit waits for the audit entries the core writes after its answers.
func (c *core) drainAudit(ctx context.Context) error {
	if c.auth == nil {
		return nil
	}
	return c.auth.DrainAudit(ctx) //nolint:wrapcheck // it says what it waited for
}
