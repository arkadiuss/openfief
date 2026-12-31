package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// KeepSale stores the owner's signed sale, unless it is stored already for another of its intents, and
// that the fief's intent id was made on it.
func (s *Store) KeepSale(ctx context.Context, id execution.IntentID, fief fiefs.ID, sale *app.SignedSale) error {
	by, sig := string(sale.Approval()), &sale.Signature
	// Another fief's part of the same sale may be stored at the same moment: it has stored all of this then.
	stored, err := s.db.Exec(ctx, `
		INSERT INTO execution.sale_signature
			(sale_id, below_percent, session_id, origin, expires_at, nonce, credential_id, public_key, authenticator_data, client_data_json, signature)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) ON CONFLICT (sale_id) DO NOTHING`,
		by, sale.BelowPercent.String(), string(sig.Session), sig.Origin, sig.ExpiresAt, []byte(sig.Nonce), []byte(sig.CredentialID), []byte(sig.PublicKey),
		[]byte(sig.AuthenticatorData), []byte(sig.ClientDataJSON), []byte(sig.Assertion))
	if err != nil {
		return fmt.Errorf("storing the sale's signature: %w", err)
	}
	b := &pgx.Batch{}
	if stored.RowsAffected() > 0 {
		for i := range sale.Holdings {
			h := &sale.Holdings[i]
			var price, currency *string
			if h.Pricing == fiefs.SaleAtPrice {
				amount, in := h.Price.Amount().String(), h.Price.Currency().String()
				price, currency = &amount, &in
			}
			b.Queue(`
				INSERT INTO execution.signed_holding (sale_id, position, fief_id, isin, symbol, units, pricing, price, currency)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
				by, i+1, string(h.Fief), h.Instrument.ISIN.String(), h.Instrument.Symbol, h.Units.String(), string(h.Pricing), price, currency)
		}
	}
	b.Queue("INSERT INTO execution.owner_sale (intent_id, fief_id, sale_id) VALUES ($1, $2, $3)", string(id), string(fief), by)
	if err := s.send(ctx, b); err != nil {
		return fmt.Errorf("storing what was sold: %w", err)
	}
	return nil
}

// SalesOf returns the fief's sale intents that were made on the sale, in ID order.
func (s *Store) SalesOf(ctx context.Context, fief fiefs.ID, sale fiefs.Approval) ([]execution.IntentID, error) {
	rows, err := s.db.Query(ctx, "SELECT intent_id FROM execution.owner_sale WHERE sale_id = $1 AND fief_id = $2 ORDER BY intent_id", string(sale), string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing the intents of a sale: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[execution.IntentID])
	if err != nil {
		return nil, fmt.Errorf("listing the intents of a sale: %w", err)
	}
	return out, nil
}

// SignedSale reads the sale that the intent id was made on with the owner's signature, to verify it
// again.
func (s *Store) SignedSale(ctx context.Context, id execution.IntentID) (app.SignedSale, error) {
	var (
		out       app.SignedSale
		by, below string
	)
	sig := &out.Signature
	err := s.db.QueryRow(ctx, `
		SELECT sale_id, below_percent::text, session_id, origin, expires_at, nonce, credential_id, public_key, authenticator_data, client_data_json, signature
		FROM execution.sale_signature JOIN execution.owner_sale USING (sale_id) WHERE intent_id = $1`, string(id)).
		Scan(&by, &below, &sig.Session, &sig.Origin, &sig.ExpiresAt, (*[]byte)(&sig.Nonce), (*[]byte)(&sig.CredentialID), (*[]byte)(&sig.PublicKey),
			(*[]byte)(&sig.AuthenticatorData), (*[]byte)(&sig.ClientDataJSON), (*[]byte)(&sig.Assertion))
	if err != nil {
		return app.SignedSale{}, fmt.Errorf("reading the sale's signature: %w", err)
	}
	sig.ExpiresAt = sig.ExpiresAt.UTC()
	if out.BelowPercent, err = kernel.ParseDecimal(below); err != nil {
		return app.SignedSale{}, fmt.Errorf("reading the sale's percentage: %w", err)
	}
	rows, err := s.db.Query(ctx, `
		SELECT fief_id, isin, symbol, units::text, pricing, COALESCE(price::text, ''), COALESCE(currency, '')
		FROM execution.signed_holding WHERE sale_id = $1 ORDER BY position`, by)
	if err != nil {
		return app.SignedSale{}, fmt.Errorf("reading what was signed: %w", err)
	}
	if out.Holdings, err = pgx.CollectRows(rows, signedHolding); err != nil {
		return app.SignedSale{}, fmt.Errorf("reading what was signed: %w", err)
	}
	return out, nil
}

// signedHolding reads one row of execution.signed_holding.
func signedHolding(row pgx.CollectableRow) (app.SignedHolding, error) {
	var (
		out                                   app.SignedHolding
		isin, symbol, units, amount, currency string
	)
	if err := row.Scan(&out.Fief, &isin, &symbol, &units, &out.Pricing, &amount, &currency); err != nil {
		return app.SignedHolding{}, err //nolint:wrapcheck // the caller says what it reads
	}
	parsed, err := ledger.ParseISIN(isin)
	if err != nil {
		return app.SignedHolding{}, err //nolint:wrapcheck // as above
	}
	out.Instrument = ledger.Instrument{ISIN: parsed, Symbol: symbol}
	d, err := kernel.ParseDecimal(units)
	if err != nil {
		return app.SignedHolding{}, err //nolint:wrapcheck // as above
	}
	out.Units = kernel.NewQuantity(d)
	if amount == "" {
		return out, nil
	}
	in, err := kernel.ParseCurrency(currency)
	if err != nil {
		return app.SignedHolding{}, err //nolint:wrapcheck // as above
	}
	if out.Price, err = kernel.ParseMoney(amount, in); err != nil {
		return app.SignedHolding{}, err //nolint:wrapcheck // as above
	}
	return out, nil
}
