package orchestration_test

import (
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/orchestration"
)

// TestFillRefNamesTheIntent names fills whatever the broker calls them: each has a reference of
// its own that can be told, the same each time, from which the agent's intent is read again and
// not the broker's name.
func TestFillRefNamesTheIntent(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, of := range [][2]string{{"buy-1.abc", "exec-1"}, {"buy-1.abc", "exec-2"}, {"buy-2", "exec-1"}, {"buy-1/x", "a/b"}, {"buy-1", "exec 3 ą"}, {strings.Repeat("a", 97), strings.Repeat("9", 500)}} {
		ref := orchestration.FillRef(of[0], of[1])
		e := orchestration.Event{Fief: fiefs.ID("fief-1"), Kind: orchestration.EventFill, Ref: ref}
		if err := e.Check(); err != nil || seen[ref] || ref != orchestration.FillRef(of[0], of[1]) || e.Intent() != of[0] || strings.Contains(ref, of[1]) {
			t.Errorf("the fill %q of %q is %q, of the intent %q; %v", of[1], of[0], ref, e.Intent(), err)
		}
		seen[ref] = true
	}
}

// TestEventIntent asks each kind of event for the agent's intent it was about.
func TestEventIntent(t *testing.T) {
	t.Parallel()
	for kind, want := range map[orchestration.EventKind]string{
		orchestration.EventPolicyDenied: "buy-1", orchestration.EventApprovalDecided: "buy-1", orchestration.EventFill: "",
		orchestration.EventActivated: "", orchestration.EventLeaseBreach: "", orchestration.EventKill: "", orchestration.EventPriceTrigger: "", orchestration.EventNewsTrigger: "",
	} {
		if got := (orchestration.Event{Kind: kind, Ref: "buy-1"}).Intent(); got != want {
			t.Errorf("%s of buy-1 is about the intent %q, want %q", kind, got, want)
		}
	}
}
