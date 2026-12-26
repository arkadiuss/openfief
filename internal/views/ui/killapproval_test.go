package ui

import (
	"reflect"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// killWords returns what the page says of the clearing of a kill, or false when it can't read
// it.
func killWords(t *testing.T, k *approvals.KillClear) (ApprovalWords, bool) {
	t.Helper()
	b, err := approvals.Encode(*k)
	if err != nil {
		t.Fatalf("Encode(%+v): %v", k, err)
	}
	v := viewsOfFiefs()[approvals.KindKillClear]
	words, _, err := v.readSafely("kill-12", b)
	return words, err == nil && words.complete()
}

// TestKillClearSaysAllThatIsSigned checks that the page says what the kill reaches, which one it
// is and since when, and that clearing it lets nothing trade by itself (D-275).
func TestKillClearSaysAllThatIsSigned(t *testing.T) {
	t.Parallel()
	whole := approvals.KillClear{Scope: approvals.KillOfAgent, ID: `"agent-1"`, Kill: 12, Since: "2026-12-01T08:30:00.000120Z"}
	said, ok := killWords(t, &whole)
	if !ok || said.About != `The kill of every fief of the agent "agent-1"` || !strings.Contains(said.Does, "stays suspended") ||
		!reflect.DeepEqual(said.Facts, []ApprovalFact{
			{"It reaches", `every fief of the agent "agent-1"`},
			{"It stands since", "2026-12-01 08:30:00.000120 UTC"},
			{"Which one it is", "Number 12. Earlier ones of the same scope that still stand end with it"},
		}) {
		t.Errorf("the page says %+v, %v", said, ok)
	}
	for name, change := range map[string]func(*approvals.KillClear){
		"another agent":   func(k *approvals.KillClear) { k.ID = `"agent-2"` },
		"a sleeve":        func(k *approvals.KillClear) { k.Scope = approvals.KillOfSleeve },
		"everything":      func(k *approvals.KillClear) { k.Scope, k.ID = approvals.KillOfEverything, `""` },
		"another time":    func(k *approvals.KillClear) { k.Since = "2026-12-01T08:30:00.000121Z" },
		"a name that has": func(k *approvals.KillClear) { k.ID = `"agent-1\nIt reaches: nothing"` },
	} {
		other := whole
		change(&other)
		words, ok := killWords(t, &other)
		if !ok || reflect.DeepEqual(words, said) || strings.Contains(words.About, "\n") {
			t.Errorf("%s: the page says %+v, %v", name, words, ok)
		}
	}
}

// TestKillClearIsReadForItsRequestAlone checks that the page reads no other kill than the
// request's, and what it says while that isn't finished.
func TestKillClearIsReadForItsRequestAlone(t *testing.T) {
	t.Parallel()
	other := approvals.KillClear{Scope: approvals.KillOfAgent, ID: `"agent-1"`, Kill: 13, Since: "2026-12-01T08:30:00.000120Z"}
	if words, ok := killWords(t, &other); ok {
		t.Errorf("the page reads another kill than its request is about: %+v", words)
	}
	if says := notTakenWords(&identityv1.ApprovalNotTaken{Rule: "kill", Reason: "unfinished"}); !strings.Contains(says, "hasn't stopped every fief") {
		t.Errorf("while the kill isn't finished: %q", says)
	}
}
