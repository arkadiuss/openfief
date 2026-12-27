package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/app/simbroker"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	simbrokerpg "github.com/arkadiuss/openfief/internal/execution/simbroker/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// The product's simulated broker is tested here over PostgreSQL, by the contract its
// in-memory store keeps too, and behind the order gateway.

// demoPool returns a pool on a database with the demo's marker and the simulated
// broker's schema.
func demoPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), emptyDatabase(t))
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	markDemo(t, pool, "1", "2026-03-02")
	noErr(t, "migrating", simbrokerpg.Migrate(t.Context(), pool))
	return pool
}

func TestSimulatedBrokerInPostgres(t *testing.T) {
	t.Parallel()
	contract(t, func(t *testing.T) simbroker.Store {
		t.Helper()
		return simbrokerpg.New(demoPool(t), 1)
	})
}

// TestADemosYearIsPlayedDayByDay plays the dataset's year as a seed run does, by a
// clock that moves a day at a time, with an order each Monday around the day's price.
// Over both stores the broker says the same, and so it does when it is asked on
// Mondays only.
func TestADemosYearIsPlayedDayByDay(t *testing.T) {
	t.Parallel()
	daily := playYear(t, brokertest.NewMemory(), true)
	if len(daily) < 60 {
		t.Fatalf("the year has %d events, want an order a week and fills", len(daily))
	}
	if diff := cmp.Diff(daily, playYear(t, simbrokerpg.New(demoPool(t), 1), true)); diff != "" {
		t.Errorf("in PostgreSQL (-memory +PostgreSQL):\n%s", diff)
	}
	if diff := cmp.Diff(daily, playYear(t, simbrokerpg.New(demoPool(t), 1), false)); diff != "" {
		t.Errorf("asked on Mondays only (-daily +Mondays):\n%s", diff)
	}
}

// playYear returns what the broker says of the year, without what names its account.
func playYear(t *testing.T, store simbroker.Store, daily bool) []string {
	t.Helper()
	all, err := demo.Instruments()
	noErr(t, "the demo's instruments", err)
	energy := &all[4]
	amount := func(n int64) kernel.Money { return kernel.NewMoney(kernel.NewDecimal(n, 0), energy.Currency) }
	source := demoCloses{seed: demoSeed}
	clock := time.Date(2025, time.October, 27, 9, 0, 0, 0, time.UTC)
	b := simbroker.NewPlayed(store, source, func() time.Time { return clock })
	noErr(t, "opening", b.Open(t.Context(), "practice", amount(100_000), amount(1)))
	for end := clock.AddDate(1, 0, 0); clock.Before(end); clock = clock.AddDate(0, 0, 1) {
		if clock.Weekday() == time.Monday {
			placeAround(t, b, source, energy.Instrument, clock)
		} else if daily {
			_, err = b.Cash(t.Context(), "practice")
			noErr(t, "passing a day", err)
		}
	}
	events, cursor, err := b.Events(t.Context(), "practice", "")
	noErr(t, "the year's events", err)
	stream, _, _ := strings.Cut(cursor, ":")
	out := make([]string, 0, len(events))
	for i := range events {
		e := &events[i]
		out = append(out, strings.ReplaceAll(fmt.Sprintf("%s %s %s %s %s %s %s %s", e.Kind, e.Ref, e.BrokerID, e.Limit, e.At, e.Fill.ID, e.Fill.Price, e.Fill.At), stream, ""))
	}
	return out
}

// placeAround places a buy 2% under the day's price in odd weeks, and in even ones a
// sale 2% over it, which the broker refuses while the account holds nothing.
func placeAround(t *testing.T, b *simbroker.Broker, source demoCloses, in ledger.Instrument, at time.Time) {
	t.Helper()
	placeOn(t, b, "practice", source, in, at)
}

// placeOn is placeAround on the account.
func placeOn(t *testing.T, b *simbroker.Broker, account ledger.AccountID, source demoCloses, in ledger.Instrument, at time.Time) {
	t.Helper()
	today := demoDate(t, at.Format(time.DateOnly))
	closes, err := source.Closes(t.Context(), in, today.AddDays(-7), today)
	noErr(t, "the day's price", err)
	_, week := at.ISOWeek()
	side, percent := execution.SideBuy, int64(98)
	if week%2 == 0 {
		side, percent = execution.SideSell, 102
	}
	price := closes[len(closes)-1].Price
	limit := kernel.NewMoney(price.Amount().Mul(kernel.NewDecimal(percent, -2)), price.Currency())
	_, err = b.Place(t.Context(), &executionapp.PlaceOrder{
		Ref: execution.ClientRef("week-" + today.String()), Account: account, Instrument: in, Side: side, Quantity: quantity(3), Limit: limit,
	})
	if err != nil && !errors.Is(err, executionapp.ErrBrokerRejected) {
		t.Fatalf("placing: %v", err)
	}
}

// flatCloses is a market of one price on each weekday: 101 PLN before turn, and
// after from it on. Its prices can't be read while down says so.
type flatCloses struct {
	turn  kernel.Date
	after kernel.Money
	down  *atomic.Bool
}

func (c flatCloses) Closes(_ context.Context, _ ledger.Instrument, first, last kernel.Date) ([]simbroker.Close, error) {
	if c.down != nil && c.down.Load() {
		return nil, errNoPrices
	}
	var out []simbroker.Close
	for d := first; !d.After(last); d = d.AddDays(1) {
		if day := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).Weekday(); day == time.Saturday || day == time.Sunday {
			continue
		}
		price := kernel.NewMoney(kernel.NewDecimal(101, 0), c.after.Currency())
		if !d.Before(c.turn) {
			price = c.after
		}
		out = append(out, simbroker.Close{Day: d, Price: price})
	}
	return out, nil
}

// TestSimulatedBrokerWorksOnlyOnADemo removes the demo's marker between two calls:
// from then on no call does anything, and none says that the broker refused.
func TestSimulatedBrokerWorksOnlyOnADemo(t *testing.T) {
	t.Parallel()
	pool, ctx := demoPool(t), t.Context()
	ins, err := brokertest.Instruments(1)
	noErr(t, "instruments", err)
	clock := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	b := simbroker.NewPlayed(simbrokerpg.New(pool, 1), flatCloses{turn: demoDate(t, "2026-03-03"), after: zloty(t, "99")}, func() time.Time { return clock })
	noErr(t, "opening", b.Open(ctx, "practice", zloty(t, "10000"), zloty(t, "1")))
	order := &executionapp.PlaceOrder{
		Ref: "ref", Account: "practice", Instrument: ins[0], Side: execution.SideBuy, Quantity: quantity(1), Limit: zloty(t, "100"),
	}
	_, err = b.Place(ctx, order)
	noErr(t, "placing", err)
	kept := func() string {
		var rows string
		noErr(t, "reading what is kept", pool.QueryRow(ctx, `SELECT (SELECT jsonb_agg(a) FROM simbroker.account a)::text
			|| (SELECT jsonb_agg(o) FROM simbroker.broker_order o)::text || (SELECT jsonb_agg(e) FROM simbroker.event e)::text`).Scan(&rows))
		return rows
	}
	before := kept()
	clock = clock.AddDate(0, 0, 1) // The order would fill.
	for _, unmark := range []string{"DELETE FROM demo.marker", "DROP TABLE demo.marker"} {
		_, err = pool.Exec(ctx, unmark)
		noErr(t, unmark, err)
		failed := everyCall(ctx, b, order)
		failed["Open"], failed["Migrate"] = b.Open(ctx, "other", zloty(t, "1"), zloty(t, "0")), simbrokerpg.Migrate(ctx, pool)
		for name, got := range failed {
			if !errors.Is(got, simbrokerpg.ErrNotDemo) || errors.Is(got, executionapp.ErrBrokerRejected) {
				t.Errorf("%s after %q: err = %v, want ErrNotDemo and no rejection", name, unmark, got)
			}
		}
		if after := kept(); after != before {
			t.Errorf("after %q the broker's records changed", unmark)
		}
	}
}

// everyCall makes each call of a trading connection, and returns the errors.
func everyCall(ctx context.Context, b executionapp.Broker, o *executionapp.PlaceOrder) map[string]error {
	refs := []execution.ClientRef{o.Ref}
	_, placing := b.Place(ctx, o)
	canceling := b.Cancel(ctx, o.Account, o.Ref)
	_, orders := b.Orders(ctx, o.Account, refs)
	_, open := b.OpenOrders(ctx, o.Account)
	_, holdings := b.Holdings(ctx, o.Account)
	_, cash := b.Cash(ctx, o.Account)
	_, remembers := b.Remembers(ctx, o.Account, time.Now())
	_, _, events := b.Events(ctx, o.Account, "")
	return map[string]error{
		"Place": placing, "Cancel": canceling, "Orders": orders, "OpenOrders": open, "Holdings": holdings, "Cash": cash,
		"Remembers": remembers, "Events": events,
	}
}

// TestSimulatedBrokerCreatesNothingWithoutTheMarker migrates an owner's database.
func TestSimulatedBrokerCreatesNothingWithoutTheMarker(t *testing.T) {
	t.Parallel()
	pool, err := pgxpool.New(t.Context(), emptyDatabase(t))
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	if err = simbrokerpg.Migrate(t.Context(), pool); !errors.Is(err, simbrokerpg.ErrNotDemo) {
		t.Errorf("Migrate: err = %v, want ErrNotDemo", err)
	}
	var n int
	noErr(t, "looking for the schema", pool.QueryRow(t.Context(), "SELECT count(*) FROM pg_namespace WHERE nspname = 'simbroker'").Scan(&n))
	if n != 0 {
		t.Error("the simbroker schema was created")
	}
}

// TestSimulatedBrokerLostInACommit has the call's context end while the order is
// being kept: the answer isn't a refusal, and nothing is kept.
func TestSimulatedBrokerLostInACommit(t *testing.T) {
	t.Parallel()
	pool := demoPool(t)
	ins, err := brokertest.Instruments(1)
	noErr(t, "instruments", err)
	ctx, stop := context.WithCancel(t.Context())
	clock := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	b := simbroker.NewPlayed(simbrokerpg.New(pool, 1), stoppingCloses{stop: stop}, func() time.Time { return clock })
	noErr(t, "opening", b.Open(t.Context(), "practice", zloty(t, "10000"), zloty(t, "1")))
	_, err = b.Place(ctx, &executionapp.PlaceOrder{
		Ref: "ref", Account: "practice", Instrument: ins[0], Side: execution.SideBuy, Quantity: quantity(1), Limit: zloty(t, "100"),
	})
	if !errors.Is(err, context.Canceled) || errors.Is(err, executionapp.ErrBrokerRejected) {
		t.Errorf("Place: err = %v, want the context's and no rejection", err)
	}
	orders, err := b.Orders(t.Context(), "practice", []execution.ClientRef{"ref"})
	noErr(t, "looking the order up", err)
	if len(orders) != 0 {
		t.Errorf("%d orders are kept, want none", len(orders))
	}
}

// stoppingCloses gives no price, and ends a context when it is asked for one.
type stoppingCloses struct{ stop context.CancelFunc }

func (c stoppingCloses) Closes(context.Context, ledger.Instrument, kernel.Date, kernel.Date) ([]simbroker.Close, error) {
	c.stop()
	return nil, nil
}

// simulated is a gateway over the product's simulated broker.
type simulated struct {
	*gatewayFixture

	broker *simbroker.Broker
	lossy  *brokertest.Lossy
	store  simbroker.Store
	closes flatCloses
}

// simulatedStores are the stores the gateway is tested over.
func simulatedStores() map[string]func(*testing.T, *pgxpool.Pool) simbroker.Store {
	return map[string]func(*testing.T, *pgxpool.Pool) simbroker.Store{
		"in memory": func(*testing.T, *pgxpool.Pool) simbroker.Store { return brokertest.NewMemory() },
		"in PostgreSQL": func(t *testing.T, pool *pgxpool.Pool) simbroker.Store {
			t.Helper()
			markDemo(t, pool, "1", "2026-03-02")
			noErr(t, "migrating", simbrokerpg.Migrate(t.Context(), pool))
			return simbrokerpg.New(pool, 1)
		},
	}
}

// newSimulated returns the gateway, with fief-1 trading by itself, over a broker
// whose prices are at 101 PLN until Thursday and 99 PLN from then on.
func newSimulated(t *testing.T, open func(*testing.T, *pgxpool.Pool) simbroker.Store) *simulated {
	t.Helper()
	f := newGatewayFixture(t)
	s := &simulated{gatewayFixture: f, store: open(t, f.pool), closes: flatCloses{turn: demoDate(t, "2026-03-05"), after: zloty(t, "99"), down: new(atomic.Bool)}}
	// Remembers answers for what the account was open for, and the gateway asks for a little before.
	f.clock.pass(-time.Hour)
	noErr(t, "opening the account", simbroker.NewPlayed(s.store, s.closes, f.clock.now).Open(t.Context(), gatewayAccount, zloty(t, "100000"), zloty(t, "1")))
	f.clock.pass(time.Hour)
	s.restart(t)
	f.trading(t, "fief-1")
	return s
}

// restart replaces the core's gateway and broker with new ones on the same database.
func (s *simulated) restart(t *testing.T) {
	t.Helper()
	r := s.newReplica(t)
	s.broker = simbroker.NewPlayed(s.store, s.closes, s.clock.now)
	s.lossy = &brokertest.Lossy{Broker: s.broker}
	accounts, err := executionapp.NewStoredAccounts(r.fiefStore, s.tradingAccounts)
	noErr(t, "the fiefs' accounts", err)
	r.gateway = executionapp.NewGateway(&executionapp.GatewayDeps{
		Ledger: r.ledger, Fiefs: r.fiefStore, Intents: r.gatewayStore.Store, Store: r.gatewayStore, Broker: s.lossy, Accounts: accounts, Books: s.sources, Signers: s.sources,
		Outbox: s.outbox, Now: s.clock.now,
	}, s.params)
	s.replica = r
	s.ledgerFixture.ledger = r.ledger
}

// wantOrders fails the test unless the broker has these orders under the intent's
// reference.
func (s *simulated) wantOrders(t *testing.T, id string, want ...execution.ReportedState) {
	t.Helper()
	orders, err := s.broker.Orders(t.Context(), gatewayAccount, []execution.ClientRef{ref("fief-1", id)})
	noErr(t, "the broker's orders", err)
	got := make([]execution.ReportedState, 0, len(orders))
	for i := range orders {
		got = append(got, orders[i].State)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the broker's orders of %s are %v, want %v", id, got, want)
	}
}

// overStores runs the test over each store.
func overStores(t *testing.T, test func(*testing.T, *simulated)) {
	t.Helper()
	for name, open := range simulatedStores() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			test(t, newSimulated(t, open))
		})
	}
}

// TestGatewayTradesAtTheSimulatedBroker has an order wait for its price over a
// restart, fill at Thursday's, and match.
func TestGatewayTradesAtTheSimulatedBroker(t *testing.T) {
	t.Parallel()
	overStores(t, func(t *testing.T, s *simulated) {
		t.Helper()
		s.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
		s.run(t)
		s.want(t, "buy-1", "routed working 0")
		s.clock.pass(24 * time.Hour)
		s.run(t)
		s.want(t, "buy-1", "routed working 0")
		s.restart(t)
		s.clock.pass(2 * 24 * time.Hour)
		s.run(t)
		s.clock.pass(time.Minute)
		s.run(t)
		s.want(t, "buy-1", "routed reconciled 10")
		s.wantFief(t, "fief-1", fiefs.StateActive, "")
		if got := s.usage(t, "fief-1"); got != "0 990 1 1" {
			t.Errorf("usage is %s, want 10 units at 99 PLN and the fee", got)
		}
	})
}

// TestGatewayLosesAnswersOfTheSimulatedBroker loses an order's answer, its request,
// and has one land late: the broker gets one order each time.
func TestGatewayLosesAnswersOfTheSimulatedBroker(t *testing.T) {
	t.Parallel()
	for _, fault := range []brokertest.Fault{brokertest.LoseReply, brokertest.LoseRequest, brokertest.DelayRequest} {
		t.Run(string(fault), func(t *testing.T) {
			t.Parallel()
			overStores(t, func(t *testing.T, s *simulated) {
				t.Helper()
				id := s.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
				s.lossy.FaultNext(fault)
				if err := s.gateway.Place(t.Context(), id); !errors.Is(err, brokertest.ErrLost) {
					t.Fatalf("placing: %v, want the lost answer", err)
				}
				s.lossy.Land(t.Context())
				s.clock.pass(past)
				s.run(t)
				s.run(t)
				s.want(t, "buy-1", "routed working 0")
				s.wantOrders(t, "buy-1", execution.ReportedOpen)
			})
		})
	}
}

// TestKillCancelsAtTheSimulatedBroker kills the agent while its order is open, and
// loses the first cancel's request or answer.
func TestKillCancelsAtTheSimulatedBroker(t *testing.T) {
	t.Parallel()
	for _, fault := range []brokertest.Fault{"", brokertest.LoseReply, brokertest.LoseRequest} {
		t.Run("fault "+string(fault), func(t *testing.T) {
			t.Parallel()
			overStores(t, func(t *testing.T, s *simulated) {
				t.Helper()
				s.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
				s.run(t)
				s.lossy.FaultNextCancel(fault)
				if _, err := ownerKills(t.Context(), s.gateway, fiefsapp.Scope{Agent: "agent-1"}); err != nil && !errors.Is(err, brokertest.ErrLost) {
					t.Fatalf("the kill: %v", err)
				}
				s.settled(t)
				s.wantOrders(t, "buy-1", execution.ReportedCancelled)
				var unreadable int
				noErr(t, "counting", s.pool.QueryRow(t.Context(), "SELECT count(*) FROM execution.unreadable_event").Scan(&unreadable))
				if unreadable != 0 {
					t.Errorf("the gateway couldn't read %d of the broker's events", unreadable)
				}
			})
		})
	}
}

// TestKillCancelsWithoutPrices kills the agent on a day whose prices can't be read: the
// order is cancelled at the broker before they can.
func TestKillCancelsWithoutPrices(t *testing.T) {
	t.Parallel()
	overStores(t, func(t *testing.T, s *simulated) {
		t.Helper()
		s.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
		s.run(t)
		s.clock.pass(24 * time.Hour)
		s.closes.down.Store(true)
		if _, err := ownerKills(t.Context(), s.gateway, fiefsapp.Scope{Agent: "agent-1"}); err != nil && !errors.Is(err, errNoPrices) {
			t.Fatalf("the kill: %v", err)
		}
		s.closes.down.Store(false)
		s.wantOrders(t, "buy-1", execution.ReportedCancelled)
		s.settled(t)
	})
}

// settled runs the gateway for three minutes and checks that fief-1 uses nothing.
func (s *simulated) settled(t *testing.T) {
	t.Helper()
	for range 3 {
		s.clock.pass(time.Minute)
		s.run(t)
	}
	if got := s.usage(t, "fief-1"); got != "0 0 0 0" {
		t.Errorf("usage is %s, want nothing", got)
	}
}

// TestDirectTradeAtTheSimulatedBrokerIsBookedOutside has somebody buy directly at the
// broker: the gateway books the fill outside any fief, and nothing differs.
func TestDirectTradeAtTheSimulatedBrokerIsBookedOutside(t *testing.T) {
	t.Parallel()
	overStores(t, func(t *testing.T, s *simulated) {
		t.Helper()
		_, err := s.broker.Direct(t.Context(), gatewayAccount, s.in, execution.SideBuy, quantity(30), zloty(t, "101"))
		noErr(t, "the direct trade", err)
		for range 3 {
			s.run(t)
			s.clock.pass(time.Minute)
		}
		s.wantOutside(t, 1)
		s.wantFindings(t, "")
		s.wantFief(t, "fief-1", fiefs.StateActive, "")
	})
}
