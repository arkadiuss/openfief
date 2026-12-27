package main

import (
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// TestARevokedFiefHandsOverOnceItsOrdersAreDone revokes a fief with an order that is still open:
// a round leaves its holdings where they are until the order is done and settled, then
// hands them over, and a later one changes nothing. An active fief keeps what it holds, and
// one that has to wait keeps the round from no other.
func TestARevokedFiefHandsOverOnceItsOrdersAreDone(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	h := &fiefHandOver{revoked: f.store, ledger: f.ledger, log: newQuietFailures(quiet(), func() time.Time { return f.at })}
	for _, id := range []fiefs.ID{"active", "busy", "done"} {
		f.open(t, id, "1000", fiefs.ModeAutotrade)
		f.buy(t, id, "held-"+string(id), 2)
	}
	order := f.place(t, "busy", "open", execution.SideBuy, 1)
	for _, id := range []fiefs.ID{"busy", "done"} {
		_, err := f.ledger.Revoke(t.Context(), id, ownerSessionID)
		noErr(t, "revoking", err)
	}
	wantHeld := func(when string, want map[fiefs.ID]bool) {
		t.Helper()
		h.round(t.Context())
		for id, held := range want {
			got := f.get(t, id).Fief
			if units := len(got.Budget.Holdings()); (units > 0) != held || got.HandedOverAt.IsZero() != held {
				t.Errorf("%s: %s holds %d instruments, handed over at %v; want it to hold them still: %t", when, id, units, got.HandedOverAt, held)
			}
		}
	}
	wantHeld("with an order open", map[fiefs.ID]bool{"active": true, "busy": true, "done": false})
	_, err := f.ledger.ConfirmCancel(t.Context(), order, f.confirms(1, 0))
	noErr(t, "confirming the cancel", err)
	wantHeld("with a fill that may still come", map[fiefs.ID]bool{"busy": true})
	_, err = f.ledger.Settle(t.Context(), order)
	noErr(t, "settling", err)
	wantHeld("once it is done", map[fiefs.ID]bool{"active": true, "busy": false, "done": false})
	at := f.get(t, "busy").Fief.HandedOverAt
	f.later()
	wantHeld("a minute later", map[fiefs.ID]bool{"active": true, "busy": false, "done": false})
	if got := f.get(t, "busy").Fief.HandedOverAt; !got.Equal(at) {
		t.Errorf("a later round moved the hand-over from %v to %v", at, got)
	}
}
