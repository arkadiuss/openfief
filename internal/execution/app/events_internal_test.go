package app

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// TestKindsTellWhatTheyAreOf checks that every state, reason, breach and difference the core
// publishes has the kind that says it.
func TestKindsTellWhatTheyAreOf(t *testing.T) {
	t.Parallel()
	check := func(got fiefsapp.EventKind, subject fiefsapp.EventSubject, word string) {
		t.Helper()
		if got.Subject() != subject || got.Word() != word {
			t.Errorf("the kind of the %s %s is %q", subject, word, got)
		}
	}
	for _, s := range execution.States() {
		if s != execution.StateSubmitted {
			check(intentKind(s), fiefsapp.SubjectIntent, string(s))
		}
	}
	for _, s := range execution.OrderStates() {
		check(orderKind(s), fiefsapp.SubjectOrder, string(s))
	}
	for _, w := range Whys() {
		check(unbookedKind(w), fiefsapp.SubjectFill, string(w))
	}
	for _, b := range fiefs.Breaches() {
		check(breachKind(b), fiefsapp.SubjectBreach, string(b))
	}
	for _, k := range execution.DifferenceKinds() {
		check(differenceKind(k), fiefsapp.SubjectReconciliation, string(k))
	}
	if got := intentKind(execution.StateSubmitted); got != "" {
		t.Errorf("an intent that no rule has decided on is told as %q", got)
	}
}

// TestEveryKindIsPublished checks that the declared kinds are the ones the fiefs and the ledger
// say they publish.
func TestEveryKindIsPublished(t *testing.T) {
	t.Parallel()
	published := slices.Concat(fiefsapp.EventKinds(), EventKinds())
	slices.Sort(published)
	if diff := cmp.Diff(fiefsapp.Kinds(), slices.Compact(published)); diff != "" {
		t.Errorf("the published kinds (-declared +published):\n%s", diff)
	}
}

// TestOwnersAnswer checks which events of an intent are the owner's answer to the agent's.
func TestOwnersAnswer(t *testing.T) {
	t.Parallel()
	agent := Placed{Intent: execution.Intent{Origin: execution.OriginAgent}, Approval: "approval-1"}
	ordered := agent
	ordered.Order = &execution.Order{}
	sale := agent
	sale.Intent.Origin = execution.OriginSellAll
	for name, tt := range map[string]struct {
		of    Placed
		event fiefsapp.Event
		want  bool
	}{
		"the approval it was routed on":              {agent, fiefsapp.Event{Approval: "approval-1"}, true},
		"that one, once it has an order":             {ordered, fiefsapp.Event{Approval: "approval-1"}, true},
		"another approval":                           {agent, fiefsapp.Event{Approval: "approval-2"}, false},
		"the owner's session, with no order":         {agent, fiefsapp.Event{Session: "session"}, true},
		"the owner's session, with an order":         {ordered, fiefsapp.Event{Session: "session"}, false},
		"neither":                                    {agent, fiefsapp.Event{}, false},
		"the owner's own sale, approved or answered": {sale, fiefsapp.Event{Approval: "approval-1", Session: "session"}, false},
	} {
		if got := ownersAnswer(&tt.of, &tt.event); got != tt.want {
			t.Errorf("%s: %t, want %t", name, got, tt.want)
		}
	}
}
