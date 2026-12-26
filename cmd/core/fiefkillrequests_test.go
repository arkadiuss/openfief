package main

import (
	"context"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
)

// TestKillEndsWhatTheOwnerWasAsked asks for a change of each kind, has the owner sign it, and
// kills the fief before the signature arrives, in each scope. Once the kill is cleared and
// the fief is active again, the signature from before does nothing: a kill voids every
// approval in its scope not yet acted on (D-275).
func TestKillEndsWhatTheOwnerWasAsked(t *testing.T) {
	t.Parallel()
	for name, tt := range askedChanges() {
		for _, scope := range killScopes() {
			t.Run(name+"/"+kindOf(scope), func(t *testing.T) {
				t.Parallel()
				w := newFiefApprovalWorld(t)
				tt.before(t, w)
				id, err := tt.ask(t, w)
				noErr(t, "asking", err)
				finish := w.signs(t, id)
				w.killsAndClears(t, scope)
				if state := w.request(t, id).State; state != identity.ApprovalWithdrawn {
					t.Errorf("after the kill the request is %s, want it withdrawn", state)
				}
				was := w.get(t, "fief-1")
				if done, late := finish(); late == nil {
					t.Errorf("the signature from before the kill was taken: %s", done.Approval.State)
				}
				if now := w.get(t, "fief-1"); now.Version != was.Version {
					t.Errorf("the fief went from version %d to %d", was.Version, now.Version)
				}
				_, err = tt.other(t, w)
				noErr(t, "asking anew", err)
			})
		}
	}
}

// killsAndClears kills the scope, clears it, and makes fief-1 what it was before if the kill
// suspended it.
func (w *fiefApprovalWorld) killsAndClears(t *testing.T, scope fiefsapp.Scope) {
	t.Helper()
	was := w.get(t, "fief-1").Fief.State
	_, err := w.ledger.Kill(t.Context(), scope, ownerSessionID)
	noErr(t, "killing", err)
	noErr(t, "clearing", w.clear(t, scope, newApproval()))
	if was != fiefs.StateActive {
		return
	}
	_, err = w.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval()})
	noErr(t, "making it active again", err)
}

// TestKillLeavesOtherFiefsRequests checks that a kill ends nothing asked about a fief it
// doesn't reach.
func TestKillLeavesOtherFiefsRequests(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	id, err := askLease("6000")(t, w)
	noErr(t, "asking", err)
	_, err = w.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-2"}, ownerSessionID)
	noErr(t, "killing", err)
	w.wantTaken(t, id)
}

// TestKillLeavesTheRequestToClearAnother checks that a kill of everything ends no request to
// clear the kill of one agent.
func TestKillLeavesTheRequestToClearAnother(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	k := w.kills(t, fiefsapp.Scope{Agent: "agent-1"})
	id := w.asksClear(t, &k)
	w.kills(t, fiefsapp.Scope{})
	if state := w.request(t, id).State; state != identity.ApprovalOpen {
		t.Errorf("the request is %s, want it open", state)
	}
}

// TestKillIsUnfinishedWhileARequestCantBeEnded checks that a kill that can't end what waits
// for the owner about a fief stays unfinished, so it can't be cleared, and ends it when it is
// resumed. The fief of an unfinished kill is held by the kill's record alone.
func TestKillIsUnfinishedWhileARequestCantBeEnded(t *testing.T) {
	t.Parallel()
	for name, before := range map[string]func(*testing.T, *fiefApprovalWorld){"active": openIn(fiefs.ModeApproveEach), "proposed": proposed} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			before(t, w)
			ask := askLease("6000")
			if name == "proposed" {
				ask = askNew(fiefTerms(1))
			}
			id, err := ask(t, w)
			noErr(t, "asking", err)
			tx, err := w.pool.Begin(t.Context())
			noErr(t, "opening a transaction", err)
			_, err = tx.Exec(t.Context(), "SELECT FROM identity.approvals FOR UPDATE")
			noErr(t, "holding the request", err)
			if _, err = w.ledger.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID); err == nil {
				t.Error("the kill is finished with a request it couldn't end")
			}
			if k := w.newest(t, fiefsapp.Scope{}); k.ID == 0 || k.Finished {
				t.Errorf("the kill is %+v, want it standing and unfinished", k)
			}
			noErr(t, "letting go of the request", tx.Rollback(t.Context()))
			noErr(t, "resuming", w.resume(t.Context()))
			if state := w.request(t, id).State; state != identity.ApprovalWithdrawn || !w.newest(t, fiefsapp.Scope{}).Finished {
				t.Errorf("once resumed the request is %s and the kill %+v", state, w.newest(t, fiefsapp.Scope{}))
			}
		})
	}
}

// records has a kill of scope stand that hasn't reached a fief yet, as one does for a moment.
func (w *fiefApprovalWorld) records(t *testing.T, scope fiefsapp.Scope) fiefsapp.KillID {
	t.Helper()
	w.byHand = true
	var id fiefsapp.KillID
	noErr(t, "recording the kill", w.store.InTx(t.Context(), func(ctx context.Context) error {
		var err error
		id, err = w.store.RecordKill(ctx, scope)
		return err
	}))
	return id
}

// TestKillEndsTheRequestOfAnOrder has the owner sign the approval of an order, and a kill come
// before the signature arrives: the intent is released, its request ended with it, and the
// order never sent, also once the kill is cleared.
func TestKillEndsTheRequestOfAnOrder(t *testing.T) {
	t.Parallel()
	w := newOrderWorld(t)
	id := w.asks(t)
	finish := w.owner.signs(t, id)
	w.owner.killsAndClears(t, fiefsapp.Scope{Agent: "agent-1"})
	if state := w.owner.request(t, id).State; state != identity.ApprovalWithdrawn {
		t.Errorf("after the kill the request is %s, want it withdrawn", state)
	}
	if done, late := finish(); late == nil {
		t.Errorf("the signature from before the kill was taken: %s", done.Approval.State)
	}
	w.run(t)
	w.wantBroker(t, 0, 0)
	w.want(t, "buy-1", "released")
}
