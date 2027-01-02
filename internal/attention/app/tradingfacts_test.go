package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// tradingFacts are the facts a test scripts. A method it doesn't script panics.
type tradingFacts struct {
	app.OrderFacts
	app.FiefFacts
	app.WakeFacts

	accounts []app.AccountInUse
	compared []app.ComparedAccount
	books    []ledger.Account
	tried    map[ledger.AccountID]bool
	unstart  []app.UnstartedFief
	lost     []app.LostAgent
	lostErr  error
	any      bool
	open     []app.UnwatchedOrders
	setAside []app.EventsSetAside
	failing  []app.FailingAgent
	unsold   []app.UnsoldSale
	before   time.Time
	asked    []app.FiefState
}

func (f *tradingFacts) AccountsInUse(context.Context) ([]app.AccountInUse, error) {
	return f.accounts, nil
}

func (f *tradingFacts) Compared(_ context.Context, of []ledger.AccountID) ([]app.ComparedAccount, error) {
	out := make([]app.ComparedAccount, 0, len(of))
	for _, id := range of {
		c := app.ComparedAccount{Account: id}
		for _, known := range f.compared {
			if known.Account == id {
				c = known
			}
		}
		out = append(out, c)
	}
	return out, nil
}

func (f *tradingFacts) Accounts(context.Context) ([]ledger.Account, error) { return f.books, nil }

func (f *tradingFacts) Tried(id ledger.AccountID) bool { return f.tried[id] }

func (f *tradingFacts) NotStarted(_ context.Context, before time.Time) ([]app.UnstartedFief, error) {
	f.before = before
	return f.unstart, nil
}

func (f *tradingFacts) Strangers(context.Context) ([]app.LostAgent, error) { return f.lost, f.lostErr }

func (f *tradingFacts) AnyFiefIn(_ context.Context, states ...app.FiefState) (bool, error) {
	f.asked = states
	return f.any, nil
}

func (f *tradingFacts) UnvaluedBefore(_ context.Context, before time.Time) ([]app.UnvaluedFief, error) {
	f.before = before
	return nil, nil
}

func (f *tradingFacts) OpenOrders(context.Context) ([]app.UnwatchedOrders, error) { return f.open, nil }

func (f *tradingFacts) AllEventsSetAside(context.Context) ([]app.EventsSetAside, error) {
	return f.setAside, nil
}

func (f *tradingFacts) FailingAgents(context.Context) ([]app.FailingAgent, error) {
	return f.failing, nil
}

func (f *tradingFacts) SalesWithUnitsUnsold(context.Context) ([]app.UnsoldSale, error) {
	return f.unsold, nil
}

func (f *tradingFacts) FiefAccount(_ context.Context, fief string) (ledger.AccountID, error) {
	return ledger.AccountID("of-" + fief), nil
}

var errUnknownPlugins = errors.New("the plugins aren't known")

// factsNow is when the facts are read.
func factsNow() time.Time { return time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC) }

// of returns what attention makes of the facts, for a core with trading on that started at
// factsNow, is connected to account-1 and account-2 and compares within an hour.
func of(f *tradingFacts) *app.TradingFacts {
	return &app.TradingFacts{
		Orders: f, Fiefs: f, Agents: f, Lost: f, Comparisons: f, Books: f,
		Connections: []ledger.AccountID{"account-1", "account-2"}, Stale: time.Hour,
		Now: factsNow, Started: factsNow(),
		AgentsUnknown: func(err error) bool { return errors.Is(err, errUnknownPlugins) },
	}
}

// TestWhichComparisonsAreLate has accounts with a connection or a fief compared lately or not:
// one that the ledger lacks is told of only when a fief trades there, and nothing while one
// of them wasn't tried yet.
func TestWhichComparisonsAreLate(t *testing.T) {
	t.Parallel()
	all := []ledger.Account{{ID: "account-1"}, {ID: "account-2"}, {ID: "account-3"}}
	tried := map[ledger.AccountID]bool{"account-1": true, "account-2": true}
	long := factsNow().Add(-2 * time.Hour)
	for name, tt := range map[string]struct {
		facts tradingFacts
		want  []app.LateComparison
		err   error
	}{
		"within the time": {facts: tradingFacts{books: all, compared: []app.ComparedAccount{{Account: "account-1", Complete: factsNow().Add(-time.Hour)}, {Account: "account-2", Complete: factsNow()}}}},
		"long ago": {
			facts: tradingFacts{books: all, tried: tried, compared: []app.ComparedAccount{{Account: "account-1", Complete: long}, {Account: "account-2", Complete: factsNow()}}},
			want:  []app.LateComparison{{Account: "account-1", Last: long}},
		},
		"not tried yet": {facts: tradingFacts{books: all}, err: app.ErrNotCompared},
		"an account without a connection that a fief trades": {
			facts: tradingFacts{
				books: all, tried: tried, accounts: []app.AccountInUse{{Account: "account-3", Trades: true}, {Account: "account-4"}},
				compared: []app.ComparedAccount{{Account: "account-1", Complete: factsNow()}, {Account: "account-2", Complete: factsNow()}},
			},
			want: []app.LateComparison{{Account: "account-3"}},
		},
		"one the ledger lacks": {
			facts: tradingFacts{books: all[:1], tried: tried, compared: []app.ComparedAccount{{Account: "account-1", Complete: factsNow()}}},
		},
		"one the ledger lacks that a fief only is on": {
			facts: tradingFacts{books: all[:1], tried: tried, accounts: []app.AccountInUse{{Account: "account-2"}}, compared: []app.ComparedAccount{{Account: "account-1", Complete: factsNow()}}},
		},
		"one the ledger lacks that a fief trades": {
			facts: tradingFacts{books: all[:1], tried: tried, accounts: []app.AccountInUse{{Account: "account-2", Trades: true}}, compared: []app.ComparedAccount{{Account: "account-1", Complete: factsNow()}}},
			want:  []app.LateComparison{{Account: "account-2", Missing: true}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := of(&tt.facts).LateComparisons(t.Context())
			if !errors.Is(err, tt.err) {
				t.Fatalf("%v, want %v", err, tt.err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

// TestWhichApprovedFiefsAreIdle leaves out those whose agent is lost, and says which should
// have been closed by now.
func TestWhichApprovedFiefsAreIdle(t *testing.T) {
	t.Parallel()
	soon, past := factsNow(), factsNow().Add(-app.IdleAfter-time.Second)
	unstarted := []app.UnstartedFief{{Fief: "lost", Until: soon}, {Fief: "waits", Until: soon}, {Fief: "kept", Until: past}, {Fief: "closed", Until: past, Closed: true}}
	idle := []app.IdleFief{{Fief: "waits", Until: soon}, {Fief: "kept", Until: past, Kept: true}, {Fief: "closed", Until: past, Closed: true}}
	lost := []app.LostAgent{{Fief: "lost"}}
	everyOne := append([]app.IdleFief{{Fief: "lost", Until: soon}}, idle...)
	for name, tt := range map[string]struct {
		lostErr error
		off     bool
		later   time.Duration
		want    []app.IdleFief
		err     error
	}{
		"a lost agent's has its own item":   {want: idle},
		"with trading off":                  {off: true, want: everyOne},
		"just started, plugins unread":      {lostErr: errUnknownPlugins, err: app.ErrPluginsUnread},
		"later, plugins unread":             {lostErr: errUnknownPlugins, later: app.PluginsWithin, want: idle},
		"another failure leaves the others": {lostErr: errors.ErrUnsupported, want: idle},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := &tradingFacts{unstart: unstarted, lost: lost, lostErr: tt.lostErr}
			trading := of(f)
			trading.Started = factsNow().Add(-tt.later)
			if tt.off {
				trading.Lost = nil
			}
			got, err := trading.IdleFiefs(t.Context())
			if !errors.Is(err, tt.err) {
				t.Fatalf("%v, want %v", err, tt.err)
			}
			if diff := cmp.Diff(tt.want, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
			if !f.before.Equal(factsNow().Add(-app.IdleAfter)) {
				t.Errorf("asked for those approved before %s", f.before)
			}
		})
	}
}

// TestWhatACoreWithoutTradingCannotSay leaves items as they are while there are fiefs they
// could be about, and says nothing of them otherwise.
func TestWhatACoreWithoutTradingCannotSay(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		check  func(context.Context, *app.TradingFacts) error
		states []app.FiefState
		err    error
	}{
		"unwatched": {
			check:  func(ctx context.Context, f *app.TradingFacts) error { _, err := f.UnwatchedFiefs(ctx); return err }, //nolint:wrapcheck // the test compares it
			states: []app.FiefState{app.FiefActive}, err: app.ErrLimitsNotSeen,
		},
		"unjudged": {
			check:  func(ctx context.Context, f *app.TradingFacts) error { _, err := f.UnjudgedDays(ctx); return err }, //nolint:wrapcheck // the test compares it
			states: []app.FiefState{app.FiefActive, app.FiefSuspended}, err: app.ErrLimitsNotSeen,
		},
		"lost agents": {
			check:  func(ctx context.Context, f *app.TradingFacts) error { _, err := f.LostAgents(ctx); return err }, //nolint:wrapcheck // the test compares it
			states: []app.FiefState{app.FiefApproved, app.FiefActive}, err: app.ErrAgentsUnread,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for some, want := range map[bool]error{true: tt.err, false: nil} {
				f := &tradingFacts{any: some}
				trading := of(f)
				trading.Lost = nil
				if err := tt.check(t.Context(), trading); !errors.Is(err, want) {
					t.Errorf("with such fiefs %t: %v, want %v", some, err, want)
				}
				if diff := cmp.Diff(tt.states, f.asked); diff != "" {
					t.Errorf("the states asked about (-want +got):\n%s", diff)
				}
			}
		})
	}
	if _, err := of(&tradingFacts{}).StuckIntents(t.Context()); !errors.Is(err, app.ErrIntentsNotSeen) {
		t.Errorf("stuck intents: %v", err)
	}
}

// TestWhatTheOwnerIsNotToldTwiceOrYet leaves out orders at a connected broker and the events of
// an agent that still fails, gives a flow time to be valued, and each unsold sale its account.
func TestWhatTheOwnerIsNotToldTwiceOrYet(t *testing.T) {
	t.Parallel()
	f := &tradingFacts{
		open:     []app.UnwatchedOrders{{Account: "account-1", Orders: 1}, {Account: "account-9", Orders: 2}},
		setAside: []app.EventsSetAside{{Fief: "fails"}, {Fief: "fief-1"}},
		failing:  []app.FailingAgent{{Fief: "fails"}},
		unsold:   []app.UnsoldSale{{Fief: "fief-1", Order: "sale-1"}},
	}
	trading := of(f)
	open, err := trading.UnwatchedOrders(t.Context())
	if diff := cmp.Diff(f.open[1:], open); diff != "" || err != nil {
		t.Errorf("unwatched orders: %v\n%s", err, diff)
	}
	aside, err := trading.EventsSetAside(t.Context())
	if diff := cmp.Diff(f.setAside[1:], aside); diff != "" || err != nil {
		t.Errorf("events set aside: %v\n%s", err, diff)
	}
	sales, err := trading.UnsoldSales(t.Context())
	if diff := cmp.Diff([]app.UnsoldSale{{Account: "of-fief-1", Fief: "fief-1", Order: "sale-1"}}, sales); diff != "" || err != nil {
		t.Errorf("unsold sales: %v\n%s", err, diff)
	}
	if _, err := trading.UnvaluedFiefs(t.Context()); err != nil || !f.before.Equal(factsNow().Add(-app.UnvaluedAfter)) {
		t.Errorf("unvalued before %s: %v", f.before, err)
	}
}
