package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/jurisdiction"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
	"github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// inputs are synthetic inputs of every kind.
type inputs struct {
	prices   []valuation.Price
	rates    []valuation.FXRate
	readings []valuation.IndexReading
	bond     ledger.ISIN
	terms    pl.Terms
}

func syntheticInputs(t *testing.T) inputs {
	t.Helper()
	etf := instrument(t, etfISIN, "SYNTH").String()
	usd, err := kernel.ParseCurrency("USD")
	if err != nil {
		t.Fatal(err)
	}
	series, err := pl.ParseSeries("EDO0336")
	if err != nil {
		t.Fatal(err)
	}
	return inputs{
		prices: []valuation.Price{
			{Instrument: etf, Date: date(t, "2026-03-02"), Close: money(t, "101.37", "USD"), Source: "vendor"},
			{Instrument: etf, Date: date(t, "2026-03-03"), Close: money(t, "102.5", "USD"), Source: "vendor"},
		},
		rates:    []valuation.FXRate{{Currency: usd, Base: money(t, "0", "PLN").Currency(), Date: date(t, "2026-03-02"), Rate: dec(t, "4.0123"), Source: "nbp-a"}},
		readings: []valuation.IndexReading{{Kind: valuation.CPI, Year: 2026, Month: time.January, Value: dec(t, "0.029"), Source: "gus"}},
		bond:     instrument(t, bondISIN, "EDO0336").ISIN,
		terms:    pl.Terms{Series: series, FirstPeriodRate: dec(t, "0.0560"), Margin: dec(t, "0.02"), EarlyRedemptionFee: money(t, "3.00", "PLN")},
	}
}

// saveInputs stores in, writing the second price twice to show that an
// upsert replaces it.
func saveInputs(t *testing.T, store *postgres.Store, in *inputs) {
	t.Helper()
	ctx := t.Context()
	first := in.prices[1]
	first.Close = money(t, "1", "USD")
	err := store.SavePrices(ctx, []valuation.Price{in.prices[0], first}, nil)
	if err == nil {
		err = store.SavePrices(ctx, in.prices[1:], nil)
	}
	if err == nil {
		err = store.SaveFXRates(ctx, in.rates, nil)
	}
	if err == nil {
		err = store.SaveIndexReadings(ctx, in.readings, nil)
	}
	if err == nil {
		err = store.SaveBondTerms(ctx, in.bond, &in.terms, "treasury-bonds", nil)
	}
	if err == nil {
		err = store.SaveTaxWrapper(ctx, acc2, "oki", nil)
	}
	if err != nil {
		t.Fatalf("saving inputs: %v", err)
	}
}

func TestInputsRoundTrip(t *testing.T) {
	t.Parallel()
	store, _ := newStore(t)
	ctx := t.Context()
	in := syntheticInputs(t)
	saveInputs(t, store, &in)

	gotPrices, err := store.Prices(ctx, in.prices[0].Instrument, date(t, "2026-03-03"))
	check(t, "prices", in.prices, gotPrices, err)
	gotPrices, err = store.Prices(ctx, in.prices[0].Instrument, date(t, "2026-03-02"))
	check(t, "prices through 2026-03-02", in.prices[:1], gotPrices, err)
	gotRates, err := store.FXRates(ctx, in.rates[0].Currency, date(t, "2026-03-09"))
	check(t, "FX rates", in.rates, gotRates, err)
	gotReadings, err := store.IndexReadings(ctx)
	check(t, "index readings", in.readings, gotReadings, err)
	gotTerms, ok, err := store.BondTerms(ctx, in.bond)
	check(t, "bond terms", in.terms, gotTerms, err)
	_, notBond, err := store.BondTerms(ctx, instrument(t, etfISIN, "SYNTH").ISIN)
	if !ok || notBond || err != nil {
		t.Errorf("BondTerms found: bond %v, ETF %v, %v", ok, notBond, err)
	}
	w1, ok1, err1 := store.TaxWrapper(ctx, acc1)
	w2, ok2, err2 := store.TaxWrapper(ctx, acc2)
	if w1 != "" || ok1 || w2 != "oki" || !ok2 || err1 != nil || err2 != nil {
		t.Errorf("TaxWrapper = %q %v, %q %v (%v, %v); want none and OKI", w1, ok1, w2, ok2, err1, err2)
	}
}

// TestBondTermsAttribution stores terms read from published data with
// their attribution, then terms the owner entered for the same series,
// which replace them and their attribution: the latest entry wins (D-97).
func TestBondTermsAttribution(t *testing.T) {
	t.Parallel()
	store, _ := newStore(t)
	ctx := t.Context()
	in := syntheticInputs(t)
	published := in.terms
	published.Attribution = &pl.Attribution{
		Publisher: "Ministerstwo Finansów", Dataset: "Dane dotyczące obligacji detalicznych", License: "CC BY 4.0",
		URL: "https://www.example.org/attachment/x", Made: date(t, "2026-10-26"),
		Fetched: time.Date(2026, time.November, 7, 6, 0, 0, 0, time.UTC), Processing: "read",
	}
	err := store.SaveBondTerms(ctx, in.bond, &published, "treasury-bonds", nil)
	if err != nil {
		t.Fatalf("SaveBondTerms: %v", err)
	}
	got, _, err := store.BondTerms(ctx, in.bond)
	check(t, "published terms", published, got, err)
	entered := in.terms
	entered.FirstPeriodRate = dec(t, "0.0575")
	if err = store.SaveBondTerms(ctx, in.bond, &entered, "treasury-bonds", nil); err != nil {
		t.Fatalf("SaveBondTerms: %v", err)
	}
	got, _, err = store.BondTerms(ctx, in.bond)
	check(t, "the owner's terms", entered, got, err)
}

// TestBondFeeSource stores where a series' fee came from with its terms
// and lists every stored series' terms; the owner's fee replaces only the
// fee and its source, and a series without terms has no fee to change
// (D-97).
func TestBondFeeSource(t *testing.T) {
	t.Parallel()
	store, _ := newStore(t)
	ctx := t.Context()
	in := syntheticInputs(t)
	assumed := in.terms
	assumed.FeeSource = pl.FeeAssumed
	if err := store.SaveBondTerms(ctx, in.bond, &assumed, "treasury-bonds", nil); err != nil {
		t.Fatalf("SaveBondTerms: %v", err)
	}
	all, err := store.AllBondTerms(ctx)
	check(t, "every stored series' terms", map[ledger.ISIN]pl.Terms{in.bond: assumed}, all, err)
	fee := money(t, "2.50", "PLN")
	if saveErr := store.SaveBondFee(ctx, in.bond, fee, pl.FeeEntered, nil); saveErr != nil {
		t.Fatalf("SaveBondFee: %v", saveErr)
	}
	owner := assumed
	owner.EarlyRedemptionFee, owner.FeeSource = fee, pl.FeeEntered
	got, _, err := store.BondTerms(ctx, in.bond)
	check(t, "the owner's fee", owner, got, err)
	other := instrument(t, etfISIN, "SYNTH").ISIN
	if saveErr := store.SaveBondFee(ctx, other, fee, pl.FeeEntered, nil); !errors.Is(saveErr, postgres.ErrNoBondTerms) {
		t.Errorf("SaveBondFee without terms: %v, want ErrNoBondTerms", saveErr)
	}
}

func check[T any](t *testing.T, what string, want, got T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("%s (-want +got):\n%s", what, diff)
	}
}

// TestExemptionClasses checks the owner's classifications (D-132): none at
// first, one per instrument, and setting one again replaces it.
func TestExemptionClasses(t *testing.T) {
	t.Parallel()
	store, _ := newStore(t)
	ctx := t.Context()
	got, err := store.ExemptionClasses(ctx)
	check(t, "no classes", map[string]jurisdiction.ExemptionClass{}, got, err)
	for _, c := range []jurisdiction.ExemptionClass{"other", "investment"} {
		if saveErr := store.SaveExemptionClass(ctx, etfISIN, c); saveErr != nil {
			t.Fatalf("SaveExemptionClass: %v", saveErr)
		}
	}
	if saveErr := store.SaveExemptionClass(ctx, otherISIN, "savings"); saveErr != nil {
		t.Fatalf("SaveExemptionClass: %v", saveErr)
	}
	got, err = store.ExemptionClasses(ctx)
	check(t, "classes", map[string]jurisdiction.ExemptionClass{etfISIN: "investment", otherISIN: "savings"}, got, err)
	if saveErr := store.SaveExemptionClass(ctx, etfISIN, ""); saveErr == nil {
		t.Error("stored an empty class")
	}
}

func TestReplaceValuations(t *testing.T) {
	t.Parallel()
	store, _ := newStore(t)
	ctx := t.Context()
	etf := instrument(t, etfISIN, "SYNTH")
	row := func(on string) valuation.HoldingValuation {
		return valuation.HoldingValuation{
			Account: acc1, Instrument: etf, Date: date(t, on), Basis: valuation.Market, Quantity: kernel.NewQuantity(dec(t, "12.5")),
			Value: money(t, "1267.125", "USD"), Reporting: money(t, "5084.09", "PLN"), Source: "vendor",
			PriceDate: date(t, "2026-03-02"), RateDate: date(t, "2026-03-02"),
			Net: money(t, "5030.11", "PLN"), Liquidation: money(t, "4997.58", "PLN"),
			TaxCost: money(t, "4800.00", "PLN"), SaleCost: money(t, "40.16", "PLN"),
		}
	}
	gap := valuation.HoldingValuation{
		Account: acc1, Instrument: etf, Date: date(t, "2026-03-04"), Basis: valuation.Market, Quantity: kernel.NewQuantity(dec(t, "12.5")),
		Source: "vendor", PriceDate: date(t, "2026-03-02"), Missing: valuation.MissingFXRate, Detail: "no FX rate: USD on or before 2026-03-04",
	}
	// An IKZE row without the owner's marginal rate, and one with no lots.
	ikze := row("2026-03-03")
	ikze.Instrument, ikze.Liquidation, ikze.LiquidationMissing = instrument(t, otherISIN, "OTHER"), kernel.Money{}, valuation.MissingMarginalRate
	noLots := row("2026-03-03")
	noLots.Instrument, noLots.Net, noLots.Liquidation = instrument(t, otherISIN, "SHORT"), kernel.Money{}, kernel.Money{}
	noLots.NetMissing, noLots.LiquidationMissing = valuation.MissingLots, valuation.MissingLots
	// Without a net value, no cost basis or sale cost is stored (D-128).
	noLots.TaxCost, noLots.SaleCost = kernel.Money{}, kernel.Money{}
	// A bond without the CPI of July 2023 names that reading.
	noCPI := valuation.HoldingValuation{
		Account: acc1, Instrument: instrument(t, otherISIN, "EDO0932"), Date: date(t, "2026-03-04"), Basis: valuation.GrossAccrued,
		Quantity: kernel.NewQuantity(dec(t, "10")), Source: valuation.StatutorySource, Missing: valuation.MissingIndexReading,
		Reading: valuation.ReadingMonth{Kind: valuation.CPI, Year: 2023, Month: time.July}, Detail: "no index reading",
	}
	all := []valuation.HoldingValuation{row("2026-03-02"), row("2026-03-03"), ikze, noLots, gap, noCPI}
	err := store.ReplaceValuations(ctx, acc1, date(t, "2026-03-02"), all, date(t, "2026-03-03"))
	if err != nil {
		t.Fatalf("ReplaceValuations: %v", err)
	}
	got, err := store.Valuations(ctx, acc1, date(t, "2026-03-01"), date(t, "2026-03-31"))
	check(t, "valuations", all, got, err)
	// Revaluing from 2026-03-03 replaces that day on and keeps the day before.
	err = store.ReplaceValuations(ctx, acc1, date(t, "2026-03-03"), []valuation.HoldingValuation{row("2026-03-03")}, date(t, "2026-03-05"))
	if err != nil {
		t.Fatalf("ReplaceValuations again: %v", err)
	}
	got, err = store.Valuations(ctx, acc1, date(t, "2026-03-01"), date(t, "2026-03-31"))
	check(t, "valuations after revaluing from 2026-03-03", all[:2], got, err)
	unknown := row("2026-03-03")
	unknown.Basis = valuation.GrossAccrued + 1 // no basis since D-77 removed net_if_redeemed
	if replaceErr := store.ReplaceValuations(ctx, acc1, date(t, "2026-03-03"), []valuation.HoldingValuation{unknown}, date(t, "2026-03-05")); replaceErr == nil {
		t.Error("stored a row on an unknown basis")
	}
	through, ok, err := store.ValuedThrough(ctx, acc1)
	check(t, "valued-through date", date(t, "2026-03-05"), through, err)
	if _, never, err := store.ValuedThrough(ctx, ledger.AccountID("acc-9")); !ok || never || err != nil {
		t.Errorf("ValuedThrough found: %v, unknown account %v, %v", ok, never, err)
	}
}
