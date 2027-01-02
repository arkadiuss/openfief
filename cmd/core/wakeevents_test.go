package main

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
)

// tells has the wakes told of what the fiefs and the ledger publish, as an install's core does.
func (f *wakesFixture) tells() {
	f.outbox.audit.next = &orchestrationapp.Telling{Wakes: f.wakes, Fiefs: f.store, Log: quiet()}
}

// wantTold checks what the fief's agent was or will be told of, in order: each event's kind and
// reference, for a breach only until its time.
func (f *wakesFixture) wantTold(t *testing.T, fief fiefs.ID, want ...string) {
	t.Helper()
	got := one[[]string](t, f.ledgerFixture, "SELECT COALESCE(array_agg(kind || ' ' || split_part(ref, '@', 1) ORDER BY event_id), '{}') FROM orchestration.event WHERE fief_id = $1", string(fief))
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("the agent of %s is told of (-want +got):\n%s", fief, diff)
	}
}

// TestAgentsAreToldOfWhatHappens goes through what D-260 names of the fiefs and the gateway:
// a fief that becomes active, by its approval, a fill, a denied intent, the owner's answers to
// intents, a breach, a kill, which every fief in its scope hears of, and a fief approved again.
func TestAgentsAreToldOfWhatHappens(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tells()
	f.open(t, "fief-2", "5000", fiefs.ModeApproveEach)
	rules, err := f.store.RuleSet(t.Context(), "fief-2")
	noErr(t, "reading the approval", err)
	activated := "fief_activated " + string(rules.Approval)
	f.wantTold(t, "fief-2", activated)

	f.submit(t, "fief-2", "yes", execution.SideBuy, 1)
	f.submit(t, "fief-2", "no", execution.SideBuy, 1)
	f.submit(t, "fief-2", "lowered", execution.SideBuy, 1)
	_, err = f.ledger.Approve(t.Context(), "yes", newApproval())
	noErr(t, "approving", err)
	_, err = f.ledger.Deny(t.Context(), "no", ownerSessionID)
	noErr(t, "denying", err)
	_, err = f.ledger.ChangeMode(t.Context(), "fief-2", fiefs.ModeDraftOnly, "")
	noErr(t, "lowering the mode", err)
	if got := f.state(t, "lowered"); got != "released" {
		t.Errorf("the lower mode left the intent %s", got)
	}
	f.wantTold(t, "fief-2", activated, "approval_decided yes", "approval_decided no")

	f.buy(t, "fief-1", "buy-1", 1)
	past, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "too-much", execution.SideBuy, 1000))
	if err != nil || past.State != execution.StateRejected {
		t.Fatalf("an intent past the lease is %s, %v", past.State, err)
	}
	over := f.place(t, "fief-1", "buy-2", execution.SideBuy, 1)
	dear := f.fillOf(t, "exec 2", 1) // an ID no reference can be
	dear.Price = zloty(t, "150")
	_, err = f.fill(t, over, dear)
	noErr(t, "filling past the limit", err)
	f.wantTold(t, "fief-1", "fill "+orchestration.FillRef("buy-1", "exec-buy-1"), "policy_denied too-much", "fill "+orchestration.FillRef("buy-2", "exec 2"), "lease_breach reconciliation_mismatch")

	f.open(t, "fief-3", "1000", fiefs.ModeAutotrade)
	rules, err = f.store.RuleSet(t.Context(), "fief-3")
	noErr(t, "reading the approval", err)
	f.kill(t)
	f.wantTold(t, "fief-1", "fill "+orchestration.FillRef("buy-1", "exec-buy-1"), "policy_denied too-much", "fill "+orchestration.FillRef("buy-2", "exec 2"), "lease_breach reconciliation_mismatch", "kill 1")
	f.wantTold(t, "fief-2", activated, "approval_decided yes", "approval_decided no", "kill 1")
	scope := fiefsapp.Scope{Agent: "agent-1"}
	noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, f.newest(t, scope).ID, newApproval()))
	by := newApproval()
	_, err = f.ledger.Reapprove(t.Context(), "fief-3", &fiefs.Reactivation{Approval: by, Mode: fiefs.ModeAutotrade})
	noErr(t, "approving again", err)
	f.wantTold(t, "fief-3", "fief_activated "+string(rules.Approval), "kill 1", "fief_activated "+string(by))
}

// takerThatFails takes no event.
type takerThatFails struct{ err error }

func (s takerThatFails) Receive(context.Context, orchestration.Event) error { return s.err }

// TestAnEventThatCannotBeToldStopsNoChange checks that a change goes through without its event
// when that can't be told, and that no change is made whose event isn't stored.
func TestAnEventThatCannotBeToldStopsNoChange(t *testing.T) {
	t.Parallel()
	f := newWakesFixture(t)
	f.tells()
	f.propose(t, "fief-2", "5000")
	noErr(t, "approving", f.fiefs.ApproveWithRules(t.Context(), "fief-2", terms(fiefs.ModeAutotrade), f.rules(t, func(*fiefs.RuleSpec) {})))
	f.outbox.audit.next = &orchestrationapp.Telling{Wakes: takerThatFails{errSourceDown}, Fiefs: f.store, Log: quiet()}
	if err := f.fiefs.Activate(t.Context(), "fief-2"); !errors.Is(err, errSourceDown) {
		t.Errorf("activating with no way to store the event: %v", err)
	}
	if got := f.get(t, "fief-2").Fief.State; got != fiefs.StateApproved {
		t.Errorf("the fief is %s, want it left approved", got)
	}
	f.outbox.audit.next = &orchestrationapp.Telling{Wakes: takerThatFails{orchestration.ErrInvalidEvent}, Fiefs: f.store, Log: quiet()}
	noErr(t, "activating with an event nobody can be told of", f.fiefs.Activate(t.Context(), "fief-2"))
}
