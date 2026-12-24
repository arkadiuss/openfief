package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var errDown = errors.New("down")

// market is every port of app.MarketData, each part failing when it is down.
type market struct {
	price    *execution.LatestPrice
	sessions []execution.TradingSession
	at       time.Time
	down     string
}

func (m *market) LatestPrice(context.Context, ledger.Instrument) (*execution.LatestPrice, error) {
	return m.price, m.fail("price")
}

func (m *market) Sessions(context.Context, ledger.Instrument, *execution.LatestPrice, time.Time) ([]execution.TradingSession, error) {
	return m.sessions, m.fail("sessions")
}

func (m *market) Turnover(context.Context, ledger.Instrument) (execution.Turnover, error) {
	return execution.Turnover{}, m.fail("turnover")
}

func (m *market) Now(context.Context) (time.Time, error) { return m.at, m.fail("time") }

func (m *market) fail(part string) error {
	if m.down == part {
		return errDown
	}
	return nil
}

// TestMarketDataNeverGuesses checks what is told of an instrument when a part of the
// market data is there, missing or down: a quote only with everything it is made of.
func TestMarketDataNeverGuesses(t *testing.T) {
	t.Parallel()
	pln, err := kernel.ParseCurrency("PLN")
	if err != nil {
		t.Fatal(err)
	}
	day, err := kernel.ParseDate("2026-12-04")
	if err != nil {
		t.Fatal(err)
	}
	opens := time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)
	price := &execution.LatestPrice{Price: kernel.NewMoney(kernel.NewDecimal(100, 0), pln), Session: day, Source: "market-1"}
	for name, tt := range map[string]struct {
		price                *execution.LatestPrice
		down                 string
		ago                  time.Duration
		quote, turnover, bad bool
	}{
		"everything":            {price: price, quote: true, turnover: true},
		"no price":              {turnover: true},
		"the turnover down":     {price: price, down: "turnover", quote: true},
		"the prices down":       {price: price, down: "price", bad: true},
		"the calendar down":     {price: price, down: "sessions", bad: true},
		"the time down":         {price: price, down: "time", bad: true},
		"a price of tomorrow's": {price: price, ago: 24 * time.Hour, bad: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := &market{
				price: tt.price, down: tt.down, at: opens.Add(time.Hour - tt.ago),
				sessions: []execution.TradingSession{{Date: day, Opens: opens, Closes: opens.Add(8 * time.Hour)}},
			}
			got, err := app.NewMarketData(m, m, m, m).Market(t.Context(), ledger.Instrument{})
			if (err != nil) != tt.bad || (got.Quote != nil) != tt.quote || (got.Turnover != nil) != tt.turnover {
				t.Fatalf("Market = %+v, %v", got, err)
			}
			if (got.Source == "market-1") != tt.quote {
				t.Errorf("the quote is from %q", got.Source)
			}
			if tt.quote && got.Quote.Basis != fiefs.QuoteSession {
				t.Errorf("the quote is a %s", got.Quote.Basis)
			}
		})
	}
}
