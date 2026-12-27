package execution_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// TestIntentIDIsOfOneInstallOfOneFief gives one ID of an agent's in two fiefs and from two
// installs: each makes another intent, the same one each time, and all are called what the agent
// called them.
func TestIntentIDIsOfOneInstallOfOneFief(t *testing.T) {
	t.Parallel()
	longest := strings.Repeat("a", 64)
	seen := map[execution.IntentID]bool{}
	for _, of := range []struct{ fief, install, sentAs string }{
		{"fief-1", "uid-one", "buy-1"}, {"fief-2", "uid-one", "buy-1"}, {"fief-1", "uid-two", "buy-1"}, {"fief-1", "uid-one", "buy-2"}, {"fief-1", "uid-one", longest},
	} {
		id, err := execution.NewIntentID(fiefs.ID(of.fief), of.install, of.sentAs)
		again, againErr := execution.NewIntentID(fiefs.ID(of.fief), of.install, of.sentAs)
		if err != nil || againErr != nil || id != again || seen[id] || id.SentAs() != of.sentAs || !kernel.IsRecordID(string(id)) {
			t.Errorf("the ID of %v is %q, sent as %q, and then %q; %v", of, id, id.SentAs(), again, err)
		}
		seen[id] = true
	}
}

// TestIntentIDRefusesWhatNoAgentMayChoose checks the texts an agent may not name an intent by,
// one that ends as another's ID does among them.
func TestIntentIDRefusesWhatNoAgentMayChoose(t *testing.T) {
	t.Parallel()
	other, err := execution.NewIntentID("fief-2", "uid-one", "buy-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, sentAs := range []string{"", "-buy", "Buy", "buy 1", "buy.1", "buy_1", "kup-\u0105", strings.Repeat("a", 65), string(other)} {
		if id, err := execution.NewIntentID("fief-1", "uid-one", sentAs); !errors.Is(err, execution.ErrIntentText) || id != "" {
			t.Errorf("an intent sent as %q has the ID %q, %v; want ErrIntentText", sentAs, id, err)
		}
	}
	for _, of := range [][2]string{{"", "uid-one"}, {"fief-1", ""}} {
		if _, err := execution.NewIntentID(fiefs.ID(of[0]), of[1], "buy-1"); !errors.Is(err, execution.ErrInvalidIntent) {
			t.Errorf("an intent of the fief %q from the install %q: %v, want ErrInvalidIntent", of[0], of[1], err)
		}
	}
}

// TestSentAsLeavesOtherIDs checks IDs that NewIntentID didn't make, such as an owner's sale's.
func TestSentAsLeavesOtherIDs(t *testing.T) {
	t.Parallel()
	for _, id := range []execution.IntentID{"", "buy-1", "exit.PLTEST000010", "." + execution.IntentID(strings.Repeat("a", 32)), "buy." + execution.IntentID(strings.Repeat("1", 32))} {
		if got := id.SentAs(); got != string(id) {
			t.Errorf("%q is called %q, want it as it is", id, got)
		}
	}
}

// TestAgentUnfitEndsWhatIsNotRouted ends an intent in each state by a rule about its agent: one
// that isn't routed yet is released as one that expired, denied by that rule alone, and no other is.
func TestAgentUnfitEndsWhatIsNotRouted(t *testing.T) {
	t.Parallel()
	for _, state := range execution.States() {
		i := execution.Intent{State: state, Decision: execution.PolicyDecision{Outcome: execution.OutcomeAllow, PolicyVersion: "rules-7"}}
		expired, expires := i.Expire()
		for _, rule := range []execution.RuleID{execution.RuleAgentReplaced, execution.RuleAgentEval} {
			next, err := i.AgentUnfit(rule)
			if (err == nil) != (expires == nil) {
				t.Errorf("an intent %s ended by %s: %v, though as an expired one: %v", state, rule, err, expires)
			}
			want := execution.PolicyDecision{Outcome: execution.OutcomeDeny, Rules: []execution.RuleID{rule}, PolicyVersion: "rules-7"}
			if err == nil && (next.State != expired.State || !reflect.DeepEqual(next.RoutingDecision, want)) {
				t.Errorf("an intent %s ended by %s is %s on %+v", state, rule, next.State, next.RoutingDecision)
			}
		}
	}
}
