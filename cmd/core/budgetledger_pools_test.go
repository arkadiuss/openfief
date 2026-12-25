package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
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
			// One that asked for the kills before may still be taken, or find the fief stopped.
			if _, err := f.ledger.Submit(t.Context(), subs[i]); err != nil && !errors.Is(err, fiefsapp.ErrKilled) && !errors.Is(err, fiefs.ErrNotActive) {
				t.Errorf("submitting %s: %v, want it taken or refused", subs[i].Request.ID, err)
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
	out, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID)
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

// TestKillIsRecordedBehindOtherKills takes every connection that kills stop fiefs on,
// as kills that wait for stuck fiefs do: another kill is recorded all the same, so
// nothing trades in its scope, and stops its fief once there is a connection.
func TestKillIsRecordedBehindOtherKills(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	taken := make([]*pgxpool.Conn, stoppingConns)
	for n := range taken {
		conn, err := f.kills.stopping.Acquire(t.Context())
		noErr(t, "taking a connection", err)
		taken[n] = conn
	}
	letGo := sync.OnceFunc(func() {
		for _, conn := range taken {
			conn.Release()
		}
	})
	defer letGo()
	done := make(chan error, 1)
	go func() {
		_, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID)
		done <- err
	}()
	f.until(t, "SELECT EXISTS (SELECT FROM fiefs.kill)")
	if _, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1)); !errors.Is(err, fiefsapp.ErrKilled) {
		t.Errorf("submitting once the kill is recorded: %v, want ErrKilled", err)
	}
	letGo()
	noErr(t, "killing", <-done)
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateSuspended {
		t.Errorf("the fief is %s, want it suspended", got)
	}
}

// TestKillsOfAScopeShareTheWork kills everything many times while the first kill is at
// work: each has its own record, one more round serves all the others, each caller is
// told every fief, and all the kills are finished.
func TestKillsOfAScopeShareTheWork(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "a", "5000", fiefs.ModeAutotrade)
	f.open(t, "b", "5000", fiefs.ModeAutotrade)
	const kills = 8
	var (
		rounds  atomic.Int32
		started = make(chan struct{})
		release = make(chan struct{})
		first   = make(chan error, 1)
	)
	f.store.passing = func(fiefsapp.Scope) {
		if rounds.Add(1) == 1 {
			close(started)
			<-release
		}
	}
	kill := func(ctx context.Context) error {
		out, err := f.ledger.Kill(ctx, fiefsapp.Scope{}, ownerSessionID)
		if err == nil && (out["a"].Fief != fiefs.StateSuspended || out["b"].Fief != fiefs.StateSuspended) {
			err = fmt.Errorf("it was told %+v, want both fiefs suspended", out) //nolint:err113 // the test prints it
		}
		return err
	}
	go func() { first <- kill(t.Context()) }()
	<-started
	errs := make([]error, kills-1)
	later := make(chan struct{})
	go func() {
		defer close(later)
		atOnce(len(errs), func(n int) { errs[n] = kill(t.Context()) })
	}()
	f.until(t, fmt.Sprintf("SELECT count(*) = %d FROM fiefs.kill", kills))
	close(release)
	noErr(t, "killing first", <-first)
	<-later
	noErr(t, "killing meanwhile", errors.Join(errs...))
	// A kill may be recorded and not have asked yet when the first is over.
	if n := rounds.Load(); n < 2 || n > 3 {
		t.Errorf("%d rounds of work for %d kills, want one after the first's", n, kills)
	}
	standing, err := f.fiefs.Kills(t.Context())
	noErr(t, "listing the kills", err)
	if n := len(slices.DeleteFunc(standing, func(k fiefsapp.StandingKill) bool { return !k.Finished })); n != kills {
		t.Errorf("%d kills are finished, want all %d", n, kills)
	}
}

// TestKillsThatShareAbandonedWorkFail has the work that three kills share panic, and the
// one that does it recover: none of them is told that the scope is stopped, and the
// kills stay unfinished until they are resumed.
func TestKillsThatShareAbandonedWorkFail(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "a", "5000", fiefs.ModeAutotrade)
	const kills = 3
	var (
		rounds  atomic.Int32
		started = make(chan struct{})
		release = make(chan struct{})
		first   = make(chan error, 1)
	)
	f.store.passing = func(fiefsapp.Scope) {
		if rounds.Add(1) > 1 {
			panic("the work ends here")
		}
		close(started)
		<-release
	}
	scope := fiefsapp.Scope{Agent: "agent-1"}
	go func() {
		_, err := f.ledger.Kill(t.Context(), scope, ownerSessionID)
		first <- err
	}()
	<-started
	var (
		errs      [kills]error
		recovered [kills]bool
		later     = make(chan struct{})
	)
	go func() {
		defer close(later)
		atOnce(kills, func(n int) {
			defer func() { recovered[n] = recover() != nil }()
			_, errs[n] = f.ledger.Kill(t.Context(), scope, ownerSessionID)
		})
	}()
	f.until(t, fmt.Sprintf("SELECT count(*) = %d FROM fiefs.kill", kills+1))
	close(release)
	noErr(t, "killing first", <-first)
	<-later
	for n, err := range errs {
		if err == nil && !recovered[n] {
			t.Errorf("kill %d was told that the scope is stopped, though the work was abandoned", n)
		}
	}
	f.store.passing = nil
	noErr(t, "resuming", f.ledger.ResumeKills(t.Context(), func(fiefs.ID, executionapp.Outcome) {}))
	standing, err := f.fiefs.Kills(t.Context())
	noErr(t, "listing the kills", err)
	if n := len(slices.DeleteFunc(standing, func(k fiefsapp.StandingKill) bool { return !k.Finished })); n != kills+1 {
		t.Errorf("%d kills are finished once resumed, want all %d", n, kills+1)
	}
}

// TestKillsOfOtherScopesDontWaitForEachOther holds one agent's kill up: another
// agent's is done meanwhile.
func TestKillsOfOtherScopesDontWaitForEachOther(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	started, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	f.store.passing = func(s fiefsapp.Scope) {
		if s.Agent == "agent-1" {
			close(started)
			<-release
		}
	}
	go func() {
		_, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
		done <- err
	}()
	<-started
	_, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-2"}, ownerSessionID)
	noErr(t, "killing another agent", err)
	close(release)
	noErr(t, "killing the first", <-done)
}

// TestUnrecordedKillSaysOnlyThat checks that a kill that can't be recorded says so,
// though the scope has another one, standing, which can't be finished either.
func TestUnrecordedKillSaysOnlyThat(t *testing.T) {
	t.Parallel()
	f := newLedgerFixtureOf(t, func(cfg *pgxpool.Config) { cfg.ConnConfig.RuntimeParams["lock_timeout"] = "1min" })
	f.open(t, "stuck", "5000", fiefs.ModeAutotrade)
	letGo := f.holdRow(t, "stuck")
	defer letGo()
	f.store.refusing = errOutboxDown
	_, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID)
	if !errors.Is(err, fiefsapp.ErrKillUnrecorded) || errors.Is(err, fiefsapp.ErrBusy) || errors.Is(err, fiefsapp.ErrKillUnfinished) {
		t.Errorf("the kill: %v, want ErrKillUnrecorded alone", err)
	}
}

// TestSettingsThatWaitForAValueAreNotInvalid narrows the drawdown limit while the fief
// can't be valued: the error says that and not that the settings are wrong, and what is
// wrong with settings is told alone.
func TestSettingsThatWaitForAValueAreNotInvalid(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.sources.down = "value"
	for percent, want := range map[int64]error{15: fiefsapp.ErrFlowUnvalued, 30: fiefs.ErrApprovalNeeded, 0: fiefs.ErrInvalidFief} {
		_, _, err := f.ledger.ChangeSettings(t.Context(), "fief-1", &fiefs.Settings{Gains: fiefs.GainsSweep, DrawdownLimit: kernel.NewDecimal(percent, 0)}, "")
		for _, one := range []error{fiefsapp.ErrFlowUnvalued, fiefs.ErrApprovalNeeded, fiefs.ErrInvalidFief, fiefs.ErrInvalidAmount} {
			if errors.Is(err, one) != errors.Is(want, one) {
				t.Errorf("a limit of %d percent: %v, want %q alone", percent, err, want)
			}
		}
	}
}
