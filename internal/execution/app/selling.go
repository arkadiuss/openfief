package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrSaleUnsigned reports a sale of the owner's without their passkey signature, or without a part
// of it (D-271). Nothing is sold.
var ErrSaleUnsigned = errors.New("a sale of what a fief holds needs the owner's passkey")

// SignedSale is the owner's sale of everything that one or more suspended or revoked fiefs hold
// (D-245, D-246), as they signed it with their passkey: the percentage and the holdings they were
// shown, not the limit prices worked out from the quotes (D-266). The signature is verified before
// one of these is made (identity's Auth.FinishSale): nothing here can. It is kept with the sales, so
// that it can be verified again.
type SignedSale struct {
	// BelowPercent is how far below the latest quote each order's limit price is (D-266).
	BelowPercent kernel.Decimal
	// Holdings are the fiefs' holdings in the order they were signed.
	Holdings  []SignedHolding
	Signature fiefsapp.OwnerSignature
}

// SignedHolding is a fief's holding as the owner was shown it and signed its sale.
type SignedHolding struct {
	fiefs.ShownHolding

	Fief fiefs.ID
}

// Check fails with ErrSaleUnsigned for a sale whose signature lacks a part. Whatever sells asks it
// before it does anything.
func (s *SignedSale) Check() error {
	if s == nil {
		return ErrSaleUnsigned
	}
	return s.Signature.Check(ErrSaleUnsigned) //nolint:wrapcheck // it is this package's own
}

// Approval names the sale, by the nonce that no other signature has.
func (s *SignedSale) Approval() fiefs.Approval {
	const short = 16
	sum := sha256.Sum256(s.Signature.Nonce)
	return fiefs.Approval(hex.EncodeToString(sum[:short]))
}

// Fiefs returns the fiefs the sale is of, each once, in the order they were signed.
func (s *SignedSale) Fiefs() []fiefs.ID {
	var out []fiefs.ID
	for i := range s.Holdings {
		if id := s.Holdings[i].Fief; !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// shown returns what the owner was shown of the fief.
func (s *SignedSale) shown(fief fiefs.ID) []fiefs.ShownHolding {
	var out []fiefs.ShownHolding
	for i := range s.Holdings {
		if s.Holdings[i].Fief == fief {
			out = append(out, s.Holdings[i].ShownHolding)
		}
	}
	return out
}

// ErrSaleNotServed reports a sell-all of a fief whose account has no trading connection now, in a core
// that doesn't serve the orders the owner places by hand: its orders would wait for good.
var ErrSaleNotServed = errors.New("the account has no trading connection, and this core serves no orders placed by hand")

// Sold is what came of a SignedSale for one fief.
type Sold struct {
	Outcome

	// Intents are the sales, one for each holding, by their IDs: routed on an account with a
	// trading connection, and on one without it awaiting the owner, who places them by hand.
	Intents []execution.Intent
	// Unpriced are the holdings left unsold for want of a price, for the owner to price in
	// another sale (D-271). It is empty for a repeated one.
	Unpriced []fiefs.Unpriced
	// OpenEnded is how many of the sales have no end, since nobody could tell when their session
	// closes: each stays open until the owner cancels it.
	OpenEnded int
	// Repeated says that the signed sale had sold for the fief before, so nothing changed.
	Repeated bool
}

// SignedSales keeps the owner's signed sales, and which one each sale intent was made on.
type SignedSales interface {
	// KeepSale stores the sale with its signature, unless it is stored already, and that the
	// fief's intent id was made on it.
	KeepSale(ctx context.Context, id execution.IntentID, fief fiefs.ID, sale *SignedSale) error
	// SalesOf returns the fief's sale intents made on the sale, in ID order.
	SalesOf(ctx context.Context, fief fiefs.ID, sale fiefs.Approval) ([]execution.IntentID, error)
}

// SaleHolding is a holding of a sell-all as PreviewSale has it. CloseUnknown says that nobody can tell
// now when its session closes, so that a sale of it would have no end.
type SaleHolding struct {
	fiefs.SaleHolding

	CloseUnknown bool
}

// PreviewSale returns what a sale of everything the suspended or revoked fief holds would sell now,
// at which lowest prices for the percentage below the quotes, and which holdings have no price or no
// close that anybody can tell. It changes nothing.
func (l *BudgetLedger) PreviewSale(ctx context.Context, fief fiefs.ID, below kernel.Decimal) ([]SaleHolding, error) {
	rec, err := l.fiefs.Read(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("previewing a sale: reading the fief: %w", err)
	}
	var held []ledger.Instrument
	for i := range rec.Lots {
		held = append(held, rec.Lots[i].Instrument)
	}
	quotes, err := l.saleQuotes(ctx, held)
	if err != nil {
		return nil, fmt.Errorf("previewing a sale: %w", err)
	}
	holdings, err := rec.Fief.PreviewSale(quotes, below)
	if err != nil {
		return nil, fmt.Errorf("previewing a sale: %w", err)
	}
	closes := l.saleCloses(ctx, held)
	out := make([]SaleHolding, 0, len(holdings))
	for i := range holdings {
		_, known := closes[holdings[i].Instrument]
		out = append(out, SaleHolding{SaleHolding: holdings[i], CloseUnknown: holdings[i].Units.Sign() > 0 && !known})
	}
	return out, nil
}

// SellAll sells everything of the fief that no other sale has reserved, on the owner's signed sale
// (execution.SellAll). The sales, their reservations and the signature are stored in one
// transaction, and placing the orders is the gateway's. A sale that covers several fiefs is a
// SellAll of each.
//
// It is the owner's own action, so the fief's mode and rules don't apply (D-271), a kill
// doesn't stop it, and it doesn't wait for a reconciliation: it only sheds risk. It fails
// with ErrUnavailable while the audit log can take no entry or the fees can't be read. A
// holding whose market data can't be read has no price, and doesn't hold back the rest.
//
// It fails with fiefs.ErrSaleChanged when the fief no longer has free to sell just what the owner was
// shown (fiefs.Fief.PriceShown). The limit prices are worked out from the quotes read now (D-266).
//
// The same signed sale of the same fief again changes nothing and returns the sales as they are now.
// One that sold nothing of the fief, since no holding had a price, isn't stored.
//
// Each sale ends at the close of the trading session it is for (D-306), and the owner is told of
// one that leaves units unsold (NeedsOwner.UnsoldSales). One whose close can't be told has no end,
// which Sold.OpenEnded says.
//
// On an account without a trading connection the sales await the owner, who places them by hand. In a
// core that doesn't serve that it fails with ErrSaleNotServed.
func (l *BudgetLedger) SellAll(ctx context.Context, fief fiefs.ID, sale *SignedSale) (Sold, error) {
	out, err := l.sellAll(ctx, fief, sale)
	if err != nil {
		return Sold{}, fmt.Errorf("selling all of the fief: %w", err)
	}
	return out, nil
}

func (l *BudgetLedger) sellAll(ctx context.Context, fief fiefs.ID, sale *SignedSale) (Sold, error) {
	if err := sale.Check(); err != nil {
		return Sold{}, err
	}
	if err := l.saleServed(ctx, fief, sale); err != nil {
		return Sold{}, err
	}
	if err := l.sources.AuditLog(ctx); err != nil {
		return Sold{}, fmt.Errorf("%w: the audit log: %w", ErrUnavailable, err)
	}
	p, err := l.priceSale(ctx, fief, sale)
	if err != nil {
		return Sold{}, err
	}
	var out Sold
	out.Outcome, err = l.change(ctx, fief, func(ctx context.Context, s *step) error {
		before, bad := l.soldBefore(ctx, fief, sale)
		if bad != nil {
			return bad
		}
		if len(before) > 0 {
			out.Repeated, s.same = true, true
			for i := range before {
				out.add(&before[i].Intent, before[i].ExpiresAt)
			}
			return nil
		}
		out.Unpriced, bad = l.sell(ctx, s, p)
		for i := range s.sales {
			out.add(&s.sales[i], s.ends[s.sales[i].Instrument])
		}
		return bad
	})
	return out, err
}

// add adds the sale i, which ends at the time end, zero for one without an end.
func (s *Sold) add(i *execution.Intent, end time.Time) {
	s.Intents = append(s.Intents, *i)
	if end.IsZero() {
		s.OpenEnded++
	}
}

// salePrices is what a sale is priced with, read before the transaction at the time at.
type salePrices struct {
	at      time.Time
	sale    *SignedSale
	shown   []fiefs.ShownHolding
	request fiefs.SellAllRequest
	fees    fiefs.FeeSchedule
	// closes are when the sessions of the holdings' instruments end, without those nobody can tell.
	closes map[ledger.Instrument]time.Time
}

// priceSale reads the fees and the latest quote of each holding of the fief that the owner was shown.
func (l *BudgetLedger) priceSale(ctx context.Context, fief fiefs.ID, sale *SignedSale) (*salePrices, error) {
	p := &salePrices{sale: sale, shown: sale.shown(fief), request: fiefs.SellAllRequest{
		ID: saleID(fief, sale.Approval()), Approval: sale.Approval(), BelowPercent: sale.BelowPercent,
	}}
	var err error
	if p.fees, err = l.sources.Fees(ctx, fief); err != nil {
		return nil, fmt.Errorf("%w: reading the fees: %w", ErrUnavailable, err)
	}
	if p.at, err = l.now(ctx); err != nil {
		return nil, err
	}
	var held []ledger.Instrument
	for i := range p.shown {
		held = append(held, p.shown[i].Instrument)
	}
	if p.request.Quotes, err = l.saleQuotes(ctx, held); err != nil {
		return nil, err
	}
	// A sale whose close isn't known goes out all the same, since it only sheds risk.
	p.closes = l.saleCloses(ctx, held)
	return p, nil
}

// saleCloses returns when the session of each of the instruments ends, without those nobody can tell.
func (l *BudgetLedger) saleCloses(ctx context.Context, held []ledger.Instrument) map[ledger.Instrument]time.Time {
	out, asked := map[ledger.Instrument]time.Time{}, map[ledger.Instrument]bool{}
	for _, in := range held {
		if asked[in] {
			continue
		}
		asked[in] = true
		if closes, failed := l.sources.SessionCloses(ctx, in); failed == nil && !closes.IsZero() {
			out[in] = closes
		}
	}
	return out
}

// saleQuotes returns the latest quote of each of the instruments that has one. One that can't be read
// is one without a price, which the owner is told of.
func (l *BudgetLedger) saleQuotes(ctx context.Context, held []ledger.Instrument) (map[ledger.Instrument]fiefs.Quote, error) {
	out, asked := map[ledger.Instrument]fiefs.Quote{}, map[ledger.Instrument]bool{}
	for _, in := range held {
		if asked[in] {
			continue
		}
		asked[in] = true
		if m, failed := l.sources.Market(ctx, in); failed == nil && m.Quote != nil {
			out[in] = *m.Quote
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("asking for the quotes: %w", err)
	}
	return out, nil
}

// saleID names the fief's part of the sale, and its intents and reservations with it: the same for
// the same signature and fief, and another for any other.
func saleID(fief fiefs.ID, sale fiefs.Approval) string {
	const short = 16
	sum := sha256.Sum256([]byte(string(sale) + "\x00" + string(fief)))
	return "sale-" + hex.EncodeToString(sum[:short])
}

// soldBefore returns the intents the signed sale made for the fief already.
func (l *BudgetLedger) soldBefore(ctx context.Context, fief fiefs.ID, sale *SignedSale) ([]Placed, error) {
	ids, err := l.store.SalesOf(ctx, fief, sale.Approval())
	if err != nil {
		return nil, fmt.Errorf("looking for the sale's intents: %w", err)
	}
	var out []Placed
	for _, id := range ids {
		p, err := l.store.Intent(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("reading a sale: %w", err)
		}
		out = append(out, p)
	}
	return out, nil
}

// sell makes the step the sale priced with p, and returns what has no price. It fails with
// fiefs.ErrSaleChanged when the fief isn't as the owner was shown it, with ErrUnavailable when the
// quotes are too old, and with ErrSaleNotServed when nobody could place the orders.
func (l *BudgetLedger) sell(ctx context.Context, s *step, p *salePrices) ([]fiefs.Unpriced, error) {
	at, err := l.now(ctx)
	if err != nil {
		return nil, err
	}
	if at.Sub(p.at) > maxDataAge {
		return nil, fmt.Errorf("%w: the market data is too old by now", ErrUnavailable)
	}
	for _, closes := range p.closes {
		if over(closes, at) {
			return nil, fmt.Errorf("%w: the trading session has ended meanwhile", ErrUnavailable)
		}
	}
	if refused := s.was.Fief.CanSellAll(); refused != nil {
		return nil, refused //nolint:wrapcheck // it says what was refused
	}
	account, err := l.saleConnection(ctx, s.was)
	if err != nil {
		return nil, err
	}
	request, err := s.was.Fief.PriceShown(&p.request, p.shown)
	if err != nil {
		return nil, err //nolint:wrapcheck // it says what was refused
	}
	next, sales, unpriced, err := execution.SellAll(&s.was.Fief, &request, account, p.fees)
	if err != nil {
		return nil, err //nolint:wrapcheck // it says what was refused
	}
	s.next, s.sales, s.ends, s.sale, s.session, s.same = next, sales, p.closes, p.sale, p.sale.Signature.Session, len(sales) == 0
	return unpriced, nil
}

// saleServed fails with ErrSaleNotServed where saleConnection does, before anything else a sale needs is
// read: what fails of that may pass, and this doesn't by trying again. A sale that was made already passes
// whatever became of the connection, and sellAll returns it once the audit log and the fees can be read.
// So does a fief that can't be sold, which sell refuses.
func (l *BudgetLedger) saleServed(ctx context.Context, fief fiefs.ID, sale *SignedSale) error {
	rec, err := l.fiefs.Read(ctx, fief)
	if err != nil {
		return fmt.Errorf("reading the fief: %w", err)
	}
	if sellable := rec.Fief.CanSellAll() == nil; !sellable {
		return nil
	}
	_, refused := l.saleConnection(ctx, &rec)
	if refused == nil {
		return nil
	}
	before, err := l.soldBefore(ctx, fief, sale)
	if err != nil {
		return err
	}
	if len(before) > 0 {
		return nil
	}
	return refused
}

// saleConnection returns the connection of the fief's account, or fails with ErrSaleNotServed for one
// without any in a core where nobody can place an order by hand.
func (l *BudgetLedger) saleConnection(ctx context.Context, was *fiefsapp.Record) (fiefs.Connection, error) {
	account, err := l.money.Connection(ctx, was)
	if err != nil {
		return "", fmt.Errorf("reading the account's connection: %w", err)
	}
	if account == fiefs.ConnectionTrading {
		return account, nil
	}
	if bad := l.money.ServesMode(fiefs.ModeManual); bad != nil {
		return "", fmt.Errorf("%w: %w", ErrSaleNotServed, bad)
	}
	return account, nil
}

// insertSales stores the sale intents the step made, on the sale the owner signed.
func (l *BudgetLedger) insertSales(ctx context.Context, s *step, at time.Time) error {
	for i := range s.sales {
		if err := l.store.Insert(ctx, &NewIntent{Intent: s.sales[i], ExpiresAt: s.ends[s.sales[i].Instrument]}, at); err != nil {
			return fmt.Errorf("storing a sale: %w", err)
		}
		if err := l.store.KeepSale(ctx, s.sales[i].ID, s.next.ID, s.sale); err != nil {
			return fmt.Errorf("storing a sale: %w", err)
		}
	}
	return nil
}
