package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
)

// approved approves the fief id, proposed for the agent and of the sleeve, and
// leaves it not yet active. Its lease compounds, so its approval set every term.
func (f *ledgerFixture) approved(t *testing.T, id fiefs.ID, agent fiefsapp.AgentID, sleeve fiefsapp.SleeveID) {
	t.Helper()
	f.proposeOf(t, id, agent, sleeve)
	of := terms(fiefs.ModeApproveEach)
	of.Gains, of.Ceiling = fiefs.GainsCompound, zloty(t, "6000")
	noErr(t, "approving", f.fiefs.Approve(t.Context(), id, of))
}

// wantVoided checks that the fief is proposed again for why, with its lease and
// none of what the approval set.
func (f *ledgerFixture) wantVoided(t *testing.T, id fiefs.ID, why fiefs.Voiding) {
	t.Helper()
	got := f.get(t, id).Fief
	_, compounds := got.Budget.Ceiling()
	if got.State != fiefs.StateProposed || got.Voided != why || got.Mode != "" || !got.DrawdownLimit.IsZero() || compounds || got.Budget.Record().Gains != "" {
		t.Errorf("%s is %s, voided by %q, with mode %q: want it proposed, voided by %s and without terms", id, got.State, got.Voided, got.Mode, why)
	}
	if lease := got.Budget.Lease().Amount(); !lease.Equal(zloty(t, "5000")) {
		t.Errorf("%s doesn't ask for the lease it was proposed with", id)
	}
	n := one[int](t, f, `SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' = 'fief.void_approval'
		AND args->'event'->>'Fief' = $1 AND args->'event'->>'Voiding' = $2`, string(id), string(why))
	if n != 1 {
		t.Errorf("%d events say the approval of %s was voided by %s, want 1", n, id, why)
	}
}

// lessee is an agent and a sleeve it leases from, with one fief approved and one
// active whose intent waits for the owner.
type lessee struct {
	agent  fiefsapp.AgentID
	sleeve fiefsapp.SleeveID
}

func (l lessee) approved() fiefs.ID {
	return fiefs.ID("approved-" + string(l.agent) + "-" + string(l.sleeve))
}

func (l lessee) active() fiefs.ID {
	return fiefs.ID("active-" + string(l.agent) + "-" + string(l.sleeve))
}
func (l lessee) intent() string { return "buy-" + string(l.agent) + "-" + string(l.sleeve) }

// in says whether a kill of the scope reaches the fiefs.
func (l lessee) in(s fiefsapp.Scope) bool {
	return (s.Agent == "" || s.Agent == l.agent) && (s.Sleeve == "" || s.Sleeve == l.sleeve)
}

// lease opens the fiefs of l.
func (f *ledgerFixture) lease(t *testing.T, l lessee) {
	t.Helper()
	f.approved(t, l.approved(), l.agent, l.sleeve)
	f.approved(t, l.active(), l.agent, l.sleeve)
	noErr(t, "activating", f.fiefs.Activate(t.Context(), l.active()))
	if i := f.submit(t, l.active(), l.intent(), execution.SideBuy, 1); i.State != execution.StateAwaitingApproval {
		t.Fatalf("the intent is %s, want it to wait for the owner", i.State)
	}
}

// TestKillVoidsEveryApprovalInItsScope kills at each scope with two agents' fiefs
// in two sleeves: in the scope each waiting intent is released with its
// reservation, each approved fief is proposed again and each active one suspended;
// outside it nothing changes (D-245, D-275).
func TestKillVoidsEveryApprovalInItsScope(t *testing.T) {
	t.Parallel()
	all := []lessee{{"agent-1", "sleeve-1"}, {"agent-1", "sleeve-2"}, {"agent-2", "sleeve-1"}, {"agent-2", "sleeve-2"}}
	for _, scope := range killScopes() {
		t.Run(kindOf(scope), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			for _, l := range all {
				f.lease(t, l)
			}
			out, err := f.ledger.Kill(t.Context(), scope)
			noErr(t, "killing", err)
			want := map[fiefs.ID]executionapp.Outcome{}
			for _, l := range all {
				if !l.in(scope) {
					f.wantUntouched(t, l)
					continue
				}
				want[l.approved()] = executionapp.Outcome{Fief: fiefs.StateProposed}
				want[l.active()] = executionapp.Outcome{Fief: fiefs.StateSuspended, Released: []execution.IntentID{execution.IntentID(l.intent())}}
				f.wantStopped(t, l)
			}
			if diff := cmp.Diff(want, out); diff != "" {
				t.Errorf("the outcomes (-want +got):\n%s", diff)
			}
		})
	}
}

// wantStopped checks what a kill made of the fiefs of l and of the intent.
func (f *ledgerFixture) wantStopped(t *testing.T, l lessee) {
	t.Helper()
	f.wantVoided(t, l.approved(), fiefs.VoidingKill)
	got := f.get(t, l.active()).Fief
	if held := len(got.Budget.Reservations()); got.State != fiefs.StateSuspended || got.Suspension != fiefs.SuspensionKill || held != 0 {
		t.Errorf("%s is %s for %q with %d reservations, want it suspended by the kill with none", got.ID, got.State, got.Suspension, held)
	}
	if state := f.intentState(t, l.intent()); state != string(execution.StateReleased) {
		t.Errorf("the intent of %s is %s, want it released", got.ID, state)
	}
}

// intentState returns the state of an intent as it is stored.
func (f *ledgerFixture) intentState(t *testing.T, id string) string {
	t.Helper()
	return one[string](t, f, "SELECT state FROM execution.intent WHERE intent_id = $1", id)
}

// wantUntouched checks that a kill of another scope left the fiefs of l and the
// intent as they were.
func (f *ledgerFixture) wantUntouched(t *testing.T, l lessee) {
	t.Helper()
	was, is := f.get(t, l.approved()).Fief, f.get(t, l.active()).Fief
	if was.State != fiefs.StateApproved || was.Mode != fiefs.ModeApproveEach || is.State != fiefs.StateActive || len(is.Budget.Reservations()) != 1 {
		t.Errorf("out of the scope %s is %s and %s is %s, want them untouched", was.ID, was.State, is.ID, is.State)
	}
	if state := f.intentState(t, l.intent()); state != string(execution.StateAwaitingApproval) {
		t.Errorf("out of the scope the intent of %s is %s, want it waiting", is.ID, state)
	}
}

// TestVoidedFiefNeedsANewApproval checks at each scope that a fief whose approval a
// kill voided can't be activated, under the kill or after it, that the owner can
// approve it afresh once the kill is cleared, and that it then forgets the cause.
func TestVoidedFiefNeedsANewApproval(t *testing.T) {
	t.Parallel()
	for _, scope := range killScopes() {
		t.Run(kindOf(scope), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.approved(t, "fief-1", "agent-1", "sleeve-1")
			for range 2 {
				_, err := f.ledger.Kill(t.Context(), scope)
				noErr(t, "killing", err)
				f.wantVoided(t, "fief-1", fiefs.VoidingKill)
			}
			approve := func() error { return f.fiefs.Approve(t.Context(), "fief-1", terms(fiefs.ModeManual)) }
			if err := approve(); !errors.Is(err, fiefsapp.ErrKilled) {
				t.Errorf("approving under the kill: %v, want ErrKilled", err)
			}
			noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, ownerApproval))
			if err := f.fiefs.Activate(t.Context(), "fief-1"); !errors.Is(err, fiefs.ErrTransition) {
				t.Errorf("activating on the voided approval: %v, want ErrTransition", err)
			}
			noErr(t, "approving afresh", approve())
			if got := f.get(t, "fief-1").Fief; got.State != fiefs.StateApproved || got.Mode != fiefs.ModeManual || got.Voided != "" {
				t.Errorf("approved afresh the fief is %s in mode %q, voided by %q", got.State, got.Mode, got.Voided)
			}
			noErr(t, "activating", f.fiefs.Activate(t.Context(), "fief-1"))
		})
	}
}

// authorityLeft is what a kill takes, as another connection sees it: whether one
// stands, the approved and the active fiefs, the intents not yet routed and the
// events.
func (f *ledgerFixture) authorityLeft(ctx context.Context) (string, error) {
	var out string
	err := f.pool.QueryRow(ctx, `
		SELECT concat_ws(' ', (SELECT count(*) FROM fiefs.kill), (SELECT count(*) FROM fiefs.fief WHERE state = 'approved'),
			(SELECT count(*) FROM fiefs.fief WHERE state = 'active'), (SELECT count(*) FROM execution.intent WHERE state = 'awaiting_approval'),
			(SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' IN ('kill.stands', 'fief.suspend', 'fief.void_approval')))`).Scan(&out)
	if err != nil {
		return "", fmt.Errorf("reading what is left: %w", err)
	}
	return out, nil
}

// TestKillIsOneTransaction looks at the database from outside just before the
// last thing a kill does: none of it is there yet, and all of it once it commits;
// and one cut off then has done nothing, says so, and still names the orders.
func TestKillIsOneTransaction(t *testing.T) {
	t.Parallel()
	const before = "0 1 1 1 0"
	for name, tt := range map[string]struct {
		cut   bool
		left  string
		state fiefs.State
	}{
		"committed": {left: "1 0 0 0 3", state: fiefs.StateSuspended},
		"cut off":   {cut: true, left: before},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "a-active", "5000", fiefs.ModeApproveEach)
			f.submit(t, "a-active", "waiting", execution.SideBuy, 1)
			routed := f.submit(t, "a-active", "routed", execution.SideBuy, 1)
			_, err := f.ledger.Approve(t.Context(), routed.ID, ownerApproval)
			noErr(t, "approving", err)
			f.approved(t, "b-approved", "agent-1", "sleeve-1")
			var seen string
			out, err := f.watchedKill(t, tt.cut, &seen)
			if (err != nil) != tt.cut {
				t.Fatalf("killing: %v, want an error: %t", err, tt.cut)
			}
			left, err := f.authorityLeft(t.Context())
			noErr(t, "looking after it", err)
			if seen != before || left != tt.left {
				t.Errorf("before it was over the kill showed %q and then left %q, want %q and %q", seen, left, before, tt.left)
			}
			killed := executionapp.OpenOrders{Cancel: []executionapp.OpenOrder{{Intent: "routed"}}}
			if diff := cmp.Diff(killed, out["a-active"].OpenOrders); diff != "" || out["a-active"].Fief != tt.state {
				t.Errorf("the fief is said to be %q, want %q, its orders (-want +got):\n%s", out["a-active"].Fief, tt.state, diff)
			}
		})
	}
}

// watchedKill kills everything and tells seen what another connection sees just
// before the kill voids an approval; there it is cut off, if cut.
func (f *ledgerFixture) watchedKill(t *testing.T, cut bool, seen *string) (map[fiefs.ID]executionapp.Outcome, error) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var unseen error
	f.outbox.before = func(kind string) {
		if kind != "fief.void_approval" {
			return
		}
		if *seen, unseen = f.authorityLeft(t.Context()); cut {
			cancel()
		}
	}
	out, err := f.ledger.Kill(ctx, fiefsapp.Scope{})
	noErr(t, "looking from outside", unseen)
	return out, err //nolint:wrapcheck // the test reads the ledger's own error
}

// TestCorruptApprovedFiefHoldsUpNoKill damages an approved fief: the kill voids and
// suspends the others and names it, it can't be activated and the kill can't be
// cleared until the fief is repaired and killed again (D-248, D-275).
func TestCorruptApprovedFiefHoldsUpNoKill(t *testing.T) {
	t.Parallel()
	for name, d := range map[string]damage{
		"its numbers": {
			do:   []string{"UPDATE fiefs.fief SET shortfall = repeat('9', 500)::numeric WHERE fief_id = 'b-corrupt'"},
			undo: []string{"UPDATE fiefs.fief SET shortfall = 0 WHERE fief_id = 'b-corrupt'"},
		},
		"its totals": {
			do: []string{`INSERT INTO fiefs.reservation (reservation_id, fief_id, side, isin, symbol, units, limit_price, notional, exit_reserve, unsold, claimed, claimed_units, made_at)
				SELECT 'stray', 'b-corrupt', side, isin, symbol, units, limit_price, notional, exit_reserve, unsold, claimed, claimed_units, made_at FROM fiefs.reservation`},
			undo: []string{"UPDATE fiefs.reservation SET released_at = made_at WHERE reservation_id = 'stray'"},
		},
	} {
		for _, scope := range killScopes() {
			t.Run(name+"/"+kindOf(scope), func(t *testing.T) {
				t.Parallel()
				newLedgerFixture(t).wantKilledAround(t, scope, d)
			})
		}
	}
}

// wantKilledAround kills the scope with the approved fief b-corrupt damaged by d,
// and again once it is repaired.
func (f *ledgerFixture) wantKilledAround(t *testing.T, scope fiefsapp.Scope, d damage) {
	t.Helper()
	f.open(t, "a-active", "5000", fiefs.ModeApproveEach)
	f.submit(t, "a-active", "waiting", execution.SideBuy, 1)
	f.approved(t, "b-corrupt", "agent-1", "sleeve-1")
	f.approved(t, "c-approved", "agent-1", "sleeve-1")
	f.exec(t, d.do...)
	out, err := f.ledger.Kill(t.Context(), scope)
	if !errors.Is(err, fiefsapp.ErrCorrupt) || !strings.Contains(err.Error(), "b-corrupt") {
		t.Errorf("killing: %v, want ErrCorrupt naming the fief", err)
	}
	want := map[fiefs.ID]executionapp.Outcome{
		"a-active": {Fief: fiefs.StateSuspended, Released: []execution.IntentID{"waiting"}}, "b-corrupt": {}, "c-approved": {Fief: fiefs.StateProposed},
	}
	if diff := cmp.Diff(want, out); diff != "" {
		t.Errorf("the outcomes (-want +got):\n%s", diff)
	}
	f.wantVoided(t, "c-approved", fiefs.VoidingKill)
	if err = f.ledger.ClearKill(t.Context(), scope, ownerApproval); !errors.Is(err, fiefsapp.ErrFiefActive) {
		t.Errorf("clearing with an approval left: %v, want ErrFiefActive", err)
	}
	f.exec(t, d.undo...)
	if err = f.fiefs.Activate(t.Context(), "b-corrupt"); !errors.Is(err, fiefsapp.ErrKilled) {
		t.Errorf("activating the repaired fief: %v, want ErrKilled", err)
	}
	_, err = f.ledger.Kill(t.Context(), scope)
	noErr(t, "killing again", err)
	f.wantVoided(t, "b-corrupt", fiefs.VoidingKill)
	noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, ownerApproval))
}

// TestOverlappingKillsAtOnce runs a kill of each scope over the same fiefs at the
// same time, many times: none fails, as one would in a deadlock, and each approval
// is voided once.
func TestOverlappingKillsAtOnce(t *testing.T) {
	t.Parallel()
	const runs, each = 15, 4
	f := newLedgerFixture(t)
	scopes := killScopes()
	for run := range runs {
		ids := make([]fiefs.ID, 0, each)
		for n := range each {
			id := fiefs.ID(fmt.Sprintf("fief-%d-%d", run, n))
			f.approved(t, id, "agent-1", "sleeve-1")
			ids = append(ids, id)
			f.open(t, id+"-active", "5000", fiefs.ModeApproveEach)
		}
		errs := make([]error, len(scopes))
		atOnce(len(scopes), func(i int) { _, errs[i] = f.ledger.Kill(t.Context(), scopes[i]) })
		noErr(t, "killing", errors.Join(errs...))
		for _, id := range ids {
			f.wantVoided(t, id, fiefs.VoidingKill)
			if got := f.get(t, id+"-active").Fief.State; got != fiefs.StateSuspended {
				t.Errorf("%s-active is %s, want it suspended", id, got)
			}
		}
		for _, scope := range scopes {
			noErr(t, "clearing", f.ledger.ClearKill(t.Context(), scope, ownerApproval))
		}
	}
}

// TestRemovedPasskeyVoidsItsApprovals voids the approvals of the fiefs a caller
// names: the approved ones are proposed again, those acted on or never approved
// stay, one that can't be read is named and holds up none, and doing it again
// voids what is left (D-276).
func TestRemovedPasskeyVoidsItsApprovals(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	for _, id := range []fiefs.ID{"approved-1", "approved-2", "corrupt", "unnamed"} {
		f.approved(t, id, "agent-1", "sleeve-1")
	}
	f.open(t, "active", "5000", fiefs.ModeApproveEach)
	f.submit(t, "active", "waiting", execution.SideBuy, 1)
	f.propose(t, "proposed", "5000")
	f.exec(t, "UPDATE fiefs.fief SET shortfall = repeat('9', 500)::numeric WHERE fief_id = 'corrupt'")
	named := []fiefs.ID{"proposed", "corrupt", "approved-2", "active", "gone", "approved-1", "approved-2"}
	voided, err := f.fiefs.VoidApprovals(t.Context(), named)
	if diff := cmp.Diff([]fiefs.ID{"approved-1", "approved-2"}, voided); diff != "" {
		t.Errorf("the voided approvals (-want +got):\n%s", diff)
	}
	if !errors.Is(err, fiefsapp.ErrCorrupt) || !errors.Is(err, fiefsapp.ErrUnknownFief) || !strings.Contains(err.Error(), "corrupt") {
		t.Errorf("voiding with a corrupt and an unknown fief: %v, want both errors", err)
	}
	f.exec(t, "UPDATE fiefs.fief SET shortfall = 0 WHERE fief_id = 'corrupt'")
	voided, err = f.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"approved-1", "corrupt", "active"})
	noErr(t, "voiding again", err)
	if !slices.Equal(voided, []fiefs.ID{"corrupt"}) {
		t.Errorf("voiding again voided %v, want the repaired fief alone", voided)
	}
	for _, id := range []fiefs.ID{"approved-1", "approved-2", "corrupt"} {
		f.wantVoided(t, id, fiefs.VoidingPasskeyRemoved)
	}
	f.wantLeftAlone(t)
}

// wantLeftAlone checks that the voiding left the fiefs it isn't for.
func (f *ledgerFixture) wantLeftAlone(t *testing.T) {
	t.Helper()
	for id, want := range map[fiefs.ID]fiefs.State{"active": fiefs.StateActive, "proposed": fiefs.StateProposed, "unnamed": fiefs.StateApproved} {
		if got := f.get(t, id).Fief; got.State != want || got.Voided != "" {
			t.Errorf("%s is %s, voided by %q, want it %s and not voided", id, got.State, got.Voided, want)
		}
	}
	if state := f.intentState(t, "waiting"); state != string(execution.StateAwaitingApproval) {
		t.Errorf("the waiting intent of the active fief is %s, want it left", state)
	}
}

// errRemoval is a removal of a passkey that fails.
var errRemoval = errors.New("the removal failed")

// TestVoidingJoinsTheRemoval checks that approvals voided in the transaction that
// removes the passkey are voided only if it commits.
func TestVoidingJoinsTheRemoval(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.approved(t, "fief-1", "agent-1", "sleeve-1")
	remove := func(fails error) error {
		pool := joined(f.pool)
		return pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			if _, err := f.fiefs.VoidApprovals(pool.Join(t.Context(), tx), []fiefs.ID{"fief-1"}); err != nil {
				return err //nolint:wrapcheck // the test reads its own error
			}
			return fails
		})
	}
	if err := remove(errRemoval); !errors.Is(err, errRemoval) {
		t.Fatalf("removing: %v, want errRemoval", err)
	}
	if got := f.get(t, "fief-1").Fief.State; got != fiefs.StateApproved {
		t.Errorf("a removal that failed left the fief %s, want it approved", got)
	}
	noErr(t, "removing", remove(nil))
	f.wantVoided(t, "fief-1", fiefs.VoidingPasskeyRemoved)
}

// beforeVoiding returns a database with the fiefs schema as it was before voided
// approvals were kept, and a fief in each state, whose ID is its state.
func beforeVoiding(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), emptyDatabase(t))
	noErr(t, "connecting", err)
	t.Cleanup(pool.Close)
	const first = "0001_fiefs.sql"
	sql, err := os.ReadFile(filepath.Join("..", "..", "internal", "fiefs", "postgres", "migrations", first))
	noErr(t, "reading the first migration", err)
	for _, s := range []string{
		`CREATE SCHEMA fiefs; CREATE TABLE fiefs.schema_migrations (version integer PRIMARY KEY, name text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())`,
		string(sql),
		"INSERT INTO fiefs.schema_migrations (version, name) VALUES (1, '" + first + "')",
		`INSERT INTO fiefs.fief (fief_id, agent_id, sleeve_id, thesis_id, version, state, mode, suspension, drawdown_limit, currency, lease, gains,
			reserved, cost, exit_reserve, shortfall, created_at, changed_at)
		SELECT state, 'agent-1', 'sleeve-1', 'thesis-1', 3, state, mode, suspension, CASE mode WHEN '' THEN 0 ELSE 20 END, 'PLN', 5000,
			CASE mode WHEN '' THEN '' ELSE 'sweep' END, 0, 0, 0, 0, now(), now()
		FROM (VALUES ('proposed', '', ''), ('approved', 'approve_each', ''), ('active', 'autotrade', ''), ('suspended', 'autotrade', 'kill'),
			('revoked', 'autotrade', ''), ('closed', '', '')) AS f (state, mode, suspension)`,
	} {
		_, err = pool.Exec(t.Context(), s)
		noErr(t, "building the schema before the upgrade", err)
	}
	return pool
}

// TestUpgradeKeepsTheFiefsStored stores fiefs under the schema before voided
// approvals were kept and migrates it: each reads back as it was, not voided, and
// an approval given before the upgrade can be voided after it (D-161).
func TestUpgradeKeepsTheFiefsStored(t *testing.T) {
	t.Parallel()
	pool := beforeVoiding(t)
	const rows = "SELECT json_agg(to_jsonb(f) - 'voided' ORDER BY fief_id)::text FROM fiefs.fief f"
	var before, after string
	err := pool.QueryRow(t.Context(), rows).Scan(&before)
	noErr(t, "reading the fiefs", err)
	for range 2 {
		noErr(t, "upgrading", fiefspg.Migrate(t.Context(), pool))
	}
	noErr(t, "reading the fiefs", pool.QueryRow(t.Context(), rows).Scan(&after))
	if diff := cmp.Diff(before, after); diff != "" {
		t.Errorf("the upgrade changed the fiefs (-before +after):\n%s", diff)
	}
	store := fiefspg.New(joined(pool))
	for _, state := range []fiefs.State{fiefs.StateProposed, fiefs.StateApproved, fiefs.StateActive, fiefs.StateSuspended, fiefs.StateRevoked, fiefs.StateClosed} {
		var r fiefsapp.Record
		r, err = store.Read(t.Context(), fiefs.ID(state))
		noErr(t, "reading the fief", err)
		if r.Fief.State != state || r.Fief.Voided != "" || r.Version != 3 {
			t.Errorf("the %s fief reads back %s, voided by %q", state, r.Fief.State, r.Fief.Voided)
		}
	}
	wantVoidable(t, pool, store)
}

// wantVoidable voids the approval given before the upgrade, and checks what the
// upgraded schema refuses.
func wantVoidable(t *testing.T, pool *pgxpool.Pool, store *fiefspg.Store) {
	t.Helper()
	was, err := store.Read(t.Context(), "approved")
	noErr(t, "reading the approved fief", err)
	next, err := was.Fief.VoidApproval(fiefs.VoidingKill)
	noErr(t, "voiding its approval", err)
	noErr(t, "storing it", store.Save(t.Context(), &fiefsapp.Change{Was: &was, Next: next, At: was.Fief.HandedOverAt}))
	now, err := store.Read(t.Context(), "approved")
	noErr(t, "reading it again", err)
	if now.Fief.State != fiefs.StateProposed || now.Fief.Voided != fiefs.VoidingKill {
		t.Errorf("it is %s, voided by %q, want it proposed and voided by the kill", now.Fief.State, now.Fief.Voided)
	}
	for _, s := range []string{
		"UPDATE fiefs.fief SET voided = 'lost' WHERE fief_id = 'approved'", "UPDATE fiefs.fief SET voided = 'kill' WHERE fief_id = 'active'",
		"UPDATE fiefs.fief SET drawdown_limit = 20 WHERE fief_id = 'approved'",
	} {
		if _, err = pool.Exec(t.Context(), s); err == nil {
			t.Errorf("the upgraded schema took: %s", s)
		}
	}
}
