//go:build demohistory

package main

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/identity"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	portfolioapp "github.com/arkadiuss/openfief/internal/portfolio/app"
	portfoliopg "github.com/arkadiuss/openfief/internal/portfolio/postgres"
	"github.com/arkadiuss/openfief/internal/views"
)

// loadsDemo puts the dataset's agents' account, sleeves and prices there.
func loadsDemo(t *testing.T, dsn string, today kernel.Date) {
	t.Helper()
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, dsn)
	noErr(t, "connecting", err)
	defer pool.Close()
	noErr(t, "migrating", migrate(ctx, pool))
	ds, err := demo.Generate(yearSeed, today)
	noErr(t, "the dataset", err)
	books := ledgerapp.New(ledgerpg.New(joined(pool)))
	sleeves := portfolioapp.NewRegistry(portfoliopg.New(joined(pool)), books)
	for _, s := range ds.Sleeves {
		noErr(t, "a sleeve", sleeves.SaveSleeve(ctx, s))
	}
	for _, a := range ds.Accounts {
		noErr(t, "an account", books.SaveAccount(ctx, a))
		noErr(t, "placing it", sleeves.PlaceAccount(ctx, a.ID, ds.AccountSleeves[a.ID]))
	}
	_, err = books.Seed(ctx, ds.AgentsOpening.Transactions, ds.AgentsOpening.Assertions)
	noErr(t, "seeding", err)
	vstore, err := joinedStore(pool)
	noErr(t, "the valuation store", err)
	_, recorder := ingestDeps(pool, vstore)
	noErr(t, "recording the prices", recorder.RecordPrices(ctx, ds.Prices))
	markDemo(t, pool, "20261028", today.String())
	_, err = pool.Exec(ctx, "ALTER TABLE demo.marker ADD COLUMN history_complete boolean NOT NULL DEFAULT false")
	noErr(t, "a past to play", err)
}

// TestThePlayedYear plays the demo's history through the core over PostgreSQL, for a year that reaches
// the drawdown limit after one narrowing and one after three. The sketch of the same year
// (sketchedYear) has the same steps on the same days and the same value of the fief at each day's
// end, so what the sketch finds over two years of loading days holds for the core. One is played
// early in the morning and has of that day only the wake after the day before; the other is played
// after the owner's time of day.
func TestThePlayedYear(t *testing.T) {
	t.Parallel()
	for at, last := range map[string]string{"2026-12-30T06:00:00+01:00": "2026-12-30 00:10", "2028-02-29T10:30:00+01:00": "2028-02-29 10:00"} {
		on, _, _ := strings.Cut(at, "T")
		t.Run(on, func(t *testing.T) {
			t.Parallel()
			today, err := kernel.ParseDate(on)
			noErr(t, "today", err)
			now, err := time.Parse(time.RFC3339, at)
			noErr(t, "now", err)
			dsn := emptyDatabase(t)
			loadsDemo(t, dsn, today)
			cfg := &pastConfig{DSN: dsn, Agent: "agent-1", Scripted: digestList{scriptedDigest}, Wait: time.Second, Now: func() time.Time { return now }}
			noErr(t, "playing", playPast(t.Context(), cfg, installed{}, quiet()))
			pool, err := pgxpool.New(t.Context(), dsn)
			noErr(t, "connecting", err)
			t.Cleanup(pool.Close)
			sketched := newSketchedYear(t, today)
			sketched.ref = referencesOf(t, pool)
			noErr(t, "the sketch", sketched.play())
			sameValues(t, pool, sketched)
			leavesNothing(t, pool)
			valuesWhatWasTraded(t, pool)
			playsUntil(t, pool, now, last)
			reviewsEveryWake(t, pool, now)
			noErr(t, "playing again", playPast(t.Context(), cfg, nil, quiet()))
		})
	}
}

// reviewsEveryWake checks that the agent ended each wake of the played past with a review, as its
// image does, and none with a time after now.
func reviewsEveryWake(t *testing.T, pool *pgxpool.Pool, now time.Time) {
	t.Helper()
	var wakes, without, later int
	noErr(t, "the reviews", pool.QueryRow(t.Context(), `SELECT count(*), count(*) FILTER (WHERE r.wake_id IS NULL), count(*) FILTER (WHERE r.written_at > $1)
		FROM orchestration.wake w LEFT JOIN orchestration.review r USING (wake_id)`, now).Scan(&wakes, &without, &later))
	if wakes == 0 || without != 0 || later != 0 {
		t.Errorf("of %d wakes %d have no review and %d one after %s", wakes, without, later, now)
	}
}

// referencesOf returns the reference that the core gave the order of an intent, by the ID its agent sent it as.
func referencesOf(t *testing.T, pool *pgxpool.Pool) func(id string) string {
	t.Helper()
	var fief fiefs.ID
	noErr(t, "the fief", pool.QueryRow(t.Context(), "SELECT fief_id FROM fiefs.fief").Scan(&fief))
	return func(id string) string {
		intent, err := execution.NewIntentID(fief, "uid-one", id)
		noErr(t, "the intent", err)
		return string(execution.NewClientRef("agent-1", string(demo.OffensiveSleeve), fief, intent))
	}
}

// valuesWhatWasTraded checks that the agents' account is valued again from the day of the agent's
// first trade: otherwise it shows its cash alone, on every day of the history.
func valuesWhatWasTraded(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var again bool
	noErr(t, "what is valued again", pool.QueryRow(t.Context(), `
		SELECT EXISTS (SELECT FROM river.river_job WHERE kind = 'valuation.revalue_account' AND state = 'available' AND args->>'account' = $1)
			AND (SELECT from_date FROM valuation.dirty WHERE account_id = $1)
				<= (SELECT min(date) FROM ledger.transaction_versions WHERE account_id = $1 AND kind = 'buy')`, string(demo.AgentsAccount)).Scan(&again))
	if !again {
		t.Error("the agents' account isn't valued again from the agent's first trade")
	}
}

// installed is the agent's Plugin as the operator runs it.
type installed struct{}

func (installed) Plugin(context.Context) (views.PluginRecord, bool, error) {
	return views.PluginRecord{Instance: "agent-1", UID: "uid-one", Running: "registry.example/agent@" + scriptedDigest, CreatedAt: time.Now().UTC().Truncate(time.Second)}, true, nil
}

// sameValues checks that the fief was worth the same at the end of each day in both.
func sameValues(t *testing.T, pool *pgxpool.Pool, y *sketchedYear) {
	t.Helper()
	rows, err := pool.Query(t.Context(), "SELECT day::text, value::text FROM fiefs.day_value")
	noErr(t, "the stored values", err)
	core := map[string]kernel.Decimal{}
	var day, value string
	_, err = pgx.ForEachRow(rows, []any{&day, &value}, func() error {
		core[day] = decimal(t, value)
		return nil
	})
	noErr(t, "the stored values", err)
	compared := 0
	for n, worth := range y.ends {
		if got, ok := core[y.days[n].String()]; ok {
			compared++
			if got.Cmp(worth.Value.Amount()) != 0 {
				t.Errorf("on %s the fief is worth %s, in the sketch %s", y.days[n], got, worth.Value.Amount())
			}
		}
	}
	if compared < 200 {
		t.Errorf("%d days have a value in both, want 200", compared)
	}
}

// narrowedByTheOwner checks that the audit log names the owner for each narrowed limit.
func narrowedByTheOwner(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var narrowed, byOthers int
	noErr(t, "who narrowed the limit", pool.QueryRow(t.Context(), `SELECT count(*), count(*) FILTER (WHERE actor_kind <> 'owner')
		FROM identity.audit_log WHERE action = 'fief_changed' AND refs @> '[{"kind": "change", "id": "change_settings"}]'`).Scan(&narrowed, &byOthers))
	if narrowed == 0 || byOthers != 0 {
		t.Errorf("the audit log has %d changes of the settings, %d of them not the owner's; want some, all theirs", narrowed, byOthers)
	}
}

// leavesNothing checks what the run leaves: a past that is complete, no way in, nothing that waits
// for the owner, the narrowed limits as the owner's, and an audit log whose chain verifies.
func leavesNothing(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var ways, incomplete, stopped int
	noErr(t, "what the run left", pool.QueryRow(t.Context(), `SELECT
		(SELECT count(*) FROM identity.passkeys) + (SELECT count(*) FROM identity.sessions WHERE revoked_at IS NULL),
		(SELECT count(*) FROM demo.marker WHERE NOT history_complete),
		(SELECT count(*) FROM fiefs.fief WHERE state <> 'active' OR mode <> 'autotrade')`).Scan(&ways, &incomplete, &stopped))
	narrowedByTheOwner(t, pool)
	if ways != 0 || incomplete != 0 || stopped != 0 {
		t.Errorf("%d passkeys and sessions, %d incomplete demos, %d fiefs that don't autotrade, want none", ways, incomplete, stopped)
	}
	given, err := identitypg.New(pool).ThesisGrants(t.Context(), identity.GrantMatch{Holder: identity.DemoSessions()}, true)
	if err != nil || len(given) != 1 || given[0].Target.ID != string(demo.AgentsAccount) {
		t.Errorf("the demo's visitors have the theses of %v, %v; want the agents' account's", given, err)
	}
	items, err := attentionapp.New(attentionpg.New(joined(pool)), nil, time.Now).List(t.Context())
	noErr(t, "the Inbox", err)
	for i := range items {
		if items[i].State() != attentiondomain.StateResolved {
			t.Errorf("%s of %s still waits for the owner", items[i].Kind, items[i].Subject)
		}
	}
	noErr(t, "the audit log", verifyAudit(t.Context(), identitypg.New(pool), nil, io.Discard))
}

// playsUntil checks that the audit log's last entry is of the minute last, and that neither it nor
// an order, a fill or an approval has a time after now.
func playsUntil(t *testing.T, pool *pgxpool.Pool, now time.Time, last string) {
	t.Helper()
	var end string
	var later int
	noErr(t, "the times of the history", pool.QueryRow(t.Context(), `SELECT
		(SELECT to_char(max(at AT TIME ZONE 'Europe/Warsaw'), 'YYYY-MM-DD HH24:MI') FROM identity.audit_log),
		(SELECT count(*) FROM (SELECT at AS t FROM identity.audit_log
			UNION ALL SELECT requested_at AS t FROM identity.approvals
			UNION ALL SELECT created_at AS t FROM execution.broker_order
			UNION ALL SELECT filled_at AS t FROM execution.fill
			UNION ALL SELECT filled_at AS t FROM simbroker.fill
			UNION ALL SELECT decided_at AS t FROM fiefs.decision
			UNION ALL SELECT booked_at AS t FROM fiefs.booking) AS times WHERE t > $1)`, now).Scan(&end, &later))
	if end != last || later != 0 {
		t.Errorf("the audit log ends at %s, with %d times after %s, want %s and none", end, later, now, last)
	}
}

// notInstalled is a cluster without the agent's Plugin, or with another as it.
type notInstalled struct{ other *views.PluginRecord }

func (n notInstalled) Plugin(context.Context) (views.PluginRecord, bool, error) {
	if n.other == nil {
		return views.PluginRecord{}, false, nil
	}
	return *n.other, true, nil
}

// TestNoPastIsPlayed checks what the run refuses: a database that isn't a demo's, and an agent that
// isn't there, doesn't run yet or isn't the scripted one.
func TestNoPastIsPlayed(t *testing.T) {
	t.Parallel()
	const load = "CREATE SCHEMA demo; CREATE TABLE demo.marker (demo boolean, seed text, loaded_on date, history_complete boolean); INSERT INTO demo.marker VALUES (true, '20261028', '2026-12-30', false)"
	for name, tt := range map[string]struct {
		sql   string
		agent agentLookup
		want  error
	}{
		"no demo":             {"SELECT 1", installed{}, errNotADemo},
		"no agent":            {load, notInstalled{}, errNoAgentRuns},
		"an agent that waits": {load, notInstalled{&views.PluginRecord{Instance: "agent-1"}}, errNoAgentRuns},
		"another agent":       {load, notInstalled{&views.PluginRecord{Running: "registry.example/agent@" + otherDigest}}, errOtherAgent},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dsn := emptyDatabase(t)
			pool, err := pgxpool.New(t.Context(), dsn)
			noErr(t, "connecting", err)
			t.Cleanup(pool.Close)
			_, err = pool.Exec(t.Context(), tt.sql)
			noErr(t, "the database", err)
			cfg := &pastConfig{DSN: dsn, Agent: "agent-1", Scripted: digestList{scriptedDigest}, Wait: time.Millisecond, Now: time.Now}
			if err := playPast(t.Context(), cfg, tt.agent, quiet()); !errors.Is(err, tt.want) {
				t.Errorf("the run: %v, want %v", err, tt.want)
			}
		})
	}
}

// rollsOut is a cluster whose operator still runs the agent's image before when it is first asked, and
// the scripted one from then on.
type rollsOut struct{ asked int }

func (r *rollsOut) Plugin(ctx context.Context) (views.PluginRecord, bool, error) {
	r.asked++
	if r.asked == 1 {
		return views.PluginRecord{Instance: "agent-1", Running: "registry.example/agent@" + otherDigest}, true, nil
	}
	return installed{}.Plugin(ctx)
}

// TestTheRunWaitsForARollOut checks that the run waits while the operator still runs another image,
// and doesn't end for it before its time is over.
func TestTheRunWaitsForARollOut(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		agent := &rollsOut{}
		cfg := &pastConfig{Agent: "agent-1", Scripted: digestList{scriptedDigest}, Wait: defaultAgentWait}
		r, err := waitsForAgent(t.Context(), agent, cfg, quiet())
		if err != nil || r.UID != "uid-one" || agent.asked != 2 {
			t.Errorf("asked %d times: %+v, %v; want the install of the second", agent.asked, r, err)
		}
	})
}

// TestAPastIsPlayedOnce checks that a run doesn't go on from where another stopped, whose owner has
// a passkey already.
func TestAPastIsPlayedOnce(t *testing.T) {
	t.Parallel()
	today, err := kernel.ParseDate("2026-12-30")
	noErr(t, "today", err)
	dsn := emptyDatabase(t)
	loadsDemo(t, dsn, today)
	loc, err := time.LoadLocation("Europe/Warsaw")
	noErr(t, "the time zone", err)
	install, _, err := installed{}.Plugin(t.Context())
	noErr(t, "the install", err)
	_, closeAll, err := newPlayedYear(t.Context(), &pastConfig{DSN: dsn, Scripted: digestList{scriptedDigest}}, &install, today, time.Now(), loc, quiet())
	noErr(t, "beginning", err)
	closeAll()
	cfg := &pastConfig{DSN: dsn, Agent: "agent-1", Scripted: digestList{scriptedDigest}, Wait: time.Second, Now: time.Now}
	if err := playPast(t.Context(), cfg, installed{}, quiet()); !errors.Is(err, errPastBegun) {
		t.Errorf("a second run: %v, want errPastBegun", err)
	}
}

// TestThePastsArguments checks what the command can't do without.
func TestThePastsArguments(t *testing.T) {
	t.Parallel()
	env := func(string) string { return "postgres://demo" }
	if _, err := parsePast(nil, func(string) string { return "" }); !errors.Is(err, errNoDemoDSN) {
		t.Errorf("without a database: %v", err)
	}
	if _, err := parsePast(nil, env); !errors.Is(err, errNoAgentNamed) {
		t.Errorf("without an agent: %v", err)
	}
	cfg, err := parsePast([]string{"--agent=agent-1", "--scripted-agent-digests=" + scriptedDigest, "--wait=1m"}, env)
	noErr(t, "the arguments", err)
	if cfg.Agent != "agent-1" || cfg.Wait != time.Minute || len(cfg.Scripted) != 1 {
		t.Errorf("read as %+v", cfg)
	}
}
