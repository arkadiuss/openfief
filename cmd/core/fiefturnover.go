package main

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// pricesBetween reads the stored prices of an instrument from its one source:
// *valuationpg.Store.
type pricesBetween interface {
	PricesBetween(ctx context.Context, instrument string, from, to kernel.Date) ([]valuation.Price, error)
}

var _ pricesBetween = (*valuationpg.Store)(nil)

// turnoverDays tells which completed trading days a turnover asked for today is of, in
// date order: *simulatedVenue.
type turnoverDays interface {
	TurnoverDays(in ledger.Instrument, today kernel.Date) ([]kernel.Date, error)
}

// storedTurnovers tell the fiefs' minimum-liquidity rule what an instrument traded
// (D-273), from the closes and volumes the market-data connectors delivered. Like
// connectorPrices, nothing in serve makes one yet (docs/concepts/fiefs.md, "Not built
// yet").
type storedTurnovers struct {
	prices pricesBetween
	days   turnoverDays
	// today is the date of a question, in the install's time zone.
	today func() kernel.Date
}

var _ executionapp.Turnovers = (*storedTurnovers)(nil)

// Turnover returns what the instrument traded on the last completed trading days, with a
// day the stored prices have no volume of left out. It fails for an instrument whose
// market has no calendar.
func (s *storedTurnovers) Turnover(ctx context.Context, in ledger.Instrument) (execution.Turnover, error) {
	completed, err := s.days.TurnoverDays(in, s.today())
	if err != nil {
		return execution.Turnover{}, fmt.Errorf("the completed trading days: %w", err)
	}
	if len(completed) == 0 {
		return execution.Turnover{}, nil
	}
	prices, err := s.prices.PricesBetween(ctx, in.String(), completed[0], completed[len(completed)-1])
	if err != nil {
		return execution.Turnover{}, fmt.Errorf("the stored volumes: %w", err)
	}
	delivered := make([]execution.MarketDay, 0, len(prices))
	for i := range prices {
		p := &prices[i]
		delivered = append(delivered, execution.MarketDay{Date: p.Date, Close: p.Close, Volume: p.Volume})
	}
	return execution.TurnoverOf(completed, delivered), nil
}
