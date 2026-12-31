package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/selling"
	"github.com/arkadiuss/openfief/internal/views/connectapi"
)

// quotesWithin is how long the latest prices of a sale may take: one that doesn't come makes a holding
// without a price.
const quotesWithin = 15 * time.Second

// saleDesk is what the owner sells everything through that suspended or revoked fiefs hold (D-245,
// D-246, D-271): identity verifies the signature, the budget ledger makes the orders and the gateway
// places them.
type saleDesk struct {
	signer interface {
		BeginSale(ctx context.Context, origin, token, below string, holdings []identity.SaleOrderHolding) (identityapp.Started, error)
		FinishSale(ctx context.Context, origin, token, ceremonyID string, credential []byte) (identityapp.SignedSale, error)
	}
	owners *ownerSessions
	// books prices and orders the sales, and gateway cancels them. Both are nil while trading is off.
	books interface {
		PreviewSale(ctx context.Context, fief fiefs.ID, below kernel.Decimal) ([]executionapp.SaleHolding, error)
		SellAll(ctx context.Context, fief fiefs.ID, sale *executionapp.SignedSale) (executionapp.Sold, error)
	}
	gateway interface {
		CancelSale(ctx context.Context, s *executionapp.OpenSale, ownerSession fiefsapp.OwnerSessionID) error
	}
	// modes says whether this core serves the orders that the owner places by hand; nil while trading is
	// off.
	modes interface {
		ServesMode(mode fiefs.Mode) error
	}
	fiefs   *fiefspg.Store
	orders  *executionpg.Store
	names   *fiefPages
	trading tradingConnections
	log     *slog.Logger
}

var _ selling.Core = (*saleDesk)(nil)

// withKillsAndSales gives c what the owner signs to stop agents and to sell what their fiefs hold.
func withKillsAndSales(c *core, pool *pgxpool.Pool, cfg *serveConfig, auth *identityapp.Auth, browser identityconnect.Callers, now func() time.Time, log *slog.Logger) (*core, error) {
	c, err := withKills(c, pool, cfg, auth, browser, now, log)
	if err != nil {
		return nil, err
	}
	return withSales(c, pool, cfg, auth, browser, log), nil
}

// withSales mounts the SaleService on c's plugin port next to the others, as withKills does the
// KillService: for the owner's session alone, and nothing stores its responses.
func withSales(c *core, pool *pgxpool.Pool, cfg *serveConfig, auth *identityapp.Auth, browser identityconnect.Callers, log *slog.Logger) *core {
	db := joined(pool)
	desk := &saleDesk{
		signer: auth, owners: &ownerSessions{auth: auth, origins: cfg.Auth.Origins, noSession: selling.ErrNoSession, notOwner: selling.ErrNotOwner},
		fiefs: fiefspg.New(db), orders: executionpg.New(db), names: newFiefPages(c.deps, c.trading, nil), log: log,
	}
	if t := c.trading; t != nil {
		desk.books, desk.gateway, desk.trading, desk.modes = t.ledger, t.gateway, t.connections, t.fiefs
	}
	path, handler := connectapi.NewSales(selling.New(desk.owners, desk), identityconnect.NewCallerInterceptor(browser, log), log)
	mux := http.NewServeMux()
	mux.Handle(path, noStore(handler))
	mux.Handle("/", c.pluginPort)
	c.pluginPort = mux
	return c
}

// Preview reads what a sale would sell.
func (d *saleDesk) Preview(ctx context.Context, of *views.SaleOf, below *kernel.Decimal) (views.SalePreview, error) {
	out := views.SalePreview{BelowPercent: fiefs.DefaultSalePercent(), Trading: d.books != nil}
	if below != nil {
		out.BelowPercent = *below
	}
	if err := fiefs.CheckSalePercent(out.BelowPercent); err != nil {
		return views.SalePreview{}, fmt.Errorf("%w: %w", selling.ErrInvalidPercent, err)
	}
	ids, err := d.fiefsOf(ctx, of)
	if err != nil {
		return views.SalePreview{}, err
	}
	around, err := d.names.around(ctx)
	if err != nil {
		return views.SalePreview{}, err
	}
	for _, id := range ids {
		f, err := d.fief(ctx, id, around, out.BelowPercent)
		if err != nil {
			return views.SalePreview{}, err
		}
		if of.Scope == nil || len(f.Holdings) > 0 {
			out.Fiefs = append(out.Fiefs, f)
		}
	}
	return out, nil
}

// Begin asks for the owner's signature.
func (d *saleDesk) Begin(ctx context.Context, by selling.Caller, order *views.SaleOrder) (selling.Ceremony, error) {
	if d.books == nil {
		return selling.Ceremony{}, selling.ErrTradingOff
	}
	if err := fiefs.CheckSalePercent(order.BelowPercent); err != nil {
		return selling.Ceremony{}, fmt.Errorf("%w: %w", selling.ErrInvalidPercent, err)
	}
	holdings := make([]identity.SaleOrderHolding, 0, len(order.Holdings))
	for i := range order.Holdings {
		h := &order.Holdings[i]
		row := identity.SaleOrderHolding{Fief: h.Fief, ISIN: h.Instrument.ISIN.String(), Symbol: h.Instrument.Symbol, Units: h.Units.String(), Pricing: string(h.Pricing)}
		if h.Price != nil {
			row.Price, row.Currency = h.Price.Amount().String(), h.Price.Currency().String()
		}
		holdings = append(holdings, row)
	}
	got, err := d.signer.BeginSale(ctx, by.Origin, by.SessionToken, order.BelowPercent.String(), holdings)
	if err != nil {
		return selling.Ceremony{}, saleRefused(err)
	}
	return selling.Ceremony{ID: got.CeremonyID, Options: got.Options, ExpiresAt: got.ExpiresAt}, nil
}

// Sell verifies the owner's signature and orders the sale of each fief it names, one after another. A
// fief that can't be sold leaves the others alone.
func (d *saleDesk) Sell(ctx context.Context, by selling.Caller, ceremony string, credential []byte) (views.SaleResult, error) {
	if d.books == nil {
		return views.SaleResult{}, selling.ErrTradingOff
	}
	vctx, cancel := context.WithTimeout(ctx, verifyWithin)
	signed, err := d.signer.FinishSale(vctx, by.Origin, by.SessionToken, ceremony, credential)
	cancel()
	if err != nil {
		return views.SaleResult{}, saleRefused(err)
	}
	sale, err := signedSaleOf(&signed)
	if err != nil {
		return views.SaleResult{}, fmt.Errorf("%w: %w", selling.ErrNotSigned, err)
	}
	out := views.SaleResult{BelowPercent: sale.BelowPercent}
	for _, id := range sale.Fiefs() {
		sctx, stop := context.WithTimeout(ctx, quotesWithin)
		sold, err := d.books.SellAll(sctx, id, sale)
		stop()
		outcome := saleOutcome(err)
		if outcome == views.SaleFailed {
			d.log.LogAttrs(ctx, slog.LevelError, "a sale of the owner's failed", slog.String("fief", string(id)),
				slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
		}
		out.Fiefs = append(out.Fiefs, views.SoldFief{ID: string(id), Outcome: outcome, Orders: len(sold.Intents), Unpriced: len(sold.Unpriced), OpenEnded: sold.OpenEnded})
	}
	return out, nil
}

// saleOutcome says what a sale that ended with err did.
func saleOutcome(err error) views.SaleOutcome {
	switch {
	case err == nil:
		return views.SaleSold
	case errors.Is(err, fiefs.ErrSaleChanged):
		return views.SaleChanged
	case errors.Is(err, executionapp.ErrUnavailable):
		return views.SaleUnavailable
	case errors.Is(err, executionapp.ErrSaleNotServed):
		return views.SaleNoConnection
	case errors.Is(err, fiefs.ErrNotActive), errors.Is(err, fiefsapp.ErrUnknownFief), errors.Is(err, fiefs.ErrInvalidAmount):
		return views.SaleRefused
	}
	return views.SaleFailed
}

// Cancel cancels the owner's own sale.
func (d *saleDesk) Cancel(ctx context.Context, by selling.Caller, order string) error {
	session, err := d.owners.OwnerSession(ctx, by.Origin, by.SessionToken)
	if err != nil {
		return err
	}
	if d.gateway == nil {
		return selling.ErrTradingOff
	}
	id := execution.IntentID(order)
	fief, err := d.orders.Fief(ctx, id)
	if errors.Is(err, executionapp.ErrUnknownIntent) {
		return fmt.Errorf("%w: %w", selling.ErrUnknown, err)
	}
	if err != nil {
		return err //nolint:wrapcheck // the store says what it did
	}
	err = d.gateway.CancelSale(ctx, &executionapp.OpenSale{Fief: fief, OpenOrder: executionapp.OpenOrder{Intent: id}}, fiefsapp.OwnerSessionID(session))
	if err == nil {
		return nil
	}
	if is := cancelRefused(err); is != nil {
		return fmt.Errorf("%w: %w", is, err)
	}
	d.log.LogAttrs(ctx, slog.LevelError, "cancelling a sale of the owner's isn't done; the gateway goes on with it",
		slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
	return fmt.Errorf("%w: %w", selling.ErrCancelUnconfirmed, err)
}

// cancelRefused returns the sales' error for one of the gateway's that it doesn't go on after, and nil
// for any other.
func cancelRefused(err error) error {
	for _, r := range []struct{ of, is error }{
		{executionapp.ErrNotOwnersSale, selling.ErrNotASale},
		{executionapp.ErrUnknownIntent, selling.ErrUnknown},
		{executionapp.ErrNoConnection, selling.ErrPlacedByHand},
		{executionapp.ErrHeldForOwner, selling.ErrTransactionHeld},
		{execution.ErrTransition, selling.ErrSaleMovedOn},
	} {
		if errors.Is(err, r.of) {
			return r.is
		}
	}
	return nil
}

// fiefsOf returns the fiefs that of names. A fief or an order there isn't fails with
// selling.ErrUnknown.
func (d *saleDesk) fiefsOf(ctx context.Context, of *views.SaleOf) ([]fiefs.ID, error) {
	if of.Scope != nil {
		scope, err := fiefsScope(*of.Scope)
		if err != nil {
			return nil, err
		}
		return d.fiefs.InScope(ctx, scope) //nolint:wrapcheck // the store says what it did
	}
	if of.Order != "" {
		id, err := d.orders.Fief(ctx, execution.IntentID(of.Order))
		if errors.Is(err, executionapp.ErrUnknownIntent) {
			return nil, fmt.Errorf("%w: %w", selling.ErrUnknown, err)
		}
		return []fiefs.ID{id}, err //nolint:wrapcheck // the store says what it did
	}
	out := make([]fiefs.ID, 0, len(of.Fiefs))
	for _, id := range of.Fiefs {
		out = append(out, fiefs.ID(id))
	}
	return out, nil
}

// fief returns the fief id with what a sale of it would sell.
func (d *saleDesk) fief(ctx context.Context, id fiefs.ID, around *fiefSurroundings, below kernel.Decimal) (views.SaleFief, error) {
	rec, err := d.fiefs.Read(ctx, id)
	if errors.Is(err, fiefsapp.ErrUnknownFief) {
		return views.SaleFief{}, fmt.Errorf("%w: %w", selling.ErrUnknown, err)
	}
	if err != nil {
		return views.SaleFief{}, err //nolint:wrapcheck // the store says what it did
	}
	out := views.SaleFief{
		ID: string(id), Agent: string(rec.Agent), SleeveName: around.sleeves[string(rec.Sleeve)], AccountName: around.accounts[rec.Fief.Account],
		State: string(rec.Fief.State), Currency: rec.Fief.Budget.Lease().Currency(), Connected: d.trading.has(rec.Fief.Account),
		Sellable: rec.Fief.CanSellAll() == nil,
	}
	if !out.Sellable || d.books == nil {
		return out, nil
	}
	out.ByHand = !out.Connected && d.modes.ServesMode(fiefs.ModeManual) == nil
	ctx, cancel := context.WithTimeout(ctx, quotesWithin)
	defer cancel()
	held, err := d.books.PreviewSale(ctx, id, below)
	if err != nil {
		return views.SaleFief{}, err //nolint:wrapcheck // the ledger says what failed
	}
	for i := range held {
		h := views.SaleHolding{Instrument: held[i].Instrument, Units: held[i].Units, OnSale: held[i].OnSale, CloseUnknown: held[i].CloseUnknown}
		if held[i].Priced() {
			h.Latest, h.Lowest, h.AgeTradingDays = &held[i].Quote.Price, &held[i].Limit, held[i].Quote.AgeTradingDays
		}
		out.Holdings = append(out.Holdings, h)
	}
	return out, nil
}

// saleRefused maps an error of identity's to one of the sales'.
func saleRefused(err error) error {
	for _, r := range []struct{ of, is error }{
		{identityapp.ErrInvalidSession, selling.ErrNoSession},
		{identityapp.ErrForbidden, selling.ErrNotOwner},
		{identityapp.ErrNoPasskeyHere, selling.ErrNoPasskey},
		{identityapp.ErrSaleNotSigned, selling.ErrNotSigned},
		{identityapp.ErrCeremony, selling.ErrCeremonyOver},
		{identityapp.ErrInvalidRequest, views.ErrInvalidSale},
	} {
		if errors.Is(err, r.of) {
			return fmt.Errorf("%w: %w", r.is, err)
		}
	}
	return err
}

// signedSaleOf returns the sale identity verified, for the context that carries it out.
func signedSaleOf(s *identityapp.SignedSale) (*executionapp.SignedSale, error) {
	below, err := kernel.ParseDecimal(s.Order.BelowPercent)
	if err != nil {
		return nil, err //nolint:wrapcheck // it says what is wrong with the number
	}
	out := &executionapp.SignedSale{BelowPercent: below, Signature: ownerSignature(s.Order.Session, s.Order.ExpiresAt, &s.Signature)}
	for i := range s.Order.Holdings {
		h, err := signedHoldingOf(&s.Order.Holdings[i])
		if err != nil {
			return nil, err
		}
		out.Holdings = append(out.Holdings, h)
	}
	return out, nil
}

func signedHoldingOf(h *identity.SaleOrderHolding) (executionapp.SignedHolding, error) {
	isin, err := ledger.ParseISIN(h.ISIN)
	if err != nil {
		return executionapp.SignedHolding{}, err //nolint:wrapcheck // it says what is wrong with it
	}
	units, err := kernel.ParseDecimal(h.Units)
	if err != nil {
		return executionapp.SignedHolding{}, err //nolint:wrapcheck // as above
	}
	out := executionapp.SignedHolding{Fief: fiefs.ID(h.Fief), ShownHolding: fiefs.ShownHolding{
		Instrument: ledger.Instrument{ISIN: isin, Symbol: h.Symbol}, Units: kernel.NewQuantity(units), Pricing: fiefs.SalePricing(h.Pricing),
	}}
	if h.Price == "" {
		return out, nil
	}
	currency, err := kernel.ParseCurrency(h.Currency)
	if err != nil {
		return executionapp.SignedHolding{}, err //nolint:wrapcheck // as above
	}
	if out.Price, err = kernel.ParseMoney(h.Price, currency); err != nil {
		return executionapp.SignedHolding{}, err //nolint:wrapcheck // as above
	}
	return out, nil
}
