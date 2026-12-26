package main

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// TestTheUIKnowsEveryRefusal checks that the rules the UI has words for are those that the
// contexts refuse a signed request by: neither of them may import the other.
func TestTheUIKnowsEveryRefusal(t *testing.T) {
	t.Parallel()
	refused := slices.Concat(fiefsapp.DenialRules(), executionapp.OrderDenialRules())
	slices.Sort(refused)
	if diff := cmp.Diff(slices.Compact(refused), approvals.RefusalRules()); diff != "" {
		t.Errorf("the rules the UI knows (-refused by +known):\n%s", diff)
	}
}
