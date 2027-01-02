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

// TestOwnersAnswer checks which events a step says are the owner's answer to the agent.
func TestOwnersAnswer(t *testing.T) {
	t.Parallel()
	agent := Placed{Intent: execution.Intent{Request: execution.Request{ID: "buy-1"}, Origin: execution.OriginAgent, State: execution.StateRouted}}
	sale := agent
	sale.Intent.Origin = execution.OriginSellAll
	for name, tt := range map[string]struct {
		step step
		of   Placed
		want []bool
	}{
		"an answer":                          {step{answers: true}, agent, []bool{true}},
		"an answer with a note beside it":    {step{answers: true, note: fiefsapp.KindOrderCorrected}, agent, []bool{false, true}},
		"the owner's approval, by itself":    {step{approval: "approval-1"}, agent, []bool{false}},
		"the owner's session, by itself":     {step{session: "session"}, agent, []bool{false}},
		"an intent of the owner's own sale":  {step{answers: true}, sale, []bool{false}},
		"an intent a stop of the fief swept": {step{answers: true, swept: []execution.IntentID{"buy-1"}}, agent, []bool{false}},
	} {
		events := tt.step.changes(&tt.of)
		got := make([]bool, 0, len(events))
		for _, e := range events {
			got = append(got, e.OwnersAnswer)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: %v, want %v", name, got, tt.want)
		}
	}
}
