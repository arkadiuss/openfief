package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// holdRow holds the fief's row, as a statement that hangs does, until the function
// it returns is called.
func (f *ledgerFixture) holdRow(t *testing.T, id fiefs.ID) func() {
	t.Helper()
	tx, err := f.pool.Begin(t.Context())
	noErr(t, "opening a transaction", err)
	_, err = tx.Exec(t.Context(), "SELECT FROM fiefs.fief WHERE fief_id = $1 FOR UPDATE", string(id))
	noErr(t, "holding the row", err)
	letGo := func() {
		if err := tx.Rollback(context.WithoutCancel(t.Context())); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			t.Errorf("letting go of the row: %v", err)
		}
	}
	t.Cleanup(letGo)
	return letGo
}

// wantUnfinished checks that the kill of the scope stands, isn't finished and
// can't be cleared.
func (f *ledgerFixture) wantUnfinished(t *testing.T, scope fiefsapp.Scope) {
	t.Helper()
	if k := f.newest(t, scope); k.ID == 0 || k.Finished {
		t.Errorf("the kill is %+v, want it standing and unfinished", k)
	}
	if err := f.clear(t, scope, newApproval()); !errors.Is(err, fiefsapp.ErrKillUnfinished) {
		t.Errorf("clearing an unfinished kill: %v, want ErrKillUnfinished", err)
	}
}

// TestStuckFiefHoldsUpNoOther kills while another transaction holds one fief's row
// and the caller's time is over at once: the other fief is stopped, the kill stands
// for both, and going on with it once the row is free, in three replicas at once,
// finishes it.
func TestStuckFiefHoldsUpNoOther(t *testing.T) {
	t.Parallel()
	for _, scope := range killScopes() {
		t.Run(kindOf(scope), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "a-stuck", "5000", fiefs.ModeAutotrade)
			waiting := f.submit(t, "a-stuck", "waiting", execution.SideBuy, 1)
			f.open(t, "b-free", "5000", fiefs.ModeAutotrade)
			letGo := f.holdRow(t, "a-stuck")
			ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
			defer cancel()
			out, err := f.ledger.Kill(ctx, scope, ownerSessionID)
			if err == nil || out["a-stuck"].Fief != "" || out["b-free"].Fief != fiefs.StateSuspended {
				t.Errorf("the kill: %v, and left %+v, want the free fief suspended and the stuck one told", err, out)
			}
			soon, stop := context.WithTimeout(t.Context(), time.Minute)
			defer stop()
			if _, err = f.ledger.Route(soon, waiting.ID); !errors.Is(err, fiefsapp.ErrKilled) {
				t.Errorf("routing in the stuck fief: %v, want ErrKilled", err)
			}
			f.wantUnfinished(t, scope)
			letGo()
			errs := make([]error, 3)
			atOnce(len(errs), func(i int) { errs[i] = f.resume(t.Context()) })
			noErr(t, "resuming", errors.Join(errs...))
			if got := f.get(t, "a-stuck").Fief.State; got != fiefs.StateSuspended {
				t.Errorf("resumed, the kill left the stuck fief %s", got)
			}
			noErr(t, "clearing", f.clear(t, scope, newApproval()))
		})
	}
}

// TestChangeThatMissedTheKillIsCaught holds open a change that read that no kill
// stood, until the kill has given up waiting for it. The kill stopped the other
// fief, and a fill was booked meanwhile. The change then commits what the kill never
// saw: the kill isn't finished, the fief can't be used, and going on with the kill
// stops it.
func TestChangeThatMissedTheKillIsCaught(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"approve", "activate", "reapprove"} {
		for _, scope := range killScopes() {
			t.Run(name+"/"+kindOf(scope), func(t *testing.T) {
				t.Parallel()
				change := authorities()[name]
				change.wantMissedAndCaught(t, scope)
			})
		}
	}
}

// wantMissedAndCaught holds the change open until a kill of the scope gave up.
func (a *authority) wantMissedAndCaught(t *testing.T, scope fiefsapp.Scope) {
	t.Helper()
	f := newLedgerFixture(t)
	f.open(t, "other", "5000", fiefs.ModeAutotrade)
	placed := f.place(t, "other", "other-buy", execution.SideBuy, 2)
	a.before(t, f)
	var killed, filled error
	err := f.holding(t, a.event, func(ctx context.Context) error { return a.do(ctx, t, f) }, func(ctx context.Context) {
		done := make(chan struct{})
		go func() { defer close(done); _, killed = f.ledger.Kill(ctx, scope, ownerSessionID) }()
		if !f.waits(ctx, t, done) {
			t.Error("the kill didn't wait for the change under way")
		}
		_, filled = f.fill(t, placed, f.fillOf(t, "exec-1", 1)) //nolint:contextcheck // the test's own context is as good
		select {
		case <-done:
			t.Error("the fill waited until the kill was over")
		default:
		}
		<-done
	}, untilDone)
	noErr(t, "the change", err)
	noErr(t, "filling while the kill waited", filled)
	if killed == nil {
		t.Error("the kill says it is done with a change still under way")
	}
	f.wantCaught(t, scope)
}

// wantCaught checks that fief-1 has authority it can't use, and loses it when the
// kill goes on.
func (f *ledgerFixture) wantCaught(t *testing.T, scope fiefsapp.Scope) {
	t.Helper()
	if got := f.get(t, "other").Fief.State; got != fiefs.StateSuspended {
		t.Errorf("the other fief is %s, want it suspended", got)
	}
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateActive && got != fiefs.StateApproved {
		t.Fatalf("the change left the fief %s, so nothing was missed", got)
	}
	if err := authorities()["submit"].do(t.Context(), t, f); !errors.Is(err, fiefsapp.ErrKilled) {
		t.Errorf("submitting to the fief: %v, want ErrKilled", err)
	}
	f.wantUnfinished(t, scope)
	noErr(t, "resuming", f.resume(t.Context()))
	f.wantKilled(t)
	noErr(t, "clearing", f.clear(t, scope, newApproval()))
}

// TestSlowReplicaLeavesAFiefApprovedAgain goes on with a kill in one replica while
// another finishes it, the owner clears it and approves the second fief again: the
// slow one then leaves that fief active.
func TestSlowReplicaLeavesAFiefApprovedAgain(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "a", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.outbox.fails = "fief.suspend"
	if _, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID); !errors.Is(err, errOutboxDown) {
		t.Fatalf("killing with the outbox down: %v, want errOutboxDown", err)
	}
	f.outbox.fails = ""
	overtaken := false
	f.store.locking = func(id fiefs.ID) {
		if id != "fief-1" || overtaken {
			return
		}
		overtaken = true
		f.resumeAndReapprove(t, fiefsapp.Scope{})
	}
	noErr(t, "resuming", f.resume(t.Context()))
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateActive || !overtaken {
		t.Errorf("the slow replica left the fief %s, want it active as the owner approved it", got)
	}
}

// TestClearEndsOnlyTheKillTheOwnerSaw kills a scope that is killed already: a clear
// of the first doesn't end the second, one of the second ends both, and neither
// that one repeated nor its approval used again ends a third.
func TestClearEndsOnlyTheKillTheOwnerSaw(t *testing.T) {
	t.Parallel()
	for _, scope := range killScopes() {
		t.Run(kindOf(scope), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			kill := func() fiefsapp.KillID {
				_, err := f.ledger.Kill(t.Context(), scope, ownerSessionID)
				noErr(t, "killing", err)
				return f.newest(t, scope).ID
			}
			clearSeen := func(seen fiefsapp.KillID, by fiefs.Approval) error {
				return f.ledger.ClearKill(t.Context(), scope, seen, by)
			}
			first, by := kill(), newApproval()
			second := kill()
			if err := clearSeen(first, newApproval()); !errors.Is(err, fiefsapp.ErrKillChanged) || second == first {
				t.Errorf("clearing the first of two kills: %v, want ErrKillChanged", err)
			}
			noErr(t, "clearing the second", clearSeen(second, by))
			noErr(t, "waking after it", f.fiefs.CheckWake(t.Context(), "agent-1"))
			third := kill()
			for what, tt := range map[string]struct{ got, want error }{
				"repeating the clear under the third kill":    {clearSeen(second, by), fiefsapp.ErrApprovalSpent},
				"clearing a cleared kill on another approval": {clearSeen(second, newApproval()), fiefsapp.ErrKillChanged},
				"clearing the third on the second's approval": {clearSeen(third, by), fiefsapp.ErrApprovalUsed},
			} {
				if !errors.Is(tt.got, tt.want) {
					t.Errorf("%s: %v, want %v", what, tt.got, tt.want)
				}
			}
			if err := f.fiefs.CheckWake(t.Context(), "agent-1"); !errors.Is(err, fiefsapp.ErrKilled) {
				t.Errorf("waking under the third kill: %v, want ErrKilled", err)
			}
		})
	}
}

// TestReplicaThatListedAClearedKill has the owner clear a kill, and approve the
// fief again, once a slow replica listed it as unfinished and before it goes on:
// the fief stays active.
func TestReplicaThatListedAClearedKill(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.outbox.fails = "fief.suspend"
	if _, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID); !errors.Is(err, errOutboxDown) {
		t.Fatalf("killing with the outbox down: %v, want errOutboxDown", err)
	}
	f.outbox.fails = ""
	f.store.listed = func() { f.resumeAndReapprove(t, fiefsapp.Scope{}) }
	noErr(t, "resuming", f.resume(t.Context()))
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateActive || f.store.listed != nil {
		t.Errorf("the slow replica left the fief %s, want it active as the owner approved it", got)
	}
}

// TestClearLeavesAKillThatCameLate commits a kill after one with a higher ID, whose
// clear the owner signed without having seen it: the late one stands until it is
// cleared itself.
func TestClearLeavesAKillThatCameLate(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.byHand = true
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	late, err := f.pool.Begin(t.Context())
	noErr(t, "opening a transaction", err)
	t.Cleanup(func() {
		if undone := late.Rollback(context.WithoutCancel(t.Context())); undone != nil && !errors.Is(undone, pgx.ErrTxClosed) {
			t.Errorf("rolling back: %v", undone)
		}
	})
	_, err = late.Exec(t.Context(), "INSERT INTO fiefs.kill (scope, scope_id, at) VALUES ('global', '', now())")
	noErr(t, "recording the late kill", err)
	_, err = f.ledger.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID)
	noErr(t, "killing", err)
	seen := f.newest(t, fiefsapp.Scope{})
	noErr(t, "committing the late kill", late.Commit(t.Context()))
	noErr(t, "resuming", f.resume(t.Context()))
	noErr(t, "clearing the kill the owner saw", f.ledger.ClearKill(t.Context(), fiefsapp.Scope{}, seen.ID, newApproval()))
	left := f.newest(t, fiefsapp.Scope{})
	if err := f.fiefs.CheckWake(t.Context(), "agent-1"); !errors.Is(err, fiefsapp.ErrKilled) || left.ID == 0 || left.ID >= seen.ID {
		t.Errorf("waking after it: %v, with kill %d left of an earlier ID than %d, want ErrKilled by the late one", err, left.ID, seen.ID)
	}
	noErr(t, "clearing the late kill", f.clear(t, fiefsapp.Scope{}, newApproval()))
	noErr(t, "waking after both", f.fiefs.CheckWake(t.Context(), "agent-1"))
}

// until waits until the condition, a query of one boolean, holds in the database.
func (f *ledgerFixture) until(t *testing.T, condition string) {
	t.Helper()
	ctx, stop := context.WithTimeout(t.Context(), 10*time.Second)
	defer stop()
	for holds := false; !holds; {
		if err := f.pool.QueryRow(ctx, condition).Scan(&holds); err != nil {
			t.Errorf("waiting until %s: %v", condition, err)
			return
		}
	}
}

// TestSlowCallerHoldsUpNoFief has the caller take its time over the first fief a kill
// stopped: the second is stopped meanwhile. The kill returns once both were told, one
// after the other, though it is finished before.
func TestSlowCallerHoldsUpNoFief(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "a", "5000", fiefs.ModeAutotrade)
	f.open(t, "b", "5000", fiefs.ModeAutotrade)
	var (
		told     []fiefs.ID
		returned = make(chan error, 1)
		done     = make(chan struct{})
	)
	go func() {
		returned <- f.ledger.KillEach(t.Context(), fiefsapp.Scope{}, ownerSessionID, func(id fiefs.ID, _ executionapp.Outcome) {
			told = append(told, id)
			if id == "a" {
				f.until(t, "SELECT state = 'suspended' FROM fiefs.fief WHERE fief_id = 'b'")
				return
			}
			defer close(done)
			f.until(t, "SELECT EXISTS (SELECT FROM fiefs.kill_step WHERE step = 'finished')")
			select {
			case err := <-returned:
				t.Errorf("the kill returned with a fief still being told: %v", err)
				returned <- err
			case <-time.After(100 * time.Millisecond):
			}
		})
	}()
	<-done
	noErr(t, "killing", <-returned)
	if diff := cmp.Diff([]fiefs.ID{"a", "b"}, told); diff != "" {
		t.Errorf("the fiefs told (-want +got):\n%s", diff)
	}
}
