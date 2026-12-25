package app

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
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
	// Compared is when the latest complete comparison of the fief's account began to read,
	// zero when there never was one. One that failed since says nothing of the fief.
	Compared time.Time
	// Standing are the confirmed ones that it found, in a fixed order.
	Standing []StandingDifference
}

// StandingDifference is a confirmed difference that the latest complete comparison found.
type StandingDifference struct {
	execution.Difference

	// Units and Limit are what was sent, for a difference in the order itself
	// (execution.DifferenceKind.OfOrder) and none for any other.
	Units kernel.Quantity
	Limit kernel.Money
}

// JudgedReader reads what Judged says and the other ports don't.
type JudgedReader interface {
	// AnsweredReports returns the reports of the kept fills that the owner said aren't the
	// fief's and that no approval has named yet.
	AnsweredReports(ctx context.Context, fief fiefs.ID) ([]UnbookedFill, error)
	// Differences counts the fief's confirmed differences.
	Differences(ctx context.Context, fief fiefs.ID) (int, error)
	// StandingDifferences returns when the latest complete comparison of the account began
	// to read, zero for none, with the fief's confirmed differences that it found.
	StandingDifferences(ctx context.Context, account ledger.AccountID, fief fiefs.ID) (time.Time, []execution.Difference, error)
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
	if err = l.differing(ctx, fief, out); err != nil {
		return nil, fmt.Errorf("reading the differences that stand: %w", err)
	}
	return out, nil
}

// differing puts into out what the latest complete comparison found of the fief.
func (l *BudgetLedger) differing(ctx context.Context, fief fiefs.ID, out *Judged) error {
	r, err := l.fiefs.Read(ctx, fief)
	if err != nil {
		return fmt.Errorf("reading the fief: %w", err)
	}
	at, found, err := l.store.StandingDifferences(ctx, r.Fief.Account, fief)
	if err != nil {
		return err //nolint:wrapcheck // the caller says what is read
	}
	out.Compared, out.Standing = at, make([]StandingDifference, 0, len(found))
	for i := range found {
		d := StandingDifference{Difference: found[i]}
		if d.Kind.OfOrder() && d.Intent != "" {
			p, err := l.store.Intent(ctx, d.Intent)
			if err != nil {
				return fmt.Errorf("reading an order that differs: %w", err)
			}
			d.Units, d.Limit = p.Intent.Quantity, p.Intent.Limit
		}
		out.Standing = append(out.Standing, d)
	}
	return nil
}
