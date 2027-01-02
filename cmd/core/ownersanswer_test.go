package main

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// saidAnswers has f note what is published of intents and orders with an approval, a session
// or an answer of the owner's from here on, each as whether it is said to be their answer.
func (f *ledgerFixture) saidAnswers(t *testing.T) *[]string {
	t.Helper()
	var said []string
	f.outbox.saw = func(_ context.Context, events []fiefsapp.Event) {
		for i := range events {
			if e := &events[i]; e.Kind.OfIntentOrOrder() && (e.Approval != "" || e.Session != "" || e.OwnersAnswer) {
				said = append(said, fmt.Sprintf("%s %t", e.Kind, e.OwnersAnswer))
			}
		}
	}
	return &said
}

// TestWhatIsTheOwnersAnswer goes through the paths that publish an intent or its order with an
// approval or a session of the owner's, and through those that end an intent without either.
// The owner's answer is an approval that the routing is decided on, a denial, and their word
// that they placed the order: nothing else is (D-260).
func TestWhatIsTheOwnersAnswer(t *testing.T) {
	t.Parallel()
	waiting := func(t *testing.T) *ledgerFixture {
		t.Helper()
		f := newLedgerFixture(t)
		f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
		f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
		return f
	}
	for name, tt := range map[string]struct {
		path func(t *testing.T) *[]string
		want []string
	}{
		"approved": {func(t *testing.T) *[]string {
			t.Helper()
			f := waiting(t)
			said := f.saidAnswers(t)
			_, err := f.ledger.Approve(t.Context(), "buy-1", newApproval())
			noErr(t, "approving", err)
			return said
		}, []string{"intent.routed true"}},
		"denied": {func(t *testing.T) *[]string {
			t.Helper()
			f := waiting(t)
			said := f.saidAnswers(t)
			_, err := f.ledger.Deny(t.Context(), "buy-1", ownerSessionID)
			noErr(t, "denying", err)
			return said
		}, []string{"intent.released true"}},
		"approved, and refused by the rules": {func(t *testing.T) *[]string {
			t.Helper()
			f := waiting(t)
			f.sources.market.Turnover = &execution.Turnover{}
			said := f.saidAnswers(t)
			got, err := f.ledger.Approve(t.Context(), "buy-1", newApproval())
			noErr(t, "approving", err)
			if got.Result.Outcome != execution.ApprovalDenied {
				t.Errorf("the rules made %s of the approved intent", got.Result.Outcome)
			}
			return said
		}, []string{"intent.released true"}},
		"denied on the approval page": {func(t *testing.T) *[]string {
			t.Helper()
			w := newOrderWorld(t)
			w.asks(t)
			said := w.saidAnswers(t)
			noErr(t, "ending", w.orders.asking.EndOrder(t.Context(), "buy-1", execution.EventDeny))
			return said
		}, []string{"intent.released true"}},
		"a request that expired": {func(t *testing.T) *[]string {
			t.Helper()
			w := newOrderWorld(t)
			w.asks(t)
			said := w.saidAnswers(t)
			noErr(t, "ending", w.orders.asking.EndOrder(t.Context(), "buy-1", execution.EventExpire))
			w.want(t, "buy-1", "released")
			return said
		}, nil},
		"lapsed": {func(t *testing.T) *[]string {
			t.Helper()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
			f.sources.market.Closes = f.at.Add(time.Hour)
			f.sources.opens = f.at.Add(20 * time.Hour)
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
			said := f.saidAnswers(t)
			f.at = f.at.Add(time.Hour)
			_, err := f.ledger.Expire(t.Context(), "buy-1")
			noErr(t, "expiring", err)
			return said
		}, nil},
		"killed": {func(t *testing.T) *[]string {
			t.Helper()
			f := waiting(t)
			said := f.saidAnswers(t)
			_, err := ownerKills(t.Context(), f.ledger, fiefsapp.Scope{})
			noErr(t, "killing", err)
			return said
		}, nil},
		"revoked": {func(t *testing.T) *[]string {
			t.Helper()
			f := waiting(t)
			said := f.saidAnswers(t)
			_, err := f.ledger.Revoke(t.Context(), revoking("fief-1"))
			noErr(t, "revoking", err)
			return said
		}, nil},
		"ended by a lower mode in the owner's session": {func(t *testing.T) *[]string {
			t.Helper()
			f := waiting(t)
			said := f.saidAnswers(t)
			_, err := f.ledger.LowerMode(t.Context(), "fief-1", fiefs.ModeDraftOnly, ownerSessionID)
			noErr(t, "lowering the mode", err)
			return said
		}, []string{"intent.released false"}},
		"the owner's own sale": {func(t *testing.T) *[]string {
			t.Helper()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			f.buy(t, "fief-1", "buy-1", 2)
			_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionKill)
			noErr(t, "suspending", err)
			said := f.saidAnswers(t)
			f.sellAll(t, 1)
			return said
		}, []string{"intent.routed false"}},
		"placed by hand": {func(t *testing.T) *[]string {
			t.Helper()
			f := newHandFixture(t)
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
			said := f.saidAnswers(t)
			f.mark(t, "buy-1")
			return said
		}, []string{"intent.routed true"}},
		"cancelled by hand": {func(t *testing.T) *[]string {
			t.Helper()
			f := newHandFixture(t)
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
			f.mark(t, "buy-1")
			said := f.saidAnswers(t)
			noErr(t, "cancelling", f.hand.Cancel(t.Context(), "buy-1", ownerSessionID))
			return said
		}, []string{"order.cancelled false"}},
		"settled on the owner's word": {func(t *testing.T) *[]string {
			t.Helper()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.trading(t, "fief-2")
			noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "a-listed", execution.SideBuy, 5)))
			f.unaccounted(t, execution.SideBuy, 5)
			f.tryFor(t, 4*time.Minute)
			f.ownerTrades(t, execution.SideBuy, 1)
			f.cancelUnheard(t, "fief-2", "a-listed")
			f.ownerTrades(t, execution.SideSell, 1)
			f.cashMoves(t, "2")
			said := f.saidAnswers(t)
			noErr(t, "settling", f.settle(t, "lost", "a-listed"))
			slices.Sort(*said)
			return said
		}, []string{"order.ended_by_list false", "order.settled_by_owner false"}},
		"cancelled on the owner's own sale": {func(t *testing.T) *[]string {
			t.Helper()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.buy(t, "fief-1", "buy-1", 2)
			_, err := f.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionKill)
			noErr(t, "suspending", err)
			said := f.saidAnswers(t)
			sale := f.ledgerFixture.sellAll(t, 1)[0]
			noErr(t, "cancelling", f.gateway.CancelSale(t.Context(), &executionapp.OpenSale{Fief: "fief-1", OpenOrder: executionapp.OpenOrder{Intent: sale.ID}}, ownerSessionID))
			return said
		}, []string{"intent.routed false", "order.cancel_requested false"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, *tt.path(t)); diff != "" {
				t.Errorf("what was said (-want +got):\n%s", diff)
			}
		})
	}
}
