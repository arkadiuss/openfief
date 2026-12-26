package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/thesis"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
)

// errNoInstruments reports a fief that holds nothing and whose rules allow nothing, so that
// no market is its own.
var errNoInstruments = errors.New("the fief holds nothing and may trade nothing")

// fiefScope reads what a fief holds and may trade: *fiefspg.Store.
type fiefScope interface {
	Read(ctx context.Context, id fiefs.ID) (fiefsapp.Record, error)
	RuleSet(ctx context.Context, id fiefs.ID) (fiefsapp.StoredRuleSet, error)
}

// fiefMarkets tell the agents' wakes when a fief's market closes and whether that day's
// prices are there (D-260). The simulated venue is the only one with a calendar, so a fief
// with any other instrument has none, and its agent isn't woken on a schedule. Nothing in
// serve makes one yet (docs/concepts/wakes.md, "Not built yet").
type fiefMarkets struct {
	fiefs  fiefScope
	prices pricesBetween
	venue  *simulatedVenue
}

var (
	_ orchestrationapp.TradingCalendar = (*fiefMarkets)(nil)
	_ orchestrationapp.Prices          = (*fiefMarkets)(nil)
)

// Sessions returns the simulated venue's sessions from the last one that closed at or before
// from to the last that closes until `until`. It fails with errNoCalendar when the fief holds or may
// trade anything the venue doesn't.
func (m *fiefMarkets) Sessions(ctx context.Context, fief fiefs.ID, from, until time.Time) (orchestration.Calendar, error) {
	if _, err := m.instruments(ctx, fief); err != nil {
		return orchestration.Calendar{}, err
	}
	const longestBreak = 5 // days: more than a weekend
	day, err := dayIn(from, m.venue.loc)
	if err != nil {
		return orchestration.Calendar{}, err
	}
	sessions, err := execution.SimulatedSessions(day.AddDays(-longestBreak), until, m.venue.loc)
	if err != nil {
		return orchestration.Calendar{}, fmt.Errorf("the simulated venue's sessions: %w", err)
	}
	out := orchestration.Calendar{Through: until}
	for i, s := range sessions {
		before := i+1 < len(sessions) && !sessions[i+1].Closes.After(from)
		if before || s.Closes.After(until) {
			continue
		}
		out.Sessions = append(out.Sessions, orchestration.TradingSession{Date: s.Date, Close: s.Closes})
	}
	return out, nil
}

// Arrived says whether a close of the day whose session closed then is stored of every
// instrument the fief holds or may trade.
func (m *fiefMarkets) Arrived(ctx context.Context, fief fiefs.ID, closed time.Time) (bool, error) {
	of, err := m.instruments(ctx, fief)
	if err != nil {
		return false, err
	}
	// A session ends with its day, so the moment of its close is the next day's already.
	day, err := dayIn(closed.Add(-time.Nanosecond), m.venue.loc)
	if err != nil {
		return false, err
	}
	for _, in := range of {
		prices, err := m.prices.PricesBetween(ctx, in.String(), day, day)
		if err != nil {
			return false, fmt.Errorf("the stored prices: %w", err)
		}
		if len(prices) == 0 {
			return false, nil
		}
	}
	return true, nil
}

// instruments returns what the fief holds or may trade, each once, or fails with
// errNoCalendar when the venue doesn't trade one of them.
func (m *fiefMarkets) instruments(ctx context.Context, fief fiefs.ID) ([]ledger.Instrument, error) {
	r, err := m.fiefs.Read(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("reading the fief: %w", err)
	}
	rules, err := m.fiefs.RuleSet(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("reading the fief's rules: %w", err)
	}
	if inForce := rules.InForce(); inForce != nil {
		return nil, fmt.Errorf("reading the fief's rules: %w", inForce)
	}
	spec := rules.Rules.Spec()
	out := slices.Clone(spec.Instruments)
	for i := range r.Lots {
		if in := r.Lots[i].Instrument; !slices.Contains(out, in) {
			out = append(out, in)
		}
	}
	if len(out) == 0 {
		return nil, errNoInstruments
	}
	for _, in := range out {
		if !slices.Contains(m.venue.trades, in) {
			return nil, fmt.Errorf("%w: %s", errNoCalendar, in)
		}
	}
	return out, nil
}

// dayIn returns the day it is in loc at the time at.
func dayIn(at time.Time, loc *time.Location) (kernel.Date, error) {
	year, month, day := at.In(loc).Date()
	d, err := kernel.NewDate(year, month, day)
	if err != nil {
		return kernel.Date{}, fmt.Errorf("the day it is: %w", err)
	}
	return d, nil
}

// followableFiefs reads the fiefs and which of them have an agent to wake: *fiefspg.Store.
type followableFiefs interface {
	Read(ctx context.Context, id fiefs.ID) (fiefsapp.Record, error)
	Followable(ctx context.Context) ([]fiefs.ID, error)
	Listed(ctx context.Context, id fiefs.ID) (fiefsapp.Listed, error)
}

// followedFiefs tell the agents' wakes of the fiefs, each with the horizon of its thesis's
// latest version (D-260). Like fiefMarkets, nothing in serve makes one yet.
type followedFiefs struct {
	fiefs  followableFiefs
	theses thesisReader
	// agents says whether the agent installed now is the one the fief is leased to:
	// *fiefsapp.Fiefs.
	agents agentLeases
	// rights say whether SpiceDB lets the agent act on its fief: identityapp.FiefAuthorizer.
	rights agentRights
}

// agentRights answers whether an agent may act on its fief.
type agentRights interface {
	AgentMayAct(ctx context.Context, agent identity.AgentID, r identity.FiefRecord) (bool, error)
}

// agentLeases fails unless the agent of the fief r is the one the owner leased it to.
type agentLeases interface {
	SameAgent(ctx context.Context, r *fiefsapp.Record) error
}

var _ orchestrationapp.Fiefs = (*followedFiefs)(nil)

// unreadable marks err as orchestration/app.ErrUnreadable when reading again wouldn't help: the
// rows of the fief or its thesis make none, or its thesis is gone.
func unreadable(err error) error {
	for _, lasting := range []error{fiefsapp.ErrCorrupt, thesispg.ErrCorrupt, thesis.ErrNotFound} {
		if errors.Is(err, lasting) {
			return fmt.Errorf("%w: %w", orchestrationapp.ErrUnreadable, err)
		}
	}
	return err
}

// Followable returns the fiefs that are active or suspended.
func (f *followedFiefs) Followable(ctx context.Context) ([]fiefs.ID, error) {
	ids, err := f.fiefs.Followable(ctx)
	if err != nil {
		return nil, fmt.Errorf("the fiefs whose agents are woken: %w", err)
	}
	return ids, nil
}

// View returns the fief as orchestration reads it. Of one that is active it says whether its
// agent is the one it is leased to and may act on it, so that no other is woken with its money,
// and it fails while the installed plugins or SpiceDB can't say so. An active fief whose thesis can't be read
// fails, so its agent isn't woken for a text nobody can give it. Any other is told without a
// horizon then: nobody wakes its agent, and one that still runs is stopped for what the fief's
// state says.
func (f *followedFiefs) View(ctx context.Context, fief fiefs.ID) (orchestrationapp.FiefView, error) {
	r, err := f.fiefs.Read(ctx, fief)
	if err != nil {
		return orchestrationapp.FiefView{}, fmt.Errorf("the fief whose agent is woken: %w", unreadable(err))
	}
	view := orchestrationapp.FiefView{Agent: r.Agent, State: r.Fief.State}
	if view.State == fiefs.StateActive {
		listed, listErr := f.fiefs.Listed(ctx, fief)
		if listErr != nil {
			return orchestrationapp.FiefView{}, fmt.Errorf("since when the fief is active: %w", unreadable(listErr))
		}
		view.ActiveSince = listed.Since
		if err = f.holds(ctx, &r, &view); err != nil {
			return orchestrationapp.FiefView{}, fmt.Errorf("the agent of the fief to be woken: %w", unreadable(err))
		}
	}
	followed, err := f.theses.Get(ctx, r.Thesis)
	switch {
	case err == nil:
		view.Horizon = followed.Latest().Draft.Horizon
	case view.State == fiefs.StateActive:
		return orchestrationapp.FiefView{}, fmt.Errorf("the thesis of the fief whose agent is woken: %w", unreadable(err))
	}
	return view, nil
}

// holds sets in view whether the agent installed now is the one the fief r is leased to, and then
// whether SpiceDB lets it act. The state alone doesn't say so: a fief can be active before SpiceDB has it.
func (f *followedFiefs) holds(ctx context.Context, r *fiefsapp.Record, view *orchestrationapp.FiefView) error {
	err := f.agents.SameAgent(ctx, r)
	switch {
	case errors.Is(err, fiefsapp.ErrAgentNotInstalled), errors.Is(err, fiefsapp.ErrAgentReplaced):
		view.Leased = orchestration.No
		return nil
	case err != nil:
		return err //nolint:wrapcheck // the caller says which agent
	}
	view.Leased = orchestration.Yes
	may, err := f.rights.AgentMayAct(ctx, identity.AgentID(r.Agent), identity.FiefRecord{Kind: identity.FiefRecordFief, ID: string(r.Fief.ID)})
	switch {
	case err != nil:
		return fmt.Errorf("whether it may act on the fief: %w", err)
	case may:
		view.Granted = orchestration.Yes
	default:
		view.Granted = orchestration.No
	}
	return nil
}
