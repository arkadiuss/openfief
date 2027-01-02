package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// namesOfFief are those of the fief of the events below.
func namesOfFief() *fiefsapp.Names {
	return &fiefsapp.Names{Agent: "agent-1", Thesis: fiefThesis, Version: fiefs.ThesisVersion{Number: 2, SHA256: strings.Repeat("a", 64)}}
}

// eventOf returns an event of kind with what the use cases put in one of its subject.
func eventOf(kind fiefsapp.EventKind) *fiefsapp.Event {
	e := &fiefsapp.Event{Kind: kind, At: time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC), Fief: "fief-1"}
	switch subject, _, _ := strings.Cut(string(kind), "."); subject {
	case "intent":
		e.Intent, e.Policy, e.Approval = "buy-1", "rules-1", "00000000000000a2"
	case "order", "placement":
		e.Intent, e.Account = "buy-1", "account-1"
	case "fill", "by_hand":
		e.Intent, e.Fill, e.Account = "buy-1", "exec-1", "account-1"
	case "kept_fill", "direct_trade":
		e.Fief, e.Fill, e.Account = "", "exec-1", "account-1"
	case "breach":
		e.Fill = "exec-1"
	case "reconciliation":
		e.Reconciliation = "7/1"
	case "broker_event":
		e.Fief, e.Account = "", "account-1"
	case "kill":
		e.Fief, e.Kill, e.Scope = "", 3, fiefsapp.Scope{Agent: "agent-1"}
		if kind == "kill.cleared" {
			e.Approval = "00000000000000a2"
		}
	}
	return e
}

// TestEveryTradingEventHasItsEntry makes the entry of every kind of event the fiefs, the
// budget ledger and the gateway publish: each is one the log takes, and one of a kind that
// nobody mapped is refused, which rolls its change back.
func TestEveryTradingEventHasItsEntry(t *testing.T) {
	t.Parallel()
	for _, kind := range slices.Concat(fiefsapp.EventKinds(), executionapp.EventKinds()) {
		event, names := eventOf(kind), namesOfFief()
		if event.Fief == "" {
			names = &fiefsapp.Names{}
		}
		e, err := tradingEntry(event, names)
		if err != nil || (e == nil) != executionapp.OnlyTells(kind) {
			t.Errorf("the entry of %s: %v, %v", kind, e, err)
		}
	}
	for _, why := range fiefs.Voidings() {
		if _, err := tradingEntry(&fiefsapp.Event{Kind: "fief.void_approval", Fief: "fief-1", Voiding: why, At: eventOf("fief.void_approval").At}, namesOfFief()); err != nil {
			t.Errorf("the entry of an approval voided for %s: %v", why, err)
		}
	}
	for _, kind := range []fiefsapp.EventKind{"", "fief", "fief.unheard_of", "order.unheard_of", "intent.", "kill.unheard_of", "fill.unheard_of", "breach.unheard_of"} {
		if e, err := tradingEntry(eventOf(kind), namesOfFief()); err == nil {
			t.Errorf("the entry of the unknown kind %q: %v, want an error", kind, e)
		}
	}
}

// TestThesisThatIsNoneKeepsNoEntry checks that a fief whose thesis has an ID no thesis has
// gets its entry without one, so that a kill still suspends it.
func TestThesisThatIsNoneKeepsNoEntry(t *testing.T) {
	t.Parallel()
	names := namesOfFief()
	names.Thesis = "thesis-1"
	e, err := tradingEntry(eventOf("fief.suspend"), names)
	noErr(t, "building the entry", err)
	for _, r := range e.Refs {
		if r.Kind == identity.RefThesis || r.Kind == identity.RefThesisVersion {
			t.Errorf("the entry names the %s %s", r.Kind, r.ID)
		}
	}
}

// TestTradingEntryNamesWhoAndWhat checks who an entry says made the change, its outcome and
// the records it names, and that an ID an agent or a broker made up puts no text of theirs
// in the log.
func TestTradingEntryNamesWhoAndWhat(t *testing.T) {
	t.Parallel()
	const whose = " fief=fief-1 agent=agent-1 thesis=" + fiefThesis + " thesis_version=2"
	for name, tt := range map[string]struct {
		event fiefsapp.Event
		want  string
	}{
		"an intent the rules allowed": {
			fiefsapp.Event{Kind: "intent.reserved", Intent: "buy-1", Policy: "rule-set-3/rules-1.1", By: fiefsapp.PartyAgent},
			"agent/agent-1 intent_submitted ok" + whose + " intent=buy-1 policy_version=rule-set-3/rules-1.1 change=reserved",
		},
		"one that two rules denied": {
			fiefsapp.Event{Kind: "intent.rejected", Intent: "buy-1", Policy: "rules-1", Rules: []string{"price-band", "order.limit-only"}, By: fiefsapp.PartyAgent},
			"agent/agent-1 intent_submitted refused" + whose + " intent=buy-1 policy_version=rules-1 rule=price-band rule=order.limit-only change=rejected",
		},
		"one routed on an approval": {
			fiefsapp.Event{Kind: "intent.routed", Intent: "buy-1", Policy: "rules-1", Approval: "00000000000000a2"},
			"system/core intent_changed ok" + whose + " intent=buy-1 policy_version=rules-1 approval=00000000000000a2 change=routed",
		},
		"one the agent withdrew": {
			fiefsapp.Event{Kind: "intent.released", Intent: "buy-1", By: fiefsapp.PartyAgent},
			"agent/agent-1 intent_changed ok" + whose + " intent=buy-1 change=released",
		},
		"one that expired": {
			fiefsapp.Event{Kind: "intent.released", Intent: "buy-1", Cause: "expire"},
			"system/core intent_changed ok" + whose + " intent=buy-1 change=released cause=expire",
		},
		"one the owner denied": {
			fiefsapp.Event{Kind: "intent.released", Intent: "buy-1", Session: ownerSessionID},
			"owner/0123456789abcdef intent_changed ok" + whose + " intent=buy-1 change=released",
		},
		"a fill": {
			fiefsapp.Event{Kind: "fill.booked", Intent: "buy-1", Fill: "exec-1", By: fiefsapp.PartyBroker},
			"broker/broker fill_booked ok" + whose + " intent=buy-1 fill=exec-1",
		},
		"a fill whose ID is a text": {
			fiefsapp.Event{Kind: "fill.booked", Intent: "sold for 12,000 PLN", Fill: "a b", By: fiefsapp.PartyBroker},
			"broker/broker fill_booked ok" + whose + " intent=" + identity.RecordID("sold for 12,000 PLN") + " fill=" + identity.RecordID("a b"),
		},
		"a suspension": {
			fiefsapp.Event{Kind: "fief.suspend", Cause: "lease_breach"},
			"system/core fief_changed ok" + whose + " change=suspend cause=lease_breach",
		},
		"an approval voided": {
			fiefsapp.Event{Kind: "fief.void_approval", Voiding: fiefs.VoidingPasskeyRemoved},
			"system/core fief_changed ok" + whose + " change=void_approval cause=passkey_removed",
		},
		"a cancel the owner asked for": {
			fiefsapp.Event{Kind: "order.cancel_requested", Intent: "buy-1", Account: "account-1", Cause: "cancel", Session: ownerSessionID},
			"owner/0123456789abcdef order_changed ok" + whose + " intent=buy-1 change=cancel_requested cause=cancel",
		},
		"a kill in what is no session": {
			fiefsapp.Event{Kind: "kill.recorded", Kill: 3, Session: "a browser of the owner's"},
			"system/core kill_recorded ok kill=3",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			names := namesOfFief()
			if tt.event.Fief = "fief-1"; tt.event.Kill != 0 {
				tt.event.Fief, names = "", &fiefsapp.Names{}
			}
			tt.event.At = time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
			e, err := tradingEntry(&tt.event, names)
			noErr(t, "building the entry", err)
			refs := make([]string, 0, len(e.Refs))
			for _, r := range e.Refs {
				refs = append(refs, string(r.Kind)+"="+r.ID)
			}
			got := fmt.Sprintf("%s/%s %s %s %s", e.Actor.Kind, e.Actor.ID, e.Action, e.Outcome, strings.Join(refs, " "))
			if got != tt.want {
				t.Errorf("the entry is\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

// fullQueue is an outbox that takes no audit entry.
type fullQueue struct{}

var errQueueFull = errors.New("the entry can't be queued")

func (fullQueue) Enqueue(context.Context, *identity.AuditEntry) error { return errQueueFull }

// TestNoChangeWithoutItsEntry makes each kind of change of the budget ledger while its audit
// entry can't be queued: the change fails and every table stays as it was, with nothing in
// the outbox (D-250). Then the entry can be queued and the same change is made.
func TestNoChangeWithoutItsEntry(t *testing.T) {
	t.Parallel()
	for name, tt := range auditedChanges() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			do := tt(t, f)
			before, queue := f.everything(t), f.outbox.audit.queue
			f.outbox.audit.queue = fullQueue{}
			if err := do(t.Context()); !errors.Is(err, errQueueFull) {
				t.Errorf("with no room for the entry: %v, want errQueueFull", err)
			}
			if f.everything(t) != before {
				t.Error("the change was made without its entry")
			}
			f.outbox.audit.queue = queue
			noErr(t, "with the entry", do(t.Context()))
			if f.everything(t) == before {
				t.Error("nothing changed")
			}
		})
	}
}

// auditedChanges are the changes, each with what goes before it.
func auditedChanges() map[string]func(*testing.T, *ledgerFixture) func(context.Context) error {
	type change = func(context.Context) error
	out := map[string]func(*testing.T, *ledgerFixture) change{
		"propose": func(t *testing.T, f *ledgerFixture) change {
			t.Helper()
			l, err := fiefs.NewLease(zloty(t, "100"))
			noErr(t, "the lease", err)
			return func(ctx context.Context) error {
				return f.fiefs.Propose(ctx, &fiefsapp.Proposal{ID: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: fiefThesis, Lease: l})
			}
		},
		"reject": func(t *testing.T, f *ledgerFixture) change {
			t.Helper()
			f.propose(t, "fief-1", "5000")
			return func(ctx context.Context) error { return f.fiefs.Reject(ctx, "fief-1", ownerSessionID) }
		},
		"revoke": func(t *testing.T, f *ledgerFixture) change {
			t.Helper()
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			return withoutAnswer(func(ctx context.Context) (executionapp.Outcome, error) {
				return f.ledger.Revoke(ctx, revoking("fief-1"))
			})
		},
	}
	out["tighten the rules"] = func(t *testing.T, f *ledgerFixture) change {
		t.Helper()
		f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
		small := f.rules(t, func(s *fiefs.RuleSpec) { s.MaxNotional = zloty(t, "99") })
		return func(ctx context.Context) error {
			return f.fiefs.TightenRules(ctx, "fief-1", seen(1, small), ownerSessionID)
		}
	}
	for name, a := range authorities() {
		out[name] = func(t *testing.T, f *ledgerFixture) change {
			t.Helper()
			a.before(t, f)
			return func(ctx context.Context) error { return a.do(ctx, t, f) }
		}
	}
	waits := map[string]func(*ledgerFixture, context.Context) (executionapp.Outcome, error){
		"deny": func(f *ledgerFixture, ctx context.Context) (executionapp.Outcome, error) {
			return f.ledger.Deny(ctx, "buy-1", ownerSessionID)
		},
		"withdraw an intent": func(f *ledgerFixture, ctx context.Context) (executionapp.Outcome, error) {
			return f.ledger.Withdraw(ctx, "buy-1")
		},
		"approve an intent": func(f *ledgerFixture, ctx context.Context) (executionapp.Outcome, error) {
			a, err := f.ledger.Approve(ctx, "buy-1", newApproval())
			return a.Outcome, err //nolint:wrapcheck // the test reads the use case's own error
		},
	}
	for name, do := range waits {
		out[name] = func(t *testing.T, f *ledgerFixture) change {
			t.Helper()
			f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
			return withoutAnswer(func(ctx context.Context) (executionapp.Outcome, error) { return do(f, ctx) })
		}
	}
	out["accept"] = func(t *testing.T, f *ledgerFixture) change {
		t.Helper()
		f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
		i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 2)
		return withoutAnswer(func(ctx context.Context) (executionapp.Outcome, error) {
			return f.ledger.Accept(ctx, i.ID, orderOf(&i))
		})
	}
	out["fill"] = func(t *testing.T, f *ledgerFixture) change {
		t.Helper()
		f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
		id, fill := f.place(t, "fief-1", "buy-1", execution.SideBuy, 2), f.fillOf(t, "exec-1", 1)
		p, err := executionpg.New(joined(f.pool)).Intent(t.Context(), id)
		noErr(t, "reading the intent", err)
		return withoutAnswer(func(ctx context.Context) (executionapp.Booked, error) {
			return f.ledger.Fill(ctx, id, orderOf(&p.Intent), fill)
		})
	}
	out["the end of an order"] = func(t *testing.T, f *ledgerFixture) change {
		t.Helper()
		f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
		id := f.place(t, "fief-1", "buy-1", execution.SideBuy, 2)
		return withoutAnswer(func(ctx context.Context) (executionapp.Confirmed, error) {
			return f.ledger.ConfirmCancel(ctx, id, cancelOf(execution.EventCancel, 0))
		})
	}
	out["clear a kill"] = func(t *testing.T, f *ledgerFixture) change {
		t.Helper()
		_, err := ownerKills(t.Context(), f.ledger, fiefsapp.Scope{})
		noErr(t, "killing", err)
		kill, by := f.newest(t, fiefsapp.Scope{}).ID, newApproval()
		return func(ctx context.Context) error { return f.ledger.ClearKill(ctx, fiefsapp.Scope{}, kill, by) }
	}
	return out
}

// withoutAnswer returns do without its answer.
func withoutAnswer[T any](do func(context.Context) (T, error)) func(context.Context) error {
	return func(ctx context.Context) error {
		_, err := do(ctx)
		return err
	}
}

// TestKillWithoutItsEntryStillStops kills while no audit entry can be queued: the kill
// doesn't stand, which it says, no fief is stopped in the ledger, and the orders are
// cancelled at the broker all the same.
func TestKillWithoutItsEntryStillStops(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 10)
	queue := f.outbox.audit.queue
	f.outbox.audit.queue = fullQueue{}
	if err := f.halts()["kill"](t.Context()); !errors.Is(err, fiefsapp.ErrKillUnrecorded) {
		t.Errorf("killing: %v, want ErrKillUnrecorded", err)
	}
	f.wantBroker(t, 1, 0)
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM fiefs.kill"); n != 0 {
		t.Errorf("%d kills stand without an entry", n)
	}
	f.outbox.audit.queue = queue
	noErr(t, "killing again", f.halts()["kill"](t.Context()))
	f.tryFor(t, 10*time.Second)
	f.wantFief(t, "fief-1", fiefs.StateSuspended, fiefs.SuspensionKill)
}

// TestNoOrderGoesOutWithoutItsEntry has the entry of an order being sent refused: nothing is
// sent and no attempt is stored. The cancel of another goes out though its entry can't be
// queued, is asked for again, and has its entry once there is room.
func TestNoOrderGoesOutWithoutItsEntry(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 1)
	next := f.routed(t, "fief-1", "buy-2", execution.SideBuy, 1)
	queue := f.outbox.audit.queue
	f.outbox.audit.queue = fullQueue{}
	if err := f.gateway.Place(t.Context(), next); !errors.Is(err, errQueueFull) {
		t.Errorf("placing with no room for the entry: %v, want errQueueFull", err)
	}
	f.wantBroker(t, 1, 1)
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.placement"); n != 1 {
		t.Errorf("%d attempts are stored, want the first order's alone", n)
	}
	if err := f.gateway.Cancel(t.Context(), "fief-1", "buy-1", execution.EventCancel); !errors.Is(err, errQueueFull) {
		t.Errorf("withdrawing: %v, want to be told that it couldn't be entered", err)
	}
	f.wantBroker(t, 1, 0)
	f.outbox.audit.queue = queue
	f.tryFor(t, 30*time.Second)
	f.want(t, "buy-1", "released cancelled 0")
	f.want(t, "buy-2", "routed working 0")
	f.wantBroker(t, 2, 1)
}

// realLog has the fixture ask the core's own check of the audit log.
func (f *gatewayFixture) realLog(t *testing.T) {
	t.Helper()
	jobs, err := valuationpg.NewStore(f.pool)
	noErr(t, "the job queue", err)
	f.sources.log = &auditStopped{jobs: jobs, log: identitypg.New(f.pool)}
}

// TestStoppedAuditLogStopsNewOrdersAlone stops the audit log in every way there is: a new
// intent is refused and leaves no trace, an order routed before waits, and the cancel of an
// open one goes out and is booked, its entries waiting in the outbox (criterion 4 of the
// first milestone). Once the log is back, trading goes on, and every entry is written.
func TestStoppedAuditLogStopsNewOrdersAlone(t *testing.T) {
	t.Parallel()
	for name, stop := range map[string]func(*testing.T, *gatewayFixture) func(){
		"its worker is stopped": func(t *testing.T, f *gatewayFixture) func() {
			t.Helper()
			f.sql(t, "UPDATE river.river_job SET created_at = created_at - interval '2 minutes' WHERE queue = 'audit'")
			return func() { (&auditCheck{pool: f.pool}).writeEntries(t.Context(), t, identitypg.New(f.pool)) }
		},
		"it is gone": func(t *testing.T, f *gatewayFixture) func() {
			t.Helper()
			f.sql(t, "ALTER TABLE identity.audit_log RENAME TO away")
			return func() { f.sql(t, "ALTER TABLE identity.away RENAME TO audit_log") }
		},
		"it is locked": func(t *testing.T, f *gatewayFixture) func() {
			t.Helper()
			tx, err := f.pool.Begin(t.Context())
			noErr(t, "opening a transaction", err)
			// A transaction left open would keep the pool from closing.
			t.Cleanup(func() {
				if endErr := tx.Rollback(context.WithoutCancel(t.Context())); endErr != nil && !errors.Is(endErr, pgx.ErrTxClosed) {
					t.Errorf("ending the transaction: %v", endErr)
				}
			})
			// The log's owner takes back a right it gave up, as this lock needs one.
			_, err = tx.Exec(t.Context(), "GRANT DELETE ON identity.audit_log TO CURRENT_USER; LOCK TABLE identity.audit_log IN SHARE MODE")
			noErr(t, "locking the log", err)
			return func() { noErr(t, "unlocking the log", tx.Rollback(t.Context())) }
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.realLog(t)
			f.placed(t, "open", execution.SideBuy, 1)
			f.run(t)
			f.routed(t, "fief-1", "held", execution.SideBuy, 1)
			restore := stop(t, f)
			before := f.everything(t)
			if _, err := f.replica.ledger.Submit(t.Context(), f.submission(t, "fief-1", "new", execution.SideBuy, 1)); !errors.Is(err, executionapp.ErrUnavailable) {
				t.Errorf("submitting: %v, want ErrUnavailable", err)
			}
			if f.everything(t) != before {
				t.Error("the refused intent left a trace")
			}
			noErr(t, "withdrawing", f.gateway.Cancel(t.Context(), "fief-1", "open", execution.EventCancel))
			f.tryFor(t, 10*time.Second)
			f.want(t, "open", "released cancelled 0")
			f.wantBroker(t, 1, 0)
			f.want(t, "held", "routed")
			restore()
			f.realLog(t)
			f.tryFor(t, 10*time.Second)
			f.want(t, "held", "routed working 0")
			f.submit(t, "fief-1", "new", execution.SideBuy, 1)
		})
	}
}
