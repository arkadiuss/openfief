package main

import (
	"errors"
	"testing"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// withoutManualOrders returns the fixture's fiefs of a core that doesn't serve the orders placed by hand.
func (f *ledgerFixture) withoutManualOrders() *fiefsapp.Fiefs {
	return fiefsapp.New(f.store, fixtureSleeveCash(f.sources), f.sources, f.sources, executionpg.New(joined(f.pool)), f.sources, f.outbox).
		WithAgentSwitch(f.sources).WithAgentInstalls(f.sources).WithAgentEvals(f.sources).WithFeeRules(f.sources)
}

// TestManualModeNotServed checks that a core that doesn't serve the orders placed by hand gives no
// fief manual mode (D-291): not when the owner is asked which account it takes, not at its approval,
// by a change of its mode, or as it becomes active again. The refusal is a rule the owner reads of,
// and changes nothing. A fief that has the mode already keeps it, and leaves it.
func TestManualModeNotServed(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	bare := f.withoutManualOrders()
	ledger := executionapp.New(f.store, executionpg.New(joined(f.pool)), f.sources, bare, f.sources, f.outbox)
	refused := func(doing string, err error) {
		t.Helper()
		if rule, denies := fiefsapp.RefusalOf(err); !errors.Is(err, fiefsapp.ErrManualNotServed) || !denies || rule != (fiefsapp.Refusal{Rule: "manual_mode"}) {
			t.Errorf("%s = %v (%v), want ErrManualNotServed by the rule manual_mode", doing, err, rule)
		}
	}
	has := func(id fiefs.ID, state fiefs.State, mode fiefs.Mode) {
		t.Helper()
		if got := f.get(t, id).Fief; got.State != state || got.Mode != mode {
			t.Fatalf("%s is %s in mode %q, want %s in %q", id, got.State, got.Mode, state, mode)
		}
	}

	f.propose(t, "fief-1", "5000")
	_, err := bare.AccountFor(t.Context(), "fief-1", fiefs.ModeManual)
	refused("asking for its account", err)
	refused("approving", bare.Approve(t.Context(), "fief-1", terms(fiefs.ModeManual)))
	has("fief-1", fiefs.StateProposed, "")
	noErr(t, "approving to draft only", bare.Approve(t.Context(), "fief-1", terms(fiefs.ModeDraftOnly)))

	// The other was opened by a core that served the mode.
	f.open(t, "fief-2", "5000", fiefs.ModeManual)
	_, err = ledger.ChangeMode(t.Context(), "fief-2", fiefs.ModeManual, "")
	noErr(t, "leaving the mode as it is", err)
	_, err = ledger.Suspend(t.Context(), "fief-2", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	_, err = ledger.Reapprove(t.Context(), "fief-2", &fiefs.Reactivation{Approval: newApproval()})
	refused("making it active again", err)
	has("fief-2", fiefs.StateSuspended, fiefs.ModeManual)
	_, err = ledger.Reapprove(t.Context(), "fief-2", &fiefs.Reactivation{Approval: newApproval(), Mode: fiefs.ModeDraftOnly})
	noErr(t, "making it active again to draft only", err)
	_, err = ledger.ChangeMode(t.Context(), "fief-2", fiefs.ModeManual, newApproval())
	refused("raising it to manual", err)
	has("fief-2", fiefs.StateActive, fiefs.ModeDraftOnly)

	offers := func(by *fiefsapp.Fiefs) bool {
		return (&fiefChanges{asking: &fiefsapp.Asking{}, trading: &trading{fiefs: by}}).ServesManual()
	}
	if offers(bare) || !offers(bare.WithManualOrders()) || (&fiefChanges{}).ServesManual() {
		t.Error("a form offers manual mode where the core doesn't serve it, or doesn't where it does")
	}
}
