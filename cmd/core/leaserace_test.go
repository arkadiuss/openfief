package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// leaseChange is a change of fief-1 that takes room or authority away from its agent, or gives a
// suspended one both back. suspended starts it on a fief that is suspended and short of a fee.
type leaseChange struct {
	suspended bool
	do        func(t *testing.T, f *ledgerFixture) func(context.Context) error
	// state is the fief's afterwards when the change came first.
	state fiefs.State
}

func leaseChanges() map[string]leaseChange {
	return map[string]leaseChange{
		"lowering the lease": {state: fiefs.StateActive, do: func(t *testing.T, f *ledgerFixture) func(context.Context) error {
			t.Helper()
			to, err := fiefs.NewLease(zloty(t, "500"))
			noErr(t, "the lower lease", err)
			return func(ctx context.Context) error { return f.fiefs.ChangeLease(ctx, "fief-1", to, newApproval()) }
		}},
		"topping up": {suspended: true, state: fiefs.StateActive, do: func(t *testing.T, f *ledgerFixture) func(context.Context) error {
			t.Helper()
			by := &fiefs.Reactivation{Approval: newApproval(), TopUp: zloty(t, "52")}
			return func(ctx context.Context) error {
				_, err := f.ledger.Reapprove(ctx, "fief-1", by)
				return err //nolint:wrapcheck // the test reads the ledger's own error
			}
		}},
		"revoking": {state: fiefs.StateRevoked, do: func(_ *testing.T, f *ledgerFixture) func(context.Context) error {
			signed := revoking("fief-1")
			return func(ctx context.Context) error {
				_, err := f.ledger.Revoke(ctx, signed)
				return err //nolint:wrapcheck // as above
			}
		}},
		"closing": {state: fiefs.StateClosed, do: func(_ *testing.T, f *ledgerFixture) func(context.Context) error {
			return func(ctx context.Context) error { return f.fiefs.Close(ctx, "fief-1", ownerSessionID) }
		}},
	}
}

// TestALeaseChangedWhileAnIntentIsSubmitted holds the fief's row while a change and a submission
// of 1,000 PLN are under way, so that the two overlap for certain, in either order. Whichever goes
// first, the fief never takes more than its lease, and one that is revoked or closed has taken
// nothing. A suspended fief refuses a submission without waiting for the row, so a top-up has one
// order: the submission comes while the top-up waits.
func TestALeaseChangedWhileAnIntentIsSubmitted(t *testing.T) {
	t.Parallel()
	for name, change := range leaseChanges() {
		orders := []bool{true, false}
		if change.suspended {
			orders = orders[:1]
		}
		for _, changeFirst := range orders {
			t.Run(fmt.Sprintf("%s, change first %t", name, changeFirst), func(t *testing.T) {
				t.Parallel()
				raceLeaseChange(t, change, changeFirst)
			})
		}
	}
}

// raceLeaseChange runs one case of TestALeaseChangedWhileAnIntentIsSubmitted.
func raceLeaseChange(t *testing.T, change leaseChange, changeFirst bool) {
	t.Helper()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	if change.suspended {
		f.sellAt(t, "lost", "95")
		_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
		noErr(t, "suspending", err)
	}
	changing := change.do(t, f)
	buy := f.submission(t, "fief-1", "buy", execution.SideBuy, 10)

	var (
		changed, submitted error
		intent             execution.Intent
	)
	first := func() { changed = changing(t.Context()) }
	second := func() { intent, submitted = f.ledger.Submit(t.Context(), buy) }
	if !changeFirst {
		first, second = second, first
	}
	f.overlapOnTheFief(t, first, second, !change.suspended)

	// A submission that went second to a revocation or a closing finds the fief ended, and a
	// closing that went second finds the reservation.
	took := submitted == nil && intent.State != execution.StateRejected
	if want := !changeFirst && !change.suspended; took != want {
		t.Errorf("the intent took %t (%v, %s), want %t", took, submitted, intent.State, want)
	}
	f.leaseKept(t)
	checkEnded(t, f, change, changeFirst, changed)
}

// overlapOnTheFief holds fief-1's row, starts first and, once it waits for a lock, second, and
// lets the row go when second waits too, or, when it isn't one that waits, once it has returned.
func (f *ledgerFixture) overlapOnTheFief(t *testing.T, first, second func(), secondWaits bool) {
	t.Helper()
	held, err := f.pool.BeginTx(t.Context(), pgx.TxOptions{})
	noErr(t, "beginning", err)
	var wg sync.WaitGroup
	// The row is let go before the two are waited for, also when the test fails here.
	defer wg.Wait()
	defer func() {
		if left := held.Rollback(context.WithoutCancel(t.Context())); left != nil && !errors.Is(left, pgx.ErrTxClosed) {
			t.Errorf("letting the fief go: %v", left)
		}
	}()
	_, err = held.Exec(t.Context(), "SELECT FROM fiefs.fief WHERE fief_id = 'fief-1' FOR UPDATE")
	noErr(t, "holding the fief", err)
	const waiting = "SELECT count(*) >= %d FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'"
	wg.Go(first)
	f.until(t, fmt.Sprintf(waiting, 1))
	if secondWaits {
		wg.Go(second)
		f.until(t, fmt.Sprintf(waiting, 2))
	} else {
		second()
	}
	noErr(t, "letting the fief go", held.Rollback(t.Context()))
}

// leaseKept fails t when fief-1 uses more than its lease.
func (f *ledgerFixture) leaseKept(t *testing.T) {
	t.Helper()
	budget := f.get(t, "fief-1").Fief.Budget
	used, lease := budget.Used(), budget.Lease().Amount()
	if used.Amount().Cmp(lease.Amount()) > 0 {
		t.Errorf("the fief uses %s of a lease of %s", used.Amount(), lease.Amount())
	}
}

// checkEnded checks what became of the change and of the fief: a change that came first is made,
// and a fief that is revoked or closed has taken nothing.
func checkEnded(t *testing.T, f *ledgerFixture, change leaseChange, changeFirst bool, changed error) {
	t.Helper()
	state := f.get(t, "fief-1").Fief.State
	// An intent that came first keeps the lease from being lowered under it and the fief from
	// being closed; a top-up and a revocation are made either way.
	refused := !changeFirst && (change.state == fiefs.StateClosed || !change.suspended && change.state == fiefs.StateActive)
	if (changed != nil) != refused {
		t.Errorf("the change: %v, want refused %t", changed, refused)
	}
	want := change.state
	if refused {
		want = fiefs.StateActive
	}
	if state != want {
		t.Errorf("the fief is %s, want %s", state, want)
	}
	if state != fiefs.StateRevoked && state != fiefs.StateClosed {
		return
	}
	open := one[int](t, f, `SELECT (SELECT count(*) FROM fiefs.reservation WHERE fief_id = 'fief-1' AND released_at IS NULL)::int
		+ (SELECT count(*) FROM execution.intent WHERE fief_id = 'fief-1' AND state NOT IN ('released', 'rejected'))::int`)
	if open != 0 {
		t.Errorf("the fief is %s with %d reservations or intents open", state, open)
	}
}
