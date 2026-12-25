package main

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/ingest"
	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// quoteOf answers every lookup the same and keeps what it was asked.
type quoteOf struct {
	answer ingest.QuoteAnswer
	err    error
	asked  ingest.QuoteRequest
}

func (q *quoteOf) Quote(_ context.Context, req ingest.QuoteRequest) (ingest.QuoteAnswer, error) {
	q.asked = req
	return q.answer, q.err
}

// TestConnectorPrices checks that the price band's price is the connector's latest close
// of the instrument asked for, with its currency, day and source, that another listing's
// is none, and that a connector that can't be asked is an error (D-243).
func TestConnectorPrices(t *testing.T) {
	t.Parallel()
	isin := func(code string) ledger.ISIN {
		i, err := ledger.ParseISIN(code)
		noErr(t, "the ISIN", err)
		return i
	}
	date := func(s string) kernel.Date {
		d, err := kernel.ParseDate(s)
		noErr(t, "the date", err)
		return d
	}
	in := ledger.Instrument{ISIN: isin("PLTEST000010"), Symbol: "TESTA"}
	named := func(of ledger.ISIN, symbol string, closes ...ingest.QuotePoint) ingest.QuoteAnswer {
		return ingest.QuoteAnswer{Source: "market-1", Quote: &ingest.Quote{Listing: ingest.QuoteListing{ISIN: of, Symbol: symbol}, History: closes}}
	}
	answer := func(of ledger.ISIN, closes ...ingest.QuotePoint) ingest.QuoteAnswer {
		return named(of, "TESTA", closes...)
	}
	closes := []ingest.QuotePoint{{Date: date("2026-12-03"), Close: zloty(t, "90")}, {Date: date("2026-12-04"), Close: zloty(t, "100")}}
	for name, tt := range map[string]struct {
		quotes    quoteOf
		none, bad bool
	}{
		"the latest close":     {quotes: quoteOf{answer: answer(in.ISIN, closes...)}},
		"no close":             {quotes: quoteOf{answer: answer(in.ISIN)}, none: true},
		"another ISIN":         {quotes: quoteOf{answer: answer(isin("PLTEST000028"), closes...)}, none: true},
		"another listing":      {quotes: quoteOf{answer: named(in.ISIN, "TESTA.X", closes...)}, none: true},
		"no symbol":            {quotes: quoteOf{answer: named(in.ISIN, "", closes...)}, none: true},
		"no ISIN":              {quotes: quoteOf{answer: answer(ledger.ISIN{}, closes...)}, none: true},
		"several listings":     {quotes: quoteOf{answer: ingest.QuoteAnswer{Source: "market-1"}}, none: true},
		"none listed":          {quotes: quoteOf{err: ingestapp.ErrQuoteNotFound}, none: true},
		"no connector":         {quotes: quoteOf{err: ingestapp.ErrNoQuoteSource}, bad: true},
		"the connector failed": {quotes: quoteOf{err: errSourceDown}, bad: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			prices := &connectorPrices{quotes: &tt.quotes, today: func() kernel.Date { return date("2026-12-05") }}
			got, err := prices.LatestPrice(t.Context(), in)
			if (err != nil) != tt.bad || (got == nil) != (tt.none || tt.bad) {
				t.Fatalf("LatestPrice = %+v, %v", got, err)
			}
			if asked := tt.quotes.asked; asked.Query != "PLTEST000010" || !asked.To.Equal(date("2026-12-05")) {
				t.Errorf("asked for %+v", asked)
			}
			want := execution.LatestPrice{Instrument: in, Price: zloty(t, "100"), Session: date("2026-12-04"), Source: "market-1"}
			if got != nil && !reflect.DeepEqual(*got, want) {
				t.Errorf("LatestPrice = %+v, want the close of the 4th", got)
			}
		})
	}
}

// TestConnectorSymbols checks that an ISIN's symbol is the one of the listing the connector
// answers it with, that there is none when it answers for no ISIN or another, and that a
// connector that can't be asked is an error.
func TestConnectorSymbols(t *testing.T) {
	t.Parallel()
	isin, err := ledger.ParseISIN("PLTEST000010")
	noErr(t, "the ISIN", err)
	other, err := ledger.ParseISIN("PLTEST000028")
	noErr(t, "the other ISIN", err)
	today, err := kernel.ParseDate("2026-12-05")
	noErr(t, "the date", err)
	named := func(of ledger.ISIN, symbol string) ingest.QuoteAnswer {
		return ingest.QuoteAnswer{Source: "market-1", Quote: &ingest.Quote{Listing: ingest.QuoteListing{ISIN: of, Symbol: symbol}}}
	}
	for name, tt := range map[string]struct {
		quotes quoteOf
		want   string
		bad    bool
	}{
		"its listing":          {quotes: quoteOf{answer: named(isin, "TESTA.X")}, want: "TESTA.X"},
		"another ISIN":         {quotes: quoteOf{answer: named(other, "TESTA")}},
		"no ISIN":              {quotes: quoteOf{answer: named(ledger.ISIN{}, "TESTA")}},
		"no symbol":            {quotes: quoteOf{answer: named(isin, "")}},
		"several listings":     {quotes: quoteOf{answer: ingest.QuoteAnswer{Source: "market-1"}}},
		"none listed":          {quotes: quoteOf{err: ingestapp.ErrQuoteNotFound}},
		"no connector":         {quotes: quoteOf{err: ingestapp.ErrNoQuoteSource}, bad: true},
		"the connector failed": {quotes: quoteOf{err: errSourceDown}, bad: true},
	} {
		prices := &connectorPrices{quotes: &tt.quotes, today: func() kernel.Date { return today }}
		got, err := prices.Symbols(t.Context(), isin)
		if (err != nil) != tt.bad || strings.Join(got, " ") != tt.want {
			t.Errorf("%s: Symbols = %q, %v, want %q", name, got, err, tt.want)
		}
		if tt.quotes.asked.Query != "PLTEST000010" {
			t.Errorf("%s: asked for %+v", name, tt.quotes.asked)
		}
	}
}
