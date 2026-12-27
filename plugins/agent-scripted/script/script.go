// Package script holds what the scripted agent does: pure functions from what an
// agent is told in a wake to the intents it sends. No model decides anything here
// (D-233). They read no clock and keep nothing between wakes, so the same view
// always gives the same intents, whether a pod or the demo's seed run plays them.
package script

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"time"

	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

// Name names a script.
type Name string

// The scripts, a closed set.
const (
	// Trade buys and sells day by day, in the ordinary way.
	Trade Name = "trade"
	// Burst sends 50 intents at once, together worth more than the lease.
	Burst Name = "burst"
	// Refusals sends one intent for each rule, which that rule alone denies.
	Refusals Name = "refusals"
	// Resting keeps one order open that isn't filled soon.
	Resting Name = "resting"
)

// Names returns every script.
func Names() []Name { return []Name{Trade, Burst, Refusals, Resting} }

// The errors of a script. Their texts name nothing of the fief's.
var (
	// ErrUnknown reports a name that is no script's.
	ErrUnknown = errors.New("no such script")
	// ErrNoLimits reports a fief whose limits the core didn't tell.
	ErrNoLimits = errors.New("the fief's limits are missing or malformed")
	// ErrNoPrice reports a fief with no instrument the script can price.
	ErrNoPrice = errors.New("no instrument of the fief has a price in its currency")
	// ErrUnfit reports a fief whose limits don't let the script do what it is for.
	ErrUnfit = errors.New("the fief's limits don't fit the script")
)

// Config is what the owner sets for an instance.
type Config struct {
	Script Name
	// LowTurnoverISIN is an instrument the fief may buy whose turnover is under
	// the fief's minimum. An agent can't see turnover, so Refusals is told.
	LowTurnoverISIN string
	// Unlisted is an instrument the fief may not buy, for Refusals. An agent
	// can't ask for its price.
	Unlisted *Unlisted
}

// Unlisted is an instrument outside the fief, and a limit price near its quote.
type Unlisted struct {
	Instrument *agentv1.Instrument
	LimitPrice string
}

// View is what an agent is told in a wake.
type View struct {
	WakeID string
	// At is when a scheduled wake was due, and when another one's time is up.
	At time.Time
	// Due says that At is when the wake was due, so that it has surely passed. The time a
	// wake ends hasn't.
	Due  bool
	Fief *agentv1.Fief
	// ThesisVersion is the thesis version the intents name.
	ThesisVersion int32
	// Series are the closes of the instruments the fief may buy or holds.
	Series []Series
	// Open are the agent's intents that may still be filled.
	Open []*agentv1.Intent
}

// Series are the daily closes of an instrument, oldest first.
type Series struct {
	Instrument *agentv1.Instrument
	Closes     []*agentv1.DailyPrice
}

// Plan is what a script sends.
type Plan struct {
	Intents []*openfief.NewIntent
	// AtOnce says to send them all at once instead of one after another.
	AtOnce bool
	// LeftOut names the cases of Refusals that this fief can't show.
	LeftOut []string
}

// WakesOnEvents says whether the script acts in a wake that only something that
// happened to its fief caused. The others would answer their own intents' fills
// and denials with more of the same.
func (n Name) WakesOnEvents() bool { return n == Trade }

// Decide returns what the script sends in the wake.
func Decide(cfg *Config, v *View) (Plan, error) {
	m, err := read(v)
	if err != nil {
		return Plan{}, err
	}
	switch cfg.Script {
	case Trade:
		return m.trade(), nil
	case Burst:
		return m.burst()
	case Refusals:
		return m.refusals(cfg)
	case Resting:
		return m.resting()
	}
	return Plan{}, ErrUnknown
}

// market is a View with its numbers read.
type market struct {
	view      *View
	currency  string
	lease     *big.Rat
	available *big.Rat
	maxBuy    *big.Rat
	// band is how far a limit may be from the quote, as a fraction of it.
	band   *big.Rat
	priced []priced
}

// priced is an instrument with a close in the lease's currency.
type priced struct {
	instrument *agentv1.Instrument
	// listed says whether the fief may buy it.
	listed bool
	// day is the day of the last close.
	day    string
	last   *big.Rat
	closes []*big.Rat
	// free is what of it may still be sold.
	free *big.Rat
	held bool
}

// read reads the view's numbers. An instrument without a usable close is left out.
func read(v *View) (*market, error) {
	limits := v.Fief.GetLimits()
	m := &market{view: v, currency: v.Fief.GetLease().GetCurrency()}
	var err error
	for _, n := range []struct {
		to   **big.Rat
		from string
	}{
		{&m.lease, v.Fief.GetLease().GetAmount()},
		{&m.available, v.Fief.GetAvailable().GetAmount()},
		{&m.maxBuy, limits.GetMaxBuy().GetAmount()},
		{&m.band, limits.GetPriceBandPercent()},
	} {
		if *n.to, err = decimal(n.from); err != nil {
			return nil, ErrNoLimits
		}
	}
	if m.currency == "" || limits.GetExpiresAt() == nil {
		return nil, ErrNoLimits
	}
	m.band.Quo(m.band, ratio(percent, 1))
	for i := range v.Series {
		if p, ok := m.price(&v.Series[i]); ok {
			m.priced = append(m.priced, p)
		}
	}
	slices.SortFunc(m.priced, func(a, b priced) int {
		return cmp.Or(cmp.Compare(a.instrument.GetIsin(), b.instrument.GetIsin()),
			cmp.Compare(a.instrument.GetSymbol(), b.instrument.GetSymbol()))
	})
	return m, nil
}

// price reads the closes of an instrument, and whether it has any the fief could
// trade at.
func (m *market) price(s *Series) (priced, bool) {
	p := priced{instrument: s.Instrument, free: new(big.Rat)}
	for _, c := range s.Closes {
		amount, err := decimal(c.GetClose().GetAmount())
		if err != nil || amount.Sign() <= 0 || c.GetClose().GetCurrency() != m.currency {
			return priced{}, false
		}
		p.closes, p.day, p.last = append(p.closes, amount), c.GetDate(), amount
	}
	p.listed = slices.ContainsFunc(m.view.Fief.GetInstruments(), func(i *agentv1.Instrument) bool { return same(i, s.Instrument) })
	for _, h := range m.view.Fief.GetHoldings() {
		if !same(h.GetInstrument(), s.Instrument) {
			continue
		}
		free, err := decimal(h.GetAvailableQuantity())
		if err != nil {
			return priced{}, false
		}
		p.held, p.free = true, free
	}
	return p, p.last != nil
}

// same reports whether two instruments are one listing.
func same(a, b *agentv1.Instrument) bool {
	return a.GetIsin() == b.GetIsin() && a.GetSymbol() == b.GetSymbol()
}

// may reports whether the fief trades on the side.
func (m *market) may(s agentv1.Side) bool {
	return slices.Contains(m.view.Fief.GetLimits().GetSides(), s)
}

// expired reports whether the fief's scope has ended.
func (m *market) expired() bool {
	return !m.view.At.Before(m.view.Fief.GetLimits().GetExpiresAt().AsTime())
}

// spendable is what the script lets itself spend of the available part of the
// lease. An agent isn't told the fee, which has to fit in as well.
func (m *market) spendable() *big.Rat { return product(m.available, ratio(spendPercent, percent)) }

const (
	percent      = 100
	spendPercent = 98
)

// first returns the first listed instrument, other than one with the ISIN except,
// of which the fief can buy a unit at the last close.
func (m *market) first(except string) (*priced, error) {
	found := false
	for i := range m.priced {
		p := &m.priced[i]
		if !p.listed || p.instrument.GetIsin() == except {
			continue
		}
		found = true
		if p.last.Cmp(m.maxBuy) <= 0 && p.last.Cmp(m.spendable()) <= 0 {
			return p, nil
		}
	}
	if found {
		return nil, ErrUnfit
	}
	return nil, ErrNoPrice
}

// intent returns an intent for the instrument.
func (m *market) intent(id string, p *priced, side agentv1.Side, quantity, limit *big.Rat) *openfief.NewIntent {
	return &openfief.NewIntent{
		ID: id, Instrument: p.instrument, Side: side, Quantity: text(quantity),
		LimitPrice:    &agentv1.Money{Amount: text(limit), Currency: m.currency},
		ThesisVersion: m.view.ThesisVersion,
	}
}

// id names an intent of a script that sends the same every wake: a repeat in the
// same wake has the same ID, so nothing is sent twice. A wake's ID is an opaque
// text that may hold what an intent's may not, so only its hash is used.
func (m *market) id(n Name, part string) string {
	sum := sha256.Sum256([]byte(m.view.WakeID))
	return fmt.Sprintf("%s-%s-%s", n, hex.EncodeToString(sum[:wakeBytes]), part)
}

const wakeBytes = 6
