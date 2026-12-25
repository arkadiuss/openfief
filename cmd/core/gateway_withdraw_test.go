package main

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// An agent withdraws its intent at any point before it is filled.

// withdraw has the agent withdraw the intent.
func (f *gatewayFixture) withdraw(t *testing.T, id execution.IntentID) {
	t.Helper()
	noErr(t, "withdrawing", f.gateway.Cancel(t.Context(), "fief-1", id, execution.EventCancel))
}

// wantFree checks that fief-1 holds nothing and trades on.
func (f *gatewayFixture) wantFree(t *testing.T) {
	t.Helper()
	if got := f.usage(t, "fief-1"); got != "0 0 0 0" {
		t.Errorf("the usage is %s, want nothing", got)
	}
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
}

// TestAgentWithdrawsAnIntentThatIsNoOrderYet withdraws an intent that is reserved, that
// waits for the owner, and that is routed with no attempt at its order: its reservation
// is released at once, and no order is ever placed.
func TestAgentWithdrawsAnIntentThatIsNoOrderYet(t *testing.T) {
	t.Parallel()
	for state, tt := range map[string]struct {
		mode  fiefs.Mode
		route bool
		ends  string
	}{
		"reserved":          {fiefs.ModeAutotrade, false, "released"},
		"awaiting_approval": {fiefs.ModeApproveEach, false, "released"},
		"routed":            {fiefs.ModeAutotrade, true, "released cancelled 0"},
	} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.open(t, "fief-1", "5000", tt.mode)
			f.run(t)
			id := f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10).ID
			if tt.route {
				_, err := f.replica.ledger.Route(t.Context(), id)
				noErr(t, "routing", err)
			}
			f.want(t, "buy-1", state)
			f.withdraw(t, id)
			f.want(t, "buy-1", tt.ends)
			f.wantFree(t)
			if _, err := f.replica.ledger.Approve(t.Context(), id, newApproval()); !errors.Is(err, execution.ErrTransition) {
				t.Errorf("approving a withdrawn intent: %v, want ErrTransition", err)
			}
			f.withdraw(t, id)
			f.run(t)
			f.wantBroker(t, 0, 0)
			f.want(t, "buy-1", tt.ends)
		})
	}
}

// TestWithdrawalReleasesNothingWhileACallIsUnanswered withdraws an intent while nobody
// knows whether the broker has its order: the reservation stays held until the order is
// found and cancelled, or the broker has shown that it never took it.
func TestWithdrawalReleasesNothingWhileACallIsUnanswered(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		fault brokertest.Fault
		took  int
	}{
		"the request is lost": {brokertest.LoseRequest, 0},
		"the request is late": {brokertest.DelayRequest, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
			held := f.usage(t, "fief-1")
			f.placingFails(t, id, tt.fault)
			f.withdraw(t, id)
			f.run(t)
			f.run(t)
			f.want(t, "buy-1", "routed")
			if got := f.usage(t, "fief-1"); got != held {
				t.Errorf("the usage is %s while the call is unanswered, want %s as before", got, held)
			}
			f.conn.Land()
			f.clock.pass(past)
			f.run(t)
			f.run(t)
			f.wantBroker(t, tt.took, 0)
			f.want(t, "buy-1", "released cancelled 0")
			f.wantFree(t)
		})
	}
}

// TestWithdrawalFindsAnAttemptThatJustBegan has another core try to place the order once the
// withdrawal has found no attempt and before it holds the fief: it counts as unanswered.
func TestWithdrawalFindsAnAttemptThatJustBegan(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id, other := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10), f.newReplica(t)
	f.conn.FaultNext(brokertest.DelayRequest)
	f.fiefStore.locking = func(fiefs.ID) {
		f.fiefStore.locking = nil
		if err := other.gateway.Place(t.Context(), id); !errors.Is(err, brokertest.ErrLost) {
			t.Errorf("placing: %v, want the lost answer", err)
		}
	}
	f.withdraw(t, id)
	f.want(t, "buy-1", "routed")
	f.conn.Land()
	f.clock.pass(past)
	f.run(t)
	f.run(t)
	f.wantBroker(t, 1, 0)
	f.want(t, "buy-1", "released cancelled 0")
	f.wantFree(t)
}

// TestAgentWithdrawsAnOrderTheBrokerHas withdraws one whose acceptance is lost, one that
// works, one filled in part and one filled: what is unfilled is cancelled and released,
// what is filled stays.
func TestAgentWithdrawsAnOrderTheBrokerHas(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		lost   bool
		filled int64
		ends   string
	}{
		"its acceptance is lost": {lost: true, ends: "released cancelled 0"},
		"it works":               {ends: "released cancelled 0"},
		"it is filled in part":   {filled: 4, ends: "routed committed 4"},
		"it is filled":           {filled: 10, ends: "routed committed 10"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
			if tt.lost {
				f.placingFails(t, id, brokertest.LoseReply)
			} else {
				noErr(t, "placing", f.gateway.Place(t.Context(), id))
			}
			if tt.filled > 0 {
				f.brokerFills(t, f.onlyOrder(t, ref("fief-1", "buy-1")), tt.filled)
			}
			f.withdraw(t, id)
			f.wantBroker(t, 1, 0)
			f.run(t)
			f.withdraw(t, id)
			f.run(t)
			f.want(t, "buy-1", tt.ends)
			r := f.get(t, "fief-1")
			if u := r.Fief.Budget.Usage(); !u.Reserved.IsZero() {
				t.Errorf("%s is still reserved, want nothing", u.Reserved)
			}
			if got := r.Fief.Budget.Holdings()[f.in]; !got.Equal(quantity(tt.filled)) {
				t.Errorf("the fief holds %s units, want %d", got, tt.filled)
			}
		})
	}
}

// TestAgentWithdrawsWhileTheIntentGoesOn withdraws at the same time as the owner approves
// the intent and the order is placed, by other cores: no order stays open, and nothing
// stays reserved.
func TestAgentWithdrawsWhileTheIntentGoesOn(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	f.run(t)
	other := f.newReplica(t)
	for n := range 10 {
		id := f.submit(t, "fief-1", fmt.Sprintf("buy-%d", n), execution.SideBuy, 1).ID
		var all sync.WaitGroup
		all.Go(func() {
			// The withdrawal may come first: then there is nothing to approve or place.
			if _, err := other.ledger.Approve(t.Context(), id, newApproval()); err == nil {
				noErr(t, "placing", other.gateway.Place(t.Context(), id))
			} else if !errors.Is(err, execution.ErrTransition) {
				t.Errorf("approving: %v, want ErrTransition", err)
			}
		})
		all.Go(func() {
			if err := f.gateway.Cancel(t.Context(), "fief-1", id, execution.EventCancel); err != nil {
				t.Errorf("withdrawing: %v", err)
			}
		})
		all.Wait()
		f.run(t)
	}
	f.run(t)
	f.wantBroker(t, f.conn.Placed(), 0)
	f.wantFree(t)
}

// TestAgentCantWithdrawWhatIsntItsOwn refuses the withdrawal of the owner's sale, and of
// an order that the owner placed by hand, also when they did so meanwhile.
func TestAgentCantWithdrawWhatIsntItsOwn(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.halted(t)
	f.saleOpen(t)
	sale := execution.IntentID(one[string](t, f.ledgerFixture, "SELECT intent_id FROM execution.intent WHERE origin = 'sell_all'"))
	if err := f.gateway.Cancel(t.Context(), "fief-1", sale, execution.EventCancel); !errors.Is(err, executionapp.ErrOwnersSale) {
		t.Errorf("withdrawing the owner's sale: %v, want ErrOwnersSale", err)
	}
	f.run(t)
	if f.openSale() == "" {
		t.Error("the owner's sale is cancelled")
	}
	f.open(t, "fief-3", "1000", fiefs.ModeApproveEach)
	f.run(t)
	id := f.submit(t, "fief-3", "waits", execution.SideBuy, 1).ID
	f.fiefStore.locking = func(fiefs.ID) {
		f.fiefStore.locking, f.byHand = nil, true
		f.exec(t, "UPDATE execution.intent SET state = 'routed', route = 'by_hand' WHERE intent_id = 'waits'")
	}
	for _, event := range []execution.Event{execution.EventCancel, execution.EventCancel, execution.EventExpire} {
		if err := f.gateway.Cancel(t.Context(), "fief-3", id, event); !errors.Is(err, executionapp.ErrNoConnection) {
			t.Errorf("the %s of an order placed by hand: %v, want ErrNoConnection", event, err)
		}
	}
	f.want(t, "waits", "routed")
}
