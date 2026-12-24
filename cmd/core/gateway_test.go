package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// The order gateway is tested here with the budget ledger, over PostgreSQL and
// the simulated broker, for the reasons the ledger is.

const gatewayAccount ledger.AccountID = "account-1"

// errGatewayStoreDown stands for a database that fails.
var errGatewayStoreDown = errors.New("the database is down")

// testClock is a clock the test moves.
type testClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

// moment returns a moment that is after every one before and before every one after.
func (c *testClock) moment() time.Time {
	c.pass(time.Millisecond)
	defer c.pass(time.Millisecond)
	return c.now()
}

func (c *testClock) pass(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

// fiefAccounts are the accounts fiefs trade on: account-1, but for the fiefs it
// names.
type fiefAccounts map[fiefs.ID]ledger.AccountID

func (a fiefAccounts) Account(_ context.Context, fief fiefs.ID) (ledger.AccountID, error) {
	if of, ok := a[fief]; ok {
		return of, nil
	}
	return gatewayAccount, nil
}

func (a fiefAccounts) Trading() []ledger.AccountID {
	out := append(make([]ledger.AccountID, 0, 1+len(a)), gatewayAccount)
	for _, of := range a {
		out = append(out, of)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// reconciledSources are ledgerSources whose reconciliation is the gateway's.
type reconciledSources struct {
	*ledgerSources

	fresh *executionapp.Freshness
}

func (s reconciledSources) Reconciled(ctx context.Context, fief fiefs.ID) error {
	return s.fresh.Reconciled(ctx, fief) //nolint:wrapcheck // the test reads the gateway's own error
}

// flakyStore is the gateway's store with a failure a test switches on, by the
// method, and a hook before a claim's transaction ends.
type flakyStore struct {
	*executionpg.Store

	mu   sync.Mutex
	down map[string]bool
	// hangs are the methods that wait until their context is done.
	hangs map[string]bool
	// before is called once, before the method.
	before map[string]func()
	// meanwhile is called once in the middle of a comparison, if set.
	meanwhile func()
}

func (s *flakyStore) End(ctx context.Context, p *executionapp.Placement, state executionapp.PlacementState, at time.Time) (bool, error) {
	if err := s.enter(ctx, "End"); err != nil {
		return false, err
	}
	return s.Store.End(ctx, p, state, at) //nolint:wrapcheck // as the store itself
}

func (s *flakyStore) Booked(ctx context.Context, r *executionapp.Received, o executionapp.EventOutcome, at time.Time) (bool, error) {
	if err := s.enter(ctx, "Booked"); err != nil {
		return false, err
	}
	return s.Store.Booked(ctx, r, o, at) //nolint:wrapcheck // as the store itself
}

func (s *flakyStore) Request(ctx context.Context, o executionapp.OrderKey, e execution.Event, at time.Time) error {
	if err := s.enter(ctx, "Request"); err != nil {
		return err
	}
	return s.Store.Request(ctx, o, e, at) //nolint:wrapcheck // as the store itself
}

func (s *flakyStore) Working(ctx context.Context, fief fiefs.ID, origin execution.Origin, before time.Time) ([]execution.IntentID, error) {
	if err := s.enter(ctx, "Working"); err != nil {
		return nil, err
	}
	return s.Store.Working(ctx, fief, origin, before) //nolint:wrapcheck // as the store itself
}

func (s *flakyStore) Unmatched(ctx context.Context, account ledger.AccountID) ([]executionapp.Placement, error) {
	if do := s.meanwhile; do != nil {
		s.meanwhile = nil
		do()
	}
	return s.Store.Unmatched(ctx, account) //nolint:wrapcheck // as the store itself
}

func (s *flakyStore) Begin(ctx context.Context, p *executionapp.Placement, at time.Time) (bool, error) {
	if err := s.enter(ctx, "Begin"); err != nil {
		return false, err
	}
	return s.Store.Begin(ctx, p, at) //nolint:wrapcheck // as the store itself
}

func (s *flakyStore) Requested(ctx context.Context, o executionapp.OrderKey) (execution.Event, error) {
	if err := s.enter(ctx, "Requested"); err != nil {
		return "", err
	}
	return s.Store.Requested(ctx, o) //nolint:wrapcheck // as the store itself
}

func (s *flakyStore) PlacementOf(ctx context.Context, r execution.ClientRef) (executionapp.Placement, error) {
	if err := s.enter(ctx, "PlacementOf"); err != nil {
		return executionapp.Placement{}, err
	}
	return s.Store.PlacementOf(ctx, r) //nolint:wrapcheck // as the store itself
}

func (s *flakyStore) Match(ctx context.Context, id execution.IntentID, since, at time.Time) error {
	if err := s.enter(ctx, "Match"); err != nil {
		return err
	}
	return s.Store.Match(ctx, id, since, at) //nolint:wrapcheck // as the store itself
}

func (s *flakyStore) fail(methods ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.down = map[string]bool{}
	for _, m := range methods {
		s.down[m] = true
	}
}

// hang makes the methods wait until their context is done.
func (s *flakyStore) hang(methods ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hangs = map[string]bool{}
	for _, m := range methods {
		s.hangs[m] = true
	}
}

// once has do called before the next call of method.
func (s *flakyStore) once(method string, do func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.before == nil {
		s.before = map[string]func(){}
	}
	s.before[method] = do
}

// enter does what the test has scripted for the method.
func (s *flakyStore) enter(ctx context.Context, method string) error {
	s.mu.Lock()
	do, hangs, down := s.before[method], s.hangs[method], s.down[method]
	delete(s.before, method)
	s.mu.Unlock()
	if do != nil {
		do()
	}
	if hangs {
		<-ctx.Done()
		return ctx.Err() //nolint:wrapcheck // as a database that hangs
	}
	if down {
		return errGatewayStoreDown
	}
	return nil
}

// gatewayParams are the durations of the tests.
func gatewayParams() executionapp.GatewayParams {
	return executionapp.GatewayParams{
		CallTimeout: 5 * time.Second, Settle: 10 * time.Second, Every: time.Minute, Lag: 10 * time.Second,
		Patience: execution.Patience{Confirm: 30 * time.Second, InFlight: 2 * time.Minute},
	}
}

// freshFor is how old a comparison may be for a new intent.
const freshFor = 5 * time.Minute

// past is longer than a placement without an answer waits before it is looked up.
const past = 16 * time.Second

// replica is one core's gateway and ledger.
type replica struct {
	gateway      *executionapp.Gateway
	ledger       *executionapp.BudgetLedger
	fiefStore    *clockedStore
	gatewayStore *flakyStore
}

// gatewayFixture is a budget ledger with a gateway over a simulated broker that
// holds 100,000 PLN, and a clock that both share.
type gatewayFixture struct {
	*ledgerFixture
	replica

	clock  *testClock
	broker *brokertest.Broker
	conn   *brokertest.Connection
	// brokers has conn for account-1, and another for each account a test adds
	// (secondAccount), whose fiefs accounts names.
	brokers  brokertest.Connections
	accounts fiefAccounts
	params   executionapp.GatewayParams
	// killed are the times of the kills, which every core reads.
	killed *sync.Map
}

func newGatewayFixture(t *testing.T) *gatewayFixture {
	t.Helper()
	return newGatewayFixtureOn(t, newLedgerFixture(t))
}

// newGatewayFixtureOn is newGatewayFixture on the database of lf.
func newGatewayFixtureOn(t *testing.T, lf *ledgerFixture) *gatewayFixture {
	t.Helper()
	b, err := brokertest.New(&brokertest.Config{
		Account: gatewayAccount, Cash: zloty(t, "100000"), Fee: zloty(t, "1"), Instruments: []ledger.Instrument{lf.in}, Start: lf.at,
	})
	noErr(t, "the broker", err)
	noErr(t, "the price", b.SetPrice(lf.in, zloty(t, "100")))
	conn := brokertest.Connect(b)
	f := &gatewayFixture{
		ledgerFixture: lf, clock: &testClock{at: lf.at}, broker: b, conn: conn,
		brokers: brokertest.Connections{gatewayAccount: conn}, accounts: fiefAccounts{}, params: gatewayParams(), killed: &sync.Map{},
	}
	f.replica = f.newReplica(t)
	lf.ledger = f.replica.ledger
	return f
}

// newReplica returns another core on the same database and broker.
func (f *gatewayFixture) newReplica(t *testing.T) replica {
	t.Helper()
	return f.newReplicaAt(t, f.clock.now)
}

// newReplicaAt returns another core whose clock is now.
func (f *gatewayFixture) newReplicaAt(t *testing.T, now func() time.Time) replica {
	t.Helper()
	db := joined(f.pool)
	fiefStore, store := &clockedStore{Store: fiefspg.New(db, fiefspg.WithKillPools(joined(f.kills.recording), joined(f.kills.stopping))), now: now, killing: f.clock.moment, killed: f.killed}, &flakyStore{Store: executionpg.New(db)}
	fresh := executionapp.NewFreshness(f.accounts, store, freshFor, now)
	sources := reconciledSources{ledgerSources: f.sources, fresh: fresh}
	l := executionapp.New(fiefStore, store.Store, sources, fiefsapp.New(fiefStore, f.sources, f.sources, store.Store, f.outbox), f.outbox)
	g, err := executionapp.NewGateway(&executionapp.GatewayDeps{
		Ledger: l, Fiefs: fiefStore, Intents: store.Store, Store: store, Broker: f.brokers, Accounts: f.accounts, Outbox: f.outbox, Now: now,
	}, f.params)
	noErr(t, "the gateway", err)
	return replica{gateway: g, ledger: l, fiefStore: fiefStore, gatewayStore: store}
}

// run runs the gateway once, and fails the test on an error.
func (f *gatewayFixture) run(t *testing.T) {
	t.Helper()
	noErr(t, "running the gateway", f.gateway.Run(t.Context()))
}

// trading opens a fief that trades by itself, with a lease of 5,000 PLN, and
// reconciles its account.
func (f *gatewayFixture) trading(t *testing.T, id fiefs.ID) {
	t.Helper()
	f.open(t, id, "5000", fiefs.ModeAutotrade)
	f.run(t)
}

// routed submits and routes an intent, and leaves its order to be placed.
func (f *gatewayFixture) routed(t *testing.T, fief fiefs.ID, id string, side execution.Side, n int64) execution.IntentID {
	t.Helper()
	i := f.submit(t, fief, id, side, n)
	_, err := f.replica.ledger.Route(t.Context(), i.ID)
	noErr(t, "routing", err)
	return i.ID
}

// waitingToo opens fief-2, whose intents wait for the owner, with one that does.
func (f *gatewayFixture) waitingToo(t *testing.T) {
	t.Helper()
	f.open(t, "fief-2", "5000", fiefs.ModeApproveEach)
	f.run(t)
	if i := f.submit(t, "fief-2", "waits", execution.SideBuy, 1); i.State != execution.StateAwaitingApproval {
		t.Fatalf("the intent is %s, want it waiting for the owner", i.State)
	}
}

// ref is the client reference of an intent of the fief's.
func ref(fief fiefs.ID, id string) execution.ClientRef {
	return execution.NewClientRef("agent-1", "sleeve-1", fief, execution.IntentID(id))
}

// placed submits, routes and places an intent of fief-1, and returns the broker's ID.
func (f *gatewayFixture) placed(t *testing.T, id string, side execution.Side, n int64) execution.BrokerOrderID {
	t.Helper()
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-1", id, side, n)))
	return f.onlyOrder(t, ref("fief-1", id))
}

// onlyOrder returns the one order the broker has under the reference.
func (f *gatewayFixture) onlyOrder(t *testing.T, r execution.ClientRef) execution.BrokerOrderID {
	t.Helper()
	ids := f.conn.IDs(r)
	if len(ids) != 1 {
		t.Fatalf("the broker has %d orders under one reference, want 1", len(ids))
	}
	return ids[0]
}

// brokerFills has the broker fill n units of the order.
func (f *gatewayFixture) brokerFills(t *testing.T, id execution.BrokerOrderID, n int64) {
	t.Helper()
	_, err := f.conn.Fill(id, quantity(n))
	noErr(t, "filling at the broker", err)
}

// state says where the intent and its order are, and what is booked of it.
func (f *gatewayFixture) state(t *testing.T, id string) string {
	t.Helper()
	p, err := f.gatewayStore.Intent(t.Context(), execution.IntentID(id))
	noErr(t, "reading the intent", err)
	if p.Order == nil {
		return string(p.Intent.State)
	}
	return fmt.Sprintf("%s %s %s", p.Intent.State, p.Order.State, p.Order.Filled().String())
}

// want fails the test unless the intent is in the state.
func (f *gatewayFixture) want(t *testing.T, id, state string) {
	t.Helper()
	if got := f.state(t, id); got != state {
		t.Errorf("intent %s is %q, want %q", id, got, state)
	}
}

// wantFief fails the test unless the fief is in the state for the cause.
func (f *gatewayFixture) wantFief(t *testing.T, id fiefs.ID, state fiefs.State, why fiefs.Suspension) {
	t.Helper()
	r := f.get(t, id)
	if r.Fief.State != state || r.Fief.Suspension != why {
		t.Errorf("the fief is %s for %q, want %s for %q", r.Fief.State, r.Fief.Suspension, state, why)
	}
}

// wantBroker fails the test unless the broker took this many orders and has this
// many open.
func (f *gatewayFixture) wantBroker(t *testing.T, took, open int) {
	t.Helper()
	orders := f.conn.Placed()
	if got := len(f.broker.OpenOrders()); orders != took || got != open {
		t.Errorf("the broker took %d orders and has %d open, want %d and %d", orders, got, took, open)
	}
}

func TestGatewayPlacesFillsAndReconcilesAnOrder(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.run(t)
	f.want(t, "buy-1", "routed working 0")
	id := f.onlyOrder(t, ref("fief-1", "buy-1"))
	f.brokerFills(t, id, 4)
	f.conn.Repeat()
	f.run(t)
	f.want(t, "buy-1", "routed partially_filled 4")
	f.brokerFills(t, id, 6)
	f.run(t)
	f.clock.pass(time.Minute)
	f.run(t)
	f.want(t, "buy-1", "routed reconciled 10")
	f.wantFief(t, "fief-1", fiefs.StateActive, "")
	f.wantBroker(t, 1, 0)
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.placement WHERE matched_at IS NULL"); n != 0 {
		t.Errorf("%d orders are still compared, want none", n)
	}
}

// TestOrderWithoutAnAnswerIsLookedUpBeforeItIsPlacedAgain covers a lost answer, a
// lost request and one that lands late.
func TestOrderWithoutAnAnswerIsLookedUpBeforeItIsPlacedAgain(t *testing.T) {
	t.Parallel()
	for _, fault := range []brokertest.Fault{brokertest.LoseReply, brokertest.LoseRequest, brokertest.DelayRequest} {
		t.Run(string(fault), func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.conn.Hold() // The events don't tell either.
			f.conn.FaultNext(fault)
			id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
			if err := f.gateway.Place(t.Context(), id); !errors.Is(err, brokertest.ErrLost) {
				t.Fatalf("placing: %v, want the lost answer", err)
			}
			if err := f.gateway.Place(t.Context(), id); err != nil {
				t.Fatalf("placing at once again: %v, want it to wait", err)
			}
			took := f.conn.Placed()
			f.conn.Land()
			f.clock.pass(past)
			noErr(t, "placing again", f.gateway.Place(t.Context(), id))
			f.wantBroker(t, 1, 1)
			if fault != brokertest.LoseReply && took != 0 {
				t.Errorf("the broker had %d orders before the attempt was over, want none", took)
			}
			f.want(t, "buy-1", "routed working 0")
		})
	}
}

// placingFails has the intent's order placed, whose answer is lost to fault.
func (f *gatewayFixture) placingFails(t *testing.T, id execution.IntentID, fault brokertest.Fault) {
	t.Helper()
	f.conn.FaultNext(fault)
	if err := f.gateway.Place(t.Context(), id); !errors.Is(err, brokertest.ErrLost) {
		t.Fatalf("placing: %v, want the lost answer", err)
	}
}

// TestReplicasPlaceALostOrderOnce has several replicas find at once that the
// broker never got an order.
func TestReplicasPlaceALostOrderOnce(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	const orders, replicas = 5, 4
	for k := range orders {
		id := f.routed(t, "fief-1", fmt.Sprintf("buy-%d", k), execution.SideBuy, 1)
		f.placingFails(t, id, brokertest.LoseRequest)
		f.clock.pass(past)
		f.placeAtOnce(t, id, replicas)
	}
	f.wantBroker(t, orders, orders)
}

// TestCrashAroundTheCallPlacesOneOrder crashes a replica after the broker took the
// order and before that is stored, and has two others go on.
func TestCrashAroundTheCallPlacesOneOrder(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.conn.Hold()
	f.gatewayStore.fail("End")
	if err := f.gateway.Place(t.Context(), id); !errors.Is(err, errGatewayStoreDown) {
		t.Fatalf("placing: %v, want the store's failure", err)
	}
	f.want(t, "buy-1", "routed")
	f.clock.pass(past)
	f.placeAtOnce(t, id, 2)
	f.wantBroker(t, 1, 1)
	f.want(t, "buy-1", "routed working 0")
}

// placeAtOnce has n replicas place the intent's order at the same time.
func (f *gatewayFixture) placeAtOnce(t *testing.T, id execution.IntentID, n int) {
	t.Helper()
	var all sync.WaitGroup
	errs := make([]error, n)
	for k := range n {
		r := f.newReplica(t)
		all.Go(func() { errs[k] = r.gateway.Place(t.Context(), id) })
	}
	all.Wait()
	noErr(t, "placing at once", errors.Join(errs...))
}

func TestReplicasPlaceAnOrderOnce(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	const orders, replicas = 5, 4
	for k := range orders {
		f.placeAtOnce(t, f.routed(t, "fief-1", fmt.Sprintf("buy-%d", k), execution.SideBuy, 1), replicas)
	}
	f.wantBroker(t, orders, orders)
}

func TestOrderTheBrokerRejectsReleasesItsIntent(t *testing.T) {
	t.Parallel()
	for _, fault := range []brokertest.Fault{"", brokertest.LoseReply} {
		f := newGatewayFixture(t)
		f.trading(t, "fief-1")
		f.broker.RejectNext()
		f.conn.FaultNext(fault)
		f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
		if err := f.gateway.Run(t.Context()); err != nil && !errors.Is(err, brokertest.ErrLost) {
			t.Fatalf("running: %v", err)
		}
		f.run(t)
		f.clock.pass(past)
		f.run(t)
		f.want(t, "buy-1", "released")
		f.wantBroker(t, 0, 0)
		if got := f.usage(t, "fief-1"); got != "0 0 0 0" {
			t.Errorf("rejected, usage is %s, want nothing", got)
		}
	}
}

// halts are the ways a fief is stopped, by the replica f's own.
func (f *gatewayFixture) halts() map[string]func(context.Context) error {
	return map[string]func(context.Context) error{
		"kill": func(ctx context.Context) error {
			_, err := f.gateway.Kill(ctx, fiefsapp.Scope{Agent: "agent-1"})
			return err //nolint:wrapcheck // the test reads the gateway's own error
		},
		"revoke": func(ctx context.Context) error {
			_, err := f.gateway.Revoke(ctx, "fief-1", ownerSessionID)
			return err //nolint:wrapcheck // the test reads the gateway's own error
		},
		"ledger kill": func(ctx context.Context) error {
			_, err := f.replica.ledger.Kill(ctx, fiefsapp.Scope{})
			return err //nolint:wrapcheck // the test reads the ledger's own error
		},
	}
}

// TestHaltBeforeTheCallPlacesNothing halts a fief with an intent routed and not
// yet tried.
func TestHaltBeforeTheCallPlacesNothing(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"kill", "revoke", "ledger kill"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
			noErr(t, how, f.halts()[how](t.Context()))
			noErr(t, "placing", f.gateway.Place(t.Context(), "buy-1"))
			f.wantBroker(t, 0, 0)
			f.run(t)
			f.wantBroker(t, 0, 0)
			f.want(t, "buy-1", "released cancelled 0")
			if got := f.usage(t, "fief-1"); got != "0 0 0 0" {
				t.Errorf("usage is %s, want nothing", got)
			}
		})
	}
}

// TestHaltDuringTheCallCancelsTheOrder halts the fief at the worst moments: after
// the last look at it and before the broker has the order, and just after.
func TestHaltDuringTheCallCancelsTheOrder(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"kill", "revoke", "ledger kill"} {
		for _, when := range []string{"before", "after"} {
			t.Run(how+" "+when, func(t *testing.T) {
				t.Parallel()
				f := newGatewayFixture(t)
				f.trading(t, "fief-1")
				id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
				halt := func(*executionapp.PlaceOrder) { noErr(t, how, f.halts()[how](t.Context())) }
				if when == "before" {
					f.conn.BeforePlace = halt
				} else {
					f.conn.AfterPlace = halt
				}
				noErr(t, "placing", f.gateway.Place(t.Context(), id))
				f.wantBroker(t, 1, 0)
				f.run(t)
				f.want(t, "buy-1", "released cancelled 0")
				f.clock.pass(past)
				f.run(t)
				f.wantNoCancelLeft(t)
			})
		}
	}
}

// wantNoCancelLeft fails the test if an order is still to be cancelled.
func (f *gatewayFixture) wantNoCancelLeft(t *testing.T) {
	t.Helper()
	asked, err := f.gatewayStore.Asked(t.Context())
	noErr(t, "listing the cancels", err)
	if len(asked) != 0 {
		t.Errorf("%d orders are still to be cancelled, want none", len(asked))
	}
}

// TestKilledOrderThatLandsLateIsCancelled kills while nobody knows whether the
// broker has the order, which it gets only afterwards.
func TestKilledOrderThatLandsLateIsCancelled(t *testing.T) {
	t.Parallel()
	for _, lands := range []bool{true, false} {
		f := newGatewayFixture(t)
		f.trading(t, "fief-1")
		f.conn.FaultNext(brokertest.DelayRequest)
		id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
		if err := f.gateway.Place(t.Context(), id); !errors.Is(err, brokertest.ErrLost) {
			t.Fatalf("placing: %v, want the lost answer", err)
		}
		noErr(t, "killing", f.halts()["kill"](t.Context()))
		f.run(t)
		if lands {
			f.conn.Land()
		}
		f.clock.pass(past)
		f.run(t)
		f.run(t)
		f.clock.pass(past)
		f.run(t)
		if lands {
			f.wantBroker(t, 1, 0)
		} else {
			f.wantBroker(t, 0, 0)
		}
		f.want(t, "buy-1", "released cancelled 0")
		f.wantNoCancelLeft(t)
	}
}

// TestFiefHaltedElsewhereHasItsOrdersCancelled suspends a fief without the
// gateway, as the drawdown limit does, or kills it so.
func TestFiefHaltedElsewhereHasItsOrdersCancelled(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	f.placed(t, "buy-1", execution.SideBuy, 10)
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "buy-2", execution.SideBuy, 10)))
	_, err := f.replica.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	f.run(t)
	f.wantBroker(t, 2, 1)
	f.run(t)
	f.want(t, "buy-1", "released cancelled 0")
	f.want(t, "buy-2", "routed working 0")
	noErr(t, "killing", f.halts()["ledger kill"](t.Context()))
	f.run(t)
	f.wantBroker(t, 2, 0)
}

// TestOrderThatExpiresOnItsWayIsCancelled has an intent expire while nobody knows
// whether the broker has its order.
func TestOrderThatExpiresOnItsWayIsCancelled(t *testing.T) {
	t.Parallel()
	for fault, took := range map[brokertest.Fault]int{brokertest.DelayRequest: 1, brokertest.LoseRequest: 0} {
		f := newGatewayFixture(t)
		f.trading(t, "fief-1")
		id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
		f.placingFails(t, id, fault)
		if err := f.gateway.Cancel(t.Context(), id, execution.EventCancel); !errors.Is(err, executionapp.ErrNoOrder) {
			t.Errorf("the agent's cancel: %v, want ErrNoOrder", err)
		}
		noErr(t, "expiring", f.gateway.Cancel(t.Context(), id, execution.EventExpire))
		f.run(t)
		f.conn.Land()
		f.clock.pass(past)
		f.run(t)
		f.run(t)
		f.wantBroker(t, took, 0)
		f.want(t, "buy-1", "released cancelled 0")
		f.wantFief(t, "fief-1", fiefs.StateActive, "")
	}
}

// TestApprovedIntentIsRoutedAtOnce has the owner approve a waiting intent: it is
// routed with the approval, and its order goes out with no other step (D-277).
func TestApprovedIntentIsRoutedAtOnce(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.waitingToo(t)
	f.run(t)
	f.wantBroker(t, 0, 0)
	got, err := f.replica.ledger.Approve(t.Context(), "waits", newApproval())
	noErr(t, "approving", err)
	if got.Result.Outcome != execution.ApprovalRouted {
		t.Fatalf("the approval came out as %s, want routed", got.Result.Outcome)
	}
	f.want(t, "waits", "routed")
	f.run(t)
	f.wantBroker(t, 1, 1)
	f.want(t, "waits", "routed working 0")
	f.onlyOrder(t, ref("fief-2", "waits"))
}

// TestKillEndsEveryIntentWhereverItIs kills with one intent's order open, one's
// routed and not yet sent, and one waiting for the owner: the gateway cancels
// the orders, and the ledger releases what never was one.
func TestKillEndsEveryIntentWhereverItIs(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.waitingToo(t)
	f.placed(t, "open", execution.SideBuy, 1)
	f.routed(t, "fief-1", "routed", execution.SideBuy, 1)
	_, err := f.gateway.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"})
	noErr(t, "killing", err)
	f.wantBroker(t, 1, 0)
	f.want(t, "waits", "released")
	f.run(t)
	f.wantBroker(t, 1, 0)
	f.want(t, "open", "released cancelled 0")
	f.want(t, "routed", "released cancelled 0")
	for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
		f.wantFief(t, id, fiefs.StateSuspended, fiefs.SuspensionKill)
		if got := f.usage(t, id); got != "0 0 0 0" {
			t.Errorf("the usage of %s is %s, want nothing", id, got)
		}
	}
	if _, err := f.replica.ledger.Approve(t.Context(), "waits", newApproval()); !errors.Is(err, fiefsapp.ErrKilled) {
		t.Errorf("approving after the kill: %v, want ErrKilled", err)
	}
}

// TestKillVoidsAnApprovedFief kills with a fief the owner approved and nobody
// activated yet, and one that trades: the approval is void (D-275).
func TestKillVoidsAnApprovedFief(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 1)
	f.propose(t, "fief-2", "5000")
	noErr(t, "approving", f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade)))
	out, err := f.gateway.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"})
	noErr(t, "killing", err)
	if got := [2]fiefs.State{out["fief-1"].Fief, out["fief-2"].Fief}; got != [2]fiefs.State{fiefs.StateSuspended, fiefs.StateProposed} {
		t.Errorf("the kill left the fiefs %v, want them suspended and proposed", got)
	}
	f.wantVoided(t, "fief-2", fiefs.VoidingKill)
	f.wantBroker(t, 1, 0)
	if err := f.fiefs.Activate(t.Context(), "fief-2"); err == nil {
		t.Error("the fief is activated on the void approval")
	}
}

// TestKillGoesOnOnceAStuckFiefIsFree has a fief's row held while its agent is
// killed: the others' orders are cancelled and theirs too, and a later run stops the
// fief and ends the kill.
func TestKillGoesOnOnceAStuckFiefIsFree(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.trading(t, "fief-2")
	f.placed(t, "buy-1", execution.SideBuy, 1)
	noErr(t, "placing", f.gateway.Place(t.Context(), f.routed(t, "fief-2", "buy-2", execution.SideBuy, 1)))
	letGo := f.holdRow(t, "fief-2")
	if err := f.halts()["kill"](t.Context()); err == nil || errors.Is(err, fiefsapp.ErrKillUnrecorded) {
		t.Errorf("killing: %v, want that it stands and isn't finished", err)
	}
	f.wantBroker(t, 2, 0)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionKill)
	letGo()
	f.run(t)
	f.wantFief(t, "fief-2", fiefs.StateSuspended, fiefs.SuspensionKill)
	noErr(t, "clearing the finished kill", f.clear(t, fiefsapp.Scope{Agent: "agent-1"}, newApproval()))
}

// TestCancelIsAskedUntilTheBrokerConfirms loses the cancels of a kill.
func TestCancelIsAskedUntilTheBrokerConfirms(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.brokerFills(t, f.placed(t, "buy-1", execution.SideBuy, 10), 4)
	f.conn.Disconnect()
	if err := f.halts()["kill"](t.Context()); !errors.Is(err, brokertest.ErrDisconnected) {
		t.Fatalf("killing: %v, want the broker's failure", err)
	}
	f.conn.Reconnect()
	f.wantBroker(t, 1, 1)
	f.conn.FaultNextCancel(brokertest.LoseRequest, brokertest.LoseRequest)
	if err := f.gateway.Run(t.Context()); !errors.Is(err, brokertest.ErrLost) {
		t.Fatalf("running: %v, want the lost cancel", err)
	}
	f.run(t)
	f.wantBroker(t, 1, 0)
	f.run(t)
	f.want(t, "buy-1", "routed committed 4")
	f.wantNoCancelLeft(t)
}

// TestCancelsGoOutWithoutTheLedger kills while different things fail, with an
// order open at the broker.
func TestCancelsGoOutWithoutTheLedger(t *testing.T) {
	t.Parallel()
	breaks := map[string]func(*testing.T, *gatewayFixture){
		"outbox": func(_ *testing.T, f *gatewayFixture) { f.outbox.fails = "fief.suspend" },
		"kill's own event": func(_ *testing.T, f *gatewayFixture) {
			f.outbox.before = func(kind string) {
				if strings.HasPrefix(kind, "kill") {
					f.outbox.fails = kind
				}
			}
		},
		"ledger that hangs": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			f.outbox.before = func(string) {
				if !f.cancelledWithin(t, 1, 5*time.Second) {
					t.Error("the cancel waited for the ledger")
				}
			}
		},
		"rules": func(_ *testing.T, f *gatewayFixture) { f.sources.down = "policy" },
		"unreadable fief": func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			_, err := f.pool.Exec(t.Context(), "ALTER TABLE execution.intent DROP CONSTRAINT IF EXISTS intent_isin_check; UPDATE execution.intent SET isin = 'broken'")
			noErr(t, "breaking the intent", err)
		},
		"gateway's tables": func(_ *testing.T, f *gatewayFixture) { f.gatewayStore.fail("Working", "Request") },
		"core's pool":      func(_ *testing.T, f *gatewayFixture) { f.pool.Close() },
		"database":         func(_ *testing.T, f *gatewayFixture) { f.closePools() },
	}
	for what, damage := range breaks {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.placed(t, "buy-1", execution.SideBuy, 10)
			_, err := f.broker.Place(f.in, execution.SideBuy, quantity(1), zloty(t, "90"))
			noErr(t, "the owner's own order", err)
			damage(t, f)
			killed := f.halts()["kill"](t.Context())
			wantKillSays(t, what, killed)
			open := f.broker.OpenOrders()
			if len(open) != 1 || !open[0].Order.Limit.Equal(zloty(t, "90")) {
				t.Errorf("%d orders are open after the kill, want the owner's own alone", len(open))
			}
		})
	}
}

// wantKillSays checks that a kill while what is broken says so, and whether it
// stands. The ledger stops a fief it can't read by its state alone.
func wantKillSays(t *testing.T, what string, killed error) {
	t.Helper()
	if fine := what == "rules" || what == "ledger that hangs" || what == "unreadable fief"; fine != (killed == nil) {
		t.Errorf("the kill says %v", killed)
	}
	if stored := what != "database"; stored == errors.Is(killed, fiefsapp.ErrKillUnrecorded) {
		t.Errorf("the kill says %v, and that it is stored is %t", killed, stored)
	}
}

// cancelledWithin says whether no more than left orders are open at the broker
// before d is over.
func (f *gatewayFixture) cancelledWithin(t *testing.T, left int, d time.Duration) bool {
	t.Helper()
	tick, over := time.NewTicker(time.Millisecond), time.NewTimer(d)
	defer tick.Stop()
	defer over.Stop()
	for len(f.broker.OpenOrders()) > left {
		select {
		case <-tick.C:
		case <-over.C:
			return false
		}
	}
	return true
}

// closePools takes the database from the core.
func (f *gatewayFixture) closePools() {
	f.pool.Close()
	f.kills.Close()
}

// TestKillThatIsNotRecordedIsTriedAgain has the first try to record a kill fail: the
// kill stands all the same, and says so.
func TestKillThatIsNotRecordedIsTriedAgain(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 10)
	f.fiefStore.refusing = errOutboxDown
	// What a kill does once it was tried to be recorded.
	f.fiefStore.passing = func(fiefsapp.Scope) { f.fiefStore.refusing = nil }
	noErr(t, "killing", f.halts()["kill"](t.Context()))
	f.wantBroker(t, 1, 0)
	if k := f.newest(t, fiefsapp.Scope{Agent: "agent-1"}); k.ID == 0 || !k.Finished {
		t.Errorf("the kill is %+v, want it standing and finished", k)
	}
}

// TestKillThatCouldNotBeStoredGoesOnCancelling loses both the database and the
// broker at the kill, and gets the broker back.
func TestKillThatCouldNotBeStoredGoesOnCancelling(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 10)
	f.closePools()
	f.conn.Disconnect()
	if err := f.halts()["kill"](t.Context()); err == nil {
		t.Fatal("the kill says nothing of what failed")
	}
	f.conn.Reconnect()
	if err := f.gateway.Run(t.Context()); err == nil {
		t.Error("running without a database says nothing of it")
	}
	f.wantBroker(t, 1, 0)
}

// TestOwnersSaleGoesOnWhileItsFiefIsHalted checks that a halted fief's sweep
// leaves the owner's sale of it alone.
func TestOwnersSaleGoesOnWhileItsFiefIsHalted(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.brokerFills(t, f.placed(t, "buy-1", execution.SideBuy, 10), 10)
	f.run(t)
	noErr(t, "killing", f.halts()["kill"](t.Context()))
	noErr(t, "selling", f.sellAll(t))
	f.run(t)
	f.wantBroker(t, 2, 1)
	open := f.broker.OpenOrders()
	f.brokerFills(t, open[0].Order.BrokerID, 4)
	f.run(t)
	f.wantBroker(t, 2, 1)
	f.brokerFills(t, open[0].Order.BrokerID, 6)
	f.run(t)
	if held := f.broker.Units(f.in); !held.IsZero() {
		t.Errorf("the account still holds %s units, want none", held)
	}
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionKill)
}

// TestKillCancelsAnOwnersSaleOnItsWay kills while nobody knows whether the broker
// has the owner's sale, which it gets only afterwards: a kill has it cancelled,
// and no other halt does.
func TestKillCancelsAnOwnersSaleOnItsWay(t *testing.T) {
	t.Parallel()
	for how, open := range map[string]int{"kill": 0, "revoke": 1} {
		f := newGatewayFixture(t)
		f.holds(t)
		noErr(t, "killing", f.halts()["kill"](t.Context()))
		noErr(t, "selling", f.sellAll(t))
		f.conn.FaultNext(brokertest.DelayRequest)
		if err := f.gateway.PlaceOrders(t.Context()); !errors.Is(err, brokertest.ErrLost) {
			t.Fatalf("placing: %v, want the lost answer", err)
		}
		noErr(t, how, f.halts()[how](t.Context()))
		f.run(t)
		f.conn.Land()
		f.clock.pass(past)
		f.run(t)
		f.run(t)
		f.wantBroker(t, 2, open)
	}
}

// TestEventsAreBookedOnceWhateverTheirOrder repeats and reverses the events of
// an order filled in part and cancelled, and crashes between booking them and
// recording that.
func TestEventsAreBookedOnceWhateverTheirOrder(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.conn.Hold()
	f.conn.FaultNext(brokertest.LoseReply)
	id := f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
	if err := f.gateway.Place(t.Context(), id); !errors.Is(err, brokertest.ErrLost) {
		t.Fatalf("placing: %v, want the lost answer", err)
	}
	order := f.onlyOrder(t, ref("fief-1", "buy-1"))
	f.brokerFills(t, order, 2)
	f.brokerFills(t, order, 3)
	noErr(t, "cancelling", f.conn.Cancel(t.Context(), gatewayAccount, ref("fief-1", "buy-1")))
	f.conn.Release()
	f.conn.Repeat()
	f.gatewayStore.fail("Booked")
	if err := f.gateway.ReceiveEvents(t.Context()); !errors.Is(err, errGatewayStoreDown) {
		t.Fatalf("receiving: %v, want the store's failure", err)
	}
	f.gatewayStore.fail()
	other := f.newReplica(t)
	noErr(t, "receiving", errors.Join(other.gateway.ReceiveEvents(t.Context()), other.gateway.ReceiveEvents(t.Context())))
	f.want(t, "buy-1", "routed committed 5")
	got := one[[]string](t, f.ledgerFixture, "SELECT array_agg(received || ' ' || kind ORDER BY received) FROM execution.broker_event WHERE outcome <> ''")
	if want := []string{"1 cancelled", "2 fill", "3 fill", "4 accepted"}; !slices.Equal(got, want) {
		t.Errorf("the events are %v, want %v", got, want)
	}
	r := f.get(t, "fief-1")
	if units := r.Fief.Budget.Holdings()[f.in]; !units.Equal(quantity(5)) {
		t.Errorf("the fief holds %s units, want 5", units)
	}
}

// TestReplicasBookEventsOnce has several replicas receive the same events at once.
func TestReplicasBookEventsOnce(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	order := f.placed(t, "buy-1", execution.SideBuy, 10)
	for range 5 {
		f.brokerFills(t, order, 2)
	}
	var all sync.WaitGroup
	for range 4 {
		r := f.newReplica(t)
		all.Go(func() {
			// One that lost a race says so, and the next run goes on.
			if err := r.gateway.ReceiveEvents(t.Context()); err != nil {
				t.Logf("receiving at once: %v", err)
			}
		})
	}
	all.Wait()
	f.run(t)
	f.want(t, "buy-1", "routed committed 10")
	if n := one[int](t, f.ledgerFixture, "SELECT count(DISTINCT received) FROM execution.broker_event"); n != 6 {
		t.Errorf("%d events are numbered, want 6", n)
	}
}

// sellAll has the owner sell what the fief holds, as nothing in the ledger does
// yet: the domain's sale, stored in one transaction.
func (f *gatewayFixture) sellAll(t *testing.T) error {
	t.Helper()
	store := fiefspg.New(joined(f.pool))
	return store.InTx(t.Context(), func(ctx context.Context) error { //nolint:wrapcheck // the test reads the error as it is
		r, err := store.Lock(ctx, "fief-1")
		if err != nil {
			return err //nolint:wrapcheck // as above
		}
		req := &fiefs.SellAllRequest{
			ID: "sale", Approval: newApproval(), BelowPercent: kernel.NewDecimal(3, 0),
			Quotes: map[ledger.Instrument]fiefs.Quote{f.in: *f.sources.market.Quote},
		}
		next, sales, _, err := execution.SellAll(&r.Fief, req, fiefs.ConnectionTrading, brokertest.FlatFee{Amount: f.sources.fee})
		if err != nil {
			return err //nolint:wrapcheck // as above
		}
		if err := store.Save(ctx, &fiefsapp.Change{Was: &r, Next: next, Lots: r.Lots, At: f.clock.now()}); err != nil {
			return err //nolint:wrapcheck // as above
		}
		for i := range sales {
			if err := f.gatewayStore.Insert(ctx, &executionapp.NewIntent{Intent: sales[i]}, f.clock.now()); err != nil {
				return err //nolint:wrapcheck // as above
			}
		}
		return nil
	})
}
