package main

import (
	"context"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// saleOpen opens fief-1 with a sale of the owner's that is open at the broker, as after
// the fief was halted.
func (f *gatewayFixture) saleOpen(t *testing.T) {
	t.Helper()
	f.holds(t)
	_, err := f.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	noErr(t, "selling", f.sellAll(t))
	noErr(t, "placing", f.gateway.PlaceOrders(t.Context()))
	f.wantBroker(t, 2, 1)
}

// TestCrashAfterAKillIsRecordedLosesNoSale has the core die once a kill is recorded and
// before it is stored that the owner's open sale is to be cancelled: another core cancels
// it, once. A kill the owner cleared before that leaves it alone.
func TestCrashAfterAKillIsRecordedLosesNoSale(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		kill func(*testing.T, *gatewayFixture)
		open int
	}{
		"before it looked for sales": {kill: func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			_, err := f.replica.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"})
			noErr(t, "killing", err)
		}},
		"before it stored the cancel": {kill: func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			f.gatewayStore.fail("Request")
			f.conn.FaultNextCancel(brokertest.LoseRequest, brokertest.LoseRequest)
			f.wantUnfinished(t)
			f.conn.ClearFaults()
		}},
		"and it was cleared": {kill: func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			_, err := f.replica.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"})
			noErr(t, "killing", err)
			noErr(t, "clearing", f.clear(t, fiefsapp.Scope{Agent: "agent-1"}, newApproval()))
		}, open: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.saleOpen(t)
			tt.kill(t, f)
			f.wantBroker(t, 2, 1)
			f.replica = f.newReplica(t)
			f.tryFor(t, 10*time.Second)
			f.wantBroker(t, 2, tt.open)
		})
	}
}

// TestSaleConfirmedBeforeAnotherCoreGoesOnStays has a kill's sales be left to another
// core, and the owner confirm a sale before that runs.
func TestSaleConfirmedBeforeAnotherCoreGoesOnStays(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	_, err := f.replica.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"})
	noErr(t, "killing", err)
	noErr(t, "selling", f.sellAll(t))
	f.replica = f.newReplica(t)
	f.tryFor(t, 10*time.Second)
	f.wantBroker(t, 2, 1)
	if n := onlyInt(t, f, "SELECT count(*) FROM fiefs.kill_step WHERE step = 'sales'"); n != 1 {
		t.Errorf("the sales of %d kills are seen to, want 1", n)
	}
}

// TestKillWaitsForNoSale has the list of the owner's sales hang: the kill is recorded
// and its fief stopped all the same, at once.
func TestKillWaitsForNoSale(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.gatewayStore.hang("Working")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	killed := make(chan struct{})
	go func() {
		defer close(killed)
		if _, err := f.gateway.Kill(ctx, fiefsapp.Scope{}); err == nil {
			t.Error("the kill says nothing of what hangs")
		}
	}()
	if !f.within(t, time.Second, "SELECT EXISTS (SELECT FROM fiefs.kill) AND NOT EXISTS (SELECT FROM fiefs.fief WHERE state = 'active')") {
		t.Error("the kill waits for the list of the owner's sales")
	}
	cancel()
	<-killed
}

// TestRepeatedKillCancelsASaleConfirmedSince has the owner sell after a kill, and kill
// again.
func TestRepeatedKillCancelsASaleConfirmedSince(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.holds(t)
	noErr(t, "killing", f.halts()["kill"](t.Context()))
	noErr(t, "selling", f.sellAll(t))
	f.run(t)
	f.wantBroker(t, 2, 1)
	noErr(t, "killing again", f.halts()["kill"](t.Context()))
	f.wantBroker(t, 2, 0)
	f.run(t)
	if got := f.state(t, string(execution.IntentID("bought"))); got != "routed reconciled 10" {
		t.Errorf("the units bought are %q, want them kept", got)
	}
}
