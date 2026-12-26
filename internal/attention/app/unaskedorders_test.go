package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/attention/app"
)

// unaskedOrders are the fiefs with an order the owner isn't asked about, or the failure to
// find them.
type unaskedOrders struct {
	fiefs []string
	err   error
}

func (u *unaskedOrders) FiefsNotAsked(context.Context) ([]string, error) { return u.fiefs, u.err }

// TestOrdersNotAskedAreTold checks that each fief with an order the owner isn't asked about has
// one item, whatever its name, and that a failure to look clears none.
func TestOrdersNotAskedAreTold(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("f", 200)
	conds, err := app.OrdersNotAsked(&unaskedOrders{fiefs: []string{"fief-1", long}}).Find(t.Context())
	if err != nil || len(conds) != 2 {
		t.Fatalf("Find = %v, %v; want two conditions", conds, err)
	}
	for i, fief := range []string{"fief-1", long} {
		c := &conds[i]
		if bad := c.Validate(); bad != nil || c.Subject != fief || c.Kind != attention.KindOrderNotAsked {
			t.Errorf("condition = %+v, %v; want one about %s", c, bad, fief)
		}
	}
	if !strings.HasPrefix(conds[0].Detail, `Fief "fief-1" has an order that waits for your approval, and OpenFief couldn't ask you for it.`) {
		t.Errorf("detail = %q", conds[0].Detail)
	}
	if _, err = app.OrdersNotAsked(&unaskedOrders{err: errFake}).Find(t.Context()); !errors.Is(err, errFake) {
		t.Errorf("Find with the orders unavailable = %v, want %v", err, errFake)
	}
}

// TestOrderNotAskedIsForTheOwner checks that the item is among the decisions, that the owner's
// own sessions alone see it, and that they can't settle it by hand.
func TestOrderNotAskedIsForTheOwner(t *testing.T) {
	t.Parallel()
	const k = attention.KindOrderNotAsked
	if !attention.OwnerOnly(k) || attention.OwnerResolves(k) || attention.GroupOf(k) != attention.GroupDecisions {
		t.Errorf("owner only %t, settled by hand %t, group %v; want true, false and the decisions", attention.OwnerOnly(k), attention.OwnerResolves(k), attention.GroupOf(k))
	}
}
