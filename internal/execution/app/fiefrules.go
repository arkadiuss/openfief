package app

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// RuleSets reads the fiefs' rule sets, which the fiefs' store keeps
// (internal/fiefs/app.RuleSets).
type RuleSets interface {
	RuleSet(ctx context.Context, fief fiefs.ID) (fiefsapp.StoredRuleSet, error)
	RuleSetVersion(ctx context.Context, fief fiefs.ID) (int, error)
}

// FiefRules is the part of Sources that tells a fief's policy: the rule set the owner set
// for it, as the rules read it. A fief without one, with one that can't be read, or with one whose
// approval was voided (fiefsapp.StoredRuleSet.InForce) has no policy, so its intents are refused.
type FiefRules struct{ sets RuleSets }

// NewFiefRules returns the policies of the fiefs whose rule sets are in from.
func NewFiefRules(from RuleSets) *FiefRules { return &FiefRules{sets: from} }

// Policy returns the fief's policy as its latest rule set has it.
func (r *FiefRules) Policy(ctx context.Context, fief fiefs.ID) (Policy, error) {
	set, err := r.sets.RuleSet(ctx, fief)
	if err != nil {
		return Policy{}, fmt.Errorf("the fief's rule set: %w", err)
	}
	if err := set.InForce(); err != nil {
		return Policy{}, fmt.Errorf("the fief's rule set: %w", err)
	}
	return Policy{Version: execution.PolicyVersion(set.Version), Params: execution.ParamsOf(&set.Rules)}, nil
}

// PolicyVersion returns the version of the fief's policy now.
func (r *FiefRules) PolicyVersion(ctx context.Context, fief fiefs.ID) (string, error) {
	version, err := r.sets.RuleSetVersion(ctx, fief)
	if err != nil {
		return "", fmt.Errorf("the fief's rule set: %w", err)
	}
	return execution.PolicyVersion(version), nil
}

// LatestPrices tells the latest price the owner's own market-data connector has of an
// instrument (D-243), with its currency, its session and the connector it is from.
type LatestPrices interface {
	// LatestPrice returns nil when the connector has no price of the instrument, and an
	// error when it can't say.
	LatestPrice(ctx context.Context, in ledger.Instrument) (*execution.LatestPrice, error)
	// Symbols returns what the connector calls the instrument with the ISIN, none when it
	// lists none, and an error when it can't say.
	Symbols(ctx context.Context, isin ledger.ISIN) ([]string, error)
}

// Calendars tell when the markets of instruments are open.
type Calendars interface {
	// Sessions returns the sessions of the instrument's market that execution.QuoteAt needs
	// for the price p at the time at, and until when it knows them all. It fails when it
	// doesn't know them.
	Sessions(ctx context.Context, in ledger.Instrument, p *execution.LatestPrice, at time.Time) (execution.Calendar, error)
	// NextClose returns the end of the session that an order for the instrument sent at the
	// time at would trade in: the one that is on, or else the next one. It fails when it
	// doesn't know.
	NextClose(ctx context.Context, in ledger.Instrument, at time.Time) (time.Time, error)
	// NextOpen returns when the first session of the instrument's market opens that doesn't
	// open before the time from. It fails when it doesn't know.
	NextOpen(ctx context.Context, in ledger.Instrument, from time.Time) (time.Time, error)
}

// Turnovers tell what an instrument traded on its last trading days (D-273).
type Turnovers interface {
	Turnover(ctx context.Context, in ledger.Instrument) (execution.Turnover, error)
}

// MarketData is the part of Sources that tells what the rules read of an instrument.
type MarketData struct {
	prices    LatestPrices
	calendars Calendars
	turnovers Turnovers
	clock     fiefsapp.Clock
}

// NewMarketData returns the market data of prices, whose age calendars tell by the time
// of clock, and of turnovers.
func NewMarketData(prices LatestPrices, calendars Calendars, turnovers Turnovers, clock fiefsapp.Clock) *MarketData {
	return &MarketData{prices: prices, calendars: calendars, turnovers: turnovers, clock: clock}
}

// priceWithin is how many days ago the session of a price may be before its calendar is
// asked. More than five trading days are too old anyway (D-278), and no market of D-51's
// is closed for that long, so a date of long ago costs no walk through every session since.
const priceWithin = 31

// Symbols returns the symbols the connector has for the ISIN (Sources.Symbols).
func (m *MarketData) Symbols(ctx context.Context, isin ledger.ISIN) ([]string, error) {
	symbols, err := m.prices.Symbols(ctx, isin)
	if err != nil {
		return nil, fmt.Errorf("the instrument's symbols: %w", err)
	}
	return symbols, nil
}

// SessionCloses returns the end of the session that an order for the instrument sent now would
// trade in (Sources.SessionCloses).
func (m *MarketData) SessionCloses(ctx context.Context, in ledger.Instrument) (time.Time, error) {
	at, err := m.clock.Now(ctx)
	if err != nil {
		return time.Time{}, fmt.Errorf("the time: %w", err)
	}
	out, err := m.calendars.NextClose(ctx, in, at)
	if err != nil {
		return time.Time{}, fmt.Errorf("the end of the session: %w", err)
	}
	return out, nil
}

// SessionOpens returns when the first session opens from the time from on
// (Sources.SessionOpens).
func (m *MarketData) SessionOpens(ctx context.Context, in ledger.Instrument, from time.Time) (time.Time, error) {
	out, err := m.calendars.NextOpen(ctx, in, from)
	if err != nil {
		return time.Time{}, fmt.Errorf("the start of the session: %w", err)
	}
	return out, nil
}

// Market returns the instrument's market data. An instrument the connector has no price
// of, or answers for another listing of, has no quote, which the price band makes a refusal, or an approval not taken
// (D-277, D-278). A price that can't be asked for, or that can't be told how old it is or
// when its market closes, is an error, and never a quote. One of a session more than priceWithin ago is no price at
// all, and the calendar isn't asked how old it is. A turnover that can't be read is left out, for the
// minimum-liquidity rule to judge: with a minimum of zero it reads none.
func (m *MarketData) Market(ctx context.Context, in ledger.Instrument) (Market, error) {
	var out Market
	if t, err := m.turnovers.Turnover(ctx, in); err == nil {
		out.Turnover = &t
	}
	p, err := m.prices.LatestPrice(ctx, in)
	if err != nil {
		return Market{}, fmt.Errorf("the latest price: %w", err)
	}
	if p == nil || p.Instrument != in {
		return out, nil
	}
	at, err := m.clock.Now(ctx)
	if err != nil {
		return Market{}, fmt.Errorf("the time: %w", err)
	}
	if ancient(p.Session, at) {
		return out, nil
	}
	calendar, err := m.calendars.Sessions(ctx, in, p, at)
	if err != nil {
		return Market{}, fmt.Errorf("the market's sessions: %w", err)
	}
	q, err := execution.QuoteAt(p, &calendar, at)
	if err != nil {
		return Market{}, fmt.Errorf("the latest price: %w", err)
	}
	if out.Closes, err = m.calendars.NextClose(ctx, in, at); err != nil {
		return Market{}, fmt.Errorf("the end of the session: %w", err)
	}
	out.Quote, out.Source = &q, p.Source
	return out, nil
}

// ancient says whether the session of a price is more than priceWithin days before the
// time at. A price without a session is for the calendar to refuse.
func ancient(session kernel.Date, at time.Time) bool {
	if session.IsZero() {
		return false
	}
	year, month, day := at.UTC().Date()
	oldest := time.Date(year, month, day-priceWithin, 0, 0, 0, 0, time.UTC)
	return time.Date(session.Year(), session.Month(), session.Day(), 0, 0, 0, 0, time.UTC).Before(oldest)
}
