package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Sale is the owner's confirmation that everything a suspended or revoked fief holds is to
// be sold (D-245, D-246). One that covers several fiefs, as after a kill, is a Sale of each,
// on the same approval.
type Sale struct {
	Fief fiefs.ID
	// Approval is the owner's passkey approval of the sale (D-271).
	Approval fiefs.Approval
	// BelowPercent is how far below the latest quote each order's limit price is (D-266).
	BelowPercent kernel.Decimal
	// Confirmed is the limit price the owner confirmed of each holding they were shown
	// without a quote.
	Confirmed map[ledger.Instrument]kernel.Money
}

// Sold is what came of a Sale.
type Sold struct {
	Outcome

	// Intents are the sales, one for each holding, by their IDs: routed on an account with a
	// trading connection, and on one without it awaiting the owner, who places them by hand.
	Intents []execution.Intent
	// Unpriced are the holdings left unsold for want of a price, for the owner to price in
	// another sale (D-271). It is empty for a repeated one.
	Unpriced []fiefs.Unpriced
	// Repeated says that the approval had sold for the fief before, so nothing changed.
	Repeated bool
}

// SaleApprovals keeps which approval of the owner each sale intent was made on.
type SaleApprovals interface {
	KeepSale(ctx context.Context, id execution.IntentID, fief fiefs.ID, by fiefs.Approval) error
	// SalesOf returns the fief's sale intents made on the approval, in ID order.
	SalesOf(ctx context.Context, fief fiefs.ID, by fiefs.Approval) ([]execution.IntentID, error)
}

// SellAll sells everything the fief holds that no other sale has reserved, on the owner's
// confirmation (execution.SellAll). The sales, their reservations and the approval are
// stored in one transaction, and placing the orders is the gateway's.
//
// It is the owner's own action, so the fief's mode and rules don't apply (D-271), a kill
// doesn't stop it, and it doesn't wait for a reconciliation: it only sheds risk. It fails
// with ErrUnavailable while the audit log can take no entry or the fees can't be read. A
// holding whose market data can't be read has no price, and doesn't hold back the rest.
//
// The same approval of the same fief again changes nothing and returns the sales as they
// are now. One that sold nothing, since no holding had a price, isn't used.
//
// Each sale ends at the close of the trading session it is for (D-306), and the owner is told of
// one that leaves units unsold (NeedsOwner.UnsoldSales). One whose close can't be told has no end.
func (l *BudgetLedger) SellAll(ctx context.Context, sale *Sale) (Sold, error) {
	out, err := l.sellAll(ctx, sale)
	if err != nil {
		return Sold{}, fmt.Errorf("selling all of the fief: %w", err)
	}
	return out, nil
}

func (l *BudgetLedger) sellAll(ctx context.Context, sale *Sale) (Sold, error) {
	if sale.Approval == "" {
		return Sold{}, fmt.Errorf("%w: a sell-all", fiefs.ErrApprovalNeeded)
	}
	if err := l.sources.AuditLog(ctx); err != nil {
		return Sold{}, fmt.Errorf("%w: the audit log: %w", ErrUnavailable, err)
	}
	p, err := l.priceSale(ctx, sale)
	if err != nil {
		return Sold{}, err
	}
	var out Sold
	out.Outcome, err = l.change(ctx, sale.Fief, func(ctx context.Context, s *step) error {
		before, bad := l.soldBefore(ctx, sale)
		if bad != nil {
			return bad
		}
		if len(before) > 0 {
			out.Intents, out.Repeated, s.same = before, true, true
			return nil
		}
		out.Unpriced, bad = l.sell(ctx, s, p)
		out.Intents = s.sales
		return bad
	})
	return out, err
}

// salePrices is what a sale is priced with, read before the transaction at the time at.
type salePrices struct {
	at      time.Time
	request fiefs.SellAllRequest
	fees    fiefs.FeeSchedule
	// asked are the instruments whose quotes were asked for, and closes when their sessions end.
	asked  map[ledger.Instrument]bool
	closes map[ledger.Instrument]time.Time
}

// priceSale reads the fees and the latest quote of each of the fief's holdings.
func (l *BudgetLedger) priceSale(ctx context.Context, sale *Sale) (*salePrices, error) {
	rec, err := l.fiefs.Read(ctx, sale.Fief)
	if err != nil {
		return nil, fmt.Errorf("reading the fief: %w", err)
	}
	p := &salePrices{asked: map[ledger.Instrument]bool{}, closes: map[ledger.Instrument]time.Time{}, request: fiefs.SellAllRequest{
		ID: sale.id(), Approval: sale.Approval, BelowPercent: sale.BelowPercent, Confirmed: sale.Confirmed, Quotes: map[ledger.Instrument]fiefs.Quote{},
	}}
	if p.fees, err = l.sources.Fees(ctx, sale.Fief); err != nil {
		return nil, fmt.Errorf("%w: reading the fees: %w", ErrUnavailable, err)
	}
	if p.at, err = l.now(ctx); err != nil {
		return nil, err
	}
	for i := range rec.Lots {
		in := rec.Lots[i].Instrument
		if p.asked[in] {
			continue
		}
		p.asked[in] = true
		// One that can't be read is one without a price, which the owner is told of.
		if m, failed := l.sources.Market(ctx, in); failed == nil && m.Quote != nil {
			p.request.Quotes[in] = *m.Quote
		}
		// While it isn't known the sale goes out all the same, since it only sheds risk.
		if closes, failed := l.sources.SessionCloses(ctx, in); failed == nil {
			p.closes[in] = closes
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("asking for the quotes: %w", err)
	}
	return p, nil
}

// id names the sale, and its intents and reservations with it: the same for the same
// approval and fief, and another for any other.
func (s *Sale) id() string {
	const short = 16
	sum := sha256.Sum256([]byte(string(s.Approval) + "\x00" + string(s.Fief)))
	return "sale-" + hex.EncodeToString(sum[:short])
}

// soldBefore returns the intents the sale's approval made for its fief already.
func (l *BudgetLedger) soldBefore(ctx context.Context, sale *Sale) ([]execution.Intent, error) {
	ids, err := l.store.SalesOf(ctx, sale.Fief, sale.Approval)
	if err != nil {
		return nil, fmt.Errorf("looking for the approval's sales: %w", err)
	}
	var out []execution.Intent
	for _, id := range ids {
		p, err := l.store.Intent(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("reading a sale: %w", err)
		}
		out = append(out, p.Intent)
	}
	return out, nil
}

// sell makes the step the sale priced with p, and returns what has no price. It fails with
// fiefsapp.ErrStale when the fief holds something by now that no quote was asked for, and
// with ErrUnavailable when the quotes are too old.
func (l *BudgetLedger) sell(ctx context.Context, s *step, p *salePrices) ([]fiefs.Unpriced, error) {
	at, err := l.now(ctx)
	if err != nil {
		return nil, err
	}
	if at.Sub(p.at) > maxDataAge {
		return nil, fmt.Errorf("%w: the market data is too old by now", ErrUnavailable)
	}
	for i := range s.was.Lots {
		in := s.was.Lots[i].Instrument
		if !p.asked[in] {
			return nil, fmt.Errorf("%w: it holds something new", fiefsapp.ErrStale)
		}
		if over(p.closes[in], at) {
			return nil, fmt.Errorf("%w: the trading session has ended meanwhile", ErrUnavailable)
		}
	}
	account, err := l.money.Connection(ctx, s.was)
	if err != nil {
		return nil, fmt.Errorf("reading the account's connection: %w", err)
	}
	next, sales, unpriced, err := execution.SellAll(&s.was.Fief, &p.request, account, p.fees)
	if err != nil {
		return nil, err //nolint:wrapcheck // it says what was refused
	}
	s.next, s.sales, s.ends, s.approval, s.same = next, sales, p.closes, p.request.Approval, len(sales) == 0
	return unpriced, nil
}

// insertSales stores the sale intents the step made, on its approval.
func (l *BudgetLedger) insertSales(ctx context.Context, s *step, at time.Time) error {
	for i := range s.sales {
		if err := l.store.Insert(ctx, &NewIntent{Intent: s.sales[i], ExpiresAt: s.ends[s.sales[i].Instrument]}, at); err != nil {
			return fmt.Errorf("storing a sale: %w", err)
		}
		if err := l.store.KeepSale(ctx, s.sales[i].ID, s.next.ID, s.approval); err != nil {
			return fmt.Errorf("storing a sale: %w", err)
		}
	}
	return nil
}
