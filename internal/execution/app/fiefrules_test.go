package app_test

import (
	"context"
	"errors"
	"slices"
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
	until    time.Time
	down     string
}

func (m *market) LatestPrice(context.Context, ledger.Instrument) (*execution.LatestPrice, error) {
	return m.price, m.fail("price")
}

func (m *market) Symbols(context.Context, ledger.ISIN) ([]string, error) {
	return []string{"TESTA"}, m.fail("symbols")
}

func (m *market) Sessions(context.Context, ledger.Instrument, *execution.LatestPrice, time.Time) (execution.Calendar, error) {
	return execution.Calendar{Sessions: m.sessions, Until: m.until}, m.fail("sessions")
}

func (m *market) NextClose(_ context.Context, _ ledger.Instrument, at time.Time) (time.Time, error) {
	return at.Add(time.Hour), m.fail("close")
}

func (m *market) NextOpen(_ context.Context, _ ledger.Instrument, from time.Time) (time.Time, error) {
	return from.Add(2 * time.Hour), m.fail("open")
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

// parsed returns what parse makes of s.
func parsed[T any](t *testing.T, parse func(string) (T, error), s string) T { //nolint:ireturn // T is a plain value that parse returns
	t.Helper()
	v, err := parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// TestMarketDataSessions checks that a session's close is asked for as of now and its opening as
// of the time given, and that neither is told when the calendar or the clock can't be read.
func TestMarketDataSessions(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	m := &market{at: at}
	d := app.NewMarketData(m, m, m, m)
	if got, err := d.SessionCloses(t.Context(), ledger.Instrument{}); err != nil || !got.Equal(at.Add(time.Hour)) {
		t.Errorf("the session closes at %s, %v; want an hour from now", got, err)
	}
	if got, err := d.SessionOpens(t.Context(), ledger.Instrument{}, at.Add(time.Hour)); err != nil || !got.Equal(at.Add(3*time.Hour)) {
		t.Errorf("the session opens at %s, %v; want two hours after the time given", got, err)
	}
	for _, m.down = range []string{"close", "time"} {
		if _, err := d.SessionCloses(t.Context(), ledger.Instrument{}); !errors.Is(err, errDown) {
			t.Errorf("the close without the %s: %v, want errDown", m.down, err)
		}
	}
	m.down = "open"
	if _, err := d.SessionOpens(t.Context(), ledger.Instrument{}, at); !errors.Is(err, errDown) {
		t.Errorf("the opening without the calendar: %v, want errDown", err)
	}
}

// TestMarketDataSymbols checks that the instrument's symbols are the connector's, and none
// are told when it is down.
func TestMarketDataSymbols(t *testing.T) {
	t.Parallel()
	isin := parsed(t, ledger.ParseISIN, "PLTEST000010")
	m := &market{}
	got, err := app.NewMarketData(m, m, m, m).Symbols(t.Context(), isin)
	if err != nil || !slices.Equal(got, []string{"TESTA"}) {
		t.Errorf("Symbols = %v, %v", got, err)
	}
	m.down = "symbols"
	if got, err = app.NewMarketData(m, m, m, m).Symbols(t.Context(), isin); !errors.Is(err, errDown) || got != nil {
		t.Errorf("Symbols of a connector that is down = %v, %v", got, err)
	}
}

// TestMarketDataNeverGuesses checks what is told of an instrument when a part of the
// market data is there, missing or down: a quote only with everything it is made of.
func TestMarketDataNeverGuesses(t *testing.T) {
	t.Parallel()
	pln := parsed(t, kernel.ParseCurrency, "PLN")
	day := parsed(t, kernel.ParseDate, "2026-12-04")
	opens := time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)
	in := ledger.Instrument{ISIN: parsed(t, ledger.ParseISIN, "PLTEST000010"), Symbol: "TESTA"}
	price := &execution.LatestPrice{Instrument: in, Price: kernel.NewMoney(kernel.NewDecimal(100, 0), pln), Session: day, Source: "market-1"}
	elsewhere := *price
	elsewhere.Instrument.Symbol = "TESTA.X"
	for name, tt := range map[string]struct {
		price                *execution.LatestPrice
		down                 string
		ago, ended           time.Duration
		quote, turnover, bad bool
	}{
		"everything":            {price: price, quote: true, turnover: true},
		"no price":              {turnover: true},
		"the turnover down":     {price: price, down: "turnover", quote: true},
		"the prices down":       {price: price, down: "price", bad: true},
		"the calendar down":     {price: price, down: "sessions", bad: true},
		"the close down":        {price: price, down: "close", bad: true},
		"the time down":         {price: price, down: "time", bad: true},
		"another listing":       {price: &elsewhere, turnover: true},
		"a calendar that ended": {price: price, ended: time.Minute, bad: true},
		"a price of tomorrow's": {price: price, ago: 24 * time.Hour, bad: true},
		"a price of 31 days":    {price: price, ago: -31 * 24 * time.Hour, down: "sessions", bad: true},
		"a price of 32 days":    {price: price, ago: -32 * 24 * time.Hour, down: "sessions", turnover: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := &market{
				price: tt.price, down: tt.down, at: opens.Add(time.Hour - tt.ago),
				until: opens.Add(time.Hour - tt.ago - tt.ended), sessions: []execution.TradingSession{{Date: day, Opens: opens, Closes: opens.Add(8 * time.Hour)}},
			}
			got, err := app.NewMarketData(m, m, m, m).Market(t.Context(), in)
			if (err != nil) != tt.bad || (got.Quote != nil) != tt.quote || (got.Turnover != nil) != tt.turnover {
				t.Fatalf("Market = %+v, %v", got, err)
			}
			if (got.Source == "market-1") != tt.quote || got.Closes.IsZero() == tt.quote {
				t.Errorf("the quote is from %q, in a session that closes at %s", got.Source, got.Closes)
			}
			if tt.quote && got.Quote.Basis != fiefs.QuoteSession {
				t.Errorf("the quote is a %s", got.Quote.Basis)
			}
		})
	}
}
