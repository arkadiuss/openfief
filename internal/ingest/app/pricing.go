package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Holdings reads what the owner holds; ledger/app.Ledger implements it.
type Holdings interface {
	// Accounts returns every account.
	Accounts(ctx context.Context) ([]ledger.Account, error)
	// HoldingsOn returns account's non-zero holdings at the end of on.
	HoldingsOn(ctx context.Context, account ledger.AccountID, on kernel.Date) ([]ledger.Holding, error)
	// EndedHoldingsOn returns the instruments account held and holds none of
	// at the end of on, each with the last day it was held.
	EndedHoldingsOn(ctx context.Context, account ledger.AccountID, on kernel.Date) ([]ledger.EndedHolding, error)
}

// StoredCloses tells which closes have arrived; an adapter over the
// valuation store implements it.
type StoredCloses interface {
	// HasCloseBetween reports whether the source that values instrument has
	// a stored close dated from the first of the two days to the second, both
	// included.
	HasCloseBetween(ctx context.Context, instrument ledger.Instrument, from, to kernel.Date) (bool, error)
}

// EndedHoldingDays is how many days after its last day a holding that ended is
// still priced for, at most. An exchange doesn't close for that long, so an
// instrument that is still traded gets a later close within them; one that was
// delisted never does, and old sales would use up a small request limit.
const EndedHoldingDays = 10

// BondSeries tells which instruments are Polish retail treasury bonds,
// which have no market price; the valuation store implements it.
type BondSeries interface {
	// BondTerms returns the series terms of the bond with isin, and false
	// when isin is no bond with stored terms.
	BondTerms(ctx context.Context, isin ledger.ISIN) (pl.Terms, bool, error)
}

// ModelTargets reads the model portfolio's targets while it is on (D-52);
// portfolio/app.Models implements it.
type ModelTargets interface {
	// MarketDataTargets returns the model portfolio's instrument targets
	// and its index targets by name, none while it is off.
	MarketDataTargets(ctx context.Context) ([]ledger.Instrument, []string, error)
}

// FiefInstruments reads what the owner's fiefs may trade; an adapter over the
// fiefs' store and the requests for approval implement it.
type FiefInstruments interface {
	// TradableInstruments returns the instruments on the lists of the fiefs
	// that are approved and neither closed nor revoked, and of the new fiefs
	// that wait for the owner's approval, never one that only a thesis names.
	TradableInstruments(ctx context.Context) ([]ledger.Instrument, error)
}

// PricingScope works out what market-data connectors are asked to price
// (D-93): every instrument held today in any account, other than treasury
// bonds with stored terms, and the model portfolio's targets while it is
// on. A newly bought instrument is in it from the sync after its purchase
// is booked, with no configuration. One that is sold stays in it until a
// close from after its last held day is stored, for EndedHoldingDays at
// most: a source may still correct its newest close, so only a later one
// makes those the holding was valued by final. What fiefs may trade is asked for
// apart (MarketDataScopeWithFiefs), so nothing about fiefs is in the scope of a
// connector that isn't approved for it (D-123).
type PricingScope struct {
	Holdings Holdings
	Bonds    BondSeries
	// Closes tells whether an ended holding still waits for a close.
	Closes StoredCloses
	// Model reads the model portfolio's targets; nil has none.
	Model ModelTargets
	// Fiefs reads what fiefs may trade; nil has none.
	Fiefs FiefInstruments
	// Today returns the day whose holdings count.
	Today func() kernel.Date
}

// MarketDataScope returns the scope of what the owner holds and targets, and
// nothing about fiefs (ingest.NewMarketDataScope).
func (p *PricingScope) MarketDataScope(ctx context.Context) (ingest.MarketDataScope, error) {
	return p.scope(ctx, nil)
}

// MarketDataScopeWithFiefs returns the scope with the instruments fiefs may
// trade too, but for treasury bonds with stored terms.
func (p *PricingScope) MarketDataScopeWithFiefs(ctx context.Context) (ingest.MarketDataScope, error) {
	if p.Fiefs == nil {
		return p.scope(ctx, nil)
	}
	tradable, err := p.Fiefs.TradableInstruments(ctx)
	if err != nil {
		return ingest.MarketDataScope{}, fmt.Errorf("what fiefs may trade: %w", err)
	}
	if tradable, err = p.withoutBonds(ctx, tradable); err != nil {
		return ingest.MarketDataScope{}, err
	}
	return p.scope(ctx, tradable)
}

// scope returns the scope of what the owner holds and targets, and of the
// instruments fiefs may trade.
func (p *PricingScope) scope(ctx context.Context, fiefs []ledger.Instrument) (ingest.MarketDataScope, error) {
	held, err := p.held(ctx)
	if err != nil {
		return ingest.MarketDataScope{}, err
	}
	var indices []string
	if p.Model != nil {
		targets, ix, err := p.Model.MarketDataTargets(ctx)
		if err != nil {
			return ingest.MarketDataScope{}, fmt.Errorf("model portfolio targets: %w", err)
		}
		held, indices = append(held, targets...), ix
	}
	return ingest.NewMarketDataScope(held, indices, fiefs), nil
}

// held returns the instruments held today in any account and those whose
// holding ended and that still wait for a close, bonds with stored terms left
// out.
func (p *PricingScope) held(ctx context.Context) ([]ledger.Instrument, error) {
	accounts, err := p.Holdings.Accounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("accounts: %w", err)
	}
	today := p.Today()
	var all []ledger.Instrument
	for i := range accounts {
		holdings, err := p.Holdings.HoldingsOn(ctx, accounts[i].ID, today)
		if err != nil {
			return nil, fmt.Errorf("holdings of %s: %w", accounts[i].ID, err)
		}
		for j := range holdings {
			all = append(all, holdings[j].Instrument)
		}
		ended, err := p.ended(ctx, accounts[i].ID, today)
		if err != nil {
			return nil, err
		}
		all = append(all, ended...)
	}
	return p.withoutBonds(ctx, all)
}

// ended returns the instruments account's holding of which ended in the last
// EndedHoldingDays and that have no close stored from after its last day yet.
func (p *PricingScope) ended(ctx context.Context, account ledger.AccountID, today kernel.Date) ([]ledger.Instrument, error) {
	ended, err := p.Holdings.EndedHoldingsOn(ctx, account, today)
	if err != nil {
		return nil, fmt.Errorf("ended holdings of %s: %w", account, err)
	}
	var out []ledger.Instrument
	for i := range ended {
		in, last := ended[i].Instrument, ended[i].Last
		if last.AddDays(EndedHoldingDays).Before(today) {
			continue
		}
		followed, err := p.Closes.HasCloseBetween(ctx, in, last.AddDays(1), today)
		if err != nil {
			return nil, fmt.Errorf("closes after an ended holding: %w", err)
		}
		if !followed {
			out = append(out, in)
		}
	}
	return out, nil
}

// withoutBonds returns in without the bonds with stored terms.
func (p *PricingScope) withoutBonds(ctx context.Context, in []ledger.Instrument) ([]ledger.Instrument, error) {
	bonds := map[ledger.ISIN]bool{}
	var out []ledger.Instrument
	for i := range in {
		bond, err := p.isBond(ctx, bonds, in[i].ISIN)
		if err != nil {
			return nil, err
		}
		if !bond {
			out = append(out, in[i])
		}
	}
	return out, nil
}

// isBond reports whether isin has stored bond terms, asking Bonds once per
// ISIN and remembering the answer in known.
func (p *PricingScope) isBond(ctx context.Context, known map[ledger.ISIN]bool, isin ledger.ISIN) (bool, error) {
	if bond, ok := known[isin]; ok {
		return bond, nil
	}
	_, bond, err := p.Bonds.BondTerms(ctx, isin)
	if err != nil {
		return false, fmt.Errorf("bond terms of %s: %w", isin, err)
	}
	known[isin] = bond
	return bond, nil
}
