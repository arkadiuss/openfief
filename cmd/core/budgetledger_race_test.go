package main

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// atOnce runs do for 0 to n-1 at once and waits for all of them.
func atOnce(n int, do func(i int)) {
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-start
			do(i)
		})
	}
	close(start)
	wg.Wait()
}

// submitAll submits the intents at once and returns each one's outcome.
func (f *ledgerFixture) submitAll(t *testing.T, subs []*executionapp.Submission) ([]execution.Intent, []error) {
	t.Helper()
	out, errs := make([]execution.Intent, len(subs)), make([]error, len(subs))
	atOnce(len(subs), func(i int) { out[i], errs[i] = f.ledger.Submit(t.Context(), subs[i]) })
	return out, errs
}

// TestConcurrentIntentsNeverReserveMoreThanTheLease is D-233's first criterion:
// 50 intents at once whose total is far above a 5,000 PLN lease. What is
// accepted never adds up to more than it, and nothing is refused that would
// still have fitted.
func TestConcurrentIntentsNeverReserveMoreThanTheLease(t *testing.T) {
	t.Parallel()
	const runs, intents = 10, 50
	f := newLedgerFixture(t)
	for run := range runs {
		fief := fiefs.ID(fmt.Sprintf("fief-%d", run))
		f.open(t, fief, "5000", fiefs.ModeAutotrade)
		subs := make([]*executionapp.Submission, intents)
		for i := range subs {
			subs[i] = f.submission(t, fief, fmt.Sprintf("%s-%d", fief, i), execution.SideBuy, int64(1+i%7))
		}
		got, errs := f.submitAll(t, subs)
		noErr(t, "submitting", errors.Join(errs...))
		accepted := checkTaken(t, run, got)
		stored := one[int64](t, f, "SELECT reserved::bigint FROM fiefs.fief WHERE fief_id = $1", string(fief))
		if stored != accepted {
			t.Errorf("run %d: the fief has %d PLN reserved, its accepted intents take %d", run, stored, accepted)
		}
		f.get(t, fief)
	}
}

// checkTaken checks what the buys got of a run take of the 5,000 PLN lease, and
// returns it. It is summed from the intents alone, apart from the budget's own
// figures: each takes its notional, and 1 PLN to buy and 1 to sell.
func checkTaken(t *testing.T, run int, got []execution.Intent) int64 {
	t.Helper()
	accepted, smallest := int64(0), int64(1<<32)
	for i := range got {
		need := int64(1+i%7)*100 + 2
		if got[i].State == execution.StateReserved {
			accepted += need
			continue
		}
		smallest = min(smallest, need)
		// A rule denies what is above the available lease before its fees, and the
		// lease itself what is above it only with them.
		if r := got[i].Decision.Rules; !slices.Equal(r, []execution.RuleID{execution.RuleNoLeverage}) && !slices.Equal(r, []execution.RuleID{executionapp.RuleLease}) {
			t.Errorf("run %d: intent %d is %s by %v, want denied for want of room alone", run, i, got[i].State, r)
		}
	}
	if accepted > 5000 {
		t.Errorf("run %d: accepted intents take %d PLN of a 5,000 PLN lease", run, accepted)
	}
	if accepted+smallest <= 5000 {
		t.Errorf("run %d: an intent of %d PLN was refused with %d PLN of the lease taken", run, smallest, accepted)
	}
	return accepted
}

func TestConcurrentSellsNeverSellTheSameUnits(t *testing.T) {
	t.Parallel()
	const runs, sells = 10, 20
	f := newLedgerFixture(t)
	for run := range runs {
		fief := fiefs.ID(fmt.Sprintf("fief-%d", run))
		f.open(t, fief, "5000", fiefs.ModeAutotrade)
		f.buy(t, fief, fmt.Sprintf("%s-buy", fief), 10)
		subs := make([]*executionapp.Submission, sells)
		for i := range subs {
			subs[i] = f.submission(t, fief, fmt.Sprintf("%s-%d", fief, i), execution.SideSell, 3)
		}
		got, errs := f.submitAll(t, subs)
		noErr(t, "submitting", errors.Join(errs...))
		accepted := 0
		for i := range got {
			if got[i].State == execution.StateReserved {
				accepted++
			}
		}
		if accepted != 3 {
			t.Errorf("run %d: %d sells of 3 units were accepted out of 10 held, want 3", run, accepted)
		}
		f.get(t, fief)
	}
}

// TestRateLimitHoldsAcrossConcurrentIntents checks that intents judged at once
// count each other.
func TestRateLimitHoldsAcrossConcurrentIntents(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.sources.params[execution.RuleRateLimit][execution.ParamMaxIntents] = "4"
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	subs := make([]*executionapp.Submission, 20)
	for i := range subs {
		subs[i] = f.submission(t, "fief-1", fmt.Sprintf("buy-%d", i), execution.SideBuy, 1)
	}
	got, errs := f.submitAll(t, subs)
	states := map[execution.State]int{}
	for i := range got {
		if errs[i] != nil && !errors.Is(errs[i], executionapp.ErrRateLimited) {
			t.Errorf("submitting: %v", errs[i])
		}
		states[got[i].State]++
	}
	if states[execution.StateReserved] != 4 || states[execution.StateRejected] < 1 || states[execution.StateRejected] > executionapp.OverTries {
		t.Errorf("the intents are %v at a limit of 4, want 4 reserved and 1 to %d rejected", states, executionapp.OverTries)
	}
}

func TestKillRacingReservationsLeavesNoneOpen(t *testing.T) {
	t.Parallel()
	const runs, intents = 10, 30
	f := newLedgerFixture(t)
	for run := range runs {
		fief := fiefs.ID(fmt.Sprintf("fief-%d", run))
		f.open(t, fief, "5000", fiefs.ModeAutotrade)
		subs := make([]*executionapp.Submission, intents)
		for i := range subs {
			subs[i] = f.submission(t, fief, fmt.Sprintf("%s-%d", fief, i), execution.SideBuy, 1)
		}
		errs := make([]error, intents+1)
		atOnce(intents+1, func(i int) {
			if i == intents {
				_, errs[i] = f.replica().Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID)
				return
			}
			if _, err := f.ledger.Submit(t.Context(), subs[i]); !errors.Is(err, fiefs.ErrNotActive) && !errors.Is(err, fiefsapp.ErrKilled) {
				errs[i] = err
			}
		})
		noErr(t, "submitting or killing", errors.Join(errs...))
		r := f.get(t, fief)
		if r.Fief.State != fiefs.StateSuspended || !r.Fief.Budget.Usage().Reserved.IsZero() {
			t.Errorf("run %d: the fief is %s with %d reservations open, want it suspended with none", run, r.Fief.State, len(r.Fief.Budget.Reservations()))
		}
		if n := one[int](t, f, "SELECT count(*) FROM execution.intent WHERE fief_id = $1 AND state <> 'released'", string(fief)); n != 0 {
			t.Errorf("run %d: %d intents survived the kill", run, n)
		}
		noErr(t, "clearing", f.clear(t, fiefsapp.Scope{}, newApproval()))
	}
}

// TestNoFiefEscapesAKill races a kill of each scope against fiefs being activated,
// suspended ones being reapproved, and an intent for each of them: none is active
// or approved afterwards, and nothing is left reserved.
func TestNoFiefEscapesAKill(t *testing.T) {
	t.Parallel()
	const runs, each = 21, 10
	scopes := killScopes()
	f := newLedgerFixture(t)
	f.sources.cash, f.sources.accountCash["account-1"] = zloty(t, "10000000"), zloty(t, "10000000")
	for run := range runs {
		scope := scopes[run%len(scopes)]
		ids := make([]fiefs.ID, 2*each)
		for i := range ids {
			ids[i] = fiefs.ID(fmt.Sprintf("fief-%d-%d", run, i))
			if i < each {
				f.propose(t, ids[i], "5000")
				noErr(t, "approving", f.fiefs.ApproveWithRules(t.Context(), ids[i], terms(fiefs.ModeAutotrade), f.rules(t, func(*fiefs.RuleSpec) {})))
				continue
			}
			f.open(t, ids[i], "5000", fiefs.ModeAutotrade)
			_, err := f.ledger.Suspend(t.Context(), ids[i], fiefs.SuspensionReconciliation)
			noErr(t, "suspending", err)
		}
		errs := make([]error, len(ids)+1)
		atOnce(len(ids)+1, func(i int) {
			if i == len(ids) {
				_, errs[i] = f.replica().Kill(t.Context(), scope, ownerSessionID)
				return
			}
			errs[i] = f.activateAndSubmit(t, ids[i], i < each)
		})
		noErr(t, "killing, activating or submitting", errors.Join(errs...))
		if n := one[int](t, f, "SELECT count(*) FROM fiefs.fief WHERE state IN ('approved', 'active')"); n != 0 {
			t.Fatalf("run %d: %d fiefs are active or approved under a kill", run, n)
		}
		if n := one[int](t, f, "SELECT count(*) FROM fiefs.reservation WHERE released_at IS NULL"); n != 0 {
			t.Errorf("run %d: %d reservations are open under a kill", run, n)
		}
		noErr(t, "clearing", f.clear(t, scope, newApproval()))
	}
}

// activateAndSubmit activates an approved fief, or reapproves a suspended one,
// and submits an intent of it. A refusal by a kill is no error.
func (f *ledgerFixture) activateAndSubmit(t *testing.T, id fiefs.ID, approved bool) error {
	t.Helper()
	var err error
	if approved {
		err = f.fiefs.Activate(t.Context(), id)
	} else {
		_, err = f.ledger.Reapprove(t.Context(), id, &fiefs.Reactivation{Approval: newApproval()})
	}
	if err == nil {
		_, err = f.ledger.Submit(t.Context(), f.submission(t, id, string(id)+"-buy", execution.SideBuy, 1))
	}
	if errors.Is(err, fiefsapp.ErrKilled) || errors.Is(err, fiefs.ErrNotActive) || errors.Is(err, fiefs.ErrTransition) {
		return nil
	}
	return err //nolint:wrapcheck // the test reads the ledger's own error
}

func TestModeLoweredWhileIntentsReserveAppliesToAllOfThem(t *testing.T) {
	t.Parallel()
	const runs = 8
	for to, want := range map[fiefs.Mode]execution.State{
		fiefs.ModeApproveEach: execution.StateAwaitingApproval,
		fiefs.ModeDraftOnly:   execution.StateReleased,
	} {
		t.Run(string(to), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			for run := range runs {
				lowerWhileReserving(t, f, fiefs.ID(fmt.Sprintf("fief-%d", run)), to, want)
			}
		})
	}
}

// lowerWhileReserving opens a fief in autotrade mode, lowers its mode
// while 30 intents reserve, and checks that every intent stored is want.
func lowerWhileReserving(t *testing.T, f *ledgerFixture, fief fiefs.ID, to fiefs.Mode, want execution.State) {
	t.Helper()
	const intents = 30
	f.open(t, fief, "5000", fiefs.ModeAutotrade)
	subs := make([]*executionapp.Submission, intents)
	for i := range subs {
		subs[i] = f.submission(t, fief, fmt.Sprintf("%s-%d", fief, i), execution.SideBuy, 1)
	}
	errs := make([]error, intents+1)
	atOnce(intents+1, func(i int) {
		if i == intents {
			_, errs[i] = f.ledger.ChangeMode(t.Context(), fief, to, "")
			return
		}
		if _, err := f.ledger.Submit(t.Context(), subs[i]); !errors.Is(err, fiefs.ErrDraftOnly) {
			errs[i] = err
		}
	})
	noErr(t, "submitting or changing the mode", errors.Join(errs...))
	if n := one[int](t, f, "SELECT count(*) FROM execution.intent WHERE fief_id = $1 AND state <> $2", string(fief), string(want)); n != 0 {
		t.Errorf("%s: %d intents aren't %s after the mode was lowered to %s", fief, n, want, to)
	}
	f.get(t, fief)
}

// TestNoIntentIsLeftWaitingOutsideManual races a move out of manual against
// intents being submitted: either the move is refused because one waits, or the
// fief has moved and none does.
func TestNoIntentIsLeftWaitingOutsideManual(t *testing.T) {
	t.Parallel()
	const runs, intents = 20, 6
	f := newLedgerFixture(t)
	for run := range runs {
		fief := fiefs.ID(fmt.Sprintf("fief-%d", run))
		f.open(t, fief, "5000", fiefs.ModeManual)
		errs := make([]error, intents+1)
		atOnce(intents+1, func(i int) {
			if i == intents {
				_, errs[i] = f.ledger.ChangeMode(t.Context(), fief, fiefs.ModeDraftOnly, "")
				return
			}
			if _, err := f.ledger.Submit(t.Context(), f.submission(t, fief, fmt.Sprintf("%s-%d", fief, i), execution.SideBuy, 1)); !errors.Is(err, fiefs.ErrDraftOnly) {
				errs[i] = err
			}
		})
		refused := errors.Is(errs[intents], execution.ErrIntentWaits)
		if refused {
			errs[intents] = nil
		}
		noErr(t, "submitting or leaving manual", errors.Join(errs...))
		waiting := one[int](t, f, "SELECT count(*) FROM execution.intent WHERE fief_id = $1 AND state = 'awaiting_approval'", string(fief))
		if mode := f.get(t, fief).Fief.Mode; (mode == fiefs.ModeManual) != refused || (!refused && waiting != 0) {
			t.Errorf("run %d: the fief is in %s with %d intents waiting", run, mode, waiting)
		}
	}
}

// TestFillRacingACancelIsBookedOnce races an order's fill, reported five times,
// with the confirmation that the rest of it is cancelled, reported twice.
func TestFillRacingACancelIsBookedOnce(t *testing.T) {
	t.Parallel()
	const runs, reports = 20, 7
	f := newLedgerFixture(t)
	for run := range runs {
		fief := fiefs.ID(fmt.Sprintf("fief-%d", run))
		f.open(t, fief, "5000", fiefs.ModeAutotrade)
		i := f.place(t, fief, fmt.Sprintf("%s-buy", fief), execution.SideBuy, 10)
		fill := f.fillOf(t, fmt.Sprintf("exec-%d", run), 4)
		errs, first := make([]error, reports), make([]bool, reports)
		atOnce(reports, func(n int) {
			if n < 2 {
				_, errs[n] = f.ledger.ConfirmCancel(t.Context(), i, cancelOf(execution.EventCancel, 4))
				return
			}
			booked, err := f.fill(t, i, fill)
			errs[n], first[n] = err, err == nil && !booked.Repeated
		})
		noErr(t, "filling or cancelling", errors.Join(errs...))
		if n := len(slices.DeleteFunc(first, func(b bool) bool { return !b })); n != 1 {
			t.Errorf("run %d: the fill was booked %d times", run, n)
		}
		_, err := f.ledger.Settle(t.Context(), i)
		noErr(t, "settling", err)
		if got := f.usage(t, fief); got != "0 400 0.4 1" {
			t.Errorf("run %d: usage is %s, want the cost of 4 units, their share of the exit-fee reserve and the fee of 1 as a shortfall", run, got)
		}
		if s := f.get(t, fief).Fief.State; s != fiefs.StateActive {
			t.Errorf("run %d: the fief is %s, want active: nothing breached", run, s)
		}
	}
}

func TestConcurrentApprovalsNeverLeaseMoreThanTheSleevesCash(t *testing.T) {
	t.Parallel()
	const runs, proposals = 10, 6
	f := newLedgerFixture(t)
	f.sources.cash = zloty(t, "8000")
	for run := range runs {
		ids := make([]fiefs.ID, proposals)
		for i := range ids {
			ids[i] = fiefs.ID(fmt.Sprintf("fief-%d-%d", run, i))
			f.propose(t, ids[i], "5000")
		}
		errs := make([]error, proposals)
		atOnce(proposals, func(i int) {
			errs[i] = f.fiefs.Approve(t.Context(), ids[i], terms(fiefs.ModeManual))
		})
		approved := 0
		for i, err := range errs {
			switch {
			case err == nil:
				approved++
				noErr(t, "expiring", f.fiefs.Expire(t.Context(), ids[i]))
			case !errors.Is(err, fiefsapp.ErrSleeveCash):
				t.Errorf("run %d: %v, want ErrSleeveCash", run, err)
			}
		}
		if approved != 1 {
			t.Errorf("run %d: %d leases of 5,000 PLN were approved out of 8,000 PLN, want 1", run, approved)
		}
	}
}

// TestRetriedFillRacingTheBookingCallIsBookedOnce reports a kept fill again while
// its rows are repaired and the kept fills are booked, all at once: it is booked
// once, whichever comes first, and nothing is left to book.
func TestRetriedFillRacingTheBookingCallIsBookedOnce(t *testing.T) {
	t.Parallel()
	const runs = 15
	for run := range runs {
		t.Run(fmt.Sprintf("run %d", run), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			order := f.openWithOrder(t)
			f.exec(t, damages()["the fief's totals"].do...)
			fill := f.fillOf(t, "exec-2", 1)
			if run%2 == 0 {
				_, err := f.ledger.Fill(t.Context(), "buy-1", order, fill)
				noErr(t, "filling", err)
			}
			noErr(t, "filling, booking or repairing", f.retryWhileRepaired(t, order, fill))
			_, err := f.ledger.BookKept(t.Context(), "fief-1")
			noErr(t, "booking what is left", err)
			if n := f.fillEvents(t, "fill.booked", fill.ID); n != 1 {
				t.Errorf("the fill was booked %d times, want once", n)
			}
			if got := f.usage(t, "fief-1"); got != "299.6 300 1.4 3" {
				t.Errorf("usage is %s, want three units held and three reserved", got)
			}
			if left, err := f.ledger.BookKept(t.Context(), "fief-1"); len(left) != 0 || err != nil {
				t.Errorf("%d fills are left to book: %v", len(left), err)
			}
		})
	}
}

// retryWhileRepaired repairs the fief's totals while the fill is reported and the
// kept fills are booked several times, all at once. That the fief is still
// damaged when they are is no error.
func (f *ledgerFixture) retryWhileRepaired(t *testing.T, order *execution.Order, fill *execution.Fill) error {
	t.Helper()
	const retries, calls = 8, 4
	errs := make([]error, retries+calls+1)
	atOnce(len(errs), func(i int) {
		switch {
		case i < retries:
			_, errs[i] = f.ledger.Fill(t.Context(), "buy-1", order, fill)
		case i < retries+calls:
			if _, err := f.ledger.BookKept(t.Context(), "fief-1"); !errors.Is(err, fiefsapp.ErrCorrupt) {
				errs[i] = err
			}
		default:
			_, errs[i] = f.pool.Exec(t.Context(), damages()["the fief's totals"].undo[0])
		}
	})
	return errors.Join(errs...)
}
