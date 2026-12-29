package app_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var errList = errors.New("listing failed")

// memInstance is one instance's state in memStore.
type memInstance struct {
	claim      app.SyncClaim
	next       time.Time
	leaseUntil time.Time
	hasState   bool
}

// memStore is app.SyncStore in memory. It records every batch's outcome.
type memStore struct {
	mu        sync.Mutex
	instances map[string]*memInstance
	// outcomes lists "<batch>:<outcome>" in order.
	outcomes []string
	// claimErr, when set, fails every claim.
	claimErr error
	// attempts lists every attempt recorded, in order.
	attempts []ingest.SyncAttempt
}

func newMemStore() *memStore { return &memStore{instances: map[string]*memInstance{}} }

func (m *memStore) ClaimSync(_ context.Context, instance string, now, until time.Time) (app.SyncClaim, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.claimErr != nil {
		return app.SyncClaim{}, m.claimErr
	}
	in := m.get(instance)
	if now.Before(in.leaseUntil) {
		return app.SyncClaim{}, app.ErrSyncRunning
	}
	in.leaseUntil, in.hasState = until, true
	c := in.claim
	if c.Open != nil {
		open := *c.Open
		c.Open = &open
	}
	return c, nil
}

func (m *memStore) ReleaseSync(_ context.Context, instance string, until time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if in := m.get(instance); in.leaseUntil.Equal(until) {
		in.leaseUntil = time.Time{}
	}
	return nil
}

func (m *memStore) KeepWatermark(_ context.Context, instance string, origin ingest.WatermarkOrigin, keep bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.get(instance)
	in.claim.Origin = origin
	if !keep {
		in.claim.Watermark = ""
	}
	return nil
}

func (m *memStore) StartBatch(_ context.Context, instance string, b app.OpenBatch, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.get(instance)
	if in.claim.Open != nil {
		m.outcomes = append(m.outcomes, string(in.claim.Open.ID)+":abandoned")
	}
	in.claim.Open = &b
	return nil
}

func (m *memStore) CompleteSync(_ context.Context, b *ingest.Batch, watermark string, a *ingest.SyncAttempt, hold time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.get(a.Instance)
	in.claim.Watermark, in.claim.Failures, in.claim.Open = watermark, 0, nil
	in.next, in.leaseUntil = a.NextSync, hold
	m.outcomes = append(m.outcomes, string(b.ID)+":completed")
	m.attempts = append(m.attempts, *a)
	return nil
}

func (m *memStore) FailSync(_ context.Context, a *ingest.SyncAttempt) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.get(a.Instance)
	in.claim.Failures, in.next, in.leaseUntil = a.Failures, a.NextSync, time.Time{}
	m.outcomes = append(m.outcomes, fmt.Sprintf("%s:failed %d", a.Batch, a.Failures))
	m.attempts = append(m.attempts, *a)
	return nil
}

func (m *memStore) SyncStates(context.Context) ([]app.SyncState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []app.SyncState
	for name, in := range m.instances {
		if in.hasState {
			out = append(out, app.SyncState{Instance: name, NextSync: in.next})
		}
	}
	return out, nil
}

func (m *memStore) get(instance string) *memInstance {
	in, ok := m.instances[instance]
	if !ok {
		in = &memInstance{}
		m.instances[instance] = in
	}
	return in
}

// xtbState returns xtb-main's state and next sync.
func (m *memStore) xtbState() (app.SyncClaim, time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.get("xtb-main")
	return in.claim, in.next
}

func (m *memStore) recorded() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.outcomes...)
}

// listed lists fixed instances, or fails with err.
type listed struct {
	names []string
	err   error
}

func (l listed) ConnectorInstances(context.Context) ([]string, error) { return l.names, l.err }

// syncCall is one Sync call a scriptedCaller saw.
type syncCall struct {
	Instance  string
	ID        ingest.BatchID
	Mode      ingest.Mode
	Watermark string
}

// scriptedCaller answers Sync with a delivery whose watermark names the
// batch, or with the next error of errs; with block set, it waits for
// release or the call's context first. While more is above 0, a delivery
// says the connector has more to deliver and counts it down; with stuck set
// its watermark stays the one the call carried.
type scriptedCaller struct {
	mu      sync.Mutex
	calls   []syncCall
	errs    []error
	block   bool
	started chan struct{}
	release chan struct{}
	base    app.Delivery
	more    int
	stuck   bool
}

func (f *scriptedCaller) Sync(ctx context.Context, instance string, call *app.SyncCall) (app.Delivery, error) {
	id := call.ID
	f.mu.Lock()
	f.calls = append(f.calls, syncCall{instance, id, call.Mode, call.Watermark})
	var err error
	more := false
	if len(f.errs) > 0 {
		err, f.errs = f.errs[0], f.errs[1:]
	}
	if err == nil && f.more > 0 {
		more = true
		f.more--
	}
	f.mu.Unlock()
	if f.block {
		f.started <- struct{}{}
		select {
		case <-f.release:
		case <-ctx.Done():
			return app.Delivery{}, fmt.Errorf("waiting: %w", ctx.Err())
		}
	}
	if err != nil {
		return app.Delivery{}, err
	}
	d := f.base
	d.Watermark, d.More = "after-"+string(id), more
	if f.stuck {
		d.Watermark = call.Watermark
	}
	return d, nil
}

func (*scriptedCaller) ImportFile(context.Context, string, ingest.BatchID, ingest.Mode, app.NamedFile) (app.Delivery, error) {
	return app.Delivery{}, errCaller
}

func (*scriptedCaller) ImportBondLots(context.Context, string, ingest.BatchID, *ingest.BondLotEntries) (app.Delivery, error) {
	return app.Delivery{}, errCaller
}

func (f *scriptedCaller) seen() []syncCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]syncCall(nil), f.calls...)
}

// clock is a settable clock.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// t0 is when the scheduler tests begin.
func t0() time.Time { return time.Date(2026, time.March, 2, 6, 0, 0, 0, time.UTC) }

// scheduler returns a scheduler over the fakes with a six-hour interval,
// ten minutes of jitter on every success, retries after 5 minutes doubling
// up to an hour, and batch IDs b-1, b-2 and so on.
func scheduler(t *testing.T, caller *scriptedCaller, store *memStore, names ...string) (*app.Scheduler, *clock) {
	t.Helper()
	c := &clock{now: t0()}
	caller.base = app.Delivery{Institution: "xtb"}
	var ids int
	var idMu sync.Mutex
	l := &lockedLedger{seeds: []ledger.AccountID{"acc-1"}}
	conns := connectors(t, caller, l, &fakeStores{})
	conns.Seeding = l
	return &app.Scheduler{
		Connectors: conns,
		Instances:  listed{names: names},
		Store:      store,
		Policy:     ingest.SyncPolicy{Interval: 6 * time.Hour, Jitter: 30 * time.Minute, RetryFirst: 5 * time.Minute, RetryMax: time.Hour},
		Timeout:    time.Minute,
		Now:        c.Now,
		NewBatchID: func() ingest.BatchID {
			idMu.Lock()
			defer idMu.Unlock()
			ids++
			return ingest.BatchID(fmt.Sprintf("b-%d", ids))
		},
		Jitter: func(time.Duration) time.Duration { return 10 * time.Minute },
	}, c
}

// tick runs one tick and waits for the syncs it started.
func tick(t *testing.T, s *app.Scheduler) {
	t.Helper()
	if err := s.Tick(t.Context()); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	s.Wait()
}

func TestSchedulerSyncsWhenDue(t *testing.T) {
	t.Parallel()
	caller, store := &scriptedCaller{}, newMemStore()
	s, c := scheduler(t, caller, store, "xtb-main")

	tick(t, s) // never synced: due at once, opening until seeded
	c.advance(6 * time.Hour)
	tick(t, s) // 6h is before 6h10m: not due
	c.advance(10 * time.Minute)
	tick(t, s) // due: transactions from the stored watermark

	want := []syncCall{
		{Instance: "xtb-main", ID: "b-1", Mode: ingest.ModeOpening},
		{Instance: "xtb-main", ID: "b-2", Mode: ingest.ModeTransactions, Watermark: "after-b-1"},
	}
	if diff := cmp.Diff(want, caller.seen()); diff != "" {
		t.Errorf("Sync calls (-want +got):\n%s", diff)
	}
	claim, next := store.xtbState()
	if claim.Watermark != "after-b-2" || claim.Open != nil {
		t.Errorf("state = %+v, want watermark after-b-2, no open batch", claim)
	}
	if want := t0().Add(12*time.Hour + 20*time.Minute); !next.Equal(want) {
		t.Errorf("next sync = %s, want %s", next, want)
	}
}

func TestSchedulerRetriesWithTheSameBatch(t *testing.T) {
	t.Parallel()
	caller, store := &scriptedCaller{errs: []error{errCaller, errLedger}}, newMemStore()
	s, c := scheduler(t, caller, store, "xtb-main")

	tick(t, s) // fails: retry after 5m
	c.advance(4 * time.Minute)
	tick(t, s) // not due yet
	c.advance(time.Minute)
	tick(t, s) // fails again: retry after 10m
	_, next := store.xtbState()
	if want := t0().Add(15 * time.Minute); !next.Equal(want) {
		t.Errorf("next sync after two failures = %s, want %s", next, want)
	}
	c.advance(10 * time.Minute)
	tick(t, s) // succeeds

	first := syncCall{Instance: "xtb-main", ID: "b-1", Mode: ingest.ModeOpening}
	if diff := cmp.Diff([]syncCall{first, first, first}, caller.seen()); diff != "" {
		t.Errorf("Sync calls (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"b-1:failed 1", "b-1:failed 2", "b-1:completed"}, store.recorded()); diff != "" {
		t.Errorf("outcomes (-want +got):\n%s", diff)
	}
	if claim, _ := store.xtbState(); claim.Failures != 0 || claim.Watermark != "after-b-1" {
		t.Errorf("state after the success = %+v", claim)
	}
}

// TestSchedulerTakesMissingPricesAsDone syncs a market-data connector whose
// provider's quota ran out on the way: the prices it delivered are stored with its
// watermark, and the next sync comes after the usual interval, not after the short wait of
// a failed one, which would ask the provider again and again.
func TestSchedulerTakesMissingPricesAsDone(t *testing.T) {
	t.Parallel()
	caller, store, stores := &scriptedCaller{}, newMemStore(), &fakeStores{}
	s, c := scheduler(t, caller, store, "xtb-main")
	s.Connectors = connectors(t, caller, &fakeLedger{}, stores)
	full := delivery(t)
	caller.base = app.Delivery{Institution: "xtb", Prices: full.Prices, MissingPrices: []ingest.MissingPrices{{Kind: ingest.MissingQuotaUsedUp, Count: 2}}}

	tick(t, s)
	if len(stores.prices) != 1 || stores.prices[0].Instrument != full.Prices[0].Instrument {
		t.Errorf("stored prices %v, want the delivered one", stores.prices)
	}
	claim, next := store.xtbState()
	if claim.Watermark != "after-b-1" || claim.Open != nil || claim.Failures != 0 {
		t.Errorf("state = %+v, want the delivery's watermark and no failure", claim)
	}
	if want := t0().Add(6*time.Hour + 10*time.Minute); !next.Equal(want) {
		t.Errorf("next sync = %s, want %s", next, want)
	}
	c.advance(6 * time.Hour)
	tick(t, s)
	if n := len(caller.seen()); n != 1 {
		t.Errorf("%d syncs within the interval, want 1", n)
	}
}

func TestSchedulerSyncsOnlyListedInstances(t *testing.T) {
	t.Parallel()
	caller, store := &scriptedCaller{}, newMemStore()
	s, c := scheduler(t, caller, store, "nbp", "xtb-main")
	s.Workers = 2 // one tick syncs both
	tick(t, s)
	// xtb-main is uninstalled: it is no longer listed, and its state stays.
	s.Instances = listed{names: []string{"nbp"}}
	c.advance(7 * time.Hour)
	tick(t, s)
	got := map[string]int{}
	for _, call := range caller.seen() {
		got[call.Instance]++
	}
	if diff := cmp.Diff(map[string]int{"nbp": 2, "xtb-main": 1}, got); diff != "" {
		t.Errorf("syncs per instance (-want +got):\n%s", diff)
	}
	if claim, _ := store.xtbState(); claim.Watermark == "" {
		t.Error("the uninstalled instance's watermark was dropped")
	}
}

func TestSchedulerSingleFlight(t *testing.T) {
	t.Parallel()
	caller := &scriptedCaller{block: true, started: make(chan struct{}), release: make(chan struct{})}
	store := newMemStore()
	s, _ := scheduler(t, caller, store, "xtb-main")
	if err := s.Tick(t.Context()); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	<-caller.started
	if err := s.Tick(t.Context()); err != nil { // the running sync is not started again
		t.Fatalf("Tick: %v", err)
	}
	if _, err := s.SyncNow(t.Context(), "xtb-main", 0); !errors.Is(err, app.ErrSyncRunning) {
		t.Errorf("SyncNow while syncing = %v, want ErrSyncRunning", err)
	}
	close(caller.release)
	s.Wait()
	if n := len(caller.seen()); n != 1 {
		t.Errorf("connector called %d times, want 1", n)
	}
}

// syncsPerInstance counts the Sync calls caller saw, by instance.
func syncsPerInstance(caller *scriptedCaller) map[string]int {
	got := map[string]int{}
	for _, call := range caller.seen() {
		got[call.Instance]++
	}
	return got
}

// TestSchedulerWorkers: one tick starts at most Workers syncs, one when
// Workers is not set (D-189); the due instances left over sync on a later
// tick.
func TestSchedulerWorkers(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		workers   int
		wantFirst int
	}{
		{name: "one by default", workers: 0, wantFirst: 1},
		{name: "below one counts as one", workers: -1, wantFirst: 1},
		{name: "one", workers: 1, wantFirst: 1},
		{name: "two", workers: 2, wantFirst: 2},
		{name: "more workers than due instances", workers: 5, wantFirst: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			caller := &scriptedCaller{block: true, started: make(chan struct{}, 3), release: make(chan struct{})}
			s, _ := scheduler(t, caller, newMemStore(), "eodhd", "nbp", "xtb-main")
			s.Workers = tt.workers
			if err := s.Tick(t.Context()); err != nil {
				t.Fatalf("Tick: %v", err)
			}
			close(caller.release) // every started sync was started while the others still ran
			s.Wait()
			if got := len(caller.seen()); got != tt.wantFirst {
				t.Errorf("syncs after the first tick = %d, want %d", got, tt.wantFirst)
			}
			for range 3 {
				tick(t, s)
			}
			if diff := cmp.Diff(map[string]int{"eodhd": 1, "nbp": 1, "xtb-main": 1}, syncsPerInstance(caller)); diff != "" {
				t.Errorf("syncs per instance after the later ticks (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSchedulerSyncNow(t *testing.T) {
	t.Parallel()
	caller, store := &scriptedCaller{errs: []error{errCaller}}, newMemStore()
	s, _ := scheduler(t, caller, store, "xtb-main")
	if _, err := s.SyncNow(t.Context(), "xtb-main", 0); !errors.Is(err, errCaller) {
		t.Fatalf("first SyncNow = %v, want the connector's error", err)
	}
	// The owner asks for a transactions batch: the open opening batch is abandoned.
	got, err := s.SyncNow(t.Context(), "xtb-main", ingest.ModeTransactions)
	if err != nil {
		t.Fatalf("SyncNow: %v", err)
	}
	if got.Batch.ID != "b-2" || got.Batch.Mode != ingest.ModeTransactions || got.Watermark != "after-b-2" {
		t.Errorf("SyncNow = %+v", got)
	}
	if diff := cmp.Diff([]string{"b-1:failed 1", "b-1:abandoned", "b-2:completed"}, store.recorded()); diff != "" {
		t.Errorf("outcomes (-want +got):\n%s", diff)
	}
}

func TestSchedulerTimeout(t *testing.T) {
	t.Parallel()
	caller := &scriptedCaller{block: true, started: make(chan struct{}, 1), release: make(chan struct{})}
	store := newMemStore()
	s, _ := scheduler(t, caller, store, "xtb-main")
	s.Timeout = time.Nanosecond
	_, err := s.SyncNow(t.Context(), "xtb-main", 0)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("SyncNow = %v, want a deadline error", err)
	}
	if diff := cmp.Diff([]string{"b-1:failed 1"}, store.recorded()); diff != "" {
		t.Errorf("outcomes (-want +got):\n%s", diff)
	}
}

func TestSchedulerFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		list     error
		claimErr error
		wantErr  error
	}{
		{name: "listing fails", list: errList, wantErr: errList},
		{name: "another replica holds the claim", claimErr: app.ErrSyncRunning},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			caller, store := &scriptedCaller{}, newMemStore()
			store.claimErr = tt.claimErr
			s, _ := scheduler(t, caller, store, "xtb-main")
			s.Instances = listed{names: []string{"xtb-main"}, err: tt.list}
			err := s.Tick(t.Context())
			s.Wait()
			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("Tick error (-want +got):\n%s", diff)
			}
			if n := len(caller.seen()); n != 0 {
				t.Errorf("connector called %d times, want 0", n)
			}
		})
	}
}

func TestSchedulerRunStopsWithItsContext(t *testing.T) {
	t.Parallel()
	caller, store := &scriptedCaller{}, newMemStore()
	s, _ := scheduler(t, caller, store, "xtb-main")
	ctx, cancel := context.WithCancel(t.Context())
	ticks := make(chan time.Time)
	done := make(chan struct{})
	go func() {
		s.Run(ctx, ticks)
		close(done)
	}()
	ticks <- t0() // Run ticked once at start and now waits for a tick
	cancel()
	<-done
	if diff := cmp.Diff([]string{"b-1:completed"}, store.recorded()); diff != "" {
		t.Errorf("outcomes (-want +got):\n%s", diff)
	}
}

func TestBind(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		instance string
		account  ledger.AccountID
		wantErr  error
		want     []ledger.AccountID
	}{
		{name: "stored account", instance: "xtb-main", account: "acc-1", want: []ledger.AccountID{"acc-1"}},
		{name: "unknown account", instance: "xtb-main", account: "acc-9", wantErr: errUnknownAccount},
		{name: "invalid instance name", instance: "XTB", account: "acc-1", wantErr: ingest.ErrInvalidInstanceName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := &memBindings{}
			err := app.Bind(t.Context(), registry{"acc-1"}, store, tt.instance, tt.account, t0())
			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("Bind error (-want +got):\n%s", diff)
			}
			got, err := store.BoundAccounts(t.Context(), tt.instance)
			if err != nil {
				t.Fatalf("BoundAccounts: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("bound (-want +got):\n%s", diff)
			}
		})
	}
}

var errUnknownAccount = errors.New("unknown account")

// registry stores the listed accounts.
type registry []ledger.AccountID

func (r registry) Account(_ context.Context, id ledger.AccountID) (ledger.Account, error) {
	if slices.Contains(r, id) {
		return ledger.Account{ID: id}, nil
	}
	return ledger.Account{}, errUnknownAccount
}

// memBindings is app.BindingStore in memory, for one instance.
type memBindings struct {
	accounts []ledger.AccountID
}

func (m *memBindings) Bind(_ context.Context, _ string, account ledger.AccountID, _ time.Time) error {
	m.accounts = append(m.accounts, account)
	return nil
}

func (m *memBindings) BoundAccounts(context.Context, string) ([]ledger.AccountID, error) {
	return m.accounts, nil
}

// lockedLedger is a fakeLedger that concurrent syncs may share. Any
// seeding seeds the accounts listed in seeds, on 2026-03-02; goLive holds
// the accounts seeded so far.
type lockedLedger struct {
	mu     sync.Mutex
	l      fakeLedger
	seeds  []ledger.AccountID
	goLive map[ledger.AccountID]kernel.Date
}

func (f *lockedLedger) GoLive(_ context.Context, account ledger.AccountID) (kernel.Date, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	day, ok := f.goLive[account]
	return day, ok, nil
}

func (f *lockedLedger) Import(ctx context.Context, txs []ledger.Transaction, assertions []ledger.BalanceAssertion) (ingest.ImportSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.l.Import(ctx, txs, assertions)
}

func (f *lockedLedger) AddOpeningLots(ctx context.Context, txs []ledger.Transaction, assertions []ledger.BalanceAssertion) (ingest.ImportSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.l.Import(ctx, txs, assertions)
}

func (f *lockedLedger) Seed(ctx context.Context, txs []ledger.Transaction, assertions []ledger.BalanceAssertion) (ingest.ImportSummary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.goLive == nil {
		f.goLive = map[ledger.AccountID]kernel.Date{}
	}
	for _, a := range f.seeds {
		if _, ok := f.goLive[a]; !ok {
			f.goLive[a] = t0Date()
		}
	}
	return f.l.Seed(ctx, txs, assertions)
}

// t0Date is t0's date.
func t0Date() kernel.Date {
	y, m, d := t0().Date()
	day, err := kernel.NewDate(y, m, d)
	if err != nil {
		return kernel.Date{}
	}
	return day
}

// TestSchedulerFollowsTheLedgersSeeding checks that the mode of a scheduled
// sync follows the bound accounts' seeding (D-95): an instance with one
// account seeded and one newly bound runs an opening batch, then a
// transactions batch, both from the watermark it had, and the next sync is
// a transactions batch on its own.
func TestSchedulerFollowsTheLedgersSeeding(t *testing.T) {
	t.Parallel()
	caller, store := &scriptedCaller{}, newMemStore()
	s, c := scheduler(t, caller, store, "xtb-main")
	l, ok := s.Connectors.Seeding.(*lockedLedger)
	if !ok {
		t.Fatal("the scheduler's seeding is not the test ledger")
	}
	l.seeds = []ledger.AccountID{"acc-1", "acc-2"}
	l.goLive = map[ledger.AccountID]kernel.Date{"acc-1": t0Date()}
	s.Connectors.Bindings = &fakeBindings{accounts: []ledger.AccountID{"acc-1", "acc-2"}}
	store.get("xtb-main").claim.Watermark = "w-0"

	tick(t, s) // acc-2 is not seeded: opening, then transactions from w-0
	c.advance(7 * time.Hour)
	tick(t, s) // both seeded: transactions alone

	want := []syncCall{
		{Instance: "xtb-main", ID: "b-1", Mode: ingest.ModeOpening, Watermark: "w-0"},
		{Instance: "xtb-main", ID: "b-2", Mode: ingest.ModeTransactions, Watermark: "w-0"},
		{Instance: "xtb-main", ID: "b-3", Mode: ingest.ModeTransactions, Watermark: "after-b-2"},
	}
	if diff := cmp.Diff(want, caller.seen()); diff != "" {
		t.Errorf("Sync calls (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"b-1:completed", "b-2:completed", "b-3:completed"}, store.recorded()); diff != "" {
		t.Errorf("outcomes (-want +got):\n%s", diff)
	}
}

// TestSchedulerRetriesAnOpeningBatchThenSyncsTransactions checks that an
// opening batch left open by a failure is retried first and still followed
// by the transactions batch the plan calls for.
func TestSchedulerRetriesAnOpeningBatchThenSyncsTransactions(t *testing.T) {
	t.Parallel()
	caller, store := &scriptedCaller{errs: []error{nil, errCaller}}, newMemStore()
	s, c := scheduler(t, caller, store, "xtb-main")
	l, ok := s.Connectors.Seeding.(*lockedLedger)
	if !ok {
		t.Fatal("the scheduler's seeding is not the test ledger")
	}
	l.seeds = []ledger.AccountID{"acc-2"}
	l.goLive = map[ledger.AccountID]kernel.Date{"acc-1": t0Date()}
	s.Connectors.Bindings = &fakeBindings{accounts: []ledger.AccountID{"acc-1", "acc-2"}}

	tick(t, s) // the opening batch completes, its transactions batch fails
	c.advance(5 * time.Minute)
	tick(t, s) // the open transactions batch is retried alone

	want := []syncCall{
		{Instance: "xtb-main", ID: "b-1", Mode: ingest.ModeOpening},
		{Instance: "xtb-main", ID: "b-2", Mode: ingest.ModeTransactions},
		{Instance: "xtb-main", ID: "b-2", Mode: ingest.ModeTransactions},
	}
	if diff := cmp.Diff(want, caller.seen()); diff != "" {
		t.Errorf("Sync calls (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"b-1:completed", "b-2:failed 1", "b-2:completed"}, store.recorded()); diff != "" {
		t.Errorf("outcomes (-want +got):\n%s", diff)
	}
}

// fixedScope is a ScopeSource with a fixed scope.
type fixedScope struct {
	scope ingest.MarketDataScope
	calls int
}

func (f *fixedScope) MarketDataScope(context.Context) (ingest.MarketDataScope, error) {
	f.calls++
	return f.scope, nil
}

func (f *fixedScope) MarketDataScopeWithFiefs(context.Context) (ingest.MarketDataScope, error) {
	f.calls++
	return ingest.MarketDataScope{Instruments: f.scope.Instruments, Indices: append([]string{"OF-A-FIEF"}, f.scope.Indices...)}, nil
}

// TestSchedulerAsksMarketDataConnectorsForTheScope checks that only a
// market-data connector, an instance whose manifest declares it and whose
// grant approves that, is asked to price the scope (D-93, D-123), bound to
// accounts or not, and that one bound to no account syncs in transactions
// mode. An instance bound to no account that isn't one, such as nbp-fx, and
// a broker connector are asked for nothing. What fiefs may trade is in the scope only of
// a market-data connector whose grant approves that too.
func TestSchedulerAsksMarketDataConnectorsForTheScope(t *testing.T) {
	t.Parallel()
	scope := ingest.MarketDataScope{Indices: []string{"FAKE20"}}
	for _, tt := range []struct {
		name       string
		bound      []ledger.AccountID
		marketData bool
		fiefs      bool
		noDecl     bool
		wantMode   ingest.Mode
		wantScope  ingest.MarketDataScope
	}{
		{name: "a market-data connector", marketData: true, wantMode: ingest.ModeTransactions, wantScope: scope},
		{name: "a market-data connector bound to an account", marketData: true, bound: []ledger.AccountID{"acc-1"}, wantMode: ingest.ModeOpening, wantScope: scope},
		{name: "one that may be told what fiefs may trade", marketData: true, fiefs: true, wantMode: ingest.ModeTransactions, wantScope: ingest.MarketDataScope{Indices: []string{"OF-A-FIEF", "FAKE20"}}},
		{name: "what fiefs may trade approved without market data", fiefs: true, wantMode: ingest.ModeTransactions},
		{name: "bound to no account, not declared", wantMode: ingest.ModeTransactions},
		{name: "no declarations port", noDecl: true, wantMode: ingest.ModeTransactions},
		{name: "a broker connector", bound: []ledger.AccountID{"acc-1"}, wantMode: ingest.ModeOpening},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			caller := &fakeCaller{delivery: app.Delivery{Institution: "eodhd"}}
			store := newMemStore()
			conns := connectors(t, caller, &fakeLedger{}, &fakeStores{})
			conns.Bindings = &fakeBindings{accounts: tt.bound}
			if !tt.noDecl {
				conns.Declarations = fakeDeclarations{byInstance: map[string]ingest.Declarations{"eodhd": {MarketData: tt.marketData, FiefInstruments: tt.fiefs}}}
			}
			s := &app.Scheduler{
				Connectors: conns, Instances: listed{names: []string{"eodhd"}}, Store: store,
				Scope: &fixedScope{scope: scope}, Policy: ingest.SyncPolicy{Interval: time.Hour, RetryFirst: time.Minute, RetryMax: time.Hour},
				Timeout: time.Minute, Now: t0, NewBatchID: func() ingest.BatchID { return "b-1" },
				Jitter: func(time.Duration) time.Duration { return 0 },
			}
			if _, err := s.SyncNow(t.Context(), "eodhd", 0); err != nil {
				t.Fatalf("SyncNow: %v", err)
			}
			if caller.mode != tt.wantMode {
				t.Errorf("mode = %s, want %s", caller.mode, tt.wantMode)
			}
			if diff := cmp.Diff(tt.wantScope, caller.scope); diff != "" {
				t.Errorf("scope (-want +got):\n%s", diff)
			}
		})
	}
}

// brokenFiefsScope is a ScopeSource that can't read what fiefs may trade.
type brokenFiefsScope struct{ held fixedScope }

func (b *brokenFiefsScope) MarketDataScope(ctx context.Context) (ingest.MarketDataScope, error) {
	return b.held.MarketDataScope(ctx)
}

func (*brokenFiefsScope) MarketDataScopeWithFiefs(context.Context) (ingest.MarketDataScope, error) {
	return ingest.MarketDataScope{}, fmt.Errorf("the rule set of a fief names XX0000000001: %w", ledger.ErrInvalidISIN)
}

// TestUnreadableFiefsKeepTheHoldingsPriced checks that a sync asks for what the owner holds
// and targets when what fiefs may trade can't be read, and logs that without an ISIN.
func TestUnreadableFiefsKeepTheHoldingsPriced(t *testing.T) {
	t.Parallel()
	scope := ingest.MarketDataScope{Indices: []string{"FAKE20"}}
	caller, store := &fakeCaller{delivery: app.Delivery{Institution: "eodhd"}}, newMemStore()
	conns := connectors(t, caller, &fakeLedger{}, &fakeStores{})
	conns.Bindings = &fakeBindings{}
	conns.Declarations = fakeDeclarations{byInstance: map[string]ingest.Declarations{"eodhd": {MarketData: true, FiefInstruments: true}}}
	var log strings.Builder
	s := &app.Scheduler{
		Connectors: conns, Instances: listed{names: []string{"eodhd"}}, Store: store,
		Scope: &brokenFiefsScope{held: fixedScope{scope: scope}}, Policy: ingest.SyncPolicy{Interval: time.Hour, RetryFirst: time.Minute, RetryMax: time.Hour},
		Timeout: time.Minute, Now: t0, NewBatchID: func() ingest.BatchID { return "b-1" },
		Jitter: func(time.Duration) time.Duration { return 0 }, Log: slog.New(slog.NewTextHandler(&log, nil)),
	}
	if _, err := s.SyncNow(t.Context(), "eodhd", 0); err != nil {
		t.Fatalf("SyncNow: %v", err)
	}
	if diff := cmp.Diff(scope, caller.scope); diff != "" {
		t.Errorf("scope (-want +got):\n%s", diff)
	}
	if got := log.String(); !strings.Contains(got, "what fiefs may trade can't be read") || strings.Contains(got, "XX0000000001") {
		t.Errorf("the log is %q, want that the fiefs' instruments can't be read and no ISIN", got)
	}
}

// TestUnreadableFiefsKeepTheWatermark checks that a sync that can't read what fiefs may
// trade gets the watermark of the one before, and the next good one gets its: the plugin
// goes on where it was, with every mark and listing in it.
func TestUnreadableFiefsKeepTheWatermark(t *testing.T) {
	t.Parallel()
	caller := &scriptedCaller{}
	s, _ := scheduler(t, caller, newMemStore(), "prices")
	s.Connectors.Declarations = fakeDeclarations{byInstance: map[string]ingest.Declarations{"prices": {Runs: true, MarketData: true, FiefInstruments: true}}}
	scopes := []app.ScopeSource{&fixedScope{}, &brokenFiefsScope{}, &fixedScope{}}
	got := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		s.Scope = scope
		if _, err := s.SyncNow(t.Context(), "prices", 0); err != nil {
			t.Fatalf("SyncNow: %v", err)
		}
		calls := caller.seen()
		got = append(got, calls[len(calls)-1].Watermark)
	}
	if diff := cmp.Diff([]string{"", "after-b-1", "after-b-2"}, got); diff != "" {
		t.Errorf("watermarks sent (-want +got):\n%s", diff)
	}
}

// TestAWatermarkStaysWithItsPlugin follows an instance through an update, approvals and
// another plugin under its name: a sync gets the last one's watermark only while it
// belongs to the plugin that runs, and one that doesn't is gone from the store too, also
// when the sync fails.
func TestAWatermarkStaysWithItsPlugin(t *testing.T) {
	t.Parallel()
	const repo, signer = "registry.invalid/prices", "OpenFiefCI/ci"
	told := ingest.Declarations{Runs: true, MarketData: true, FiefInstruments: true, Repository: repo, Signer: signer}
	caller, store := &scriptedCaller{}, newMemStore()
	s, _ := scheduler(t, caller, store, "prices")
	store.get("prices").claim.Watermark = "from-before"
	for i, step := range []struct {
		name string
		decl ingest.Declarations
		fail bool
		want string
	}{
		{name: "the first sync after the upgrade", decl: told, want: "from-before"},
		{name: "the next one", decl: told, want: "after-b-1"},
		{name: "nothing runs, so the call fails", fail: true, want: "after-b-2"},
		{name: "it runs again", decl: told, want: "after-b-2"},
		{name: "fiefs no longer approved", decl: ingest.Declarations{Runs: true, MarketData: true, Repository: repo, Signer: signer}},
		{name: "and then", decl: ingest.Declarations{Runs: true, MarketData: true, Repository: repo, Signer: signer}, want: "after-b-4"},
		{name: "another signer, whose sync fails", decl: ingest.Declarations{Runs: true, MarketData: true, Repository: repo, Signer: "Owner/other"}, fail: true},
		{name: "its retry", decl: ingest.Declarations{Runs: true, MarketData: true, Repository: repo, Signer: "Owner/other"}},
		{name: "another repository", decl: ingest.Declarations{Runs: true, MarketData: true, Repository: "registry.invalid/other", Signer: "Owner/other"}},
		{name: "no market data at all", decl: ingest.Declarations{Runs: true}},
		{name: "a broker's keeps its own", decl: ingest.Declarations{Runs: true}, want: "after-b-8"},
	} {
		s.Connectors.Declarations = fakeDeclarations{byInstance: map[string]ingest.Declarations{"prices": step.decl}}
		caller.mu.Lock()
		caller.errs = nil
		if step.fail {
			caller.errs = []error{errCaller}
		}
		caller.mu.Unlock()
		if _, err := s.SyncNow(t.Context(), "prices", 0); (err != nil) != step.fail {
			t.Fatalf("%s: SyncNow: %v", step.name, err)
		}
		calls := caller.seen()
		if len(calls) != i+1 {
			t.Fatalf("%s: %d calls, want %d", step.name, len(calls), i+1)
		}
		if got := calls[i].Watermark; got != step.want {
			t.Errorf("%s: watermark %q, want %q", step.name, got, step.want)
		}
		if step.fail && step.want == "" && store.get("prices").claim.Watermark != "" {
			t.Errorf("%s: the store still has another plugin's watermark", step.name)
		}
	}
}
