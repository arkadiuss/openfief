package execution_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

func TestClientRefSaysWhoseOrderItIs(t *testing.T) {
	t.Parallel()
	r := execution.NewClientRef("agent-1", "sleeve-1", "fief-1", "intent-1")
	if r != execution.NewClientRef("agent-1", "sleeve-1", "fief-1", "intent-1") {
		t.Error("the same intent has two references")
	}
	if !regexp.MustCompile(`^of1-[a-z2-7]{34}$`).MatchString(string(r)) {
		t.Errorf("the reference is %q", r)
	}
	for _, id := range []string{"agent-1", "sleeve-1", "fief-1", "intent-1"} {
		if strings.Contains(string(r), id) {
			t.Errorf("the reference tells the broker %q", id)
		}
	}
}

func TestClientRefIsMatchedByItsTags(t *testing.T) {
	t.Parallel()
	r := execution.NewClientRef("agent-1", "sleeve-1", "fief-1", "intent-1")
	if !r.Ours() || !r.OfAgent("agent-1") || !r.OfSleeve("sleeve-1") || !r.OfFief("fief-1") {
		t.Error("the reference doesn't know its own agent, sleeve or fief")
	}
	if r.OfAgent("agent-2") || r.OfAgent("sleeve-1") || r.OfSleeve("sleeve-2") || r.OfFief("fief-2") {
		t.Error("the reference takes another's order for its own")
	}
}

func TestClientRefIsOfOneIntentOfOneFief(t *testing.T) {
	t.Parallel()
	seen := map[execution.ClientRef]bool{}
	for _, of := range [][2]string{{"fief-1", "a"}, {"fief-1", "b"}, {"fief-2", "a"}, {"fief-1a", ""}, {"fief-", "1a"}} {
		r := execution.NewClientRef("agent-1", "sleeve-1", fiefs.ID(of[0]), execution.IntentID(of[1]))
		if seen[r] {
			t.Errorf("%v shares its reference", of)
		}
		seen[r] = true
		if !r.OfIntent(fiefs.ID(of[0]), execution.IntentID(of[1])) || r.OfIntent("fief-1", "other") || r.OfIntent("fief-3", execution.IntentID(of[1])) {
			t.Errorf("%v isn't what its reference is of, or it is of another too", of)
		}
	}
}

func TestOwnersReferencesAreNotOurs(t *testing.T) {
	t.Parallel()
	ours := string(execution.NewClientRef("a", "s", "f", "i"))
	for _, r := range []string{"", "of1-", "my order", ours[:len(ours)-1], ours + "x", "of2-" + ours[4:]} {
		if c := execution.ClientRef(r); c.Ours() || c.OfAgent("a") || c.OfSleeve("s") || c.OfFief("f") || c.OfIntent("f", "i") {
			t.Errorf("%q is taken for one of ours", r)
		}
	}
}

// TestSaleRefSaysThatItIsTheOwners checks that the reference of the owner's sale is
// told from an agent's, and matches the same scopes.
func TestSaleRefSaysThatItIsTheOwners(t *testing.T) {
	t.Parallel()
	agents := execution.NewClientRef("agent-1", "sleeve-1", "fief-1", "intent-1")
	sale := execution.NewSaleRef("agent-1", "sleeve-1", "fief-1", "intent-1")
	if !sale.Ours() || !sale.OwnersSale() || agents.OwnersSale() || len(sale) != len(agents) {
		t.Errorf("the sale's %q and the agent's %q aren't told apart", sale, agents)
	}
	if !sale.OfAgent("agent-1") || !sale.OfSleeve("sleeve-1") || !sale.OfFief("fief-1") || sale.OfFief("fief-2") {
		t.Errorf("the sale's %q isn't of its agent, sleeve and fief alone", sale)
	}
	if execution.ClientRef("of1s-of-the-owner").OwnersSale() {
		t.Error("a reference the owner gave an order is taken for one of ours")
	}
}
