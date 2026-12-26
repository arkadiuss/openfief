package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/ingest"
	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// quoteAsker asks the owner's market-data connectors for a quote: *ingestapp.Quotes, as its
// ForFiefs returns it, since what is asked tells what a fief trades (D-123).
type quoteAsker interface {
	Quote(ctx context.Context, req ingest.QuoteRequest) (ingest.QuoteAnswer, error)
}

// connectorPrices tells the fiefs' price band the latest price that the owner's own
// market-data connector has (D-243), asked of it each time and never of what was synced.
// It is one of the parts that execution/app.MarketData needs; nothing in serve makes one
// yet (docs/concepts/fiefs.md, "Not built yet").
type connectorPrices struct {
	quotes quoteAsker
	// today is the date of a lookup, in the install's time zone.
	today func() kernel.Date
}

var _ executionapp.LatestPrices = (*connectorPrices)(nil)

// LatestPrice returns the latest close the connector has of the instrument, which it is
// asked for by its ISIN, with no tick, since the connector contract has none. It returns
// nil when the connector doesn't list the instrument, or names several or another one,
// and an error when no connector can be asked. The listing it answers for has to have the
// instrument's symbol too. A provider that writes the symbol another way than the broker
// does has no price then: nothing maps one to the other, and it is never guessed.
func (c *connectorPrices) LatestPrice(ctx context.Context, in ledger.Instrument) (*execution.LatestPrice, error) {
	answer, err := c.ask(ctx, in.ISIN)
	if err != nil {
		return nil, err
	}
	if answer.Quote == nil {
		return nil, nil //nolint:nilnil // the port says nil for none
	}
	listing := ledger.Instrument{ISIN: answer.Quote.Listing.ISIN, Symbol: answer.Quote.Listing.Symbol}
	if listing != in {
		return nil, nil //nolint:nilnil // the port says nil for none
	}
	latest, ok := answer.Quote.Latest()
	if !ok {
		return nil, nil //nolint:nilnil // the port says nil for none
	}
	return &execution.LatestPrice{Instrument: listing, Price: latest.Close, Session: latest.Date, Source: answer.Source}, nil
}

// storedDays is how many days back a stored close is still a latest price. How old one may
// be for an intent is the price band's to say; this only bounds what is read.
const storedDays = 28

// storedLatest tells the latest close that is stored of an instrument. It is for the demo
// alone, whose made-up instruments no market-data connector lists: with real ones the owner's
// connector is asked (connectorPrices, D-243).
type storedLatest struct {
	prices pricesBetween
	// lists are the demo's instruments, those its simulated broker trades.
	lists []ledger.Instrument
	// today is the date of a question, in the install's time zone.
	today func() kernel.Date
}

var _ executionapp.LatestPrices = (*storedLatest)(nil)

// LatestPrice returns the latest stored close of the instrument that isn't after today, with
// no tick, and nil when there is none in the last storedDays days.
func (s *storedLatest) LatestPrice(ctx context.Context, in ledger.Instrument) (*execution.LatestPrice, error) {
	today := s.today()
	stored, err := s.prices.PricesBetween(ctx, in.String(), today.AddDays(-storedDays), today)
	if err != nil {
		return nil, fmt.Errorf("the stored prices: %w", err)
	}
	if len(stored) == 0 {
		return nil, nil //nolint:nilnil // the port says nil for none
	}
	p := &stored[len(stored)-1]
	return &execution.LatestPrice{Instrument: in, Price: p.Close, Session: p.Date, Source: p.Source}, nil
}

// Symbols returns the symbols the demo's instruments have for the ISIN, none for any other
// (execution/app.Sources.Symbols). It reads neither the ledger nor the stored prices, which
// know what the owner holds.
func (s *storedLatest) Symbols(_ context.Context, isin ledger.ISIN) ([]string, error) {
	var out []string
	for _, in := range s.lists {
		if in.ISIN == isin && in.Symbol != "" {
			out = append(out, in.Symbol)
		}
	}
	return out, nil
}

// Symbols returns the symbol of the listing that the connector answers the ISIN with, none
// when it knows no listing or answers for another ISIN, and an error when it can't be asked
// (execution/app.Sources.Symbols). It never says what the owner's ledger calls the
// instrument. It is a lookup of its own, so an intent that is judged costs the provider two.
func (c *connectorPrices) Symbols(ctx context.Context, isin ledger.ISIN) ([]string, error) {
	answer, err := c.ask(ctx, isin)
	if err != nil {
		return nil, err
	}
	if answer.Quote == nil || answer.Quote.Listing.ISIN != isin || answer.Quote.Listing.Symbol == "" {
		return nil, nil
	}
	return []string{answer.Quote.Listing.Symbol}, nil
}

// ask looks the instrument up by its ISIN. The answer has no quote when no connector lists it.
func (c *connectorPrices) ask(ctx context.Context, isin ledger.ISIN) (ingest.QuoteAnswer, error) {
	period, err := ingest.QuotePeriod(kernel.Date{}, kernel.Date{}, c.today())
	if err != nil {
		return ingest.QuoteAnswer{}, fmt.Errorf("the days to ask for: %w", err)
	}
	answer, err := c.quotes.Quote(ctx, ingest.QuoteRequest{Query: isin.String(), From: period.From, To: period.To})
	if errors.Is(err, ingestapp.ErrQuoteNotFound) {
		return ingest.QuoteAnswer{}, nil
	}
	if err != nil {
		return ingest.QuoteAnswer{}, fmt.Errorf("asking the market-data connector: %w", err)
	}
	return answer, nil
}
