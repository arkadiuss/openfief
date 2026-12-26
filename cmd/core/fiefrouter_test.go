package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// marketFor has the market data for so many questions, and is down after them.
type marketFor struct {
	*ledgerSources

	mu   sync.Mutex
	left int
}

func (m *marketFor) Market(ctx context.Context, in ledger.Instrument) (executionapp.Market, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.left == 0 {
		return executionapp.Market{}, errSourceDown
	}
	m.left--
	return m.ledgerSources.Market(ctx, in)
}

// routerOf returns a router over the fixture's database, whose market data answers so many
// questions, and what it was told of.
func (f *ledgerFixture) routerOf(questions int) (*executionapp.Router, *marketFor, *[]string) {
	market := &marketFor{ledgerSources: f.sources, left: questions}
	intents := executionpg.New(joined(f.pool))
	var told []string
	return executionapp.NewRouter(executionapp.New(f.store, intents, market, f.fiefs, f.sources, f.outbox), func(_ context.Context, fief fiefs.ID, err error) {
		told = append(told, fmt.Sprintf("%s %t", fief, errors.Is(err, executionapp.ErrUnavailable)))
	}), market, &told
}

// state is the intent's.
func (f *ledgerFixture) state(t *testing.T, id string) string {
	t.Helper()
	return one[string](t, f, "SELECT state FROM execution.intent WHERE intent_id = $1", id)
}

// TestIntentIsRoutedOnceItIsSubmitted submits one intent in autotrade mode, one that a rule
// denies and one that awaits the owner.
func TestIntentIsRoutedOnceItIsSubmitted(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "5000", fiefs.ModeApproveEach)
	r, _, told := f.routerOf(9)
	for _, tt := range []struct {
		fief  fiefs.ID
		units int64
		want  execution.State
	}{
		{"fief-1", 2, execution.StateRouted},
		{"fief-1", 2000, execution.StateRejected},
		{"fief-2", 2, execution.StateAwaitingApproval},
	} {
		id := fmt.Sprintf("%s-%d", tt.fief, tt.units)
		got, err := r.Submit(t.Context(), f.submission(t, tt.fief, id, execution.SideBuy, tt.units))
		if err != nil || got.State != tt.want || f.state(t, id) != string(tt.want) {
			t.Errorf("%s is %s, %v; want %s", id, got.State, err, tt.want)
		}
	}
	noErr(t, "a round", r.RouteWaiting(t.Context()))
	if got := f.state(t, "fief-2-2"); got != string(execution.StateAwaitingApproval) || len(*told) != 0 {
		t.Errorf("the owner's intent is %s and the failures %v, want it waiting and none", got, *told)
	}
}

// TestIntentLeftReservedIsRoutedLater has the market data go away between the submission and
// the routing: the agent is told that its intent is reserved, and a round routes it when the
// data is back and its pause is over, which grows with each failure.
func TestIntentLeftReservedIsRoutedLater(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	r, market, told := f.routerOf(1)
	got, err := r.Submit(t.Context(), f.submission(t, "fief-1", "buy-1", execution.SideBuy, 2))
	if err != nil || got.State != execution.StateReserved || len(*told) != 1 || (*told)[0] != "fief-1 true" {
		t.Fatalf("the intent is %s, %v and the router told %v; want it reserved and one failure", got.State, err, *told)
	}
	round := func(after time.Duration, fails bool) {
		t.Helper()
		f.at = f.at.Add(after)
		if err := r.RouteWaiting(t.Context()); errors.Is(err, executionapp.ErrUnavailable) != fails {
			t.Errorf("the round after %s: %v, want a failure: %t", after, err, fails)
		}
	}
	round(0, true)
	round(9*time.Second, false) // it waits
	round(time.Second, true)
	market.left = 9
	round(19*time.Second, false)
	if state := f.state(t, "buy-1"); state != "reserved" {
		t.Errorf("before its pause is over the intent is %s, want it reserved", state)
	}
	round(time.Second, false)
	if state := f.state(t, "buy-1"); state != "routed" {
		t.Errorf("the intent is %s, want it routed", state)
	}
}

// TestRoundEndsWhatIsTooLate leaves two intents past the end of the fiefs' rules, one of them
// awaiting the owner: a round releases both with what they reserved, and routes neither.
func TestRoundEndsWhatIsTooLate(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "5000", fiefs.ModeApproveEach)
	for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
		s := f.submission(t, id, "of-"+string(id), execution.SideBuy, 2)
		s.ExpiresAt = f.at.Add(time.Hour)
		_, err := f.ledger.Submit(t.Context(), s)
		noErr(t, "submitting", err)
	}
	f.at = f.at.Add(time.Hour)
	r, _, _ := f.routerOf(9)
	noErr(t, "a round", r.RouteWaiting(t.Context()))
	for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
		if state, usage := f.state(t, "of-"+string(id)), f.usage(t, id); state != "released" || usage != "0 0 0 0" {
			t.Errorf("the intent of %s is %s with %s in use, want it released with nothing", id, state, usage)
		}
	}
}

// TestRoundEndsWhatIsPastItsScope has a fief's scope expire while an intent without an expiry
// of its own awaits the owner: a round leaves it until then, and releases it after.
func TestRoundEndsWhatIsPastItsScope(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	ends := f.awaiting(t)
	r := executionapp.NewRouter(f.ledger, func(context.Context, fiefs.ID, error) {})
	for _, tt := range []struct {
		at   time.Time
		want string
	}{{f.at, "awaiting_approval"}, {ends, "released"}} {
		f.at = tt.at
		noErr(t, "a round", r.RouteWaiting(t.Context()))
		if got := f.state(t, "agents"); got != tt.want {
			t.Errorf("at %s the intent is %s, want it %s", tt.at, got, tt.want)
		}
	}
}

// TestTwoReplicasRouteAnIntentOnce runs a round on eight replicas at once.
func TestTwoReplicasRouteAnIntentOnce(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
	f.submit(t, "fief-1", "buy-2", execution.SideBuy, 2)
	var wg sync.WaitGroup
	for range 8 {
		r, _, _ := f.routerOf(9)
		wg.Go(func() {
			if err := r.RouteWaiting(t.Context()); err != nil {
				t.Errorf("a round: %v", err)
			}
		})
	}
	wg.Wait()
	if n := f.intentEvents(t, "intent.routed"); n != 1 || f.state(t, "buy-1") != "routed" || f.state(t, "buy-2") != "routed" {
		t.Errorf("%d events say that buy-1 is routed, want one, and buy-2 routed too", n)
	}
}

// TestNoLogLineHasTheIntentsID has an agent name an intent by an ISIN and an amount and the
// market data go away before it is routed: the core's log names the fief and nothing of the
// intent (GR-12).
func TestNoLogLineHasTheIntentsID(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	log := &bytes.Buffer{}
	market := &marketFor{ledgerSources: f.sources, left: 1}
	r := executionapp.NewRouter(executionapp.New(f.store, executionpg.New(joined(f.pool)), market, f.fiefs, f.sources, f.outbox), unrouted(slog.New(slog.NewTextHandler(log, nil))))
	id := f.in.ISIN.String() + "-5000PLN"
	_, err := r.Submit(t.Context(), f.submission(t, "fief-1", id, execution.SideBuy, 2))
	noErr(t, "submitting", err)
	if got := log.String(); !strings.Contains(got, "fief=fief-1") || strings.Contains(got, f.in.ISIN.String()) || strings.Contains(got, "PLN") {
		t.Errorf("the log says %q, want the fief and nothing of the intent", got)
	}
}
