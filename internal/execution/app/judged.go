package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// Judged is what the owner judges when they approve a suspended fief again, beside the
// fief itself.
type Judged struct {
	// Orders are the intents of ByHand.Orders with their orders, in that order.
	Orders []Placed
	// Fills are the reports of ByHand.Fills that the owner answered for, each that says
	// something else once. The order of each has the instrument and the side that the
	// report said.
	Fills []UnbookedFill
	// Differences is how many differences between the fief's books and its broker a
	// comparison ever confirmed, each once however long it stayed. A difference found
	// while the fief is suspended changes nothing of the fief, so only this tells of it.
	Differences int
	// Standing are the confirmed ones that the account's latest complete comparison found,
	// in a fixed order. A comparison that failed since says nothing of them.
	Standing []execution.Difference
}

// JudgedReader reads what Judged says and the other ports don't.
type JudgedReader interface {
	// AnsweredReports returns the reports of the kept fills that the owner said aren't the
	// fief's and that no approval has named yet.
	AnsweredReports(ctx context.Context, fief fiefs.ID) ([]UnbookedFill, error)
	// Differences counts the fief's confirmed differences.
	Differences(ctx context.Context, fief fiefs.ID) (int, error)
	// StandingDifferences returns the fief's confirmed differences that the latest complete
	// comparison of their account found.
	StandingDifferences(ctx context.Context, fief fiefs.ID) ([]execution.Difference, error)
}

// Judged returns what the owner judges when they approve the fief again (Reapprove). The
// orders and the fills are those that ByHand names, no more and no fewer.
func (l *BudgetLedger) Judged(ctx context.Context, fief fiefs.ID) (*Judged, error) {
	by, err := l.ByHand(ctx, fief)
	if err != nil {
		return nil, err
	}
	out := &Judged{Orders: make([]Placed, 0, len(by.Orders))}
	for _, id := range by.Orders {
		p, failed := l.store.Intent(ctx, id)
		if failed != nil {
			return nil, fmt.Errorf("reading an order settled by hand: %w", failed)
		}
		out.Orders = append(out.Orders, p)
	}
	if out.Fills, err = l.store.AnsweredReports(ctx, fief); err != nil {
		return nil, fmt.Errorf("reading the answered fills: %w", err)
	}
	if out.Differences, err = l.store.Differences(ctx, fief); err != nil {
		return nil, fmt.Errorf("counting the differences: %w", err)
	}
	if out.Standing, err = l.store.StandingDifferences(ctx, fief); err != nil {
		return nil, fmt.Errorf("reading the differences that stand: %w", err)
	}
	return out, nil
}
