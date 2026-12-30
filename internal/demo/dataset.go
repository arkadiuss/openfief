package demo

import (
	"fmt"

	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/portfolio"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// historyDays is how long before today the demo goes live: about a year.
const historyDays = 365

// pricesBeforeGoLive is how many days before go-live the price paths start,
// so that the first day valued has a close.
const pricesBeforeGoLive = 7

// The streams of the seeded generator, one per use, so that adding draws to
// one doesn't change the others.
const (
	streamIBKR uint64 = 0x1b0001
	streamXTB  uint64 = 0x470002
	streamWalk uint64 = 0x9a0000
	// streamVolume has a number of its own for each instrument and day.
	streamVolume uint64 = 0xb30000
)

// Dataset is the demo dataset: a synthetic portfolio, its history from
// go-live to today, and the valuation inputs it needs besides FX rates.
type Dataset struct {
	Seed   uint64
	Today  kernel.Date
	GoLive kernel.Date
	// FXFrom is the earliest day the dataset needs an FX rate for: the
	// open date of its earliest lot in a foreign currency, whose cost
	// converts at the tax rate of that date (D-20), or go-live.
	FXFrom kernel.Date

	Sleeves []portfolio.Sleeve
	// AccountSleeves is the sleeve each account is in.
	AccountSleeves map[ledger.AccountID]portfolio.SleeveID
	Accounts       []ledger.Account
	Instruments    []Instrument
	Bonds          []BondSeries
	// TaxWrapper is the bond account's: IKE. EarlierPayments are what was
	// paid into it before go-live (BondsEarlierPayments, D-149).
	TaxWrapper      pl.TaxWrapper
	EarlierPayments kernel.Money

	// IBKROpening is the Flex statement the IBKR account is seeded from,
	// and IBKRActivity its monthly activity statements, oldest first.
	IBKROpening  []byte
	IBKRActivity [][]byte

	XTBOpening    Batch
	XTBActivity   Batch
	BondsOpening  Batch
	BondsActivity Batch
	// AgentsOpening is the opening cash of AgentsAccount, which has no history in the dataset.
	AgentsOpening Batch

	Prices []valuation.Price
	CPI    []valuation.IndexReading
	// CrossCheckPrices are IBKR's synthetic mark prices at each monthly
	// statement's end, one of them beyond the price check threshold.
	CrossCheckPrices []valuation.CrossCheckPrice
}

// GoLive returns the demo's go-live date for today: a year before.
func GoLive(today kernel.Date) kernel.Date { return today.AddDays(-historyDays) }

// Generate returns the demo dataset for seed as of today. It depends on
// nothing else: the same seed and today always give the same dataset. A today
// whose history starts before the prices do is refused with ErrTooEarly.
func Generate(seed uint64, today kernel.Date) (Dataset, error) {
	goLive := GoLive(today)
	if first := goLive.AddDays(-pricesBeforeGoLive); first.Before(firstTradingDay()) {
		return Dataset{}, fmt.Errorf("%w: its prices would start on %s, before the first there are, of %s", ErrTooEarly, first, firstTradingDay())
	}
	ds := Dataset{Seed: seed, Today: today, GoLive: goLive, Sleeves: Sleeves(), AccountSleeves: AccountSleeves(), Accounts: Accounts(), TaxWrapper: pl.IKE, CPI: CPIReadings()}
	m, err := newMarket(seed, goLive.AddDays(-pricesBeforeGoLive), today, &ds)
	if err != nil {
		return Dataset{}, err
	}
	if ds.Bonds, err = Bonds(); err != nil {
		return Dataset{}, err
	}
	if ds.EarlierPayments, err = BondsEarlierPayments(); err != nil {
		return Dataset{}, err
	}
	h := simulateIBKR(m, newRNG(seed^streamIBKR), goLive, today)
	ds.FXFrom = earliestOpened(goLive, h.lots)
	ds.CrossCheckPrices = crossCheckPrices(m, &h)
	ds.IBKROpening = openingFlex(&h)
	for i := range h.statements {
		ds.IBKRActivity = append(ds.IBKRActivity, activityFlex(&h.statements[i]))
	}
	xtb, err := simulateXTB(m, newRNG(seed^streamXTB), goLive, today)
	if err != nil {
		return Dataset{}, err
	}
	bonds, err := simulateBonds(goLive, today, ds.CPI)
	if err != nil {
		return Dataset{}, err
	}
	if ds.AgentsOpening, err = agentsOpening(goLive); err != nil {
		return Dataset{}, err
	}
	ds.XTBOpening, ds.XTBActivity = xtb.opening, xtb.activity
	ds.BondsOpening, ds.BondsActivity = bonds.opening, bonds.activity
	return ds, nil
}

// agentsOpening returns the seeding of AgentsAccount at go-live: its cash and nothing else.
func agentsOpening(goLive kernel.Date) (Batch, error) {
	cash, _, err := AgentsTerms()
	if err != nil {
		return Batch{}, err
	}
	const inCents = agentsCash * 100
	return direct{account: AgentsAccount, source: agentsSource}.opening(goLive, nil, map[kernel.Currency]int64{cash.Currency(): inCents})
}

// earliestOpened returns the open date of the earliest of lots, or from
// when none is earlier.
func earliestOpened(from kernel.Date, lots []lot) kernel.Date {
	for i := range lots {
		if lots[i].opened.Before(from) {
			from = lots[i].opened
		}
	}
	return from
}

// newMarket returns the demo's instruments with their price paths from
// first to last, and stores them and their prices in ds.
func newMarket(seed uint64, first, last kernel.Date, ds *Dataset) (*market, error) {
	ins, err := Instruments()
	if err != nil {
		return nil, err
	}
	usd, err1 := kernel.ParseCurrency(codeUSD)
	eur, err2 := kernel.ParseCurrency(codeEUR)
	if err := firstError(err1, err2); err != nil {
		return nil, fmt.Errorf("demo market: %w", err)
	}
	m := &market{
		bySymbol: map[string]*Instrument{}, paths: map[*Instrument]pricePath{},
		usd: usd, eur: eur, pln: pl.Nominal().Currency(),
	}
	ds.Instruments = ins
	for i := range ds.Instruments {
		in := &ds.Instruments[i]
		path := cut(walkOf(seed, i, in), first, last)
		m.bySymbol[in.Instrument.Symbol], m.paths[in] = in, path
		ds.Prices = append(ds.Prices, prices(seed, i, in, path, first, last)...)
	}
	return m, nil
}
