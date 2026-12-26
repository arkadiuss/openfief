package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// A kill cancels the orders of agents and leaves the owner's own sales working, whenever
// they were confirmed and whatever fails.

// halted opens fief-1 with holdings and suspends it, so that the owner can sell them, and
// lets the agent of fief-2 have an order open.
func (f *gatewayFixture) halted(t *testing.T) {
	t.Helper()
	f.holds(t)
	f.trading(t, "fief-2")
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "buy-2", execution.SideBuy, 1)))
	_, err := f.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
}

// saleOpen has the owner sell what fief-1 holds, and the sale open at the broker.
func (f *gatewayFixture) saleOpen(t *testing.T) {
	t.Helper()
	noErr(t, "selling", f.sellAll(t))
	noErr(t, "placing", f.gateway.PlaceOrders(t.Context()))
}

// killedAll kills the agent and returns what the kill did, with its error.
func (f *gatewayFixture) killedAll(t *testing.T) (executionapp.Killed, error) {
	t.Helper()
	return f.gateway.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID) //nolint:wrapcheck // the test reads the gateway's own error
}

// wantOnlySale runs the core and another one, kills again and has the owner clear the
// kill, and checks after each that the sale is the only order open at the broker.
func (f *gatewayFixture) wantOnlySale(t *testing.T) {
	t.Helper()
	f.gatewayStore.fail()
	f.gatewayStore.hang()
	f.fiefStore.refusing, f.fiefStore.passing = nil, nil
	f.conn.Land()
	for _, then := range []struct {
		what string
		do   func()
	}{
		{"running", func() { f.tryFor(t, 30*time.Second) }},
		{"another core", func() { f.replica = f.newReplica(t); f.tryFor(t, 30*time.Second) }},
		{"killing again", func() {
			out, err := f.killedAll(t)
			noErr(t, "killing again", err)
			f.wantSales(t, &out, f.openSale())
			f.run(t)
		}},
		{"clearing the kill", func() {
			noErr(t, "clearing", f.clear(t, fiefsapp.Scope{Agent: "agent-1"}, newApproval()))
			f.run(t)
		}},
	} {
		then.do()
		if open := f.broker.OpenOrders(); len(open) != 1 || open[0].Side != execution.SideSell {
			t.Fatalf("after %s the broker has %d orders open, want the owner's sale alone", then.what, len(open))
		}
	}
}

// openSale returns the name of the owner's sale open at the broker, empty for none.
func (f *gatewayFixture) openSale() execution.BrokerOrderID {
	open := f.broker.OpenOrders()
	for i := range open {
		if open[i].Side == execution.SideSell {
			return open[i].Order.BrokerID
		}
	}
	return ""
}

// wantSales checks that the kill returned the sale of fief-1 alone, under the name the
// broker knows it by, empty for one it has yet to take.
func (f *gatewayFixture) wantSales(t *testing.T, out *executionapp.Killed, broker execution.BrokerOrderID) {
	t.Helper()
	if len(out.Sales) != 1 {
		t.Fatalf("the kill lists the sales %+v, want one", out.Sales)
	}
	if s := &out.Sales[0]; s.Fief != "fief-1" || s.Intent == "" || s.Broker != broker {
		t.Errorf("the kill lists the sale %+v, want fief-1's, the broker's %q", s, broker)
	}
	if slices.ContainsFunc(out.Fiefs["fief-1"].Cancel, func(o executionapp.OpenOrder) bool { return o.Intent == out.Sales[0].Intent }) {
		t.Error("the owner's sale is among the orders to cancel")
	}
}

// TestKillLeavesTheOwnersOpenSale kills with the owner's sale confirmed, sent without an
// answer, open, or filled in part: it stays, and the kill returns it.
func TestKillLeavesTheOwnersOpenSale(t *testing.T) {
	t.Parallel()
	for name, sell := range map[string]func(*testing.T, *gatewayFixture){
		"confirmed": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			noErr(t, "selling", f.sellAll(t))
		},
		"on its way": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			noErr(t, "selling", f.sellAll(t))
			f.conn.FaultNext(brokertest.DelayRequest)
			if err := f.gateway.PlaceOrders(t.Context()); !errors.Is(err, brokertest.ErrLost) {
				t.Fatalf("placing: %v, want the lost answer", err)
			}
		},
		"open": func(t *testing.T, f *gatewayFixture) { t.Helper(); f.saleOpen(t) },
		"filled in part": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			f.saleOpen(t)
			f.brokerFills(t, f.openSale(), 4)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.halted(t)
			sell(t, f)
			broker := f.openSale()
			out, err := f.killedAll(t)
			noErr(t, "killing", err)
			f.wantSales(t, &out, broker)
			f.wantOnlySale(t)
			f.want(t, "buy-2", "released cancelled 0")
		})
	}
}

// TestKillLeavesASaleConfirmedWhileItRuns has the owner confirm the sale and the broker
// take it at each point of a kill: once it is recorded, while it waits for the changes
// under way, while it lists the orders and while it asks the broker.
func TestKillLeavesASaleConfirmedWhileItRuns(t *testing.T) {
	t.Parallel()
	for name, at := range map[string]func(f *gatewayFixture, sell func()){
		"before the barrier": func(f *gatewayFixture, sell func()) {
			f.fiefStore.passing = func(fiefsapp.Scope) { sell() }
		},
		"while it lists the orders": func(f *gatewayFixture, sell func()) { f.gatewayStore.once("Working", sell) },
		"while it asks the broker":  func(f *gatewayFixture, sell func()) { f.conn.BeforeOpenOrders = sell },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.halted(t)
			// Another core takes the sale: this one is busy with the kill.
			other, sold := f.newReplica(t), false
			at(f, func() {
				if !sold {
					sold = true
					noErr(t, "selling", f.sellAll(t))
					noErr(t, "placing", other.gateway.PlaceOrders(t.Context()))
				}
			})
			out, err := f.killedAll(t)
			noErr(t, "killing", err)
			f.conn.BeforeOpenOrders = nil
			if !sold {
				t.Fatal("the kill never came to where the owner sells")
			}
			// The ledger may have been read before: the broker lists it all the same.
			if len(out.Sales) != 1 || out.Sales[0].Broker != f.openSale() {
				t.Errorf("the kill lists the sales %+v, want the one the broker has open", out.Sales)
			}
			f.wantOnlySale(t)
		})
	}
}

// TestKillThatFailsLeavesTheOwnersSale has a kill not be recorded, not list the orders,
// not store a cancel or the whole database hang, with the owner's sale confirmed before
// or after it: nothing that goes on with the kill touches it.
func TestKillThatFailsLeavesTheOwnersSale(t *testing.T) {
	t.Parallel()
	for name, broken := range map[string]func(*gatewayFixture){
		"it can't be recorded":        func(f *gatewayFixture) { f.fiefStore.refusing = errOutboxDown },
		"the orders can't be listed":  func(f *gatewayFixture) { f.gatewayStore.fail("Working") },
		"a cancel can't be stored":    func(f *gatewayFixture) { f.gatewayStore.fail("Request") },
		"the store hangs":             func(f *gatewayFixture) { f.gatewayStore.hang("Working", "Request") },
		"the cancels are lost, twice": func(f *gatewayFixture) { f.conn.FaultNextCancel(brokertest.LoseRequest, brokertest.LoseRequest) },
	} {
		for when, before := range map[string]bool{"sold before": true, "sold after": false} {
			t.Run(name+", "+when, func(t *testing.T) {
				t.Parallel()
				f := newGatewayFixture(t)
				f.halted(t)
				if before {
					f.saleOpen(t)
				}
				broken(f)
				f.killFails(t, before)
				f.wantOnlySale(t)
			})
		}
	}
}

// killFails kills and checks that it says so when something of it fails, and that it lists
// the sale that is open, if one is. The owner sells after it otherwise.
func (f *gatewayFixture) killFails(t *testing.T, open bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	out, err := f.gateway.Kill(ctx, fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
	if err == nil {
		t.Error("the kill says nothing of what fails")
	}
	if open {
		f.wantSales(t, &out, f.openSale())
		return
	}
	noErr(t, "selling", f.sellAll(t))
}

// TestKillListsTheSalesWithoutTheLedger kills with no database: the sale the broker has
// open is returned by its reference, and stays.
func TestKillListsTheSalesWithoutTheLedger(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.halted(t)
	f.saleOpen(t)
	f.closePools()
	out, err := f.killedAll(t)
	if !errors.Is(err, fiefsapp.ErrKillUnrecorded) {
		t.Errorf("killing: %v, want ErrKillUnrecorded", err)
	}
	if len(out.Sales) != 1 || !out.Sales[0].Ref.OwnersSale() || out.Sales[0].Broker != f.openSale() {
		t.Errorf("the kill lists the sales %+v, want the one the broker has open", out.Sales)
	}
}

// TestCoreThatDiesInAKillLeavesTheOwnersSale has the core die once the kill is recorded
// and another go on with it.
func TestCoreThatDiesInAKillLeavesTheOwnersSale(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.halted(t)
	f.saleOpen(t)
	f.byHand = true
	if _, err := f.fiefStore.RecordKill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}); err != nil {
		t.Fatalf("recording the kill: %v", err)
	}
	f.replica = f.newReplica(t)
	f.tryFor(t, 30*time.Second)
	f.wantFief(t, "fief-2", fiefs.StateSuspended, fiefs.SuspensionKill)
	f.wantOnlySale(t)
}
