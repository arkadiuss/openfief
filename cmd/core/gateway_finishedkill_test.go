package main

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// TestCrashAfterAFinishedKillLosesNoOrder finishes a kill, a suspension and a revoke in
// a core that dies before it cancels anything: another core cancels the order all the
// same, also once the owner has cleared the kill.
func TestCrashAfterAFinishedKillLosesNoOrder(t *testing.T) {
	t.Parallel()
	for name, halt := range map[string]func(*testing.T, *gatewayFixture) error{
		"killed": func(t *testing.T, f *gatewayFixture) error {
			t.Helper()
			_, err := f.replica.ledger.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID)
			return err //nolint:wrapcheck // the test reads the ledger's own error
		},
		"killed and cleared": func(t *testing.T, f *gatewayFixture) error {
			t.Helper()
			_, err := f.replica.ledger.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID)
			noErr(t, "killing", err)
			return f.clear(t, fiefsapp.Scope{}, newApproval())
		},
		"suspended": func(t *testing.T, f *gatewayFixture) error {
			t.Helper()
			_, err := f.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
			return err //nolint:wrapcheck // the test reads the ledger's own error
		},
		"revoked": func(t *testing.T, f *gatewayFixture) error {
			t.Helper()
			_, err := f.replica.ledger.Revoke(t.Context(), "fief-1", ownerSessionID)
			return err //nolint:wrapcheck // the test reads the ledger's own error
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.placed(t, "buy-1", execution.SideBuy, 10)
			f.wantBroker(t, 1, 1)
			noErr(t, "stopping", halt(t, f)) // what it returned is lost with the core
			f.replica = f.newReplica(t)
			f.run(t)
			f.wantBroker(t, 1, 0)
			f.clock.pass(past)
			f.run(t)
			f.want(t, "buy-1", "released cancelled 0")
			f.wantNoCancelLeft(t)
		})
	}
}
