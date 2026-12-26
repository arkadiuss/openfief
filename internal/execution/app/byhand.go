package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrByHandNotNamed reports an approval of a fief's reactivation that doesn't name just
// what the owner settled by hand of it since the approval before (ByHand).
var ErrByHandNotNamed = errors.New("the approval has to name everything settled by hand since the last one, and nothing else")

// ByHand is what the owner settled by hand of a fief's and that no approval has named
// yet: the one that makes the fief active again names all of it, so that it is signed
// (D-292).
type ByHand struct {
	// Orders are the intents whose orders the owner settled at what was booked, each
	// once, in the order of their names.
	Orders []execution.IntentID
	// Fills are the execution IDs of the kept fills that the owner said aren't the fief's
	// (D-294), likewise.
	Fills []fiefs.FillID
}

// SettledByHand is the owner's word that the order of an intent didn't fill further than
// is booked.
type SettledByHand struct {
	Intent  execution.IntentID
	Fief    fiefs.ID
	Session fiefsapp.OwnerSessionID
	At      time.Time
}

// OwnersWords keeps what the owner settled by hand.
type OwnersWords interface {
	OutsideBooking
	SaleApprovals
	JudgedReader

	// HeldByHand says whether a transaction is held for the intent that the owner hasn't
	// answered for (HandOrders).
	HeldByHand(ctx context.Context, id execution.IntentID) (bool, error)
	// KeepSettled stores that the owner settled an order.
	KeepSettled(ctx context.Context, s *SettledByHand) error
	// KeptReports returns every report kept of the account's fill, but for one the account
	// took (WhyOutsideFief). The order of each has the instrument and the side that the
	// report said, and its intent has its ID and fief alone.
	KeptReports(ctx context.Context, account ledger.AccountID, fill fiefs.FillID) ([]UnbookedFill, error)
	// KeepAnswer stores the owner's answer to the fill, for each reason it is kept for now,
	// so that one kept for another reason later needs an answer of its own.
	KeepAnswer(ctx context.Context, a *KeptAnswer) error
	// HasAnswer says whether the owner answered for the fill and the fief.
	HasAnswer(ctx context.Context, fief fiefs.ID, fill *KeptName) (bool, error)
	// ByHand returns what of the fief's no approval has named yet.
	ByHand(ctx context.Context, fief fiefs.ID) (ByHand, error)
	// NameByHand stores the approval as the one that named it.
	NameByHand(ctx context.Context, fief fiefs.ID, by fiefs.Approval) error
}

// keepWord stores that the owner settled p's order by hand.
func (l *BudgetLedger) keepWord(ctx context.Context, p *Placed, session fiefsapp.OwnerSessionID) error {
	at, err := l.now(ctx)
	if err != nil {
		return err
	}
	if err := l.store.KeepSettled(ctx, &SettledByHand{Intent: p.Intent.ID, Fief: p.Intent.Fief, Session: session, At: at}); err != nil {
		return fmt.Errorf("keeping the owner's word: %w", err)
	}
	return nil
}

// ByHand returns what the owner settled by hand of the fief and has to name when they
// approve it again (Reapprove).
func (l *BudgetLedger) ByHand(ctx context.Context, fief fiefs.ID) (ByHand, error) {
	by, err := l.store.ByHand(ctx, fief)
	if err != nil {
		return ByHand{}, fmt.Errorf("reading what was settled by hand: %w", err)
	}
	return by, nil
}

// nameByHand has the approval of r name what the owner settled by hand of the fief, or
// fails with ErrByHandNotNamed when r says anything else. The caller holds the fief, none
// of whose orders is open: whatever is settled later is of a later order.
func (l *BudgetLedger) nameByHand(ctx context.Context, fief fiefs.ID, r *fiefs.Reactivation) error {
	by, err := l.ByHand(ctx, fief)
	if err != nil {
		return err
	}
	if !slices.Equal(namesOf(by.Orders), sortedNames(r.SettledOrders)) || !slices.Equal(namesOf(by.Fills), sortedNames(namesOf(r.AnsweredFills))) {
		return ErrByHandNotNamed
	}
	if err := l.store.NameByHand(ctx, fief, r.Approval); err != nil {
		return fmt.Errorf("naming what was settled by hand: %w", err)
	}
	return nil
}

// namesOf returns ids as text.
func namesOf[S ~string](ids []S) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, string(id))
	}
	return out
}

// sortedNames returns names in their order.
func sortedNames(names []string) []string {
	out := slices.Clone(names)
	slices.Sort(out)
	return out
}
