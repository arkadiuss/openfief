package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// fewConns is how many connections the core's pool has on a small machine.
const fewConns = 4

// takeEveryConnection holds the fief's row, and has submissions for it wait until
// no connection is left. It returns what lets go of the row and waits for them.
func (f *ledgerFixture) takeEveryConnection(t *testing.T, id fiefs.ID) func() {
	t.Helper()
	letGo := f.holdRow(t, id)
	subs := make([]*executionapp.Submission, fewConns)
	for i := range subs {
		subs[i] = f.submission(t, id, fmt.Sprintf("queued-%d", i), execution.SideBuy, 1)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		atOnce(len(subs), func(i int) {
			// One that asked for the kills before may still be taken: the kill waits for it.
			if _, err := f.ledger.Submit(t.Context(), subs[i]); err != nil && !errors.Is(err, fiefsapp.ErrKilled) {
				t.Errorf("submitting %s: %v, want it taken or ErrKilled", subs[i].Request.ID, err)
			}
		})
	}()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for f.pool.Stat().AcquiredConns() < fewConns {
		select {
		case <-tick.C:
		case <-done:
			t.Fatal("the submissions ended with a connection left")
		}
	}
	return func() {
		letGo()
		<-done
	}
}

// TestKillIsRecordedWithThePoolFull kills everything while submissions wait for one
// fief on every connection of the core's pool: the kill is recorded, the other fief
// is stopped within the kill's own time, and it is finished once the fief is free.
func TestKillIsRecordedWithThePoolFull(t *testing.T) {
	t.Parallel()
	f := newLedgerFixtureOf(t, func(cfg *pgxpool.Config) {
		cfg.MaxConns = fewConns
		// So that none of them gives up while the kill runs.
		cfg.ConnConfig.RuntimeParams["lock_timeout"] = "1min"
	})
	f.open(t, "a-stuck", "5000", fiefs.ModeAutotrade)
	f.open(t, "b-free", "5000", fiefs.ModeAutotrade)
	letGo := f.takeEveryConnection(t, "a-stuck")
	out, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{})
	if err == nil || out["b-free"].Fief != fiefs.StateSuspended || out["a-stuck"].Fief != "" {
		t.Errorf("the kill: %v, and left %+v, want the free fief suspended and the stuck one told", err, out)
	}
	letGo()
	f.wantUnfinished(t, fiefsapp.Scope{})
	noErr(t, "resuming", f.resume(t.Context()))
	if got := f.get(t, "a-stuck").Fief.State; got != fiefs.StateSuspended {
		t.Errorf("the stuck fief is %s once it is free, want it suspended", got)
	}
	if n := one[int](t, f, "SELECT count(*) FROM execution.intent WHERE state = 'reserved'"); n != 0 {
		t.Errorf("%d intents are still reserved once the kill is finished", n)
	}
}

// TestChangeWaitsForALockOnlySoLong checks that a change gives its connection back
// when the fief it needs stays held, and is told that it may try again.
func TestChangeWaitsForALockOnlySoLong(t *testing.T) {
	t.Parallel()
	f := newLedgerFixtureOf(t, func(cfg *pgxpool.Config) { cfg.ConnConfig.RuntimeParams["lock_timeout"] = "100ms" })
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	letGo := f.holdRow(t, "fief-1")
	if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1)); !errors.Is(err, fiefsapp.ErrBusy) {
		t.Errorf("submitting for a fief that is held: %v, want ErrBusy", err)
	}
	if err := f.fiefs.Approve(t.Context(), "fief-1", terms(fiefs.ModeAutotrade)); !errors.Is(err, fiefsapp.ErrBusy) {
		t.Errorf("approving a fief that is held: %v, want ErrBusy", err)
	}
	letGo()
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
}

// TestChangeSetsItsOwnLockTimeout checks how long a change waits for a lock when
// the connection says nothing of it, also after a step of its own in a savepoint.
func TestChangeSetsItsOwnLockTimeout(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	noErr(t, "reading the timeout", f.store.InTx(t.Context(), func(ctx context.Context) error {
		if err := f.store.InTx(ctx, func(context.Context) error { return nil }); err != nil {
			return err //nolint:wrapcheck // the test reads it
		}
		var got string
		err := joined(f.pool).QueryRow(ctx, "SELECT current_setting('lock_timeout')").Scan(&got)
		if got != "10s" {
			t.Errorf("a change waits %s for a lock, want 10s", got)
		}
		return err //nolint:wrapcheck // the test reads it
	}))
}
