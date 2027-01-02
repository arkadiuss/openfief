package main

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/identity"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
)

// TestADeniedOrderWakesItsAgent denies an order on the approval page, as the owner does, and
// checks that the agent is woken for it once. A mode that the owner lowers in their session
// ends a waiting intent too, and is no answer: it wakes nobody.
func TestADeniedOrderWakesItsAgent(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		end   func(t *testing.T, w *orderWorld, id identity.ApprovalID)
		told  []string
		wakes int
	}{
		"denied on the page": {func(t *testing.T, w *orderWorld, id identity.ApprovalID) {
			t.Helper()
			_, err := w.owner.auth.DenyApproval(t.Context(), localUI, w.owner.session, id)
			noErr(t, "denying", err)
		}, []string{"approval_decided buy-1"}, 1},
		"ended by a lower mode": {func(t *testing.T, w *orderWorld, _ identity.ApprovalID) {
			t.Helper()
			_, err := w.replica.ledger.LowerMode(t.Context(), "fief-1", fiefs.ModeDraftOnly, ownerSessionID)
			noErr(t, "lowering the mode", err)
		}, []string{}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newOrderWorld(t)
			noErr(t, "migrating", orchestrationpg.Migrate(t.Context(), w.pool))
			wakes := wakesOn(t, w.ledgerFixture)
			wakes.tells()
			w.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
			noErr(t, "asking", w.orders.asking.AskWaiting(t.Context()))
			tt.end(t, w, identity.ApprovalID(w.asked(t)))
			w.want(t, "buy-1", "released")
			wakes.wantTold(t, "fief-1", tt.told...)
			noErr(t, "working the queue", wakes.drain(t))
			if got := one[int](t, w.ledgerFixture, "SELECT count(*)::int FROM orchestration.wake WHERE fief_id = 'fief-1'"); got != tt.wakes {
				t.Errorf("%d wakes are stored, want %d", got, tt.wakes)
			}
		})
	}
}
