package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river/rivertype"
	"github.com/riverqueue/rivercontrib/otelriver"

	"github.com/arkadiuss/openfief/internal/ingest/connectrpc"
	"github.com/arkadiuss/openfief/sdk/go/telemetry"
)

const (
	// coreService names the core in its spans unless OTEL_SERVICE_NAME
	// does.
	coreService = "openfief-core"
	// flushTimeout bounds sending the spans still buffered at exit.
	flushTimeout = 5 * time.Second
)

// withTracing runs fn with the core's tracing started from the standard
// OpenTelemetry variables (telemetry.ParseConfig): off, with nothing sent,
// unless an OTLP endpoint is set. After fn it sends the spans still
// buffered, for up to flushTimeout. A variable it can't use fails before fn
// runs.
func withTracing(ctx context.Context, fn func() error) error {
	tel, err := telemetry.StartFromEnv(ctx, coreService)
	if err != nil {
		return fmt.Errorf("core tracing: %w", err)
	}
	runErr := fn()
	flush, cancel := context.WithTimeout(context.WithoutCancel(ctx), flushTimeout)
	defer cancel()
	return errors.Join(runErr, tel.Shutdown(flush))
}

// newPool connects to dsn with queryTracer on every connection and the
// session timeouts of dbTimeouts, from the environment, on every connection
// (D-211).
func newPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	return newPoolOf(ctx, dsn, func(*pgxpool.Config) {})
}

// newCorePool connects to dsn as newPool does, with one connection more for each
// kind of approval, of which there are kinds: a consumer whose code hangs keeps one,
// and then neither another kind nor the rest of the core has any less
// (identityapp.CallbacksOf).
func newCorePool(ctx context.Context, dsn string, kinds int) (*pgxpool.Pool, error) {
	return newPoolOf(ctx, dsn, func(cfg *pgxpool.Config) {
		for range kinds {
			cfg.MaxConns++
		}
	})
}

// ownerConns is how many connections the owner's side has to itself: one for a
// sign-in that hangs, one for the removal or the sign-out that waits for it, and one
// for the session checks meanwhile.
const ownerConns = 3

// newOwnerPool connects to dsn as newPool does, for the owner's side alone: its
// sessions, sign-ins, passkeys and decisions. A context that hangs in its
// transactions can hold every connection of the core's pool, and the owner has to be
// able to shut a passkey out all the same (D-276). As with newKillPools, the
// connections are opened at the start.
func newOwnerPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	return newPoolOf(ctx, dsn, func(cfg *pgxpool.Config) { cfg.MinConns, cfg.MaxConns = ownerConns, ownerConns })
}

// stoppingConns is how many connections the kills share to stop fiefs: one goes on
// while another waits for a stuck fief.
const stoppingConns = 2

// killPools are the connections of the kills alone (fiefspg.WithKillPools): the
// changes that wait can hold every connection of the core's pool, and a kill has to be
// recorded all the same (D-275).
type killPools struct {
	// recording has one connection, to record kills and nothing else, so no kill waits
	// for the work of another to be recorded.
	recording *pgxpool.Pool
	stopping  *pgxpool.Pool
}

// newKillPools connects to dsn as newPool does. The connections are opened at the
// start, so a database that takes no more later doesn't matter, except when one is
// due to be replaced (pgxpool.Config.MaxConnLifetime).
func newKillPools(ctx context.Context, dsn string) (*killPools, error) {
	recording, err := newPoolOf(ctx, dsn, func(cfg *pgxpool.Config) { cfg.MinConns, cfg.MaxConns = 1, 1 })
	if err != nil {
		return nil, err
	}
	stopping, err := newPoolOf(ctx, dsn, func(cfg *pgxpool.Config) { cfg.MinConns, cfg.MaxConns = stoppingConns, stoppingConns })
	if err != nil {
		recording.Close()
		return nil, err
	}
	return &killPools{recording: recording, stopping: stopping}, nil
}

// Close closes both.
func (p *killPools) Close() {
	p.recording.Close()
	p.stopping.Close()
}

// newPoolOf is newPool with the configuration as set leaves it.
func newPoolOf(ctx context.Context, dsn string, set func(*pgxpool.Config)) (*pgxpool.Pool, error) {
	timeouts, err := dbTimeoutsFromEnv(os.Getenv)
	if err != nil {
		return nil, fmt.Errorf("connecting: %w", err)
	}
	cfg, err := poolConfig(dsn, timeouts)
	if err != nil {
		return nil, err
	}
	set(cfg)
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connecting: %w", err)
	}
	return pool, nil
}

// poolConfig returns the pool configuration for dsn with queryTracer and the
// timeouts on every connection. Transactions are READ COMMITTED whatever the
// database's or the role's default is: one that waited for a lock must then read
// what the one before it committed, or two approvals could lease the same cash
// of a sleeve (D-238).
func poolConfig(dsn string, timeouts dbTimeouts) (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("connecting: %w", err)
	}
	cfg.ConnConfig.Tracer = queryTracer()
	if cfg.ConnConfig.RuntimeParams == nil {
		cfg.ConnConfig.RuntimeParams = map[string]string{}
	}
	timeouts.apply(cfg.ConnConfig.RuntimeParams)
	cfg.ConnConfig.RuntimeParams["default_transaction_isolation"] = "read committed"
	return cfg, nil
}

// queryTracer records each query, batch and copy that runs inside a traced
// operation as a span named by its SQL operation, such as SELECT or INSERT:
// never the statement, its arguments or the connection's details (GR-12).
// A query outside any span, such as River polling its queue, records
// nothing.
func queryTracer() *otelpgx.Tracer {
	return otelpgx.NewTracer(otelpgx.WithDisableSQLStatementInAttributes(),
		otelpgx.WithDisableConnectionDetailsInAttributes(), otelpgx.WithDisableAcquireTracer())
}

// jobTracing returns the River plugins every client of the revaluation
// queue installs (D-36): spans for inserting jobs and for working them,
// named by the job's kind, with the inserting span's trace context stored
// in the job's metadata so the work span links back to the change that
// queued it. The spans carry the job's kind, queue, attempt and outcome,
// never its args. With tracing off they record nothing.
func jobTracing() []rivertype.Plugin {
	return []rivertype.Plugin{otelriver.NewMiddleware(&otelriver.MiddlewareConfig{
		EnableTracePropagation:      true,
		EnableWorkSpanJobKindSuffix: true,
	})}
}

// pluginClient is the HTTP client the core calls connector instances with
// (D-49): HTTP/2 without TLS, each call in a client span that propagates
// the core's trace to the plugin in a W3C traceparent header. It refuses a
// call made inside a change's transaction (ErrNetworkInChange).
func pluginClient() *http.Client {
	c := connectrpc.H2CClient()
	c.Transport = noChangeTransport{next: telemetry.Transport(c.Transport)}
	return c
}
