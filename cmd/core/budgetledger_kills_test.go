package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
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
				noErr(t, "approving", f.fiefs.ApproveWithRules(t.Context(), "fief-1", terms(fiefs.ModeAutotrade), f.rules(t, func(*fiefs.RuleSpec) {})))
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
				_, err := f.ledger.Reapprove(ctx, "fief-1", &fiefs.Reactivation{Approval: newApproval()})
				return err //nolint:wrapcheck // the test reads the use case's own error
			},
		},
		"submit": {
			event: "intent.reserved", before: open,
			do: func(ctx context.Context, t *testing.T, f *ledgerFixture) error {
				t.Helper()
				_, err := f.ledger.Submit(ctx, f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1)) //nolint:contextcheck // the test's own context is as good
				return err                                                                               //nolint:wrapcheck // the test reads the use case's own error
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

// newest returns the newest kill of the scope that stands, or none.
func (f *ledgerFixture) newest(t *testing.T, scope fiefsapp.Scope) fiefsapp.StandingKill {
	t.Helper()
	kills, err := f.fiefs.Kills(t.Context())
	noErr(t, "listing the kills", err)
	var out fiefsapp.StandingKill
	for _, k := range kills {
		if k.Scope == scope {
			out = k
		}
	}
	return out
}

// clear clears the kill of the scope that the owner sees now.
func (f *ledgerFixture) clear(t *testing.T, scope fiefsapp.Scope, by fiefs.Approval) error {
	t.Helper()
	return f.ledger.ClearKill(t.Context(), scope, f.newest(t, scope).ID, by) //nolint:wrapcheck // the test reads the ledger's own error
}

// replica returns the budget ledger as another replica of the core has it, over the
// same stores.
func (f *ledgerFixture) replica() *executionapp.BudgetLedger {
	return executionapp.New(f.store, executionpg.New(joined(f.pool)), f.sources, f.fiefs, f.sources, f.outbox)
}

// resume goes on in another replica with the kills that are unfinished, as the gateway
// will.
func (f *ledgerFixture) resume(ctx context.Context) error {
	return f.replica().ResumeKills(ctx, func(fiefs.ID, executionapp.Outcome) {}) //nolint:wrapcheck // the test reads the ledger's own error
}

// TestKillAndAuthorityMeet holds a change that gives a fief authority open at its
// last event while a kill of each scope begins: the kill is recorded, waits for
// the change and stops what it gave. And it tries the change once the kill is
// recorded and before any fief is stopped: the change is refused by the kill's
// record alone, an intent being taken or routed too (D-245, D-275).
func TestKillAndAuthorityMeet(t *testing.T) {
	t.Parallel()
	for _, scope := range killScopes() {
		for name, tt := range authorities() {
			t.Run(kindOf(scope)+"/"+name+" first", func(t *testing.T) {
				t.Parallel()
				tt.wantStoppedAfter(t, scope)
			})
			t.Run(kindOf(scope)+"/kill before "+name, func(t *testing.T) {
				t.Parallel()
				tt.wantRefusedByTheRecord(t, scope)
			})
		}
	}
}

// wantStoppedAfter makes the change while a kill begins, which waits for it.
func (a *authority) wantStoppedAfter(t *testing.T, scope fiefsapp.Scope) {
	t.Helper()
	f := newLedgerFixture(t)
	a.before(t, f)
	var kill error
	err := f.holding(t, a.event, func(ctx context.Context) error { return a.do(ctx, t, f) }, func(ctx context.Context) {
		if _, kill = f.ledger.Kill(ctx, scope, ownerSessionID); kill != nil {
			// A slow machine held the change longer than the kill waits.
			kill = f.resume(ctx)
		}
	})
	noErr(t, "the change before the kill", err)
	noErr(t, "killing", kill)
	f.wantKilled(t)
}

// wantRefusedByTheRecord tries the change once the kill is recorded.
func (a *authority) wantRefusedByTheRecord(t *testing.T, scope fiefsapp.Scope) {
	t.Helper()
	f := newLedgerFixture(t)
	a.before(t, f)
	before := f.get(t, "fief-1").Fief.State
	f.outbox.before = func(kind string) {
		if kind != "kill.stands" {
			return
		}
		if err := a.do(t.Context(), t, f); !errors.Is(err, fiefsapp.ErrKilled) {
			t.Errorf("the change once the kill was recorded: %v, want ErrKilled", err)
		}
		if got := f.get(t, "fief-1").Fief.State; got != before {
			t.Errorf("the fief is %s already, so its state may have refused it", got)
		}
	}
	_, err := f.ledger.Kill(t.Context(), scope, ownerSessionID)
	noErr(t, "killing", err)
	f.wantKilled(t)
}

// patience is how long holding holds its first change.
type patience int

const untilDone patience = 1

// holding runs first and, once it is about to store the event named, second,
// which has to wait for first's transaction to end: only when it does, or when it
// is done without waiting, is first let go on. With untilDone it is only once
// second is done, which gives up waiting. It returns first's error.
func (f *ledgerFixture) holding(t *testing.T, event string, first func(context.Context) error, second func(context.Context), how ...patience) error {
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
	if slices.Contains(how, untilDone) {
		<-after
	} else if !f.waits(ctx, t, after) {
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
				_, err := f.ledger.Kill(t.Context(), scope, ownerSessionID)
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
	if err := f.clear(t, scope, ""); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("clearing without the owner: %v, want ErrApprovalNeeded", err)
	}
	seen, by := f.newest(t, scope).ID, newApproval()
	for range 2 {
		noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, seen, by))
	}
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateSuspended {
		t.Errorf("clearing left the fief %s, want it suspended", got)
	}
	noErr(t, "waking after it", f.fiefs.CheckWake(t.Context(), "agent-1"))
	noErr(t, "approving after it", f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade)))
	noErr(t, "reapproving after it", authorities()["reapprove"].do(t.Context(), t, f))
	noErr(t, "submitting after it", authorities()["submit"].do(t.Context(), t, f))
	if diff := cmp.Diff([]string{"kill.recorded", "kill.stands", "kill.recorded", "kill.stands", "kill.cleared"}, f.events(t, "")); diff != "" {
		t.Errorf("events of the kill (-want +got):\n%s", diff)
	}
	if n := one[int](t, f, `SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' LIKE 'kill.%'
		AND args->'event'->'Scope'->>'Agent' = $1 AND args->'event'->'Scope'->>'Sleeve' = $2`, string(scope.Agent), string(scope.Sleeve)); n != 5 {
		t.Errorf("%d events name the kill's scope, want 5", n)
	}
}

// proposeOf proposes a fief of 5,000 PLN for the agent, of the sleeve.
func (f *ledgerFixture) proposeOf(t *testing.T, id fiefs.ID, agent fiefsapp.AgentID, sleeve fiefsapp.SleeveID) {
	t.Helper()
	l, err := fiefs.NewLease(zloty(t, "5000"))
	noErr(t, "the lease", err)
	noErr(t, "proposing", f.fiefs.Propose(t.Context(), &fiefsapp.Proposal{ID: id, Agent: agent, Sleeve: sleeve, Thesis: fiefThesis, Lease: l}))
}

// TestOverlappingKillsAreIndependent lets the three kills stand over one fief and
// clears them one by one: only the last gives way to a reapproval. A scope of an
// agent and a sleeve at once is none.
func TestOverlappingKillsAreIndependent(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	for _, scope := range killScopes() {
		_, err := f.ledger.Kill(t.Context(), scope, ownerSessionID)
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
		noErr(t, "clearing", f.clear(t, scope, newApproval()))
	}
	noErr(t, "reapproving with none left", reapprove(t.Context(), t, f))
	both := fiefsapp.Scope{Agent: "agent-1", Sleeve: "sleeve-1"}
	_, killed := f.ledger.Kill(t.Context(), both, ownerSessionID)
	if cleared := f.clear(t, both, newApproval()); !errors.Is(killed, fiefsapp.ErrInvalidScope) || !errors.Is(cleared, fiefsapp.ErrInvalidScope) {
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
			_, err := f.ledger.Kill(t.Context(), scope, ownerSessionID)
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

// TestFailedKillLeavesNoAuthority makes each part of a kill of each scope fail: one
// that couldn't suspend a fief, or whose own event couldn't be stored, stands, and
// can't be cleared before it is resumed, and one that couldn't be recorded has
// suspended the fief all the same.
func TestFailedKillLeavesNoAuthority(t *testing.T) {
	t.Parallel()
	for _, scope := range killScopes() {
		t.Run(kindOf(scope), func(t *testing.T) {
			t.Parallel()
			newLedgerFixture(t).wantNoneAfterFailures(t, scope)
		})
	}
}

// wantNoneAfterFailures makes the parts of a kill of the scope fail in turn.
func (f *ledgerFixture) wantNoneAfterFailures(t *testing.T, scope fiefsapp.Scope) {
	t.Helper()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	waiting := f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	kill := func(fails string) {
		t.Helper()
		f.outbox.fails = fails
		if _, err := f.ledger.Kill(t.Context(), scope, ownerSessionID); !errors.Is(err, errOutboxDown) {
			t.Errorf("killing without %s: %v, want errOutboxDown", fails, err)
		}
		f.outbox.fails = ""
		f.wantUnfinished(t, scope)
	}
	kill("fief.suspend")
	if _, err := f.ledger.Route(t.Context(), waiting.ID); !errors.Is(err, fiefsapp.ErrKilled) {
		t.Errorf("routing in a fief the kill missed: %v, want ErrKilled", err)
	}
	f.resumeAndReapprove(t, scope)
	kill("kill.stands")
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateSuspended || f.newest(t, scope).Told {
		t.Errorf("a kill whose event couldn't be stored left the fief %s, want it suspended and the kill not told", got)
	}
	f.resumeAndReapprove(t, scope)
	f.exec(t, "ALTER TABLE fiefs.kill ADD CONSTRAINT none CHECK (scope = 'none') NOT VALID")
	if out, err := f.ledger.Kill(t.Context(), scope, ownerSessionID); err == nil || out["fief-1"].Fief != fiefs.StateSuspended {
		t.Errorf("a kill that couldn't be recorded: %v, and left %+v, want an error and the fief suspended", err, out["fief-1"])
	}
}

// resumeAndReapprove finishes the scope's kill, clears it and reapproves fief-1.
func (f *ledgerFixture) resumeAndReapprove(t *testing.T, scope fiefsapp.Scope) {
	t.Helper()
	noErr(t, "resuming", f.resume(t.Context()))
	noErr(t, "clearing", f.clear(t, scope, newApproval()))
	noErr(t, "reapproving", authorities()["reapprove"].do(t.Context(), t, f))
}

// TestKillListsEveryOpenOrder damages in turn each kind of row a kill reads: the
// fief is suspended all the same, and the outcome has the orders the broker may
// still fill, or says that it can't tell them all (D-245).
func TestKillListsEveryOpenOrder(t *testing.T) {
	t.Parallel()
	working := executionapp.OpenOrder{Intent: "buy-1", Broker: "order-buy-1", Account: "account-1"}
	onItsWay := executionapp.OpenOrder{Intent: "buy-2"}
	both := executionapp.OpenOrders{Cancel: []executionapp.OpenOrder{working, onItsWay}}
	nameless := working
	nameless.Broker = ""
	type row struct {
		do   []string
		want executionapp.OpenOrders
	}
	tests := map[string]row{
		"nothing": {want: both},
		"the order's name": {
			do:   []string{"UPDATE execution.broker_order SET broker_order_id = '' WHERE intent_id = 'buy-1'"},
			want: executionapp.OpenOrders{Cancel: []executionapp.OpenOrder{onItsWay}, NotListed: []executionapp.OpenOrder{nameless}},
		},
		"every order": {
			do:   []string{"ALTER TABLE execution.broker_order RENAME TO gone"},
			want: executionapp.OpenOrders{NotListed: []executionapp.OpenOrder{{}}},
		},
	}
	sale := executionapp.OpenOrders{Cancel: both.Cancel[:1:1], Sales: []executionapp.OpenOrder{onItsWay}}
	tests["an order of the owner's sale"] = row{do: []string{"UPDATE execution.intent SET origin = 'sell_all', install_uid = NULL WHERE intent_id = 'buy-2'"}, want: sale}
	for name, d := range damages() {
		tests[name] = row{do: d.do, want: both}
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.openWithOrder(t)
			f.route(t, "fief-1", "buy-2", execution.SideBuy, 1)
			f.byHand = true
			f.exec(t, tt.do...)
			out, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
			noErr(t, "killing", err)
			if diff := cmp.Diff(tt.want, out["fief-1"].OpenOrders); diff != "" {
				t.Errorf("the open orders (-want +got):\n%s", diff)
			}
			stored := one[string](t, f, "SELECT state || ' ' || suspension FROM fiefs.fief")
			if got := out["fief-1"].Fief; got != fiefs.StateSuspended || stored != "suspended kill" {
				t.Errorf("the fief is said to be %q and stored as %q, want it suspended by the kill", got, stored)
			}
		})
	}
}
