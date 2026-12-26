package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
)

// TestServeRunsTheGateway starts the core with --trading=simulated on a database that the
// demo is loaded into afterwards: the loop compares the account for agents by itself.
func TestServeRunsTheGateway(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	c, _, pool := startCoreWith(t, dsn, func(cfg *serveConfig) {
		cfg.Trading.Mode = tradingSimulated
		cfg.offerApprovals()
		noErr(t, "the trading's pools", cfg.Trading.open(t.Context(), dsn))
		t.Cleanup(cfg.Trading.Pools.Close)
	})
	noErr(t, "the account", c.deps.ledger.SaveAccount(t.Context(), ledger.Account{ID: demo.AgentsAccount, Institution: "simulated", Name: "Demo agents"}))
	markDemo(t, pool, "1", "2026-10-28")
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		compared, err := executionpg.New(joined(pool)).LastCompared(ctx, []ledger.AccountID{demo.AgentsAccount})
		noErr(t, "the comparisons", err)
		if len(compared) == 1 && !compared[0].Complete.IsZero() {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("the account was never compared")
		case <-tick.C:
		}
	}
	select {
	case <-c.tradingDone:
		t.Error("the loop ended while the core runs")
	default:
	}
}

// TestTheGatewayStopsWithTheCore ends the loop's context: it returns, so that shutdown can
// close the connections.
func TestTheGatewayStopsWithTheCore(t *testing.T) {
	t.Parallel()
	b := buildTradingOn(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		b.run(ctx, quiet())
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("the loop went on")
	}
}

// TestOwnerIsToldOfOrdersNobodyWatches starts a core without the trading connection while an
// order is open at the broker, and one whose placing wasn't answered: it starts, and says so
// in its log and to the owner, until it has the connection again.
func TestOwnerIsToldOfOrdersNobodyWatches(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.holds(t)
	log := &bytes.Buffer{}
	warned := func() string {
		log.Reset()
		warnOfOpenOrders(t.Context(), executionpg.New(joined(f.pool)), slog.New(slog.NewTextHandler(log, nil)))
		return log.String()
	}
	if got := warned(); got != "" {
		t.Errorf("with every order over the log says %q", got)
	}
	f.placed(t, "open", execution.SideBuy, 1)
	f.routed(t, "fief-1", "never-sent", execution.SideBuy, 1)
	f.wantOpen(t)
	if got := warned(); !strings.Contains(got, "orders=1 accounts=1") {
		t.Errorf("the log says %q, want one order", got)
	}
	f.notices = noticesOf(t, f.ledgerFixture, nil, noTroubles{}, f.clock.now)
	says(t, f.wantOpen(t, "orders-unwatched account-1"), "orders-unwatched account-1", "An order of this account may still be open at the broker")
	f.notices = noticesOf(t, f.ledgerFixture, f.tradingAccounts(), noTroubles{}, f.clock.now)
	f.wantOpen(t)
}

// TestAFailureThatGoesOnIsLoggedOnce has the same failure each second for ten minutes, and
// another among them.
func TestAFailureThatGoesOnIsLoggedOnce(t *testing.T) {
	t.Parallel()
	log, at := &bytes.Buffer{}, time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	quiet := newQuietFailures(slog.New(slog.NewTextHandler(log, nil)), func() time.Time { return at })
	for i := range 600 {
		quiet.failed(t.Context(), "the gateway failed", errors.Join(errors.New("order of 5,000 PLN"), executionapp.ErrUnavailable)) //nolint:err113 // a text no log may have
		if i == 300 {
			quiet.failed(t.Context(), "the gateway failed", context.DeadlineExceeded)
		}
		at = at.Add(time.Second)
	}
	if got := strings.Count(log.String(), "level=WARN"); got != 3 {
		t.Errorf("%d lines, want 3:\n%s", got, log)
	}
	// A demo without the account for agents.
	quiet.failed(t.Context(), "the gateway failed", fmt.Errorf("reading: %w: demo-agents", ledgerapp.ErrUnknownAccount))
	if !strings.Contains(log.String(), `why="unknown account"`) {
		t.Errorf("the log doesn't say that the ledger lacks the account:\n%s", log)
	}
	if strings.Contains(log.String(), "PLN") {
		t.Errorf("the log has the failure's text:\n%s", log)
	}
}
