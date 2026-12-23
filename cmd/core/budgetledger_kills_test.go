package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// killScopes are the three scopes of D-245 that the fixture's fiefs are in.
func killScopes() []fiefsapp.Scope {
	return []fiefsapp.Scope{{}, {Sleeve: "sleeve-1"}, {Agent: "agent-1"}}
}

// kindOf names a scope's kind.
func kindOf(s fiefsapp.Scope) string { return string(s.Kind()) }

// authority is a change that gives a fief authority.
type authority struct {
	// before takes a fief to where the change can be made, and do makes it.
	before func(t *testing.T, f *ledgerFixture)
	do     func(ctx context.Context, t *testing.T, f *ledgerFixture) error
	// event is the last event of the change.
	event string
}

// authorities are the changes a kill refuses, by name. Each is of fief-1.
func authorities() map[string]authority {
	open := func(t *testing.T, f *ledgerFixture) { t.Helper(); f.open(t, "fief-1", "5000", fiefs.ModeAutotrade) }
	return map[string]authority{
		"approve": {
			event: "fief.approve", before: func(t *testing.T, f *ledgerFixture) { t.Helper(); f.propose(t, "fief-1", "5000") },
			do: func(ctx context.Context, _ *testing.T, f *ledgerFixture) error {
				return f.fiefs.Approve(ctx, "fief-1", terms(fiefs.ModeAutotrade))
			},
		},
		"activate": {
			event: "fief.activate", before: func(t *testing.T, f *ledgerFixture) {
				t.Helper()
				f.propose(t, "fief-1", "5000")
				noErr(t, "approving", f.fiefs.Approve(t.Context(), "fief-1", terms(fiefs.ModeAutotrade)))
			},
			do: func(ctx context.Context, _ *testing.T, f *ledgerFixture) error {
				return f.fiefs.Activate(ctx, "fief-1")
			},
		},
		"reapprove": {
			event: "fief.reapprove", before: func(t *testing.T, f *ledgerFixture) {
				t.Helper()
				open(t, f)
				_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
				noErr(t, "suspending", err)
			},
			do: func(ctx context.Context, _ *testing.T, f *ledgerFixture) error {
				_, err := f.ledger.Reapprove(ctx, "fief-1", &fiefs.Reactivation{Account: fiefs.ConnectionTrading, Approval: ownerApproval})
				return err //nolint:wrapcheck // the test reads the use case's own error
			},
		},
		"submit": {
			event: "intent.reserved", before: open,
			do: func(ctx context.Context, t *testing.T, f *ledgerFixture) error {
				t.Helper()
				_, err := f.ledger.Submit(ctx, f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1))
				return err //nolint:wrapcheck // the test reads the use case's own error
			},
		},
		"route": {
			event: "intent.routed", before: func(t *testing.T, f *ledgerFixture) {
				t.Helper()
				open(t, f)
				f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
			},
			do: func(ctx context.Context, _ *testing.T, f *ledgerFixture) error {
				_, err := f.ledger.Route(ctx, "buy-1")
				return err //nolint:wrapcheck // the test reads the use case's own error
			},
		},
	}
}

// TestKillAndAuthorityWaitForEachOther holds a change that gives a fief authority
// open at its last event while a kill of each scope begins, and the kill open
// while the change begins. The second waits for the first, so a change that went
// through is found by the kill, and one that comes after it is refused: also an
// approval under way when the kill began (D-275). Which of the two is first is
// fixed, so without the lock of a scope both cases of it fail.
func TestKillAndAuthorityWaitForEachOther(t *testing.T) {
	t.Parallel()
	for _, scope := range killScopes() {
		for name, tt := range authorities() {
			t.Run(kindOf(scope)+"/"+name+" first", func(t *testing.T) {
				t.Parallel()
				f := newLedgerFixture(t)
				tt.before(t, f)
				var kill error
				err := f.holding(t, tt.event, func(ctx context.Context) error { return tt.do(ctx, t, f) },
					func(ctx context.Context) { _, kill = f.ledger.Kill(ctx, scope) })
				noErr(t, name+" before the kill", err)
				noErr(t, "killing", kill)
				f.wantKilled(t)
			})
			t.Run(kindOf(scope)+"/kill before "+name, func(t *testing.T) {
				t.Parallel()
				f := newLedgerFixture(t)
				tt.before(t, f)
				var late error
				err := f.holding(t, "kill.stands", func(ctx context.Context) error {
					_, err := f.ledger.Kill(ctx, scope)
					return err //nolint:wrapcheck // the test reads the use case's own error
				}, func(ctx context.Context) { late = tt.do(ctx, t, f) })
				noErr(t, "killing", err)
				// The kill has suspended the fief or voided its approval too by then.
				if !errors.Is(late, fiefsapp.ErrKilled) && !errors.Is(late, fiefs.ErrNotActive) && !errors.Is(late, fiefs.ErrTransition) {
					t.Errorf("%s while the kill began: %v, want it refused", name, late)
				}
				f.wantKilled(t)
			})
		}
	}
}

// holding runs first and, once it is about to store the event named, second,
// which has to wait for first's transaction to end: only when it does, or when it
// is done without waiting, is first let go on. It returns first's error.
func (f *ledgerFixture) holding(t *testing.T, event string, first func(context.Context) error, second func(context.Context)) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	reached, release := make(chan struct{}), make(chan struct{})
	held := false
	f.outbox.before = func(kind string) {
		// Only first has got here while it is false: second starts once it is true.
		if held || kind != event {
			return
		}
		held = true
		close(reached)
		<-release
	}
	done := make(chan error, 1)
	go func() { done <- first(ctx) }()
	select {
	case <-reached:
	case err := <-done:
		t.Fatalf("%s was never reached: %v", event, err)
	}
	after := make(chan struct{})
	go func() { defer close(after); second(ctx) }()
	if !f.waits(ctx, t, after) {
		t.Errorf("a change went through while %s was still open", event)
	}
	close(release)
	err := <-done
	<-after
	return err
}

// waits says whether a statement waits for an advisory lock before done is closed.
func (f *ledgerFixture) waits(ctx context.Context, t *testing.T, done <-chan struct{}) bool {
	t.Helper()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-done:
			return false
		case <-ctx.Done():
			t.Error("nothing waited and nothing ended in time")
			return false
		case <-tick.C:
			var waiting bool
			err := f.pool.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_locks WHERE locktype = 'advisory' AND NOT granted
				AND database = (SELECT oid FROM pg_database WHERE datname = current_database()))`).Scan(&waiting)
			if err != nil {
				t.Errorf("reading the locks: %v", err)
			}
			if waiting || err != nil {
				return waiting
			}
		}
	}
}

// wantKilled checks that fief-1 isn't active or approved, and that no intent of it waits to
// be routed.
func (f *ledgerFixture) wantKilled(t *testing.T) {
	t.Helper()
	if got := f.get(t, "fief-1").Fief.State; got == fiefs.StateActive || got == fiefs.StateApproved {
		t.Errorf("the fief is %s under a kill", got)
	}
	if n := one[int](t, f, "SELECT count(*) FROM execution.intent WHERE state IN ('reserved', 'awaiting_approval')"); n != 0 {
		t.Errorf("%d intents wait under a kill", n)
	}
}

// TestKillStandsUntilTheOwnerClearsIt checks at each scope that nothing in it
// gets authority and its agent isn't woken while the kill stands, that another
// agent's fief of another sleeve is held up by the global one alone, and that
// clearing gives no authority back (D-275).
func TestKillStandsUntilTheOwnerClearsIt(t *testing.T) {
	t.Parallel()
	for _, scope := range killScopes() {
		t.Run(kindOf(scope), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.proposeOf(t, "other", "agent-2", "sleeve-2")
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			f.propose(t, "fief-2", "5000")
			for range 2 {
				_, err := f.ledger.Kill(t.Context(), scope)
				noErr(t, "killing", err)
			}
			for name, err := range map[string]error{
				"submitting": authorities()["submit"].do(t.Context(), t, f), "reapproving": authorities()["reapprove"].do(t.Context(), t, f),
				"approving": f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade)), "waking": f.fiefs.CheckWake(t.Context(), "agent-1"),
			} {
				if !errors.Is(err, fiefsapp.ErrKilled) {
					t.Errorf("%s under a kill: %v, want ErrKilled", name, err)
				}
			}
			want := scope == (fiefsapp.Scope{})
			woken, approved := f.fiefs.CheckWake(t.Context(), "agent-2"), f.fiefs.Approve(t.Context(), "other", terms(fiefs.ModeAutotrade))
			if errors.Is(woken, fiefsapp.ErrKilled) != want || errors.Is(approved, fiefsapp.ErrKilled) != want {
				t.Errorf("out of the scope, waking: %v, approving: %v, want them refused: %t", woken, approved, want)
			}
			f.wantClearedForGood(t, scope)
		})
	}
}

// wantClearedForGood clears the kill of scope, twice, and checks that it needs the
// owner, that fief-1 stays suspended until it is reapproved, and the events.
func (f *ledgerFixture) wantClearedForGood(t *testing.T, scope fiefsapp.Scope) {
	t.Helper()
	if err := f.ledger.ClearKill(t.Context(), scope, ""); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("clearing without the owner: %v, want ErrApprovalNeeded", err)
	}
	for range 2 {
		noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, ownerApproval))
	}
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateSuspended {
		t.Errorf("clearing left the fief %s, want it suspended", got)
	}
	noErr(t, "waking after it", f.fiefs.CheckWake(t.Context(), "agent-1"))
	noErr(t, "approving after it", f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade)))
	noErr(t, "reapproving after it", authorities()["reapprove"].do(t.Context(), t, f))
	noErr(t, "submitting after it", authorities()["submit"].do(t.Context(), t, f))
	if diff := cmp.Diff([]string{"kill.stands", "kill.cleared"}, f.events(t, "")); diff != "" {
		t.Errorf("events of the kill (-want +got):\n%s", diff)
	}
	if n := one[int](t, f, `SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' LIKE 'kill.%'
		AND args->'event'->'Scope'->>'Agent' = $1 AND args->'event'->'Scope'->>'Sleeve' = $2`, string(scope.Agent), string(scope.Sleeve)); n != 2 {
		t.Errorf("%d events name the kill's scope, want 2", n)
	}
}

// proposeOf proposes a fief of 5,000 PLN for the agent, of the sleeve.
func (f *ledgerFixture) proposeOf(t *testing.T, id fiefs.ID, agent fiefsapp.AgentID, sleeve fiefsapp.SleeveID) {
	t.Helper()
	l, err := fiefs.NewLease(zloty(t, "5000"))
	noErr(t, "the lease", err)
	noErr(t, "proposing", f.fiefs.Propose(t.Context(), &fiefsapp.Proposal{ID: id, Agent: agent, Sleeve: sleeve, Thesis: "thesis-1", Lease: l}))
}

// TestOverlappingKillsAreIndependent lets the three kills stand over one fief and
// clears them one by one: only the last gives way to a reapproval. A scope of an
// agent and a sleeve at once is none.
func TestOverlappingKillsAreIndependent(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	for _, scope := range killScopes() {
		_, err := f.ledger.Kill(t.Context(), scope)
		noErr(t, "killing", err)
	}
	reapprove := authorities()["reapprove"].do
	for _, scope := range killScopes() {
		if err := reapprove(t.Context(), t, f); !errors.Is(err, fiefsapp.ErrKilled) {
			t.Errorf("reapproving with the %s kill standing: %v, want ErrKilled", kindOf(scope), err)
		}
		if err := f.fiefs.CheckWake(t.Context(), "agent-1"); !errors.Is(err, fiefsapp.ErrKilled) {
			t.Errorf("waking with the %s kill standing: %v, want ErrKilled", kindOf(scope), err)
		}
		noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, ownerApproval))
	}
	noErr(t, "reapproving with none left", reapprove(t.Context(), t, f))
	both := fiefsapp.Scope{Agent: "agent-1", Sleeve: "sleeve-1"}
	_, killed := f.ledger.Kill(t.Context(), both)
	if cleared := f.ledger.ClearKill(t.Context(), both, ownerApproval); !errors.Is(killed, fiefsapp.ErrInvalidScope) || !errors.Is(cleared, fiefsapp.ErrInvalidScope) {
		t.Errorf("a kill of an agent and a sleeve: %v, clearing it: %v, want ErrInvalidScope", killed, cleared)
	}
}

// TestOwnersSaleWorksUnderAKill checks at each scope that the owner's sell-all of
// a killed fief is routed, accepted, filled and settled (D-245, D-271).
func TestOwnersSaleWorksUnderAKill(t *testing.T) {
	t.Parallel()
	for _, scope := range killScopes() {
		t.Run(kindOf(scope), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			f.buy(t, "fief-1", "buy-1", 2)
			_, err := f.ledger.Kill(t.Context(), scope)
			noErr(t, "killing", err)
			for _, i := range f.sellAll(t, 1) {
				_, err = f.ledger.Accept(t.Context(), i.ID, orderOf(&i))
				noErr(t, "accepting the sale", err)
				fill := f.fillOf(t, "exec-sale", 2)
				fill.Price = i.Limit
				_, err = f.fill(t, i.ID, fill)
				noErr(t, "filling the sale", err)
				_, err = f.ledger.Settle(t.Context(), i.ID)
				noErr(t, "settling the sale", err)
			}
			if r := f.get(t, "fief-1"); len(r.Lots) != 0 || r.Fief.State != fiefs.StateSuspended {
				t.Errorf("after the sale the fief is %s with %d lots, want it suspended with none", r.Fief.State, len(r.Lots))
			}
		})
	}
}

// TestFailedKillLeavesNoAuthority makes each half of a kill of each scope fail:
// one that couldn't suspend a fief stands and can't be cleared before it did, and
// one that couldn't be stored has suspended the fief all the same.
func TestFailedKillLeavesNoAuthority(t *testing.T) {
	t.Parallel()
	for _, scope := range killScopes() {
		t.Run(kindOf(scope), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			waiting := f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
			kill := func(fails string) {
				t.Helper()
				f.outbox.fails = fails
				if _, err := f.ledger.Kill(t.Context(), scope); !errors.Is(err, errOutboxDown) {
					t.Errorf("killing without %s: %v, want errOutboxDown", fails, err)
				}
				f.outbox.fails = ""
			}
			kill("fief.suspend")
			if _, err := f.ledger.Route(t.Context(), waiting.ID); !errors.Is(err, fiefsapp.ErrKilled) {
				t.Errorf("routing in a fief the kill missed: %v, want ErrKilled", err)
			}
			if err := f.ledger.ClearKill(t.Context(), scope, ownerApproval); !errors.Is(err, fiefsapp.ErrFiefActive) {
				t.Errorf("clearing with a fief active: %v, want ErrFiefActive", err)
			}
			_, err := f.ledger.Kill(t.Context(), scope)
			noErr(t, "killing again", err)
			noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, ownerApproval))
			noErr(t, "reapproving", authorities()["reapprove"].do(t.Context(), t, f))
			kill("kill.stands")
			if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateSuspended {
				t.Errorf("a kill that couldn't be stored left the fief %s, want it suspended", got)
			}
		})
	}
}

// TestKillListsEveryOpenOrder damages in turn each kind of row a kill reads: its
// outcome has the orders the broker may still fill, whether or not it could
// suspend the fief, and says when it can't tell them all (D-245).
func TestKillListsEveryOpenOrder(t *testing.T) {
	t.Parallel()
	working := executionapp.OpenOrder{Intent: "buy-1", Broker: "order-buy-1", Account: "account-1"}
	onItsWay := executionapp.OpenOrder{Intent: "buy-2"}
	both := executionapp.OpenOrders{Cancel: []executionapp.OpenOrder{working, onItsWay}}
	nameless := working
	nameless.Broker = ""
	type row struct {
		do     []string
		want   executionapp.OpenOrders
		missed bool
	}
	tests := map[string]row{
		"nothing": {want: both},
		"the order's name": {
			do:   []string{"UPDATE execution.broker_order SET broker_order_id = '' WHERE intent_id = 'buy-1'"},
			want: executionapp.OpenOrders{Cancel: []executionapp.OpenOrder{onItsWay}, NotListed: []executionapp.OpenOrder{nameless}},
		},
		"every order": {
			do:   []string{"ALTER TABLE execution.broker_order RENAME TO gone"},
			want: executionapp.OpenOrders{NotListed: []executionapp.OpenOrder{{}}}, missed: true,
		},
	}
	for name, d := range damages() {
		// The history's damage, and a fill numbered wrong, let a fief be suspended.
		tests[name] = row{do: d.do, want: both, missed: name != "the history, so that it takes no breach" && name != "the order's fills, so that it takes no more"}
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.openWithOrder(t)
			f.route(t, "fief-1", "buy-2", execution.SideBuy, 1)
			f.exec(t, tt.do...)
			out, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"})
			if (err != nil) != tt.missed {
				t.Errorf("killing: %v, want it to miss the fief: %t", err, tt.missed)
			}
			if diff := cmp.Diff(tt.want, out["fief-1"].OpenOrders); diff != "" {
				t.Errorf("the open orders (-want +got):\n%s", diff)
			}
			if got := out["fief-1"].Fief; (got == fiefs.StateSuspended) == tt.missed {
				t.Errorf("the fief is said to be %q, missed: %t", got, tt.missed)
			}
		})
	}
}
