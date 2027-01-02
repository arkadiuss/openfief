package main

import (
	"context"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/arkadiuss/openfief/internal/demo"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	"github.com/arkadiuss/openfief/internal/orchestration/jobs"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// TestTheDemosPast reads the marker as the loader writes it, and as one that plays a past does.
func TestTheDemosPast(t *testing.T) {
	t.Parallel()
	pool, err := pgxpool.New(t.Context(), emptyDatabase(t))
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	says := func(want bool, when string) {
		t.Helper()
		if got, failed := historyComplete(t.Context(), pool); failed != nil || got != want {
			t.Errorf("%s: %v, %v, want %v", when, got, failed, want)
		}
	}
	says(false, "before the demo is loaded")
	markDemo(t, pool, "1", "2026-10-28")
	says(true, "a marker that knows of no past")
	for _, sql := range []string{"ALTER TABLE demo.marker ADD COLUMN history_complete boolean", "UPDATE demo.marker SET history_complete = false"} {
		_, err = pool.Exec(t.Context(), sql)
		noErr(t, sql, err)
	}
	says(false, "while the past is played")
	_, err = pool.Exec(t.Context(), "UPDATE demo.marker SET history_complete = true")
	noErr(t, "completing it", err)
	says(true, "once it is complete")
	if demoHistory(pool, &authConfig{}) != nil || demoHistory(pool, &authConfig{DemoSessions: true}) == nil {
		t.Error("a core waits for a past that isn't a demo's, or a demo's doesn't")
	}
}

// TestTheLoopsWaitForThePast has the past become complete, be unknown for a while, be loaded again
// and be complete again: the loops run exactly while it is, and end with the core.
func TestTheLoopsWaitForThePast(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var complete, failing, running atomic.Bool
		var starts atomic.Int32
		ctx, cancel := context.WithCancel(t.Context())
		returned := make(chan struct{})
		go func() {
			defer close(returned)
			whileComplete(ctx, func(context.Context) (bool, error) {
				if failing.Load() {
					return false, context.DeadlineExceeded
				}
				return complete.Load(), nil
			}, time.Second, newQuietFailures(quiet(), time.Now),
				func(ctx context.Context) { running.Store(true); starts.Add(1); <-ctx.Done(); running.Store(false) })
		}()
		look := func(want bool, when string) {
			t.Helper()
			<-time.After(2 * time.Second)
			synctest.Wait()
			if got := running.Load(); got != want {
				t.Errorf("%s: the loops run: %v, want %v", when, got, want)
			}
		}
		look(false, "before the past is complete")
		complete.Store(true)
		look(true, "once it is")
		failing.Store(true)
		look(true, "while that can't be read")
		complete.Store(false)
		failing.Store(false)
		look(false, "while the demo is loaded again")
		complete.Store(true)
		look(true, "once that is complete")
		cancel()
		<-returned
		if running.Load() || starts.Load() != 2 {
			t.Errorf("after the core stopped they run: %v, having started %d times, want no and 2", running.Load(), starts.Load())
		}
	})
}

// TestTheTradingOfAPast has the simulated broker go by the clock of a past that is played.
func TestTheTradingOfAPast(t *testing.T) {
	t.Parallel()
	b := startsAFief(t)
	at := time.Date(2026, time.March, 2, 11, 0, 0, 0, time.UTC)
	served, ok := b.broker.(*simulatedConnection)
	if !ok {
		t.Fatalf("the core trades at %T", b.broker)
	}
	c := &simulatedConnection{pool: served.pool, loaded: served.loaded, terms: served.terms, loc: time.UTC, played: func() time.Time { return at }}
	c.terms.account = "played"
	_, err := c.OpenOrders(t.Context(), "played")
	noErr(t, "opening the account", err)
	for since, want := range map[time.Time]bool{at.Add(-time.Hour): false, at.Add(time.Hour): true} {
		if there, err := c.Remembers(t.Context(), "played", since); err != nil || there != want {
			t.Errorf("the account was open at %s: %v, %v, want %v", since, there, err, want)
		}
	}
}

// TestTheStoresOfAPast has the stores of the fiefs and the wakes go by the clock of a past that is
// played, a kill and its steps included. The trading that serve makes goes by the database's.
func TestTheStoresOfAPast(t *testing.T) {
	t.Parallel()
	b := startsAFief(t)
	at := time.Date(2026, time.March, 2, 11, 0, 0, 0, time.UTC)
	played := func() time.Time { return at }
	for name, tt := range map[string]struct {
		clock func() time.Time
		past  bool
	}{"a past": {played, true}, "the database's": {nil, false}} {
		kills := fiefspg.WithKillPools(joined(b.cfg.Trading.Pools.kills.recording), joined(b.cfg.Trading.Pools.kills.stopping))
		store := fiefspg.New(joined(b.pool), kills, fiefspg.WithClock(tt.clock))
		is := func(what string, got time.Time, err error) {
			t.Helper()
			noErr(t, name+": "+what, err)
			if got.Equal(at) != tt.past {
				t.Errorf("%s: %s is at %s", name, what, got)
			}
		}
		now, err := store.Now(t.Context())
		is("a fief's change", now, err)
		now, err = orchestrationpg.New(joined(b.pool), orchestrationpg.WithClock(tt.clock)).Now(t.Context())
		is("a wake", now, err)
		id, err := ownerRecords(t.Context(), store, fiefsapp.Scope{})
		noErr(t, "recording a kill", err)
		_, err = store.TellKill(t.Context(), id)
		noErr(t, "telling the kill", err)
		for what, sql := range map[string]string{
			"a kill": "SELECT at FROM fiefs.kill WHERE kill_id = $1", "its step": "SELECT at FROM fiefs.kill_step WHERE kill_id = $1",
		} {
			err = b.pool.QueryRow(t.Context(), sql, int64(id)).Scan(&now)
			is(what, now, err)
		}
	}
}

// TestTheMarketOfAPast has the price band judge an order in a past that is played by that day's
// price, which is far too old by the database's clock.
func TestTheMarketOfAPast(t *testing.T) {
	t.Parallel()
	pool, err := pgxpool.New(t.Context(), emptyDatabase(t))
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	noErr(t, "migrating", migrate(t.Context(), pool))
	at := time.Date(2026, time.March, 2, 11, 0, 0, 0, time.UTC)
	day := dateOf(t, at)
	prices, err := demo.Prices(1, day, day)
	noErr(t, "the prices", err)
	vstore, err := joinedStore(pool)
	noErr(t, "the valuation store", err)
	_, recorder := ingestDeps(pool, vstore)
	noErr(t, "recording the prices", recorder.RecordPrices(t.Context(), prices))
	played := func() time.Time { return at }
	for name, tt := range map[string]struct {
		clock func() time.Time
		known bool
	}{"a past": {played, true}, "the database's": {nil, false}} {
		over, _, err := newDemoMarket(&tradingDeps{pool: pool, pools: &tradingPools{}, loc: time.UTC, now: played, played: tt.clock})
		noErr(t, name, err)
		got, err := over.market.Market(t.Context(), demoBank(t))
		noErr(t, name, err)
		if (got.Quote != nil) != tt.known {
			t.Errorf("%s: the quote is %+v, want one: %v", name, got.Quote, tt.known)
		}
	}
}

// TestNoAgentIsWokenBeforeThePastIsComplete has the jobs of the trading come up while the demo's
// past is played: none does anything, so a fief that is active has no wake, and one of the past
// that has run since long ago by today's clock goes on running. Once the past is complete the same
// jobs take that wake for one whose core crashed.
func TestNoAgentIsWokenBeforeThePastIsComplete(t *testing.T) {
	t.Parallel()
	b, ctx := startsAFief(t), t.Context()
	noErr(t, "comparing the account", b.gateway.Run(ctx))
	var complete atomic.Bool
	b.history = func(context.Context) (bool, error) { return complete.Load(), nil }
	vstore, err := valuationpg.NewStore(b.pool)
	noErr(t, "the valuation store", err)
	client, err := valuationpg.NewClient(b.pool, vstore, ledgerpg.New(b.pool), &valuationpg.Config{
		Concurrency: 1, EndOfDay: valuationpg.DailyAt{Location: time.UTC}, Pack: jurisdictionPack(), Today: valuationpg.TodayIn(time.UTC, time.Now), Logger: quiet(), Jobs: b.jobs(),
	})
	noErr(t, "river", err)
	noErr(t, "starting", client.Start(ctx))
	t.Cleanup(func() { noErr(t, "stopping", client.Stop(context.WithoutCancel(ctx))) })
	comesUp := func(job river.JobArgs) {
		t.Helper()
		in, insertErr := client.Insert(t.Context(), job, nil)
		noErr(t, "asking for "+job.Kind(), insertErr)
		(&ledgerFixture{pool: b.pool}).until(t, fmt.Sprintf("SELECT state = 'completed' FROM river.river_job WHERE id = %d", in.Job.ID))
	}
	comesUp(jobs.Consider{Fief: "fief-1"})
	if got := b.wakesOf(t); len(got) != 0 {
		t.Errorf("before the past is complete the wakes are %q", got)
	}
	noErr(t, "the past looking at the fief", b.wakes.Consider(ctx, "fief-1"))
	open, err := b.wakes.Store.OpenWake(ctx, "fief-1")
	noErr(t, "the wake", err)
	comesUp(jobs.Run{Wake: open.ID})
	if got := b.wakesOf(t); !slices.Equal(got, []string{"activation recorded"}) {
		t.Errorf("a wake of the past that came up is %q, want it left as it was", got)
	}
	_, err = b.pool.Exec(ctx, "UPDATE orchestration.wake SET state = 'running', started_at = recorded_at, overdue_at = recorded_at")
	noErr(t, "the past running it", err)
	comesUp(jobs.Consider{Fief: "fief-1"})
	comesUp(jobs.Forget{})
	if got := b.wakesOf(t); !slices.Equal(got, []string{"activation running"}) {
		t.Errorf("a wake that the past runs is %q, want it left running", got)
	}
	complete.Store(true)
	comesUp(jobs.Consider{Fief: "fief-1"})
	(&ledgerFixture{pool: b.pool}).until(t, "SELECT EXISTS (SELECT FROM orchestration.wake WHERE failure = 'core_lost')")
}
