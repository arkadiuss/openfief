package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// valuationArgs returns the insertValuation arguments of r: its gross value
// in its own currency and in the reporting currency it names (D-180), or
// the missing input; its net and liquidation values in that currency, or
// what each lacks; and the index reading a missing one names.
func valuationArgs(r *valuation.HoldingValuation) []any {
	var value, currency, reporting, reportingCurrency, missing, net, liquidation, netMissing, liquidationMissing, taxCost, saleCost, index, month *string
	text := func(s string) *string { return &s }
	switch {
	case !r.Valued():
		missing = text(r.Missing.String())
		if m := r.Reading; !m.IsZero() {
			index, month = text(m.Kind.String()), text(monthText(m))
		}
	default:
		value, currency = text(r.Value.Amount().String()), text(r.Value.Currency().String())
		reporting, reportingCurrency = text(r.Reporting.Amount().String()), text(r.Reporting.Currency().String())
		if r.NetValued() {
			net = text(r.Net.Amount().String())
			if r.Basis == valuation.Market {
				taxCost, saleCost = text(r.TaxCost.Amount().String()), text(r.SaleCost.Amount().String())
			}
		} else {
			netMissing = text(r.NetMissing.String())
		}
		if r.LiquidationValued() {
			liquidation = text(r.Liquidation.Amount().String())
		} else {
			liquidationMissing = text(r.LiquidationMissing.String())
		}
	}
	return []any{
		string(r.Account), r.Instrument.ISIN.String(), r.Instrument.Symbol, r.Date.String(), r.Basis.String(),
		r.Quantity.String(), value, currency, reporting, reportingCurrency, r.Source, optionalDate(r.PriceDate), optionalDate(r.RateDate),
		missing, r.Detail, net, liquidation, netMissing, liquidationMissing, taxCost, saleCost, index, month,
	}
}

// monthText is the first day of m's month, as the missing_month column keeps
// it.
func monthText(m valuation.ReadingMonth) string {
	return fmt.Sprintf("%04d-%02d-01", m.Year, int(m.Month))
}

// Valuations returns account's stored valuations dated on or after from
// and on or before to, in date, instrument and basis order.
func (s *Store) Valuations(ctx context.Context, account ledger.AccountID, from, to kernel.Date) ([]valuation.HoldingValuation, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT account_id, isin, symbol, date::text, basis, quantity::text, coalesce(value::text, ''),
		       coalesce(value_currency, ''), coalesce(reporting::text, ''), coalesce(reporting_currency, ''), source, coalesce(price_date::text, ''),
		       coalesce(rate_date::text, ''), coalesce(missing, ''), detail,
		       coalesce(net::text, ''), coalesce(liquidation::text, ''), coalesce(net_missing, ''), coalesce(liquidation_missing, ''),
		       coalesce(tax_cost::text, ''), coalesce(sale_cost::text, ''),
		       coalesce(missing_index, ''), coalesce(missing_month::text, '')
		FROM valuation.holding_valuations
		WHERE account_id = $1 AND date BETWEEN $2 AND $3
		ORDER BY date, isin, symbol COLLATE "C", basis`, string(account), from.String(), to.String())
	if err != nil {
		return nil, fmt.Errorf("loading the valuations of %s: %w", account, err)
	}
	out, err := pgx.CollectRows(rows, scanValuation)
	if err != nil {
		return nil, fmt.Errorf("loading the valuations of %s: %w", account, err)
	}
	return out, nil
}

// scanValuation reads one row of Valuations.
func scanValuation(row pgx.CollectableRow) (valuation.HoldingValuation, error) {
	var account, source, detail string
	var t valuationText
	if err := row.Scan(&account, &t.isin, &t.symbol, &t.day, &t.basis, &t.quantity, &t.value, &t.currency, &t.reporting, &t.reportingCurrency,
		&source, &t.priceDate, &t.rateDate, &t.missing, &detail, &t.net, &t.liquidation, &t.netMissing, &t.liquidationMissing,
		&t.taxCost, &t.saleCost, &t.index, &t.month); err != nil {
		return valuation.HoldingValuation{}, fmt.Errorf("reading a valuation: %w", err)
	}
	v, err := decodeValuation(&t)
	if err != nil {
		return valuation.HoldingValuation{}, fmt.Errorf("%w: valuation of %s: %w", ErrCorrupt, account, err)
	}
	v.Account, v.Source, v.Detail = ledger.AccountID(account), source, detail
	return v, nil
}
