package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// What becomes of orders nobody can account for any more, and what the owner says of them
// (D-292).

// approveAgain has the owner approve the fief again, naming all that they settled and
// answered by hand.
func (f *gatewayFixture) approveAgain(t *testing.T, fief fiefs.ID) error {
	t.Helper()
	by, err := f.replica.ledger.ByHand(t.Context(), fief)
	noErr(t, "what was settled by hand", err)
	r := &fiefs.Reactivation{Approval: newApproval(), AnsweredFills: by.Fills}
	for _, id := range by.Orders {
		r.SettledOrders = append(r.SettledOrders, string(id))
	}
	_, err = f.replica.ledger.Reapprove(t.Context(), fief, r)
	return err //nolint:wrapcheck // the test reads the ledger's own error
}

// approveNaming checks that fief-1 can be approved again only by an approval that names
// just these orders, settled by the owner, and that the same one can be used again.
func (f *gatewayFixture) approveNaming(t *testing.T, orders ...string) {
	t.Helper()
	approve := func(by fiefs.Approval, named ...string) error {
		_, err := f.replica.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: by, SettledOrders: named})
		return err //nolint:wrapcheck // the test reads the ledger's own error
	}
	for _, wrong := range [][]string{nil, orders[1:], append([]string{"another"}, orders...), append([]string{orders[0]}, orders...)} {
		if err := approve(newApproval(), wrong...); !errors.Is(err, executionapp.ErrByHandNotNamed) {
			t.Errorf("approving the fief again, naming %q: %v, want ErrByHandNotNamed", wrong, err)
		}
	}
	by := newApproval()
	noErr(t, "approving the fief again", approve(by, orders...))
	noErr(t, "approving it once more by the same approval", approve(by, orders...))
	if err := approve(by); !errors.Is(err, fiefsapp.ErrApprovalUsed) {
		t.Errorf("approving without the orders by the same approval: %v, want ErrApprovalUsed", err)
	}
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.settled_by_owner WHERE approval_id = $1 AND session_id <> ''", string(by)); n != len(orders) {
		t.Errorf("the approval is stored with %d orders settled by the owner, want %d", n, len(orders))
	}
}

// forgotten has an order's request or its answer get lost, and the broker forget all that
// is done before anybody asks.
func (f *gatewayFixture) forgotten(t *testing.T, orders map[string]execution.Side, filled int64) {
	t.Helper()
	fault := brokertest.LoseRequest
	if filled > 0 {
		fault = brokertest.LoseReply
		f.conn.Lose(executionapp.EventAccepted, executionapp.EventFill, executionapp.EventCancelled)
	}
	for id, side := range orders {
		f.placingFails(t, f.routed(t, "fief-1", id, side, 5), fault)
		if filled > 0 {
			f.brokerFills(t, f.onlyOrder(t, ref("fief-1", id)), filled)
		}
	}
	f.clock.pass(time.Hour)
	f.conn.Cut(f.clock.now())
}

// buyAndSaleForgotten has nobody be able to say what became of a buy and a sale of 5
// units, each filled this far, for long enough that comparisons confirm it.
func (f *gatewayFixture) buyAndSaleForgotten(t *testing.T, filled int64) {
	t.Helper()
	f.holds(t)
	f.forgotten(t, map[string]execution.Side{"buy-1": execution.SideBuy, "sell-1": execution.SideSell}, filled)
	f.tryFor(t, 5*time.Minute)
}

// TestUnaccountedOrderSuspendsItsFiefAtOnce has nobody be able to say what became of an
// order: the run that finds that suspends the fief, and has its other order cancelled.
func TestUnaccountedOrderSuspendsItsFiefAtOnce(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	f.placed(t, "buy-1", execution.SideBuy, 1)
	f.forgotten(t, map[string]execution.Side{"buy-2": execution.SideBuy}, 0)
	f.wantBroker(t, 1, 1)
	f.run(t)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
	f.wantFief(t, "fief-2", fiefs.StateActive, "")
	f.wantBroker(t, 1, 0)
	f.want(t, "buy-2", "routed")
	f.wantEvents(t, "placement.unknown", 1)
	f.run(t)
	f.wantEvents(t, "placement.unknown", 1)
}

// TestUnaccountedOrdersAreSettledTogether has a buy and a sale of one instrument that
// nobody can account for: neither can be settled alone, and both can in one step, once
// the units and the cash of the account show that neither filled.
func TestUnaccountedOrdersAreSettledTogether(t *testing.T) {
	t.Parallel()
	for name, filled := range map[string]int64{"neither filled": 0, "both filled": 5} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.buyAndSaleForgotten(t, filled)
			for id, other := range map[execution.IntentID]string{"buy-1": "sell-1", "sell-1": "buy-1"} {
				if err := f.settle(t, id); !errors.Is(err, executionapp.ErrSettleTogether) || !strings.Contains(err.Error(), other) {
					t.Errorf("settling %s alone: %v, want ErrSettleTogether, naming %s", id, err, other)
				}
			}
			if filled > 0 {
				// The units are as before, and the two fees are gone.
				f.wantFillMissing(t, "buy-1", "sell-1")
				return
			}
			noErr(t, "settling both", f.settle(t, "sell-1", "buy-1", "sell-1"))
			f.want(t, "buy-1", "released cancelled 0")
			f.want(t, "sell-1", "released cancelled 0")
			f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
			f.approveNaming(t, "buy-1", "sell-1")
		})
	}
}

// TestOrdersAreSettledAllOrNone has one of two orders not be settled, since it is open or
// the storing of its end fails: the other isn't either.
func TestOrdersAreSettledAllOrNone(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.buyAndSaleForgotten(t, 0)
	// The second one's row can't be changed.
	f.sql(t, `
		CREATE FUNCTION refuse_sale() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'the sale can''t be stored'; END $$;
		CREATE TRIGGER refuse_sale BEFORE UPDATE ON execution.placement FOR EACH ROW WHEN (NEW.intent_id = 'sell-1') EXECUTE FUNCTION refuse_sale()`)
	if err := f.settle(t, "buy-1", "sell-1"); err == nil || !strings.Contains(err.Error(), "the sale can't be stored") {
		t.Errorf("settling: %v, want the end of the sale to fail", err)
	}
	f.want(t, "buy-1", "routed")
	f.want(t, "sell-1", "routed")
	if by, err := f.replica.ledger.ByHand(t.Context(), "fief-1"); err != nil || len(by.Orders) != 0 {
		t.Errorf("settled by hand are %q, %v, want none", by.Orders, err)
	}
	if slices.Contains(f.events(t, "fief-1"), "order.settled_by_owner") {
		t.Error("an event says that the owner settled one")
	}
}

// TestOnlyOrdersOfOneAccountAreSettledTogether has the owner name orders of two accounts.
func TestOnlyOrdersOfOneAccountAreSettledTogether(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.secondAccount(t)
	f.trading(t, "fief-0")
	f.trading(t, "fief-1")
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-0", "buy-0", execution.SideBuy, 1)))
	f.forgotten(t, map[string]execution.Side{"buy-1": execution.SideBuy}, 0)
	f.tryFor(t, 5*time.Minute)
	if err := f.settle(t, "buy-0", "buy-1"); !errors.Is(err, executionapp.ErrSettleApart) {
		t.Errorf("settling orders of two accounts: %v, want ErrSettleApart", err)
	}
	f.want(t, "buy-1", "routed")
	noErr(t, "settling one", f.settle(t, "buy-1"))
	noErr(t, "settling none", f.settle(t))
}

// TestSettlingWaitsForTheAccountToMatch has somebody trade directly and nobody report it:
// an order that never filled can't be settled until the account is what its ledger says.
func TestSettlingWaitsForTheAccountToMatch(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.forgotten(t, map[string]execution.Side{"buy-1": execution.SideBuy}, 0)
	f.ownerTrades(t, execution.SideBuy, 1)
	f.tryFor(t, 5*time.Minute)
	f.wantFillMissing(t, "buy-1")
	f.ownerTrades(t, execution.SideSell, 1)
	// The units are as they were, and the fees are gone.
	f.wantFillMissing(t, "buy-1")
}

// wantByHand fails the test unless just these orders of the fief are settled on the owner's
// word and wait for an approval to name them.
func (f *gatewayFixture) wantByHand(t *testing.T, fief fiefs.ID, want ...execution.IntentID) {
	t.Helper()
	if by, err := f.replica.ledger.ByHand(t.Context(), fief); err != nil || !slices.Equal(by.Orders, want) {
		t.Errorf("settled by hand of %s are %q, %v, want %q", fief, by.Orders, err, want)
	}
}

// cancelUnheard has the broker cancel the fief's order, whose cancel nobody hears of.
func (f *gatewayFixture) cancelUnheard(t *testing.T, fief fiefs.ID, id string) {
	t.Helper()
	f.conn.Lose(executionapp.EventCancelled)
	noErr(t, "cancelling at the broker", f.conn.Cancel(t.Context(), gatewayAccount, ref(fief, id)))
	f.conn.Lose()
}

// TestSettlingSuspendsAFiefThatIsStillActive has the suspension of a fief fail after a
// comparison found that nobody can account for its order, or that its fills are missing:
// the order isn't settled without it, and the fief is suspended in the same step.
func TestSettlingSuspendsAFiefThatIsStillActive(t *testing.T) {
	t.Parallel()
	for name, lose := range map[string]func(*testing.T, *gatewayFixture){
		"forgotten": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			f.cancelUnheard(t, "fief-1", "buy-1")
			f.conn.Cut(f.clock.now())
		},
		"fills missing": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			f.conn.OverReportNext(quantity(1))
			noErr(t, "cancelling", f.gateway.Cancel(t.Context(), "fief-1", "buy-1", execution.EventCancel))
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.placed(t, "buy-1", execution.SideBuy, 5)
			f.outbox.fails = "fief.suspend"
			lose(t, f)
			f.tryFor(t, 5*time.Minute)
			f.wantFief(t, "fief-1", fiefs.StateActive, "")
			was := f.state(t, "buy-1")
			if err := f.settle(t, "buy-1"); err == nil {
				t.Error("the order is settled though its fief can't be suspended")
			}
			f.want(t, "buy-1", was)
			f.wantByHand(t, "fief-1")
			f.outbox.fails = ""
			noErr(t, "settling", f.settle(t, "buy-1"))
			f.want(t, "buy-1", "released cancelled 0")
			f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionReconciliation)
			f.approveNaming(t, "buy-1")
		})
	}
}

// TestSettlingEndsAListedOrderByTheList has the owner settle an order that the broker's
// list shows cancelled together with one that nobody can account for: the first stays as it
// is while the second can't be settled, and then ends without the owner's word.
func TestSettlingEndsAListedOrderByTheList(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "a-listed", execution.SideBuy, 5)))
	f.unaccounted(t, "lost", execution.SideBuy, 5)
	f.tryFor(t, 4*time.Minute)
	f.ownerTrades(t, execution.SideBuy, 1)
	f.cancelUnheard(t, "fief-2", "a-listed")
	f.wantFillMissing(t, "lost", "a-listed")
	f.wantEvents(t, "order.settled_by_owner", 0)
	f.wantEvents(t, "order.ended_by_list", 0)
	f.ownerTrades(t, execution.SideSell, 1)
	f.cashMoves(t, "2") // The fees of the two trades.
	noErr(t, "settling", f.settle(t, "lost", "a-listed"))
	f.want(t, "lost", "released cancelled 0")
	f.want(t, "a-listed", "released cancelled 0")
	f.wantEvents(t, "order.settled_by_owner", 1)
	f.wantEvents(t, "order.ended_by_list", 1)
	f.wantByHand(t, "fief-1", "lost")
	f.wantByHand(t, "fief-2")
	f.wantFief(t, "fief-2", fiefs.StateActive, "")
}
