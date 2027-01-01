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
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// inferredAnswer is how the core told the owner's answer to an agent's intent apart before
// execution said it on the event: from the approval and the session, and the intent as the
// transaction that publishes the event sees it.
func inferredAnswer(ctx context.Context, t *testing.T, intents *executionpg.Store, e *fiefsapp.Event) bool {
	t.Helper()
	if !e.Kind.OfIntentOrOrder() || e.Intent == "" || (e.Approval == "" && e.Session == "") {
		return false
	}
	p, err := intents.Intent(ctx, execution.IntentID(e.Intent))
	if err != nil {
		t.Errorf("reading the intent of %s: %v", e.Kind, err)
		return false
	}
	return p.Intent.Origin == execution.OriginAgent && ((e.Approval != "" && p.Approval == e.Approval) || (e.Session != "" && p.Order == nil))
}

// saidAnswers has f note what is published of intents and orders with an approval or a session from
// here on, each as whether it is the owner's answer, and fail on any event of which execution
// says otherwise than the inference did.
func (f *ledgerFixture) saidAnswers(t *testing.T) *[]string {
	t.Helper()
	var said []string
	intents := executionpg.New(joined(f.pool))
	f.outbox.saw = func(ctx context.Context, events []fiefsapp.Event) {
		for i := range events {
			e := &events[i]
			if got, want := e.OwnersAnswer, inferredAnswer(ctx, t, intents, e); got != want {
				t.Errorf("%s of %s says answer %t, the inference %t", e.Kind, e.Intent, got, want)
			}
			if e.Kind.OfIntentOrOrder() && (e.Approval != "" || e.Session != "") {
				said = append(said, fmt.Sprintf("%s %t", e.Kind, e.OwnersAnswer))
			}
		}
	}
	return &said
}

// TestWhatIsTheOwnersAnswer goes through the paths that publish an intent or its order with an
// approval or a session of the owner's, and through those that end an intent without either.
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
		}, []string{"intent.released true"}},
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
		}, []string{"order.ended_by_list false", "order.settled_by_owner true"}},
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
