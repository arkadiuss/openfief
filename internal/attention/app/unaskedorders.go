package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/attention"
)

// UnaskedOrders finds the orders of agents that wait for the owner's approval without the
// owner being asked for it. cmd/core implements it over the orders' own records.
type UnaskedOrders interface {
	// FiefsNotAsked returns the fiefs that have any, each once.
	FiefsNotAsked(ctx context.Context) ([]string, error)
}

// OrdersNotAsked is the check that an order which needs the owner's approval doesn't wait
// unnoticed when it can't be put before them (D-130, D-244), with one condition for each fief.
// The detail names no number and no time, since a change of either would open an item again
// that the owner acknowledged.
func OrdersNotAsked(orders UnaskedOrders) Check {
	return Check{Kind: attention.KindOrderNotAsked, Find: func(ctx context.Context) ([]attention.Condition, error) {
		found, err := orders.FiefsNotAsked(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing the fiefs with orders nobody was asked about: %w", err)
		}
		out := make([]attention.Condition, 0, len(found))
		for _, fief := range found {
			out = append(out, attention.Condition{Kind: attention.KindOrderNotAsked, Subject: fief, Detail: fmt.Sprintf(
				"Fief %q has an order that waits for your approval, and OpenFief couldn't ask you for it. "+
					"Only so many of a fief's orders are put before you at once: decide on those that wait, and the next ones follow. "+
					"If none of its orders is among your approvals, something keeps OpenFief from asking, or from ending an order you denied or didn't answer in time, and the core's log says what.",
				cut(fief, maxNameShown))})
		}
		return out, nil
	}}
}
