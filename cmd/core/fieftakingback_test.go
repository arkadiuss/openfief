package main

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
)

// takesBack has the owner sign out everywhere and take their approvals back.
func (w *fiefApprovalWorld) takesBack(t *testing.T) error {
	t.Helper()
	_, err := w.auth.SignOutEverywhere(t.Context(), localUI, w.session, true)
	return err //nolint:wrapcheck // the test reads the use case's own error
}

// returns has the owner back in with another passkey.
func (w *fiefApprovalWorld) returns(t *testing.T) {
	t.Helper()
	origins, err := identity.NewOrigins([]string{localUI})
	noErr(t, "the origins", err)
	w.enroll(t, origins)
}

// TestTakingBackVoidsTheApprovedFief checks what the owner's taking their approvals back does
// to a fief they approved (D-276): one not yet active is proposed again, says why, and can be
// approved anew, and an active one stands.
func TestTakingBackVoidsTheApprovedFief(t *testing.T) {
	t.Parallel()
	for _, active := range []bool{false, true} {
		t.Run(map[bool]string{false: "not yet active", true: "active"}[active], func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			w.proposeFor(t)
			w.approvesNew(t)
			if active {
				noErr(t, "activating", w.fiefs.Activate(t.Context(), "fief-1"))
			}
			was := w.events(t, "fief-1")
			noErr(t, "taking the approvals back", w.takesBack(t))
			if active {
				if state, now := w.get(t, "fief-1").Fief.State, w.events(t, "fief-1"); state != fiefs.StateActive || !slices.Equal(now, was) {
					t.Errorf("the active fief is %s with the events %q, want it active with %q", state, now, was)
				}
				return
			}
			w.wantVoided(t, "fief-1", fiefs.VoidingTakenBack)
			w.returns(t)
			w.approvesNew(t)
			noErr(t, "activating what was approved since", w.fiefs.Activate(t.Context(), "fief-1"))
		})
	}
}

// TestNoActivationOnceTakenBack checks that a fief whose approval the owner took back is never
// activated on it, though what voids it still fails, and is proposed again once that works.
func TestNoActivationOnceTakenBack(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.proposeFor(t)
	w.approvesNew(t)
	w.exec(t, `CREATE FUNCTION public.zz_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'broken'; END $$`,
		`CREATE TRIGGER zz_fail BEFORE UPDATE ON fiefs.fief FOR EACH ROW WHEN (NEW.state = 'proposed') EXECUTE FUNCTION public.zz_fail()`)
	noErr(t, "taking the approvals back", w.takesBack(t))
	if err := w.fiefs.Activate(t.Context(), "fief-1"); !errors.Is(err, fiefsapp.ErrSignerGone) {
		t.Errorf("activating: %v, want ErrSignerGone", err)
	}
	w.exec(t, "DROP TRIGGER zz_fail ON fiefs.fief")
	w.at = w.at.Add(time.Hour)
	if failed, err := w.served.approvals.SettleEnds(t.Context()); err != nil || len(failed) > 0 {
		t.Fatalf("trying again left %d, %v", len(failed), err)
	}
	w.wantVoided(t, "fief-1", fiefs.VoidingTakenBack)
}

// TestTakingBackCrossesTheActivation has the owner take their approvals back while the fief is
// being activated, each of the two held at its very end while the other comes: the fief is
// active and stands, or it isn't activated and is proposed again.
func TestTakingBackCrossesTheActivation(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		table       string
		activeFirst bool
	}{
		"the activation first":  {"fiefs.fief", true},
		"the taking back first": {"identity.approval_round", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			w.proposeFor(t)
			w.approvesNew(t)
			var activated, back error
			steps := []func(){
				func() { activated = w.fiefs.Activate(t.Context(), "fief-1") },
				func() { back = w.takesBack(t) },
			}
			if !tt.activeFirst {
				slices.Reverse(steps)
			}
			release := w.holdsCommit(t, "UPDATE", tt.table)
			var both sync.WaitGroup
			both.Go(steps[0])
			w.waits(t, 1)
			both.Go(steps[1])
			w.waits(t, 2)
			release()
			both.Wait()
			noErr(t, "taking the approvals back", back)
			w.wantActivated(t, activated, tt.activeFirst)
		})
	}
}

// TestTakingBackEndsEveryRequest asks for a change of each kind, has the owner take their
// approvals back before they sign it, and checks that the request ended and the same one can be
// asked for anew.
func TestTakingBackEndsEveryRequest(t *testing.T) {
	t.Parallel()
	for name, tt := range askedChanges() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			tt.before(t, w)
			id, err := tt.ask(t, w)
			noErr(t, "asking", err)
			noErr(t, "taking the approvals back", w.takesBack(t))
			w.returns(t)
			if state := w.request(t, id).State; state != identity.ApprovalWithdrawn {
				t.Errorf("the request is %s, want it withdrawn", state)
			}
			again, err := tt.ask(t, w)
			noErr(t, "asking anew", err)
			w.wantTaken(t, again)
		})
	}
}

// TestTakingBackStopsAnUnsentOrder has the owner take their approvals back after they approved
// an order, and before they did: one that wasn't tried is never sent, one that waited waits
// on and is asked for anew, and one that was sent stands.
func TestTakingBackStopsAnUnsentOrder(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		approved, sent, fails bool
		took, asked, voided   int
		state                 string
	}{
		"waiting":                           {asked: 2, state: "awaiting_approval"},
		"approved":                          {approved: true, asked: 1, voided: 1, state: "released cancelled 0"},
		"approved, while the voiding fails": {approved: true, fails: true, asked: 1, voided: 1, state: "released cancelled 0"},
		"sent":                              {approved: true, sent: true, took: 1, asked: 1, state: "routed working 0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newOrderWorld(t)
			id := w.asks(t)
			if tt.approved {
				w.owner.wantTaken(t, id)
			}
			if tt.sent {
				w.run(t)
			}
			if tt.fails {
				w.orders.gateway = nil // so the voider panics
			}
			noErr(t, "taking the approvals back", w.owner.takesBack(t))
			w.run(t)
			w.wantBroker(t, tt.took, tt.took)
			w.want(t, "buy-1", tt.state)
			noErr(t, "asking for all that waits", w.orders.asking.AskWaiting(t.Context()))
			if n := w.requests(t); n != tt.asked {
				t.Errorf("there were %d requests, want %d", n, tt.asked)
			}
			w.wantVoiding(t, fiefs.VoidingTakenBack, tt.voided)
			w.wantVoiding(t, fiefs.VoidingPasskeyRemoved, 0)
		})
	}
}
