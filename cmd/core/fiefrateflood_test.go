package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// wantLimited checks that the intent isn't taken, since the agent sent as many as it may.
func (f *ledgerFixture) wantLimited(t *testing.T, id string) {
	t.Helper()
	if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", id, execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrRateLimited) {
		t.Errorf("intent %s: %v, want ErrRateLimited", id, err)
	}
}

// wantRows checks how many attempts, intents and decisions are stored, and how many
// rejections were told.
func (f *ledgerFixture) wantRows(t *testing.T, attempts, intents, rejected int) {
	t.Helper()
	got := one[string](t, f, `SELECT concat_ws(' ', (SELECT count(*) FROM execution.attempt), (SELECT count(*) FROM execution.intent),
		(SELECT count(*) FROM execution.policy_decision), (SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' = 'intent.rejected'))`)
	if want := fmt.Sprint(attempts, intents, intents, rejected); got != want {
		t.Errorf("there are %s attempts, intents, decisions and rejections told, want %s", got, want)
	}
}

// TestAFloodLeavesOneRejection keeps sending over the limit: the first intent is rejected
// as any other, and the rest leave nothing. An ID that was taken is still told so. What
// was refused doesn't count, so the next window is as large as the first.
func TestAFloodLeavesOneRejection(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.openWith(t, func(s *fiefs.RuleSpec) { s.MaxIntents, s.Window = 3, time.Minute })
	for n := range 3 {
		f.submit(t, "fief-1", fmt.Sprintf("buy-%d", n), execution.SideBuy, 1)
	}
	f.wantRejected(t, "over", execution.RuleRateLimit, 1)
	version := one[int64](t, f, "SELECT version FROM fiefs.fief")
	for n := range 20 {
		f.at = f.at.Add(time.Second)
		f.wantLimited(t, fmt.Sprintf("flood-%d", n))
	}
	for _, id := range []string{"buy-1", "over"} {
		if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", id, execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrIntentExists) {
			t.Errorf("sending %s again: %v, want ErrIntentExists", id, err)
		}
	}
	f.wantRows(t, 4, 4, 1)
	if now := one[int64](t, f, "SELECT version FROM fiefs.fief"); now != version {
		t.Errorf("the flood changed the fief from version %d to %d", version, now)
	}
	f.at = f.at.Add(time.Minute)
	for n := range 3 {
		f.submit(t, "fief-1", fmt.Sprintf("next-%d", n), execution.SideBuy, 1)
	}
	f.wantRejected(t, "over-again", execution.RuleRateLimit, 1)
	f.wantRows(t, 8, 8, 2)
}

// TestEveryRefusalCounts repeats one intent that fails each time for another reason than the
// rate limit: that a rule denies it, that the market data can't be read, or that its ID is
// taken. Each time counts, so the agent is stopped after as many as it may send.
func TestEveryRefusalCounts(t *testing.T) {
	t.Parallel()
	const most = 3
	for name, tt := range map[string]struct {
		change func(*ledgerFixture, *executionapp.Submission)
		want   error
	}{
		"another instrument": {change: func(_ *ledgerFixture, s *executionapp.Submission) { s.Request.Instrument.Symbol += ".X" }},
		"too large":          {change: func(_ *ledgerFixture, s *executionapp.Submission) { s.Request.Quantity = quantity(21) }},
		"off the price band": {change: func(f *ledgerFixture, _ *executionapp.Submission) {
			f.sources.market.Quote = &fiefs.Quote{Price: f.sources.market.Quote.Price.Mul(kernel.NewDecimal(2, 0)), Basis: fiefs.QuoteSession}
		}},
		"no market data": {change: func(f *ledgerFixture, _ *executionapp.Submission) { f.sources.down = "market" }, want: executionapp.ErrUnavailable},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newRuledFixture(t)
			f.openWith(t, func(s *fiefs.RuleSpec) { s.MaxIntents = most })
			s := f.submission(t, "fief-1", "", execution.SideBuy, 1)
			tt.change(f, s)
			for n := range most {
				i, err := f.sendAs(t, s, fmt.Sprintf("again-%d", n))
				if !errors.Is(err, tt.want) || slices.Contains(i.Decision.Rules, execution.RuleRateLimit) || i.State == execution.StateReserved {
					t.Errorf("time %d: %s by %v, %v; want it refused for its own reason", n, i.State, i.Decision.Rules, err)
				}
			}
			f.wantLimitReached(t, s)
		})
	}
}

// sendAs submits s under the ID id.
func (f *ledgerFixture) sendAs(t *testing.T, s *executionapp.Submission, id string) (execution.Intent, error) {
	t.Helper()
	s.Request.ID = execution.IntentID(id)
	return f.ledger.Submit(t.Context(), s) //nolint:wrapcheck // the test matches it
}

// wantLimitReached sends s twice more: the rate limit rejects the first, and the other isn't
// taken.
func (f *ledgerFixture) wantLimitReached(t *testing.T, s *executionapp.Submission) {
	t.Helper()
	if i, err := f.sendAs(t, s, "over"); err != nil || !slices.Contains(i.Decision.Rules, execution.RuleRateLimit) {
		t.Errorf("one more: by %v, %v; want the rate limit to reject it", i.Decision.Rules, err)
	}
	if _, err := f.sendAs(t, s, "after"); !errors.Is(err, executionapp.ErrRateLimited) {
		t.Errorf("after it: %v, want ErrRateLimited", err)
	}
}

// TestCrossingIntentsAreBounded holds the fief's row, so that no intent over the limit is
// rejected yet, while 8 are sent at once and then 8 more: only so many are let through to
// be rejected.
func TestCrossingIntentsAreBounded(t *testing.T) {
	t.Parallel()
	const atOnceSent = 8
	f := newRuledFixture(t)
	f.openWith(t, func(s *fiefs.RuleSpec) { s.MaxIntents = 1 })
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	letGo := f.holdRow(t, "fief-1")
	errs := make(chan error, 2*atOnceSent)
	send := func(batch string) {
		for n := range atOnceSent {
			s := f.submission(t, "fief-1", fmt.Sprintf("%s-%d", batch, n), execution.SideBuy, 1)
			go func() {
				_, err := f.ledger.Submit(t.Context(), s)
				errs <- err
			}()
		}
	}
	send("first")
	f.until(t, fmt.Sprintf("SELECT count(*) = %d FROM execution.attempt WHERE over_limit", atOnceSent))
	send("second")
	limited := 2*atOnceSent - executionapp.OverTries
	for range limited {
		if err := <-errs; !errors.Is(err, executionapp.ErrRateLimited) {
			t.Errorf("an intent past the bound: %v, want ErrRateLimited", err)
		}
	}
	letGo()
	for range executionapp.OverTries {
		noErr(t, "submitting one that crossed", <-errs)
	}
	f.wantRows(t, 1+executionapp.OverTries, 1+executionapp.OverTries, executionapp.OverTries)
}

// TestAnAttemptStaysWhileAWindowMayCountIt tries to change the attempts behind the store's
// back: only one older than the longest window there is can be deleted, and the store does
// so with the next.
func TestAnAttemptStaysWhileAWindowMayCountIt(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.openWith(t, func(s *fiefs.RuleSpec) { s.Window = time.Minute })
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	f.at = f.at.Add(fiefs.MaxRateWindow)
	f.submit(t, "fief-1", "buy-2", execution.SideBuy, 1)
	for _, sql := range []string{
		"DELETE FROM execution.attempt WHERE intent_id = 'buy-1'", "DELETE FROM execution.attempt",
		"UPDATE execution.attempt SET over_limit = over_limit", "TRUNCATE execution.attempt",
	} {
		if _, err := f.pool.Exec(t.Context(), sql); codeOf(err) != "23001" {
			t.Errorf("%s: %v, want it refused", sql, err)
		}
	}
	f.at = f.at.Add(time.Second)
	f.submit(t, "fief-1", "buy-3", execution.SideBuy, 1)
	if got := one[string](t, f, "SELECT string_agg(intent_id, ' ' ORDER BY attempt_id) FROM execution.attempt"); got != "buy-2 buy-3" {
		t.Errorf("the attempts are %s, want the first deleted", got)
	}
}

// TestALongerWindowCountsWhatWasSentBefore has the owner shorten the window and lengthen it
// again: what the agent sent before counts at once, also what the shorter one let go.
func TestALongerWindowCountsWhatWasSentBefore(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	window := func(d time.Duration) func(*fiefs.RuleSpec) {
		return func(s *fiefs.RuleSpec) { s.MaxIntents, s.Window = 3, d }
	}
	day, hour := f.rules(t, window(24*time.Hour)), f.rules(t, window(time.Hour))
	f.openWith(t, window(24*time.Hour))
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	f.submit(t, "fief-1", "buy-2", execution.SideBuy, 1)
	noErr(t, "shortening the window", f.fiefs.ChangeRules(t.Context(), "fief-1", seen(1, hour), newApproval()))
	f.at = f.at.Add(61 * time.Minute)
	f.submit(t, "fief-1", "buy-3", execution.SideBuy, 1)
	noErr(t, "lengthening it", f.fiefs.TightenRules(t.Context(), "fief-1", seen(2, day), ownerSessionID))
	f.wantRejected(t, "buy-4", execution.RuleRateLimit, 3)
}

// TestAnAttemptHasAShortID stores no attempt under an ID of more than 128 bytes, whatever
// sends it.
func TestAnAttemptHasAShortID(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	for id, code := range map[string]string{
		strings.Repeat("a", 128): "", strings.Repeat("a", 129): "23514", strings.Repeat("ą", 65): "23514", "": "23514",
	} {
		_, err := f.pool.Exec(t.Context(), "INSERT INTO execution.attempt (fief_id, intent_id, attempted_at, over_limit) VALUES ('fief-1', $1, now(), false)", id)
		if (err != nil || code != "") && codeOf(err) != code {
			t.Errorf("an attempt under the ID %q: %v, want the code %q", id, err, code)
		}
	}
}

// TestAWaitingIntentIsNotCalledRefused holds the fief's row, so that an intent the limit
// allows waits to be reserved while others fill the places over the limit. Sent again
// meanwhile, it is told that it can't be checked now, never that it wasn't taken: it
// becomes an order.
func TestAWaitingIntentIsNotCalledRefused(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.openWith(t, func(s *fiefs.RuleSpec) { s.MaxIntents = 1 })
	letGo := f.holdRow(t, "fief-1")
	errs := make(chan error, 1+executionapp.OverTries)
	send := func(id string) {
		s := f.submission(t, "fief-1", id, execution.SideBuy, 1)
		go func() {
			_, err := f.ledger.Submit(t.Context(), s)
			errs <- err
		}()
	}
	send("waits")
	f.until(t, "SELECT count(*) = 1 FROM execution.attempt")
	for n := range executionapp.OverTries {
		send(fmt.Sprintf("crosses-%d", n))
	}
	f.until(t, fmt.Sprintf("SELECT count(*) = %d FROM execution.attempt WHERE over_limit", executionapp.OverTries))
	s := f.submission(t, "fief-1", "waits", execution.SideBuy, 1)
	if _, err := f.ledger.Submit(t.Context(), s); !errors.Is(err, executionapp.ErrUnavailable) {
		t.Errorf("sending the one that waits again: %v, want ErrUnavailable", err)
	}
	f.wantLimited(t, "another")
	letGo()
	for range cap(errs) {
		noErr(t, "submitting", <-errs)
	}
	if state := one[string](t, f, "SELECT state FROM execution.intent WHERE intent_id = 'waits'"); state != string(execution.StateReserved) {
		t.Errorf("the one that waited is %s, want it reserved", state)
	}
	if _, err := f.ledger.Submit(t.Context(), s); !errors.Is(err, executionapp.ErrIntentExists) {
		t.Errorf("sending it once more: %v, want ErrIntentExists", err)
	}
}

// TestAnOutageKeepsNoRejectionFromTheOwner sends far more intents over the limit than have
// a place there, first while the ledger can't be used, then while no intent can be stored
// and then under an ID that is taken: none of them keeps its place, so the next is still
// rejected and told. In the first case none even had one.
func TestAnOutageKeepsNoRejectionFromTheOwner(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.openWith(t, func(s *fiefs.RuleSpec) { s.MaxIntents = 1 })
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	fails := func(id string, want error) {
		t.Helper()
		for n := range 2 * executionapp.OverTries {
			if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", fmt.Sprintf(id, n), execution.SideBuy, 1)); !errors.Is(err, want) || errors.Is(err, executionapp.ErrRateLimited) {
				t.Errorf("sending "+id+": %v, want %v", n, err, want)
			}
		}
	}
	f.sources.down = "reconciliation"
	fails("down-%d", executionapp.ErrUnavailable)
	f.sources.down = ""
	if n := one[int](t, f, "SELECT last_value FROM execution.attempt_attempt_id_seq"); n != 1 {
		t.Errorf("%d attempts were recorded, want none while the ledger can't be used", n)
	}
	f.exec(t, "ALTER TABLE execution.intent ADD CONSTRAINT full_disk CHECK (intent_id NOT LIKE 'lost-%') NOT VALID")
	for n := range 2 * executionapp.OverTries {
		if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", fmt.Sprintf("lost-%d", n), execution.SideBuy, 1)); codeOf(err) != "23514" {
			t.Errorf("sending lost-%d: %v, want it not stored", n, err)
		}
	}
	for range 2 * executionapp.OverTries {
		if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrIntentExists) {
			t.Errorf("sending buy-1 again: %v, want ErrIntentExists", err)
		}
	}
	f.wantRows(t, 1, 1, 0)
	f.wantRejected(t, "over", execution.RuleRateLimit, 1)
	f.wantLimited(t, "after")
}

// errLost stands for a connection that was lost while its transaction committed.
var errLost = errors.New("the connection was lost")

// losingStore loses the connection of its next transaction once that has begun to commit,
// which goes on in the database.
type losingStore struct {
	*clockedStore

	landed chan error
}

// InTx returns errLost once do is done, and says in landed what became of the transaction.
func (s *losingStore) InTx(ctx context.Context, do func(context.Context) error) error {
	done := make(chan struct{})
	go func() {
		s.landed <- s.clockedStore.InTx(context.WithoutCancel(ctx), func(ctx context.Context) error {
			defer close(done)
			return do(ctx)
		})
	}()
	<-done
	return errLost
}

// TestAnIntentThatLandsLateKeepsItsAttempt has the database take its time over the commit
// of an intent over the limit, whose connection is lost meanwhile, so that it seems to have
// failed. The attempt isn't given back before the commit has landed, so it still counts.
func TestAnIntentThatLandsLateKeepsItsAttempt(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.openWith(t, func(s *fiefs.RuleSpec) { s.MaxIntents = 1 })
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	f.exec(t, "CREATE FUNCTION execution.slow_commit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_advisory_xact_lock(4711); RETURN NULL; END $$",
		"CREATE CONSTRAINT TRIGGER slow_commit AFTER INSERT ON execution.intent DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION execution.slow_commit()")
	slow, err := f.pool.Begin(t.Context())
	noErr(t, "beginning", err)
	_, err = slow.Exec(t.Context(), "SELECT pg_advisory_xact_lock(4711)")
	noErr(t, "holding up the commit", err)

	losing := &losingStore{clockedStore: f.store, landed: make(chan error, 1)}
	losingLedger := executionapp.New(losing, executionpg.New(joined(f.pool)), &ruledSources{ledgerSources: f.sources, FiefRules: executionapp.NewFiefRules(f.store)}, f.fiefs, f.sources, f.outbox)
	s, failed := f.submission(t, "fief-1", "over", execution.SideBuy, 1), make(chan error, 1)
	go func() {
		_, err := losingLedger.Submit(t.Context(), s)
		failed <- err
	}()
	// The commit waits, and what gives the attempt back waits for it.
	f.until(t, "SELECT count(*) = 2 FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'")
	noErr(t, "letting the commit land", slow.Commit(t.Context()))
	noErr(t, "committing", <-losing.landed)
	if err := <-failed; !errors.Is(err, errLost) {
		t.Errorf("the intent whose connection was lost: %v, want errLost", err)
	}
	f.wantRows(t, 2, 2, 1)
	f.wantLimited(t, "after")
}

// TestKillWaitsForNoFlood kills a fief whose agent sends from 8 places at once without a
// pause: the first kill suspends it and gives its order to cancel, in well under a second.
// It does so with 300,000 attempts and rejected intents stored, as before the flood was
// stopped, with a window that never fills and every intent rejected, and with intents that
// are malformed.
func TestKillWaitsForNoFlood(t *testing.T) {
	t.Parallel()
	const submitters, soon = 8, time.Second
	for name, tt := range map[string]struct {
		most, stored int
		change       func(*executionapp.Submission)
	}{
		"full tables": {most: 100, stored: 300_000, change: func(*executionapp.Submission) {}},
		"every intent rejected": {most: 1_000_000, change: func(s *executionapp.Submission) {
			s.Request.Instrument = ledger.Instrument{ISIN: s.Request.Instrument.ISIN, Symbol: "OTHER"}
		}},
		"malformed intents": {most: 100, change: func(s *executionapp.Submission) { s.Request.Quantity = quantity(0) }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newRuledFixture(t)
			f.openWith(t, func(s *fiefs.RuleSpec) { s.MaxIntents = tt.most })
			f.place(t, "fief-1", "working", execution.SideBuy, 1)
			f.fillsTables(t, tt.stored)
			stop := f.floods(t, submitters, tt.change)
			begun := time.Now()
			out, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
			took := time.Since(begun)
			sent := stop()
			noErr(t, "killing", err)
			if took > soon {
				t.Errorf("the kill took %s under a flood of %d intents, want less than %s", took, sent, soon)
			}
			if state := f.get(t, "fief-1").Fief.State; state != fiefs.StateSuspended {
				t.Errorf("the fief is %s after the kill", state)
			}
			if orders := out["fief-1"].Cancel; len(orders) != 1 || orders[0].Intent != "working" {
				t.Errorf("the kill has %+v to cancel, want the one working order", orders)
			}
			t.Logf("the kill took %s, with %d intents sent meanwhile", took, sent)
		})
	}
}

// fillsTables stores n intents of fief-1 that its rules rejected, each with its attempt.
func (f *ledgerFixture) fillsTables(t *testing.T, n int) {
	t.Helper()
	f.byHand = f.byHand || n > 0
	const each = " FROM generate_series(1, %d) n"
	at := "'" + f.at.Format(time.RFC3339) + "'::timestamptz"
	f.exec(t,
		fmt.Sprintf("INSERT INTO execution.attempt (fief_id, intent_id, attempted_at, over_limit) SELECT 'fief-1', 'old-' || n, "+at+", false"+each, n),
		fmt.Sprintf(`INSERT INTO execution.intent (intent_id, fief_id, origin, side, isin, symbol, units, limit_price, currency, thesis_version, state, route, submitted_at, changed_at, install_uid)
			SELECT 'old-' || n, 'fief-1', 'agent', 'buy', 'PLTEST000010', 'TESTA', 1, 100, 'PLN', 1, 'rejected', '', `+at+", "+at+", 'uid-one'"+each, n),
		fmt.Sprintf(`INSERT INTO execution.policy_decision (intent_id, outcome, rules, policy_version, decided_at)
			SELECT 'old-' || n, 'deny', '{allow-list}', 'rule-set-1', `+at+each, n))
}

// floods sends intents to fief-1, each as change leaves it, from so many places at once
// until the function it returns is called, which says how many were sent. Each place has
// sent one when floods returns.
func (f *ledgerFixture) floods(t *testing.T, places int, change func(*executionapp.Submission)) func() int {
	t.Helper()
	done, begun, sent := make(chan struct{}), make(chan struct{}, 2*places), make(chan int, places)
	template := f.submission(t, "fief-1", "flood", execution.SideBuy, 1)
	change(template)
	for place := range places {
		go func() { sent <- f.keepsSending(t, template, place, begun, done) }()
	}
	for range places {
		<-begun
	}
	return func() int {
		close(done)
		total := 0
		for range places {
			total += <-sent
		}
		return total
	}
}

// keepsSending sends template under one new ID after another until done is closed, and returns how
// often. It says so in begun once it has sent the first.
func (f *ledgerFixture) keepsSending(t *testing.T, template *executionapp.Submission, place int, begun chan<- struct{}, done <-chan struct{}) int {
	t.Helper()
	s := *template
	for n := 0; ; n++ {
		if n == 1 {
			begun <- struct{}{}
		}
		select {
		case <-done:
			return n
		default:
		}
		s.Request.ID = execution.IntentID(fmt.Sprintf("flood-%d-%d", place, n))
		_, err := f.ledger.Submit(t.Context(), &s)
		if err != nil && executionapp.ForAgent(s.Request.ID, nil, err).Code == executionapp.AgentFailed {
			t.Errorf("an intent of the flood: %v, want an answer its agent can be told", err)
			begun <- struct{}{}
			return n
		}
	}
}

// TestRefusedIntentsAreCounted counts what isn't taken by the code its agent is told, and
// nothing else of it.
func TestRefusedIntentsAreCounted(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.openWith(t, func(s *fiefs.RuleSpec) { s.MaxIntents = 1 })
	reader := sdkmetric.NewManualReader()
	counted, err := newIntentRefusals(f.ledger, sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)).Meter("test"))
	noErr(t, "the metric", err)
	for _, id := range []string{"buy-1", "over", "limited-1", "limited-2", "buy-1"} {
		if _, err := counted.Submit(t.Context(), f.submission(t, "fief-1", id, execution.SideBuy, 1)); err != nil && id == "over" {
			t.Errorf("the first over the limit: %v, want it taken and rejected", err)
		}
	}
	byCode := refusedByCode(t, reader)
	if len(byCode) != 2 || byCode["rate_limited"] != 2 || byCode["id_taken"] != 1 {
		t.Errorf("the refusals counted are %v, want 2 rate_limited and 1 id_taken", byCode)
	}
}

// refusedByCode reads what the metric of refused intents counted, by code, and fails the
// test when it says anything else.
func refusedByCode(t *testing.T, reader *sdkmetric.ManualReader) map[string]int64 {
	t.Helper()
	var got metricdata.ResourceMetrics
	noErr(t, "collecting", reader.Collect(t.Context(), &got))
	if len(got.ScopeMetrics) != 1 || len(got.ScopeMetrics[0].Metrics) != 1 || got.ScopeMetrics[0].Metrics[0].Name != "openfief.intents.refused" {
		t.Fatalf("the metrics are %+v, want openfief.intents.refused", got.ScopeMetrics)
	}
	sum, ok := got.ScopeMetrics[0].Metrics[0].Data.(metricdata.Sum[int64])
	if !ok {
		t.Fatal("the metric is no counter")
	}
	out := map[string]int64{}
	for _, p := range sum.DataPoints {
		code, _ := p.Attributes.Value(attribute.Key("code"))
		if p.Attributes.Len() != 1 {
			t.Errorf("a refusal is counted with %v, want its code alone", p.Attributes)
		}
		out[code.AsString()] = p.Value
	}
	return out
}
