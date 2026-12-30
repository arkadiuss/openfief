package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrSyncRunning reports a sync of an instance that is already syncing, in
// this process or, through the store's claim, in another.
var ErrSyncRunning error = &kernel.RefusalError{
	Text:   "a sync of the instance is already running",
	Public: "This connector is syncing already, so no second sync was started. Wait for it to end.",
}

// leaseMargin is how much longer than one attempt's timeout a claim on an
// instance lasts, so a claim outlives the attempt that holds it.
const leaseMargin = time.Minute

const (
	// maxSyncsInARow bounds the syncs of one instance that follow each other
	// at once while its connector has more to deliver. Ten syncs of four
	// years of CPI cover forty years; even with four more years a sync for
	// coupons they stay under GUS's 100 requests in 15 minutes (D-104). An
	// instance that has more after them goes on after the usual interval.
	maxSyncsInARow = 10
	// catchUpPause is how long the core waits between two of them, so a
	// connector that keeps to a limit per second within one sync, such as
	// GUS's 5 requests (D-104), keeps to it across them.
	catchUpPause = time.Second
)

// InstanceLister lists the connector instances that run now (D-48): those
// to sync. An uninstalled instance is no longer listed (D-58).
type InstanceLister interface {
	ConnectorInstances(ctx context.Context) ([]string, error)
}

// OpenBatch is the import batch of an instance's sync that has not
// completed yet: a failed attempt leaves it open, and the next attempt
// retries it with the same ID and mode.
type OpenBatch struct {
	ID   ingest.BatchID
	Mode ingest.Mode
}

// SyncClaim is one instance's sync state, claimed for one attempt.
type SyncClaim struct {
	// Watermark is what the last successful sync returned, empty before it.
	Watermark string
	// Origin is whom that watermark belongs to.
	Origin ingest.WatermarkOrigin
	// Failures counts the attempts that failed since the last success.
	Failures int
	// Open is the batch a failed attempt left open, nil when none.
	Open *OpenBatch
}

// SyncState is when an instance's next sync is due. An instance that has
// no state was never synced, and is due at once.
type SyncState struct {
	Instance string
	NextSync time.Time
}

// SyncStore keeps each connector instance's watermark and sync state, and
// the history of its import batches.
type SyncStore interface {
	// KeepWatermark stores origin as the claimed instance's, and empties its
	// watermark unless keep.
	KeepWatermark(ctx context.Context, instance string, origin ingest.WatermarkOrigin, keep bool) error
	// StartBatch records b as the claimed instance's open batch, started at
	// at; a batch it replaces is recorded as abandoned.
	StartBatch(ctx context.Context, instance string, b OpenBatch, at time.Time) error
	// CompleteSync records the open batch b as completed when a, its
	// successful attempt, ended, stores watermark, resets its failures,
	// sets its next sync to a's and releases the claim, or with a non-zero
	// hold keeps the claim until hold instead, for the attempt's next batch
	// (D-154), keeps whether a left the instance catching up, and appends a
	// to the instance's sync history, all at once.
	CompleteSync(ctx context.Context, b *ingest.Batch, watermark string, a *ingest.SyncAttempt, hold time.Time) error
	// FailSync records a, a failed attempt of the open batch a.Batch, keeps
	// the batch open, sets the instance's failures and next sync to a's,
	// releases the claim and appends a to the instance's sync history, all
	// at once.
	FailSync(ctx context.Context, a *ingest.SyncAttempt) error
	// SyncStates returns the state of every instance that has one.
	SyncStates(ctx context.Context) ([]SyncState, error)
	SyncClaims
}

// SyncClaims claims a connector instance against its syncs and releases
// it. A sync claims its instance before it reads what the bound accounts
// hold, and a bond lot deletion claims it for as long as it runs, so a
// sync never books a coupon of a lot deleted after it read the lots
// (D-154).
type SyncClaims interface {
	// ClaimSync claims instance from now until until, and returns its
	// sync state; it fails with ErrSyncRunning while another unexpired
	// claim holds it.
	ClaimSync(ctx context.Context, instance string, now, until time.Time) (SyncClaim, error)
	// ReleaseSync releases the claim on instance that holds it until
	// until, and leaves any other claim alone.
	ReleaseSync(ctx context.Context, instance string, until time.Time) error
}

// ScopeSource says what market-data connectors are asked to price (D-93).
// PricingScope implements it.
type ScopeSource interface {
	// MarketDataScope returns what the owner holds and targets, and nothing
	// about fiefs.
	MarketDataScope(ctx context.Context) (ingest.MarketDataScope, error)
	// MarketDataScopeWithFiefs returns that and what fiefs may trade, for a
	// connector whose grant approves it (D-123).
	MarketDataScopeWithFiefs(ctx context.Context) (ingest.MarketDataScope, error)
}

// Scheduler owns connector instances' syncs (D-49): it syncs every running
// instance when its SyncPolicy says it is due, one sync per instance at a
// time and at most Workers at once, retries a failed batch with the same
// batch ID after a backoff, and
// stores the watermark of each completed sync. While a connector says it has
// more to deliver, its next sync follows at once (catchUp). An instance that is no
// longer listed is no longer synced; its state and data stay (D-58).
//
// The mode follows the ledger (D-23, D-95): an instance whose bound
// accounts are all seeded syncs in transactions mode on its own, one with
// none seeded in opening mode, and one with both, such as a broker account
// mapped after the others were seeded, runs an opening batch and then a
// transactions batch (ingest.PlanSync); one bound to no account syncs in
// transactions mode. Only a market-data connector, an instance whose
// manifest declares it and whose grant approves that (Connectors'
// Declarations), is asked to price what Scope says, and what fiefs may trade
// only when they declare and approve that as well (D-93, D-123).
type Scheduler struct {
	Connectors *Connectors
	Instances  InstanceLister
	Store      SyncStore
	// Scope says what to ask market-data connectors to price; nil asks for
	// nothing. Without the Connectors' Declarations no instance is a
	// market-data connector, so none is asked.
	Scope ScopeSource
	// Held says what the accounts bound to an instance hold, which every
	// sync of it carries (D-117); nil sends nothing.
	Held HeldSource
	// Provisional says which instruments the accounts bound to an instance
	// post to under a provisional ISIN, which every sync of it names
	// (D-214); nil names none.
	Provisional ProvisionalSource
	Policy      ingest.SyncPolicy
	// Workers is how many syncs Tick runs at once: one when it is zero or
	// less (D-189). Each sync holds its delivery in memory while it imports
	// it, so the owner raises it only together with the core's memory
	// limit.
	Workers int
	// Timeout bounds one attempt: the call and the import.
	Timeout time.Duration
	Now     func() time.Time
	// NewBatchID returns a new, unique import batch ID.
	NewBatchID func() ingest.BatchID
	// Jitter returns a random duration in [0, limit).
	Jitter func(limit time.Duration) time.Duration
	// Pause waits d, or until ctx ends, between the syncs of an instance
	// that is catching up; nil waits on a timer.
	Pause func(ctx context.Context, d time.Duration)
	// Log gets one line per attempt, with IDs and counts only; nil logs
	// nothing.
	Log *slog.Logger

	mu      sync.Mutex
	running map[string]bool
	// replan is when Tick may try each instance again whose last sync
	// couldn't be planned, which leaves no attempt and no next sync in the
	// store.
	replan  map[string]time.Time
	stopped bool
	wg      sync.WaitGroup
}

// Run ticks at once and then on every tick until ctx ends, then waits for
// the syncs it started; an instance that is catching up starts no further
// one. A failed tick is logged and the next one tried.
func (s *Scheduler) Run(ctx context.Context, ticks <-chan time.Time) {
	for {
		if err := s.Tick(ctx); err != nil {
			s.logger().Warn("connector sync tick failed", "error", LogSafe(err))
		}
		select {
		case <-ctx.Done():
			s.stop()
			s.Wait()
			return
		case <-ticks:
		}
	}
}

// Tick starts, in the background, a sync of every listed instance that is
// due and not syncing in this process, while fewer than Workers syncs run;
// a due instance that finds every worker busy waits for a later tick, the
// one due longest first. Wait waits for them.
func (s *Scheduler) Tick(ctx context.Context) error {
	names, err := s.Instances.ConnectorInstances(ctx)
	if err != nil {
		return fmt.Errorf("listing connector instances: %w", err)
	}
	states, err := s.Store.SyncStates(ctx)
	if err != nil {
		return fmt.Errorf("loading sync states: %w", err)
	}
	for _, name := range s.due(names, states) {
		if !s.begin(name, s.workers()) {
			continue
		}
		s.wg.Go(func() {
			defer s.end(name)
			if _, err := s.attempt(ctx, name, 0, s.awaited); err != nil && !errors.Is(err, ErrSyncRunning) {
				s.logger().Warn("connector sync failed", "instance", name, "error", LogSafe(err))
			}
		})
	}
	return nil
}

// Wait waits for the syncs Tick started.
func (s *Scheduler) Wait() { s.wg.Wait() }

// SyncNow syncs instance at once and waits for it, in mode, or with a zero
// mode in the modes its accounts call for, and for the syncs that follow
// while it catches up, and returns the last batch. It
// fails with ErrSyncRunning while the instance syncs. A failure counts like
// a scheduled one.
func (s *Scheduler) SyncNow(ctx context.Context, instance string, mode ingest.Mode) (SyncResult, error) {
	if !s.begin(instance, 0) {
		return SyncResult{}, fmt.Errorf("%w: %s", ErrSyncRunning, instance)
	}
	defer s.end(instance)
	return s.attempt(ctx, instance, mode, nil)
}

// Retry starts one sync of instance at once, in the modes its accounts call
// for, and returns once the instance is claimed for it, without waiting
// for it to end: the owner's "Retry now" (D-196). It fails with
// ErrNoInstance for an instance that isn't listed, and with ErrSyncRunning
// while a sync of it runs, in this process or, through the store's claim,
// in another (D-49). The attempt is recorded, and a failure counts, like a
// scheduled one; Wait waits for it too.
func (s *Scheduler) Retry(ctx context.Context, instance string) error {
	names, err := s.Instances.ConnectorInstances(ctx)
	if err != nil {
		return fmt.Errorf("listing connector instances: %w", err)
	}
	if !slices.Contains(names, instance) {
		return fmt.Errorf("%w: %s", ErrNoInstance, instance)
	}
	if !s.begin(instance, 0) {
		return fmt.Errorf("%w: %s", ErrSyncRunning, instance)
	}
	// The attempt outlives the owner's request.
	bg := context.WithoutCancel(ctx)
	run, err := s.prepare(bg, instance, 0, false)
	if err != nil {
		s.end(instance)
		return err
	}
	s.wg.Go(func() {
		defer s.end(instance)
		if _, err := s.catchUp(bg, instance, 0, run, s.awaited); err != nil {
			s.logger().Warn("connector sync the owner retried failed", "instance", instance, "error", LogSafe(err))
		}
	})
	return nil
}

// replanAfter is how long an instance whose sync couldn't be planned waits, so
// that it doesn't go first at every tick and keep the others from the only
// worker.
const replanAfter = 5 * time.Minute

// due returns those of names that are due now, the one due longest first
// and otherwise in their order; one without a state is due since ever, and
// one whose sync couldn't be planned not before its next try (replan).
func (s *Scheduler) due(names []string, states []SyncState) []string {
	now := s.Now()
	next := make(map[string]time.Time, len(states))
	for _, st := range states {
		next[st.Instance] = st.NextSync
	}
	s.mu.Lock()
	for name, at := range s.replan {
		if at.After(next[name]) {
			next[name] = at
		}
	}
	s.mu.Unlock()
	out := slices.DeleteFunc(slices.Clone(names), func(n string) bool { return now.Before(next[n]) })
	slices.SortStableFunc(out, func(a, b string) int { return next[a].Compare(next[b]) })
	return out
}

// awaited reports whether another instance is due that finds every worker
// busy, so an instance that is catching up ends its row and stays due. What
// can't be read says no.
func (s *Scheduler) awaited(ctx context.Context) bool {
	s.mu.Lock()
	running := maps.Clone(s.running)
	s.mu.Unlock()
	if len(running) < s.workers() {
		return false
	}
	names, err := s.Instances.ConnectorInstances(ctx)
	if err != nil {
		return false
	}
	states, err := s.Store.SyncStates(ctx)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(s.due(names, states), func(n string) bool { return !running[n] })
}

// workers is how many syncs Tick runs at once (D-189).
func (s *Scheduler) workers() int { return max(s.Workers, 1) }

// begin marks instance as syncing in this process, unless it already is
// or, with a positive limit, limit syncs already run.
func (s *Scheduler) begin(instance string, limit int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running == nil {
		s.running = map[string]bool{}
	}
	if s.running[instance] || (limit > 0 && len(s.running) >= limit) {
		return false
	}
	s.running[instance] = true
	return true
}

// end marks instance as no longer syncing in this process.
func (s *Scheduler) end(instance string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.running, instance)
}

// planned records whether instance's sync could be planned: one that couldn't
// is tried again after replanAfter.
func (s *Scheduler) planned(instance string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ok {
		delete(s.replan, instance)
		return
	}
	if s.replan == nil {
		s.replan = map[string]time.Time{}
	}
	s.replan[instance] = s.Now().Add(replanAfter)
}

// stop keeps an instance that is catching up from starting another sync.
func (s *Scheduler) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
}

// goesOn waits before the next sync of an instance that is catching up, and
// reports whether to start it: not once ctx ended or the scheduler stopped.
func (s *Scheduler) goesOn(ctx context.Context) bool {
	if s.Pause != nil {
		s.Pause(ctx, catchUpPause)
	} else {
		pause(ctx, catchUpPause)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return ctx.Err() == nil && !s.stopped
}

// pause waits d, or until ctx ends.
func pause(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// catchUp runs run, a prepared attempt of instance in mode, and, while the
// connector has more to deliver and each attempt moves the watermark, the
// next attempts at once, up to maxSyncsInARow in all. It returns the last
// one's result. Each attempt is a sync of its own, with its own claim, plan
// and batches, so a bond lot deletion can run between two; when it, or
// another core, then holds the claim, catchUp stops, and since the instance
// is still due, a later tick goes on. So it does when awaited, unless nil,
// says that another instance waits for the worker. A failed attempt ends it
// too and is retried after its backoff, like any other.
func (s *Scheduler) catchUp(ctx context.Context, instance string, mode ingest.Mode, run func() (SyncResult, error), awaited func(context.Context) bool) (SyncResult, error) {
	res, err := run()
	for n := 2; err == nil && res.CatchingUp && n <= maxSyncsInARow && s.goesOn(ctx); n++ {
		if awaited != nil && awaited(ctx) {
			return res, nil
		}
		next, claimErr := s.prepare(ctx, instance, mode, n == maxSyncsInARow)
		if errors.Is(claimErr, ErrSyncRunning) {
			return res, nil
		}
		if claimErr != nil {
			return res, claimErr
		}
		res, err = next()
	}
	return res, err
}

// attempt runs one sync attempt of instance, and those that follow while it
// catches up (catchUp): it claims the instance, plans
// the attempt's batches and runs each batch in turn, retrying an open batch
// first. The plan, with what the bound accounts hold, is read under the
// claim, and the claim is held from the first batch to the last, so no
// bond lot deletion, which claims the instance too, runs between reading a
// lot and booking its coupons (D-154). When an opening batch is followed
// by a transactions batch, both ask from the watermark the instance had
// before them, so the seeded accounts miss none of their transactions.
func (s *Scheduler) attempt(ctx context.Context, instance string, mode ingest.Mode, awaited func(context.Context) bool) (SyncResult, error) {
	run, err := s.prepare(ctx, instance, mode, false)
	if err != nil {
		return SyncResult{}, err
	}
	return s.catchUp(ctx, instance, mode, run, awaited)
}

// prepare claims instance for an attempt and plans the attempt under the
// claim (D-154), and returns what runs the attempt's batches; a claim
// another attempt or a bond lot deletion holds fails with ErrSyncRunning
// before anything runs, and a plan that fails releases the claim and is tried
// again after replanAfter. last says
// no other attempt follows at once, whatever the connector has left.
func (s *Scheduler) prepare(ctx context.Context, instance string, mode ingest.Mode, last bool) (func() (SyncResult, error), error) {
	now := s.Now()
	until := now.Add(s.Timeout + leaseMargin)
	claim, err := s.Store.ClaimSync(ctx, instance, now, until)
	if err != nil {
		return nil, fmt.Errorf("claiming %s: %w", instance, err)
	}
	plan, err := s.plan(ctx, instance, mode)
	if err == nil {
		err = s.ownWatermark(ctx, instance, &claim, plan.watermarkOrigin)
	}
	s.planned(instance, err == nil)
	if err != nil {
		err = fmt.Errorf("planning a sync of %s: %w", instance, err)
		if rerr := s.Store.ReleaseSync(context.WithoutCancel(ctx), instance, until); rerr != nil {
			return nil, errors.Join(err, fmt.Errorf("releasing %s: %w", instance, rerr))
		}
		return nil, err
	}
	plan.last = last
	return func() (SyncResult, error) { return s.runBatches(ctx, instance, mode, &plan, claim) }, nil
}

// ownWatermark empties claim's watermark, in the store too, when it doesn't belong to the
// plugin that runs as instance now (ingest.WatermarkOrigin), before anything is sent to it.
// The sync then starts from the beginning, like a first one. While no plugin runs, now is
// nil and the watermark stays: the sync fails without sending it to anyone.
func (s *Scheduler) ownWatermark(ctx context.Context, instance string, claim *SyncClaim, now *ingest.WatermarkOrigin) error {
	if now == nil {
		return nil
	}
	origin, keep := claim.Origin.Next(*now)
	if keep && origin == claim.Origin {
		return nil
	}
	if err := s.Store.KeepWatermark(ctx, instance, origin, keep); err != nil {
		return fmt.Errorf("the watermark's origin: %w", err)
	}
	claim.Origin = origin
	if !keep {
		claim.Watermark = ""
		s.logger().Info("the connector starts from the beginning: its watermark was another plugin's or grant's", "instance", instance)
	}
	return nil
}

// runBatches runs the batches of an attempt of instance planned as plan,
// on its claim, in turn, holding the claim from the first to the last.
func (s *Scheduler) runBatches(ctx context.Context, instance string, mode ingest.Mode, plan *syncPlan, claim SyncClaim) (SyncResult, error) {
	var err error
	batches := batchesFor(&claim, mode, plan.modes, s.NewBatchID)
	watermark := claim.Watermark
	var res SyncResult
	for i, b := range batches {
		if i > 0 {
			// The completed batch reset the failures, closed its batch and
			// kept the claim for this one.
			claim = SyncClaim{Watermark: watermark}
		}
		call := SyncCall{
			ID: b.ID, Mode: b.Mode, Watermark: watermark, Scope: plan.scope, Held: plan.held, BondTerms: plan.terms,
			Provisional: plan.provisional,
		}
		after := thenWait
		switch {
		case i < len(batches)-1:
			after = thenNextBatch
		case !plan.last:
			after = thenCatchUp
		}
		if res, err = s.run(ctx, instance, &claim, &call, after); err != nil {
			return res, err
		}
	}
	return res, nil
}

// syncPlan is what an attempt asks for: the modes of its batches, and what
// a market-data connector is to price, or what the accounts bound to the
// instance hold (D-117) and post to under a provisional ISIN (D-214).
type syncPlan struct {
	modes       []ingest.Mode
	scope       ingest.MarketDataScope
	held        []ingest.HeldAccount
	terms       []ingest.BondTerms
	provisional []ledger.Instrument
	// last says no other attempt follows this one at once.
	last bool
	// watermarkOrigin is the running plugin's, nil when none runs.
	watermarkOrigin *ingest.WatermarkOrigin
}

// plan returns the plan of a sync of instance: mode when the caller asks
// for one, otherwise what its bound accounts' seeding calls for
// (ingest.PlanSync); the market-data scope for a market-data connector
// (D-123), and what its bound accounts hold for one bound to some.
func (s *Scheduler) plan(ctx context.Context, instance string, mode ingest.Mode) (syncPlan, error) {
	bound, err := s.Connectors.Bindings.BoundAccounts(ctx, instance)
	if err != nil {
		return syncPlan{}, fmt.Errorf("connector bindings: %w", err)
	}
	p, err := s.told(ctx, instance, bound)
	if err != nil {
		return syncPlan{}, err
	}
	if mode != 0 {
		p.modes = []ingest.Mode{mode}
		return p, nil
	}
	goLive, err := s.Connectors.GoLiveDates(ctx, bound)
	if err != nil {
		return syncPlan{}, err
	}
	p.modes = ingest.PlanSync(bound, goLive)
	return p, nil
}

// told returns what a sync of instance tells it: the market-data scope when
// it is a market-data connector, one whose manifest declares it and whose
// grant approves that, with what fiefs may trade only when both say that too
// (D-93, D-123), and what bound, its bound accounts,
// hold (D-117) and post to under a provisional ISIN (D-214).
func (s *Scheduler) told(ctx context.Context, instance string, bound []ledger.AccountID) (syncPlan, error) {
	var p syncPlan
	decl, err := marketDataOf(ctx, s.Connectors.Declarations, instance)
	if err != nil {
		return syncPlan{}, err
	}
	if origin, runs := decl.WatermarkOrigin(); runs {
		p.watermarkOrigin = &origin
	}
	if decl.MarketData && s.Scope != nil {
		if p.scope, err = s.marketDataScope(ctx, instance, decl.FiefInstruments); err != nil {
			return syncPlan{}, fmt.Errorf("market-data scope: %w", err)
		}
	}
	if err := s.boundHoldings(ctx, bound, &p); err != nil {
		return syncPlan{}, err
	}
	return p, nil
}

// marketDataScope returns what a sync of the market-data connector instance asks it to
// price, with what fiefs may trade when it may be told that. When that can't be read,
// what the owner holds and targets is asked for alone, so nothing of the fiefs ever
// costs a holding its price. The log then names no instrument (LogSafe).
func (s *Scheduler) marketDataScope(ctx context.Context, instance string, withFiefs bool) (ingest.MarketDataScope, error) {
	if withFiefs {
		scope, err := s.Scope.MarketDataScopeWithFiefs(ctx)
		if err == nil {
			return scope, nil
		}
		s.logger().Warn("what fiefs may trade can't be read; the sync asks for holdings and model targets only",
			"instance", instance, "error", LogSafe(err))
	}
	return s.Scope.MarketDataScope(ctx) //nolint:wrapcheck // told says what it is
}

// boundHoldings adds to p what bound, the instance's bound accounts, hold
// (D-117) and the instruments they post to under a provisional ISIN
// (D-214); nothing for none, or without Held and Provisional.
func (s *Scheduler) boundHoldings(ctx context.Context, bound []ledger.AccountID, p *syncPlan) error {
	if len(bound) == 0 {
		return nil
	}
	var err error
	if s.Held != nil {
		if p.held, p.terms, err = s.Held.HeldAccounts(ctx, bound); err != nil {
			return fmt.Errorf("holdings of the bound accounts: %w", err)
		}
	}
	if s.Provisional != nil {
		if p.provisional, err = s.Provisional.ProvisionalInstruments(ctx, bound); err != nil {
			return fmt.Errorf("provisional instruments of the bound accounts: %w", err)
		}
	}
	return nil
}

// follow is what comes after a batch that completes.
type follow int

const (
	// thenWait: the next sync, after the policy's interval.
	thenWait follow = iota
	// thenCatchUp: another sync at once when the instance is catching up,
	// otherwise the next one after the interval.
	thenCatchUp
	// thenNextBatch: the attempt's next batch, on the same claim and from
	// the same watermark.
	thenNextBatch
)

// run runs one batch of an attempt on the claimed instance: it starts the
// batch unless it is the claim's open one, calls the connector and imports
// the delivery within the timeout, and records the outcome with the next
// sync's due time: at once for an instance that catches up, so that
// whatever stops this core, the next tick of one goes on. Before the
// attempt's next batch, the instance keeps its watermark and its claim,
// renewed for one more batch, because that batch follows from it.
func (s *Scheduler) run(ctx context.Context, instance string, claim *SyncClaim, call *SyncCall, after follow) (SyncResult, error) {
	b := OpenBatch{ID: call.ID, Mode: call.Mode}
	if claim.Open == nil || *claim.Open != b {
		if err := s.Store.StartBatch(ctx, instance, b, s.Now()); err != nil {
			return SyncResult{}, fmt.Errorf("starting a batch of %s: %w", instance, err)
		}
	}
	started := s.Now()
	actx, cancel := context.WithTimeout(ctx, s.Timeout)
	res, syncErr := s.Connectors.Sync(actx, instance, call)
	cancel()
	ended := s.Now()
	a := ingest.SyncAttempt{Instance: instance, Batch: b.ID, Mode: b.Mode, Started: started, Ended: ended}
	// Record the outcome even when ctx ended during the attempt.
	rctx := context.WithoutCancel(ctx)
	if syncErr != nil {
		failures := claim.Failures + 1
		a.Class, a.Failures, a.NextSync = SyncErrorClassOf(syncErr), failures, s.Policy.NextSync(ended, failures, 0)
		if err := s.Store.FailSync(rctx, &a); err != nil {
			return SyncResult{}, errors.Join(syncErr, fmt.Errorf("recording the failure: %w", err))
		}
		s.logger().Info("connector sync attempt failed", "instance", instance, "batch", string(b.ID), "failures", failures,
			"class", a.Class.String())
		return SyncResult{}, syncErr
	}
	watermark := res.Watermark
	var hold time.Time
	if after == thenNextBatch {
		watermark, hold = call.Watermark, ended.Add(s.Timeout+leaseMargin)
	}
	a.CatchingUp = res.CatchingUp
	if a.CatchingUp && after == thenCatchUp {
		a.NextSync = ended
	} else {
		a.NextSync = s.Policy.NextSync(ended, 0, s.Jitter(s.Policy.Jitter))
	}
	if err := s.Store.CompleteSync(rctx, &res.Batch, watermark, &a, hold); err != nil {
		return SyncResult{}, fmt.Errorf("recording sync %s of %s: %w", b.ID, instance, err)
	}
	s.logger().Info("connector synced", "instance", instance, "batch", string(b.ID), "mode", b.Mode.String(),
		"transactions", res.Batch.Transactions, "new", res.Batch.Imported.New, "problems", len(res.Batch.Problems), "catching_up", res.CatchingUp)
	return res, nil
}

// batchesFor returns the batches an attempt runs, in order. The open batch
// a failed attempt left is retried first, with its ID and mode, unless mode
// asks for another mode; an open opening batch is followed by a
// transactions batch when the plan has one. Otherwise each planned mode
// gets a new batch.
func batchesFor(claim *SyncClaim, mode ingest.Mode, planned []ingest.Mode, newID func() ingest.BatchID) []OpenBatch {
	if claim.Open != nil && (mode == 0 || mode == claim.Open.Mode) {
		out := []OpenBatch{*claim.Open}
		if claim.Open.Mode == ingest.ModeOpening && slices.Contains(planned, ingest.ModeTransactions) {
			out = append(out, OpenBatch{ID: newID(), Mode: ingest.ModeTransactions})
		}
		return out
	}
	out := make([]OpenBatch, 0, len(planned))
	for _, m := range planned {
		out = append(out, OpenBatch{ID: newID(), Mode: m})
	}
	return out
}

// logger returns Log, or a logger that discards everything.
func (s *Scheduler) logger() *slog.Logger {
	if s.Log == nil {
		return slog.New(slog.DiscardHandler)
	}
	return s.Log
}
