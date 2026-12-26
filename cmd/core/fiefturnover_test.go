package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// latestOf is a connector with one price of every instrument.
type latestOf struct{ price execution.LatestPrice }

// Symbols says that the connector lists nothing: no test asks it for one.
func (*latestOf) Symbols(context.Context, ledger.ISIN) ([]string, error) { return nil, nil }

func (l *latestOf) LatestPrice(_ context.Context, in ledger.Instrument) (*execution.LatestPrice, error) {
	p := l.price
	p.Instrument = in
	return &p, nil
}

// noTurnovers can't read a turnover.
type noTurnovers struct{}

func (noTurnovers) Turnover(context.Context, ledger.Instrument) (execution.Turnover, error) {
	return execution.Turnover{}, errSourceDown
}

// fixedClock always tells one time.
type fixedClock struct{ at time.Time }

func (c *fixedClock) Now(context.Context) (time.Time, error) { return c.at, nil }

// demoVenue returns the simulated broker's venue with the demo's instruments, and one of
// them.
func demoVenue(t *testing.T) (*simulatedVenue, ledger.Instrument) {
	t.Helper()
	ins, err := demo.Instruments()
	noErr(t, "the demo's instruments", err)
	venue := &simulatedVenue{loc: time.UTC}
	for i := range ins {
		venue.trades = append(venue.trades, ins[i].Instrument)
	}
	return venue, venue.trades[0]
}

// TestStoredTurnovers stores the demo's prices and asks what one of its instruments
// traded: 20 days, all before today, and one fewer once a day's volume is gone, however
// many earlier days there are (D-273).
func TestStoredTurnovers(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	pool, err := pgxpool.New(t.Context(), dsn)
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	noErr(t, "migrating", valuationpg.Migrate(t.Context(), pool))
	store, err := valuationpg.NewStore(pool)
	noErr(t, "the store", err)
	venue, in := demoVenue(t)
	today := demoDate(t, "2026-10-28")
	turnovers := &storedTurnovers{prices: store, days: venue, today: func() kernel.Date { return today }}

	got, err := turnovers.Turnover(t.Context(), in)
	if err != nil || len(got.Days) != 0 {
		t.Fatalf("with no stored prices Turnover = %+v, %v; want no days", got, err)
	}
	prices, err := demo.Prices(demoSeed, demoDate(t, "2026-09-01"), today)
	noErr(t, "the demo's prices", err)
	noErr(t, "storing them", store.SavePrices(t.Context(), prices, nil))
	got, err = turnovers.Turnover(t.Context(), in)
	if err != nil || len(got.Days) != 20 || !got.Days[0].Date.Equal(demoDate(t, "2026-09-30")) || !got.Days[19].Date.Equal(demoDate(t, "2026-10-27")) {
		t.Fatalf("Turnover = %+v, %v; want the 20 trading days up to yesterday", got, err)
	}
	_, err = pool.Exec(t.Context(), "UPDATE valuation.prices SET volume = NULL WHERE date = '2026-10-14'")
	noErr(t, "taking a volume away", err)
	if got, err = turnovers.Turnover(t.Context(), in); err != nil || len(got.Days) != 19 {
		t.Errorf("without one day's volume Turnover has %d days, %v; want 19", len(got.Days), err)
	}
}

// TestOnlyTheSimulatedVenueHasACalendar checks that an instrument the simulated broker
// doesn't trade gets no sessions and no turnover, even with a price and volumes, so its
// market data can't be told (D-248, D-278).
func TestOnlyTheSimulatedVenueHasACalendar(t *testing.T) {
	t.Parallel()
	venue, in := demoVenue(t)
	isin, err := ledger.ParseISIN("PLTEST000010")
	noErr(t, "the ISIN", err)
	other := ledger.Instrument{ISIN: isin, Symbol: "TESTA"}
	now := time.Date(2026, time.December, 7, 12, 0, 0, 0, time.UTC) // a Monday
	turnovers := &storedTurnovers{days: venue, today: func() kernel.Date { return demoDate(t, "2026-12-07") }}
	if _, err = turnovers.Turnover(t.Context(), other); !errors.Is(err, errNoCalendar) {
		t.Errorf("Turnover of a real exchange's instrument: err = %v, want errNoCalendar", err)
	}
	price := &latestOf{price: execution.LatestPrice{Price: zloty(t, "100"), Session: demoDate(t, "2026-12-04"), Source: "market-1"}}
	market := executionapp.NewMarketData(price, venue, noTurnovers{}, &fixedClock{at: now})
	if got, gotErr := market.Market(t.Context(), other); !errors.Is(gotErr, errNoCalendar) || got.Quote != nil {
		t.Errorf("Market of a real exchange's instrument = %+v, %v; want errNoCalendar and no quote", got, gotErr)
	}
	got, err := market.Market(t.Context(), in)
	if err != nil || got.Quote == nil || got.Quote.AgeTradingDays != 1 || !got.Closes.Equal(now.Add(12*time.Hour)) {
		t.Errorf("Market = %+v, %v; want Friday's quote, one trading day old, and the close of the day", got, err)
	}
	price.price.Session = kernel.Date{}
	if _, err = market.Market(t.Context(), in); !errors.Is(err, execution.ErrUnusablePrice) {
		t.Errorf("Market of a price without a session: err = %v, want ErrUnusablePrice", err)
	}
}
