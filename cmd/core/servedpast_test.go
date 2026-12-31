//go:build demohistory

package main

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"

	"github.com/arkadiuss/openfief/internal/demo"
	ingestkube "github.com/arkadiuss/openfief/internal/ingest/kube"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/jobs"
	"github.com/arkadiuss/openfief/internal/orchestration/runnertest"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
)

// servedDemo is a core that serves the demo by the real clock, as serve starts it, with an agent
// that does nothing once it is woken.
type servedDemo struct {
	*core

	pool  *pgxpool.Pool
	woken atomic.Int32
}

// servesDemo starts a core over dsn with all it does in the background, until the test ends. What
// its jobs do every minute it does all the time, so that a past of some seconds meets every one.
func servesDemo(t *testing.T, dsn string, log *slog.Logger) *servedDemo {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cfg := defaultServe(t)
	cfg.Workers, cfg.Auth.DemoSessions = 3, true
	cfg.Trading = tradingConfig{Mode: tradingSimulated, Scripted: digestList{scriptedDigest}}
	cfg.offerApprovals()
	var err error
	cfg.Auth.Pool, err = newOwnerPool(ctx, dsn)
	noErr(t, "connecting for the owner's side", err)
	t.Cleanup(cfg.Auth.Pool.Close)
	noErr(t, "the trading's connections", cfg.Trading.open(ctx, dsn))
	t.Cleanup(cfg.Trading.Pools.Close)
	pool, err := newCorePool(ctx, dsn, len(cfg.Auth.ApprovalKinds)+1)
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	agent := pluginOf("agent-1", "uid-one", time.Now().UTC(), "agent")
	noErr(t, "the agent's image", unstructured.SetNestedField(agent.Object, "registry.example/agent@"+scriptedDigest, "status", "deployed", "image"))
	installed := viewskube.NewPlugins(dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{ingestkube.PluginResource(): "PluginList"}, agent), "openfief", time.Hour)
	noErr(t, "watching the plugins", installed.Start(ctx))
	callers, err := newPluginCallers(nil, nil, time.Now, log)
	noErr(t, "the callers", err)
	c, err := newCore(ctx, pool, &cfg, time.Now, log, callers.views, callers.browser, installed)
	noErr(t, "the core", err)
	s := &servedDemo{core: c, pool: pool}
	runner := &runnertest.Runner{}
	runner.OnRun(func(context.Context, *orchestrationapp.Wake) error { s.woken.Add(1); return nil })
	wakes := c.trading.wakes.Wakes
	wakes.Runner, wakes.Switches = runner, toldOfTheSwitch{wakes.Switches}
	if fiefs, ok := wakes.Fiefs.(*followedFiefs); ok {
		fiefs.rights = playedAgents{}
	}
	noErr(t, "starting its workers", c.river.Start(context.WithoutCancel(ctx)))
	c.startTrading(ctx, pool, demoHistory(pool, &cfg.Auth), log)
	go c.audit.run(ctx)
	go c.attention.run(ctx, 50*time.Millisecond, log)
	stop := inBackground(ctx, func(ctx context.Context) {
		roundsOf(ctx, 20*time.Millisecond, func(ctx context.Context) {
			if err := s.asksForJobs(ctx); err != nil && ctx.Err() == nil {
				t.Errorf("asking for the core's jobs: %v", err)
			}
		})
	})
	t.Cleanup(func() {
		stop()
		cancel()
		noErr(t, "stopping the core", shutdown(context.WithoutCancel(ctx), &server{pool: pool}, c, 20*time.Second))
	})
	return s
}

// asksForJobs asks for the jobs that River asks for every minute, every hour or once a day, and for
// the looks at the fiefs, each once at a time: one that waits stands for the next.
func (s *servedDemo) asksForJobs(ctx context.Context) error {
	once := &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{
		rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning, rivertype.JobStateRetryable, rivertype.JobStateScheduled,
	}}}
	followed, err := s.trading.wakes.Fiefs.Followable(ctx)
	if err != nil {
		return fmt.Errorf("the fiefs: %w", err)
	}
	all := []river.JobArgs{jobs.Tick{}, jobs.Forget{}, expireApprovals{}, importSimulatedFills{}}
	for _, id := range followed {
		all = append(all, jobs.Consider{Fief: id})
	}
	// One by one: a batch could wait for the client that notes in another order that they are done.
	for _, job := range all {
		if _, err = s.river.Insert(ctx, job, once); err != nil {
			return fmt.Errorf("asking for %s: %w", job.Kind(), err)
		}
	}
	return nil
}

// toldOfTheSwitch has agents' permissions enforced, which only SpiceDB does.
type toldOfTheSwitch struct{ orchestrationapp.Switches }

func (toldOfTheSwitch) PermissionsEnforced(context.Context) (bool, error) { return true, nil }

// TestThePlayedAgentSaysWhyItMayNotCall checks that a history that stops on a call that the core
// refused says for what, so that its log is enough to tell a wake that ended from a kill.
func TestThePlayedAgentSaysWhyItMayNotCall(t *testing.T) {
	t.Parallel()
	b, ctx := startsAFief(t), t.Context()
	noErr(t, "comparing the account", b.gateway.Run(ctx))
	b.wakes.Runner = &runnertest.Runner{}
	noErr(t, "looking at the fief", b.wakes.Consider(ctx, "fief-1"))
	open, err := b.wakes.Store.OpenWake(ctx, "fief-1")
	noErr(t, "the wake", err)
	ended, err := b.wakes.Run(ctx, open.ID)
	noErr(t, "running it", err)
	err = newPlayedAgent(b.trading, playedInstall{Agent: "agent-1", Install: "uid-one"}, quiet()).Run(ctx, &ended, func() {})
	if err == nil || !strings.Contains(err.Error(), "CALL_REFUSAL_REASON_WAKE_OVER") {
		t.Errorf("a call in a wake that ended: %v, want it to say so", err)
	}
}

// TestAServingCoreLeavesThePastAlone has a core serve the demo by the real clock while the demo's
// past is played, as in a cluster, where both work on one database. The past is played to its end,
// and then the same core takes the trading on without a restart, with nothing of the past overdue.
func TestAServingCoreLeavesThePastAlone(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	today := valuationpg.TodayIn(warsaw(t), time.Now)()
	loadsDemo(t, dsn, today)
	var logged lockedBuffer
	s := servesDemo(t, dsn, slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelWarn})))
	cfg := &pastConfig{DSN: dsn, Agent: "agent-1", Scripted: digestList{scriptedDigest}, Wait: time.Second, Now: time.Now}
	from := time.Now()
	if err := playPast(t.Context(), cfg, installed{}, quiet()); err != nil {
		t.Fatalf("playing: %v\nthe core that serves meanwhile logged:\n%s", err, logged.String())
	}
	if got := s.woken.Load(); got != 0 {
		t.Errorf("the core woke %d agents while the past was played", got)
	}
	trades, done := context.WithTimeout(t.Context(), 4*historyEvery)
	defer done()
	roundsOf(trades, 20*time.Millisecond, func(context.Context) {
		if s.trading.gateway.Tried(demo.AgentsAccount) {
			done()
		}
	})
	if !s.trading.gateway.Tried(demo.AgentsAccount) {
		t.Error("the core's trading didn't start once the past was complete")
	}
	var began time.Time
	noErr(t, "the time", s.pool.QueryRow(t.Context(), "SELECT now()").Scan(&began))
	(&ledgerFixture{pool: s.pool}).until(t, `SELECT count(*) > 2 FROM river.river_job WHERE kind = '`+jobs.Tick{}.Kind()+`' AND state = 'completed' AND attempted_at > '`+began.Format(time.RFC3339Nano)+`'`)
	var fief, failed, late int
	var told string
	noErr(t, "what became of the past", s.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM fiefs.fief WHERE state = 'active'),
		(SELECT count(*) FROM orchestration.wake WHERE state <> 'done' AND ended_at IS NOT NULL), (SELECT count(*) FROM identity.approvals WHERE ended_at > $1),
		(SELECT coalesce(string_agg(kind || ' ' || state, ', '), '') FROM attention.changes JOIN attention.items ON id = item_id WHERE at > $1)`, from).Scan(&fief, &failed, &late, &told))
	if fief != 1 || failed != 0 || late != 0 || told != "" {
		t.Errorf("%d active fiefs, %d wakes that failed, %d approvals ended and the Inbox's %q by today's clock; want one and none", fief, failed, late, told)
	}
	leavesNothing(t, s.pool)
}
