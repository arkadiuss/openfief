package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/thesis"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	"github.com/arkadiuss/openfief/internal/valuation"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// marketFixture is fief-1, which holds the first of two instruments and may trade it alone,
// on a simulated venue of both whose days end at midnight in Warsaw.
type marketFixture struct {
	*ledgerFixture

	ins     []ledger.Instrument
	markets *fiefMarkets
	venue   *simulatedVenue
	prices  *valuationpg.Store
}

func newMarketFixture(t *testing.T) *marketFixture {
	t.Helper()
	f := &marketFixture{ledgerFixture: newLedgerFixture(t)}
	var err error
	f.ins, err = brokertest.Instruments(2)
	noErr(t, "the instruments", err)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 1)
	warsaw, err := time.LoadLocation("Europe/Warsaw")
	noErr(t, "the time zone", err)
	f.prices, err = valuationpg.NewStore(f.pool)
	noErr(t, "the prices", err)
	f.venue = &simulatedVenue{trades: f.ins, loc: warsaw}
	f.markets = &fiefMarkets{fiefs: f.store, prices: f.prices, venue: f.venue}
	return f
}

// clock is a time in Warsaw.
func (f *marketFixture) clock(t *testing.T, at string) time.Time {
	t.Helper()
	out, err := time.ParseInLocation("2006-01-02 15:04", at, f.venue.loc)
	noErr(t, "the time", err)
	return out
}

// mayTrade gives the fief a rule set of these instruments.
func (f *marketFixture) mayTrade(t *testing.T, ins ...ledger.Instrument) {
	t.Helper()
	held, err := f.store.RuleSet(t.Context(), "fief-1")
	noErr(t, "the rules", err)
	next := f.rules(t, func(s *fiefs.RuleSpec) { s.Instruments = ins })
	noErr(t, "storing the rules", f.store.InTx(t.Context(), func(ctx context.Context) error {
		return f.store.AddRuleSet(ctx, "fief-1", &fiefsapp.StoredRuleSet{Rules: *next, Version: held.Version + 1, Approval: newApproval(), SetAt: f.at})
	}))
}

// TestSessionsOfAFiefsMarket asks around a weekend, at a close to the second, and over the
// night the clocks change: the first session is the last one closed by then, and none that
// closes after the time asked until is told.
func TestSessionsOfAFiefsMarket(t *testing.T) {
	t.Parallel()
	f := newMarketFixture(t)
	for name, tt := range map[string]struct {
		from, until string
		want        []string // each session's date and close
	}{
		"during a day":            {"2026-03-04 12:00", "2026-03-05 12:00", []string{"2026-03-03 closed 2026-03-04 00:00", "2026-03-04 closed 2026-03-05 00:00"}},
		"at a close":              {"2026-03-04 00:00", "2026-03-05 00:00", []string{"2026-03-03 closed 2026-03-04 00:00", "2026-03-04 closed 2026-03-05 00:00"}},
		"on a Sunday":             {"2026-03-08 12:00", "2026-03-10 12:00", []string{"2026-03-06 closed 2026-03-07 00:00", "2026-03-09 closed 2026-03-10 00:00"}},
		"on a Monday":             {"2026-03-09 12:00", "2026-03-09 23:59", []string{"2026-03-06 closed 2026-03-07 00:00"}},
		"when the clocks changed": {"2026-03-28 12:00", "2026-03-31 00:00", []string{"2026-03-27 closed 2026-03-28 00:00", "2026-03-30 closed 2026-03-31 00:00"}},
	} {
		until := f.clock(t, tt.until)
		cal, err := f.markets.Sessions(t.Context(), "fief-1", f.clock(t, tt.from), until)
		noErr(t, name, err)
		got := make([]string, 0, len(cal.Sessions))
		for _, s := range cal.Sessions {
			got = append(got, s.Date.String()+" closed "+s.Close.In(f.venue.loc).Format("2006-01-02 15:04"))
		}
		if diff := cmp.Diff(tt.want, got); diff != "" || !cal.Through.Equal(until) {
			t.Errorf("%s: known through %s, sessions (-want +got):\n%s", name, cal.Through, diff)
		}
	}
}

// TestDaysPricesOfAFief asks at one day's close, while closes arrive: of the day before, of
// what the fief holds, and of what else it may trade.
func TestDaysPricesOfAFief(t *testing.T) {
	t.Parallel()
	f := newMarketFixture(t)
	arrived := func(when string, want bool) {
		t.Helper()
		got, err := f.markets.Arrived(t.Context(), "fief-1", f.clock(t, "2026-03-04 00:00"))
		noErr(t, when, err)
		if got != want {
			t.Errorf("%s: arrived %t, want %t", when, got, want)
		}
	}
	save := func(in ledger.Instrument, day string) {
		t.Helper()
		price := valuation.Price{Instrument: in.String(), Date: demoDate(t, day), Close: zloty(t, "100"), Source: "test"}
		noErr(t, "storing a price", f.prices.SavePrices(t.Context(), []valuation.Price{price}, nil))
	}
	arrived("nothing stored", false)
	save(f.ins[0], "2026-03-02")
	save(f.ins[0], "2026-03-04")
	arrived("the days around", false)
	save(f.ins[0], "2026-03-03")
	arrived("the one it holds and trades", true)
	f.mayTrade(t, f.ins[1])
	arrived("one more it may trade", false)
	save(f.ins[1], "2026-03-03")
	arrived("both", true)
}

// TestFiefOutsideTheSimulatedVenue asks about a fief that may trade, or only holds, what the
// venue doesn't: neither its sessions nor its prices are told, so nothing wakes its agent by
// a calendar that isn't its market's.
func TestFiefOutsideTheSimulatedVenue(t *testing.T) {
	t.Parallel()
	f := newMarketFixture(t)
	refused := func(when string, fief fiefs.ID, want error) {
		t.Helper()
		at := f.clock(t, "2026-03-04 00:00")
		if _, err := f.markets.Sessions(t.Context(), fief, at, at); !errors.Is(err, want) {
			t.Errorf("%s: the sessions: %v, want %v", when, err, want)
		}
		if _, err := f.markets.Arrived(t.Context(), fief, at); !errors.Is(err, want) {
			t.Errorf("%s: the prices: %v, want %v", when, err, want)
		}
	}
	f.venue.trades = f.ins[:1]
	f.mayTrade(t, f.ins...)
	refused("one it may trade", "fief-1", errNoCalendar)
	f.venue.trades = f.ins[1:]
	f.mayTrade(t, f.ins[1])
	refused("one it holds", "fief-1", errNoCalendar)
	f.propose(t, "fief-2", "1000")
	refused("a fief without rules", "fief-2", fiefsapp.ErrNoRuleSet)
	refused("no such fief", "fief-3", fiefsapp.ErrUnknownFief)
}

// TestFiefsAsTheWakesSeeThem edits the thesis of a fief, suspends the fief and closes another:
// the wakes follow the active and the suspended one, each with the horizon of the thesis's latest
// version, and an active fief whose thesis can't be read isn't told of.
func TestFiefsAsTheWakesSeeThem(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	theses := thesispg.New(joined(f.pool))
	seen := &followedFiefs{fiefs: f.store, theses: theses, agents: f.fiefs, rights: &scriptedRights{may: true}}
	for _, id := range []fiefs.ID{"fief-1", "fief-2", "fief-3"} {
		f.open(t, id, "500", fiefs.ModeAutotrade)
	}
	f.propose(t, "fief-4", "500")
	f.byHand = true
	f.exec(t, "UPDATE fiefs.fief SET thesis_id = '"+testThesis+"'")
	noErr(t, "closing fief-3", f.fiefs.Close(t.Context(), "fief-3", ownerSessionID))
	if _, err := seen.View(t.Context(), "fief-1"); !errors.Is(err, orchestrationapp.ErrUnreadable) {
		t.Errorf("an active fief without its thesis: %v, want ErrUnreadable", err)
	}
	want := func(id fiefs.ID, state fiefs.State, horizon thesis.Horizon) {
		t.Helper()
		got, err := seen.View(t.Context(), id)
		noErr(t, "reading "+string(id), err)
		if got.ActiveSince.IsZero() == (state == fiefs.StateActive) {
			t.Errorf("%s is %s and active since %v", id, state, got.ActiveSince)
		}
		got.ActiveSince = time.Time{}
		told := orchestrationapp.FiefView{Agent: "agent-1", State: state, Horizon: horizon}
		if state == fiefs.StateActive {
			told.Leased, told.Granted = orchestration.Yes, orchestration.Yes
		}
		if diff := cmp.Diff(told, got); diff != "" {
			t.Errorf("%s (-want +got):\n%s", id, diff)
		}
	}
	want("fief-3", fiefs.StateClosed, "")
	for i, horizon := range thesis.Horizons() {
		d := draftSaying(t, "Demand lasts.")
		d.Horizon = horizon
		noErr(t, "saving the thesis", theses.Save(t.Context(), testThesis, i, f.at, d, nil))
		want("fief-1", fiefs.StateActive, horizon)
	}
	f.exec(t, "UPDATE fiefs.fief SET state = 'suspended', suspension = 'kill' WHERE fief_id = 'fief-2'")
	want("fief-2", fiefs.StateSuspended, thesis.HorizonShortTerm)
	ids, err := seen.Followable(t.Context())
	noErr(t, "listing the fiefs", err)
	if diff := cmp.Diff([]fiefs.ID{"fief-1", "fief-2"}, ids); diff != "" {
		t.Errorf("the fiefs to follow (-want +got):\n%s", diff)
	}
}

// TestAFiefWhoseRowsMakeNoSenseIsToldApart reads a fief that isn't there, one whose row makes
// none, and one without a database, where another try may work.
func TestAFiefWhoseRowsMakeNoSenseIsToldApart(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	seen := &followedFiefs{fiefs: f.store, theses: thesispg.New(joined(f.pool)), agents: f.fiefs, rights: &scriptedRights{may: true}}
	f.open(t, "fief-1", "500", fiefs.ModeAutotrade)
	f.byHand = true
	if _, err := seen.View(t.Context(), "fief-9"); !errors.Is(err, fiefsapp.ErrUnknownFief) || errors.Is(err, orchestrationapp.ErrUnreadable) {
		t.Errorf("a fief that isn't there: %v, want ErrUnknownFief alone", err)
	}
	f.exec(t, "UPDATE fiefs.fief SET shortfall = repeat('9', 500)::numeric WHERE fief_id = 'fief-1'")
	if _, err := seen.View(t.Context(), "fief-1"); !errors.Is(err, orchestrationapp.ErrUnreadable) {
		t.Errorf("a fief whose row makes none: %v, want ErrUnreadable", err)
	}
	f.pool.Close()
	if _, err := seen.View(t.Context(), "fief-1"); err == nil || errors.Is(err, orchestrationapp.ErrUnreadable) {
		t.Errorf("without a database: %v, want an error that may pass", err)
	}
}

// scriptedRights are what SpiceDB says of every agent and its fief.
type scriptedRights struct {
	may bool
	err error
}

func (r *scriptedRights) AgentMayAct(_ context.Context, agent identity.AgentID, of identity.FiefRecord) (bool, error) {
	return r.may && agent == "agent-1" && of.Kind == identity.FiefRecordFief && of.ID != "", r.err
}

// scriptedLease is what the fiefs say of every fief's agent.
type scriptedLease struct{ err error }

func (l *scriptedLease) SameAgent(context.Context, *fiefsapp.Record) error { return l.err }

// TestNoAgentIsWokenForAFiefThatIsNotItsOwn has an active fief whose agent is gone or replaced,
// that SpiceDB doesn't have yet, or of which either can't be asked: the wakes are told which, and
// only what can't be asked is an error, which may pass. A suspended fief is told of whatever
// they say, so that an agent that runs is stopped.
func TestNoAgentIsWokenForAFiefThatIsNotItsOwn(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	theses, rights, lease := thesispg.New(joined(f.pool)), &scriptedRights{}, &scriptedLease{}
	seen := &followedFiefs{fiefs: f.store, theses: theses, agents: lease, rights: rights}
	noErr(t, "saving the thesis", theses.Save(t.Context(), testThesis, 0, f.at, draftSaying(t, "Demand lasts."), nil))
	f.open(t, "fief-1", "500", fiefs.ModeAutotrade)
	f.byHand = true
	f.exec(t, "UPDATE fiefs.fief SET thesis_id = '"+testThesis+"'")
	const yes, no, unknown = orchestration.Yes, orchestration.No, orchestration.Unknown
	for _, tt := range []struct {
		name            string
		lease           error
		rights          scriptedRights
		leased, granted orchestration.Answer
		want            error
	}{
		{"before SpiceDB has the fief", nil, scriptedRights{}, yes, no, nil},
		{"once SpiceDB has it", nil, scriptedRights{may: true}, yes, yes, nil},
		{"its agent gone", fiefsapp.ErrAgentNotInstalled, scriptedRights{err: errDown}, no, unknown, nil},
		{"its agent replaced", fiefsapp.ErrAgentReplaced, scriptedRights{err: errDown}, no, unknown, nil},
		{"before the plugins are read", fiefsapp.ErrAgentUnknown, scriptedRights{may: true}, unknown, unknown, fiefsapp.ErrAgentUnknown},
		{"without SpiceDB", nil, scriptedRights{err: errDown}, unknown, unknown, errDown},
	} {
		lease.err, *rights = tt.lease, tt.rights
		view, err := seen.View(t.Context(), "fief-1")
		if !errors.Is(err, tt.want) || errors.Is(err, orchestrationapp.ErrUnreadable) || view.Leased != tt.leased || view.Granted != tt.granted {
			t.Errorf("%s: leased %v, granted %v, %v; want %v, %v, %v", tt.name, view.Leased, view.Granted, err, tt.leased, tt.granted, tt.want)
		}
	}
	_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	if view, err := seen.View(t.Context(), "fief-1"); err != nil || view.State != fiefs.StateSuspended {
		t.Errorf("suspended: %+v, %v", view, err)
	}
}
