package main

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// approvedChange is a change that the owner approves, with one asked otherwise.
type approvedChange struct {
	do, other func(ctx context.Context, t *testing.T, f *ledgerFixture, id fiefs.ID, by fiefs.Approval) error
	// undo is a later change that the repeated one must not undo.
	undo func(t *testing.T, f *ledgerFixture)
}

// leaseTo changes a lease to amount PLN.
func leaseTo(amount string) func(context.Context, *testing.T, *ledgerFixture, fiefs.ID, fiefs.Approval) error {
	return func(ctx context.Context, t *testing.T, f *ledgerFixture, id fiefs.ID, by fiefs.Approval) error {
		t.Helper()
		l, err := fiefs.NewLease(zloty(t, amount))
		noErr(t, "the lease", err)
		return f.fiefs.ChangeLease(ctx, id, l, by)
	}
}

// modeTo changes a mode.
func modeTo(to fiefs.Mode) func(context.Context, *testing.T, *ledgerFixture, fiefs.ID, fiefs.Approval) error {
	return func(ctx context.Context, _ *testing.T, f *ledgerFixture, id fiefs.ID, by fiefs.Approval) error {
		_, err := f.ledger.ChangeMode(ctx, id, to, fiefs.ConnectionTrading, by)
		return err //nolint:wrapcheck // the test reads the use case's own error
	}
}

// limitTo changes a drawdown limit.
func limitTo(percent int64) func(context.Context, *testing.T, *ledgerFixture, fiefs.ID, fiefs.Approval) error {
	return func(ctx context.Context, _ *testing.T, f *ledgerFixture, id fiefs.ID, by fiefs.Approval) error {
		_, _, err := f.ledger.ChangeSettings(ctx, id, &fiefs.Settings{Gains: fiefs.GainsSweep, DrawdownLimit: kernel.NewDecimal(percent, 0)}, by)
		return err //nolint:wrapcheck // the test reads the use case's own error
	}
}

// reapproveIn suspends an active fief and reapproves it in a mode.
func reapproveIn(mode fiefs.Mode) func(context.Context, *testing.T, *ledgerFixture, fiefs.ID, fiefs.Approval) error {
	return func(ctx context.Context, _ *testing.T, f *ledgerFixture, id fiefs.ID, by fiefs.Approval) error {
		_, err := f.ledger.Reapprove(ctx, id, &fiefs.Reactivation{Account: fiefs.ConnectionTrading, Approval: by, Mode: mode})
		return err //nolint:wrapcheck // the test reads the use case's own error
	}
}

func approvedChanges() map[string]approvedChange {
	suspend := func(t *testing.T, f *ledgerFixture) {
		t.Helper()
		_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
		noErr(t, "suspending", err)
	}
	return map[string]approvedChange{
		"lease": {do: leaseTo("6000"), other: leaseTo("7000"), undo: func(t *testing.T, f *ledgerFixture) {
			t.Helper()
			noErr(t, "lowering the lease", leaseTo("4000")(t.Context(), t, f, "fief-1", newApproval()))
		}},
		"mode": {do: modeTo(fiefs.ModeAutotrade), other: modeTo(fiefs.ModeApproveEach), undo: func(t *testing.T, f *ledgerFixture) {
			t.Helper()
			noErr(t, "lowering the mode", modeTo(fiefs.ModeDraftOnly)(t.Context(), t, f, "fief-1", ""))
		}},
		"settings": {do: limitTo(30), other: limitTo(40), undo: func(t *testing.T, f *ledgerFixture) {
			t.Helper()
			noErr(t, "narrowing the limit", limitTo(20)(t.Context(), t, f, "fief-1", ""))
		}},
		"reactivation": {do: reapproveIn(fiefs.ModeAutotrade), other: reapproveIn(fiefs.ModeApproveEach), undo: suspend},
	}
}

// TestApprovalOfAChangeIsUsedOnce makes each change the owner approves, undoes it
// and makes it again on the same approval: nothing changes, and once it is undone the
// repeat says so. Another change, or the
// same of another fief, on that approval is refused (D-276).
func TestApprovalOfAChangeIsUsedOnce(t *testing.T) {
	t.Parallel()
	for name, tt := range approvedChanges() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
				f.open(t, id, "5000", fiefs.ModeApproveEach)
				if name == "reactivation" {
					_, err := f.ledger.Suspend(t.Context(), id, fiefs.SuspensionReconciliation)
					noErr(t, "suspending", err)
				}
			}
			tt.wantUsedOnce(t, f)
		})
	}
}

// wantUsedOnce makes the change of fief-1 on one approval, and tries that approval
// again for each thing it can't be used for.
func (c *approvedChange) wantUsedOnce(t *testing.T, f *ledgerFixture) {
	t.Helper()
	by := newApproval()
	noErr(t, "changing", c.do(t.Context(), t, f, "fief-1", by))
	noErr(t, "changing again while it holds", c.do(t.Context(), t, f, "fief-1", by))
	c.undo(t, f)
	before := f.everything(t)
	if err := c.do(t.Context(), t, f, "fief-1", by); !errors.Is(err, fiefsapp.ErrApprovalSpent) {
		t.Errorf("the same change on the approval once it is undone: %v, want ErrApprovalSpent", err)
	}
	if err := c.other(t.Context(), t, f, "fief-1", by); !errors.Is(err, fiefsapp.ErrApprovalUsed) {
		t.Errorf("another change on the approval: %v, want ErrApprovalUsed", err)
	}
	if err := c.do(t.Context(), t, f, "fief-2", by); !errors.Is(err, fiefsapp.ErrApprovalUsed) {
		t.Errorf("another fief's change on the approval: %v, want ErrApprovalUsed", err)
	}
	if diff := cmp.Diff(before, f.everything(t)); diff != "" {
		t.Errorf("a used approval changed something (-before +after):\n%s", diff)
	}
}

// TestVoidedApprovalIsNotUsedAgain approves a fief on the approval that a kill
// voided: the fief stays proposed, which the repeat says, also once it is approved on
// another one, and other terms on it are refused.
func TestVoidedApprovalIsNotUsedAgain(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.propose(t, "fief-1", "5000")
	old := terms(fiefs.ModeAutotrade)
	for range 2 {
		noErr(t, "approving", f.fiefs.Approve(t.Context(), "fief-1", old))
	}
	_, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{})
	noErr(t, "killing", err)
	noErr(t, "clearing", f.clear(t, fiefsapp.Scope{}, newApproval()))
	if err = f.fiefs.Approve(t.Context(), "fief-1", old); !errors.Is(err, fiefsapp.ErrApprovalSpent) {
		t.Errorf("approving again on the voided approval: %v, want ErrApprovalSpent", err)
	}
	f.wantVoided(t, "fief-1", fiefs.VoidingKill)
	noErr(t, "approving anew", f.fiefs.Approve(t.Context(), "fief-1", terms(fiefs.ModeDraftOnly)))
	if err = f.fiefs.Approve(t.Context(), "fief-1", old); !errors.Is(err, fiefsapp.ErrApprovalSpent) {
		t.Errorf("approving again on the voided approval after another: %v, want ErrApprovalSpent", err)
	}
	if got := f.get(t, "fief-1").Fief.Mode; got != fiefs.ModeDraftOnly {
		t.Errorf("the voided approval left the mode %s, want that of the newer one", got)
	}
	old.DrawdownLimit = kernel.NewDecimal(50, 0)
	if err = f.fiefs.Approve(t.Context(), "fief-1", old); !errors.Is(err, fiefsapp.ErrApprovalUsed) {
		t.Errorf("approving other terms on it: %v, want ErrApprovalUsed", err)
	}
}

// TestRepeatedReactivationTellsItsRest checks that a reactivation asked for again
// says what of its top-up stayed in the sleeve, as the first time.
func TestRepeatedReactivationTellsItsRest(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.sellAt(t, "lost", "95")
	_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	r := &fiefs.Reactivation{Account: fiefs.ConnectionTrading, Approval: newApproval(), TopUp: zloty(t, "100")}
	for n := range 2 {
		rest, err := f.ledger.Reapprove(t.Context(), "fief-1", r)
		noErr(t, "reapproving", err)
		if !rest.Equal(zloty(t, "48")) {
			t.Errorf("call %d didn't say that 48 PLN of the top-up stayed", n)
		}
	}
}

// TestApprovalRacedForIsUsedOnce changes two fiefs' leases at once on one approval,
// and approves two intents on another: the schema lets one of each through.
func TestApprovalRacedForIsUsedOnce(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ids := []fiefs.ID{"fief-1", "fief-2"}
	for _, id := range ids {
		f.open(t, id, "5000", fiefs.ModeApproveEach)
		f.submit(t, id, string(id)+"-buy", execution.SideBuy, 1)
	}
	lease, intent := newApproval(), newApproval()
	leases, intents := make([]error, len(ids)), make([]error, len(ids))
	atOnce(len(ids), func(i int) {
		leases[i] = leaseTo("4000")(t.Context(), t, f, ids[i], lease)
		_, intents[i] = f.ledger.Approve(t.Context(), execution.IntentID(ids[i]+"-buy"), intent)
	})
	if n := succeeded(t, leases, fiefsapp.ErrApprovalUsed); n != 1 {
		t.Errorf("%d leases changed on one approval, want 1", n)
	}
	if n := succeeded(t, intents, fiefsapp.ErrApprovalUsed); n != 1 {
		t.Errorf("%d intents were routed on one approval, want 1", n)
	}
	if n := one[int](t, f, "SELECT count(*) FROM execution.intent WHERE state = 'routed'"); n != 1 {
		t.Errorf("%d intents are routed, want 1", n)
	}
}
