package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
)

// rebuilt is what happened to the agents' trading, rebuilt from the audit log alone: every
// intent, decision, approval, order and fill, and with them the fiefs and the kills.
type rebuilt struct {
	unread string // ledgerFixture.unread
	// intents have the fief, the decision with its rules, the decision at routing, the
	// approval, the intent's state and its order's.
	intents map[string]*rebuiltIntent
	fiefs   map[string]*rebuiltFief
	// fills, outside and kept are the fills booked to a fief, outside any and kept aside.
	fills, outside, kept, kills, cleared []string
}

// errNotRebuilt is of an entry that doesn't fit those before it.
var errNotRebuilt = errors.New("the audit log makes no sense")

type rebuiltIntent struct {
	fief, decision, routing, approval, state, order string
}

type rebuiltFief struct {
	state, cause string
	approvals    []string
}

func (r *rebuilt) intent(id string) *rebuiltIntent {
	if r.intents[id] == nil {
		r.intents[id] = &rebuiltIntent{}
	}
	return r.intents[id]
}

// add takes one entry of the log.
func (r *rebuilt) add(e *identity.AuditEntry) error {
	refs := map[identity.RefKind]string{}
	var rules []string
	for _, ref := range e.Refs {
		if refs[ref.Kind] = ref.ID; ref.Kind == identity.RefRule {
			rules = append(rules, ref.ID)
		}
	}
	decision := ""
	if v := refs[identity.RefPolicyVersion]; v != "" {
		decision = decisionLine(v, rules)
	}
	switch e.Action { //nolint:exhaustive // the entries the rest is rebuilt from; the others name what these say
	case identity.ActionIntentSubmitted, identity.ActionIntentChanged, identity.ActionOrderChanged:
		return r.addIntent(e, refs, decision)
	case identity.ActionFillBooked:
		r.fills = append(r.fills, refs[identity.RefFief]+"|"+refs[identity.RefIntent]+"|"+refs[identity.RefFill])
	case identity.ActionDirectTradeBooked:
		r.outside = append(r.outside, refs[identity.RefAccount]+"|"+refs[identity.RefFill])
	case identity.ActionFillKept:
		r.addKept(refs)
	case identity.ActionFiefChanged:
		return r.addFief(refs)
	default:
		r.addKill(e.Action, refs)
	}
	return nil
}

// addKill takes the entry of a kill or of its clearing, and no other.
func (r *rebuilt) addKill(did identity.AuditAction, refs map[identity.RefKind]string) {
	switch did { //nolint:exhaustive // the entries of a kill
	case identity.ActionKillRecorded:
		r.kills = append(r.kills, refs[identity.RefKill]+"|"+refs[identity.RefSleeve]+refs[identity.RefAgent])
	case identity.ActionKillCleared:
		r.cleared = append(r.cleared, refs[identity.RefKill]+"|"+refs[identity.RefApproval])
	}
}

// versioned fails for an entry of a fief the owner approved that names no version of its thesis.
func (r *rebuilt) versioned(e *identity.AuditEntry) error {
	var fief, version string
	for _, ref := range e.Refs {
		switch ref.Kind { //nolint:exhaustive // the two that matter here
		case identity.RefFief:
			fief = ref.ID
		case identity.RefThesisVersion:
			version = ref.ID
		}
	}
	if f := r.fiefs[fief]; f == nil || !f.approved() || fief == r.unread || version != "" {
		return nil
	}
	return fmt.Errorf("%w: a %s entry of the fief %s names no version of its thesis", errNotRebuilt, e.Action, fief)
}

// addKept takes the entry of a fill kept aside.
func (r *rebuilt) addKept(refs map[identity.RefKind]string) {
	why := refs[identity.RefCause]
	if why != "not_the_fiefs" {
		r.kept = append(r.kept, refs[identity.RefFill]+"|"+why)
	}
	if why == "outside_fief" {
		// Booked to its order, whose fief is done.
		r.fills = append(r.fills, refs[identity.RefFief]+"|"+refs[identity.RefIntent]+"|"+refs[identity.RefFill])
	}
}

// addIntent takes an entry of an intent or its order, with the decision of the rules in it.
func (r *rebuilt) addIntent(e *identity.AuditEntry, refs map[identity.RefKind]string, decision string) error {
	change := refs[identity.RefChange]
	switch e.Action { //nolint:exhaustive // the entries of an intent and its order
	case identity.ActionIntentSubmitted:
		if r.intents[refs[identity.RefIntent]] != nil {
			return fmt.Errorf("%w: the intent %s was sent twice", errNotRebuilt, refs[identity.RefIntent])
		}
		i := r.intent(refs[identity.RefIntent])
		i.fief, i.decision, i.state = refs[identity.RefFief], decision, change
		if e.Actor != (identity.Actor{Kind: identity.ActorAgent, ID: refs[identity.RefAgent]}) {
			return fmt.Errorf("%w: the intent %s was sent by %+v", errNotRebuilt, refs[identity.RefIntent], e.Actor)
		}
	case identity.ActionIntentChanged:
		r.intent(refs[identity.RefIntent]).changed(refs, decision)
	case identity.ActionOrderChanged:
		if slices.Contains([]string{"working", "partially_filled", "filled", "cancelled", "committed", "reconciled"}, change) {
			i := r.intent(refs[identity.RefIntent])
			i.fief, i.order = refs[identity.RefFief], change
		}
	}
	return nil
}

// changed takes the entry of a change of the intent, with the decision of the rules in it.
func (i *rebuiltIntent) changed(refs map[identity.RefKind]string, decision string) {
	i.fief, i.state = refs[identity.RefFief], refs[identity.RefChange]
	switch a := refs[identity.RefApproval]; {
	case decision != "":
		i.routing, i.approval = decision, a
	case i.decision == "" && a != "":
		// The owner's sale, which no rule decides on.
		i.approval = a
	}
	if i.state == "released" && i.order != "" {
		// Its order ended with nothing filled.
		i.order = "cancelled"
	}
}

// decisionLine is a decision of the rules in one line.
func decisionLine(version string, rules []string) string {
	return strings.Join(append([]string{version}, rules...), " ")
}

// approved says whether the fief stands on a version of its thesis the owner approved.
func (f *rebuiltFief) approved() bool {
	return slices.Contains([]string{"approved", "active", "suspended", "revoked"}, f.state)
}

// addFief takes the entry of a change of a fief.
func (r *rebuilt) addFief(refs map[identity.RefKind]string) error {
	id, change := refs[identity.RefFief], refs[identity.RefChange]
	f := r.fiefs[id]
	if f == nil {
		f = &rebuiltFief{}
		r.fiefs[id] = f
	}
	becomes := map[string]string{
		"propose": "proposed", "approve": "approved", "activate": "active", "suspend": "suspended", "reapprove": "active", "revoke": "revoked",
		"void_approval": "proposed", "close": "closed", "reject": "closed", "withdraw": "closed", "expire": "closed",
	}
	if to := becomes[change]; to != "" {
		f.state, f.cause = to, refs[identity.RefCause]
		if to != "proposed" && to != "closed" && refs[identity.RefThesisVersion] == "" {
			return fmt.Errorf("%w: the fief %s came to %s with no version of its thesis", errNotRebuilt, id, to)
		}
	}
	// An approval of the fief or a reactivation that brings rules is one decision with two
	// entries: its own and the rules'.
	twice := (change == "reapprove" || change == "change_rules") && slices.Contains(f.approvals, refs[identity.RefApproval])
	if a := refs[identity.RefApproval]; a != "" && !twice {
		f.approvals = append(f.approvals, a)
	}
	return nil
}

// auditCheck compares the audit log with the database of a test's fixture.
type auditCheck struct {
	pool   *pgxpool.Pool
	unread fiefs.ID
}

// checkLater has the audit log of f checked at the end of the test. The pool is its own, as a
// test may close f's.
func (f *ledgerFixture) checkLater(t *testing.T, dsn string) {
	t.Helper()
	t.Cleanup(func() {
		if t.Failed() || t.Skipped() || f.byHand {
			return
		}
		ctx := context.WithoutCancel(t.Context())
		pool, err := newPoolOf(ctx, dsn, func(cfg *pgxpool.Config) { cfg.MaxConns = 2 })
		noErr(t, "connecting for the audit log", err)
		defer pool.Close()
		(&auditCheck{pool: pool, unread: f.unread}).run(ctx, t)
	})
}

// auditLogOf writes the entries that wait, as the core's worker does, verifies the chain,
// and returns what the log alone says happened. It takes the entries in the order of their
// jobs' IDs, which is the order in which the changes of any one record were made
// (auditWriter.drain), also of an entry the log refused at first.
func (f *auditCheck) auditLogOf(ctx context.Context, t *testing.T) *rebuilt {
	t.Helper()
	log := identitypg.New(f.pool)
	f.writeEntries(ctx, t, log)
	if _, err := identityapp.VerifyAuditChain(ctx, log, nil); err != nil {
		t.Errorf("the chain of the audit log: %v", err)
	}
	out := &rebuilt{unread: string(f.unread), intents: map[string]*rebuiltIntent{}, fiefs: map[string]*rebuiltFief{}}
	byJob := map[int64]identity.AuditEntry{}
	noErr(t, "reading the audit log", log.AuditChain(ctx, func(e *identity.ChainedAuditEntry) error {
		if e.OutboxJob != nil {
			byJob[*e.OutboxJob] = e.AuditEntry
		}
		return nil
	}))
	for _, job := range slices.Sorted(maps.Keys(byJob)) {
		e := byJob[job]
		noErr(t, "rebuilding", errors.Join(out.versioned(&e), out.add(&e)))
	}
	return out
}

// writeEntries writes every entry the outbox holds to the log, as the core does.
func (f *auditCheck) writeEntries(ctx context.Context, t *testing.T, log *identitypg.Store) {
	t.Helper()
	noErr(t, "writing the entries that wait", auditWriterOver(t, f.pool, log).drain(ctx, 0))
}

// linesOf returns the rows of a query as the log would say them: the columns, all text, with
// the IDs in it as an entry names them, joined by a "|".
func (f *auditCheck) linesOf(ctx context.Context, t *testing.T, ids int, sql string) []string {
	t.Helper()
	rows, err := f.pool.Query(ctx, sql)
	noErr(t, "reading what is stored", err)
	defer rows.Close()
	var out []string
	for rows.Next() {
		values, err := rows.Values()
		noErr(t, "reading what is stored", err)
		line := make([]string, 0, len(values))
		for i, v := range values {
			s, text := v.(string)
			if !text {
				t.Fatalf("the query says %T, not a text", v)
			}
			if i < ids && s != "" {
				s = identity.RecordID(s)
			}
			line = append(line, s)
		}
		out = append(out, strings.Join(line, "|"))
	}
	noErr(t, "reading what is stored", rows.Err())
	slices.Sort(out)
	return out
}

// run compares what the audit log alone says with what is stored: criterion 8 of the first
// milestone (D-233, D-250). The fixture does it at the end of every test.
func (f *auditCheck) run(ctx context.Context, t *testing.T) {
	t.Helper()
	log := f.auditLogOf(ctx, t)
	same := func(what string, got []string, ids int, sql string) {
		t.Helper()
		slices.Sort(got)
		if want := f.linesOf(ctx, t, ids, sql); !slices.Equal(got, want) {
			t.Errorf("%s by the audit log alone:\n%s\nand as stored:\n%s", what, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	intents := make([]string, 0, len(log.intents))
	for id, i := range log.intents {
		intents = append(intents, strings.Join([]string{id, i.fief, i.decision, i.routing, i.approval, i.state, i.order}, "|"))
	}
	// The log names the rules that denied, and not each one that was asked. Of a sale that a
	// test turned an agent's intent into, it only says what became of it.
	same("the intents, decisions, approvals and orders", intents, 2, `
		SELECT i.intent_id, i.fief_id,
			CASE WHEN i.origin = 'agent' THEN d.policy_version || CASE d.outcome WHEN 'deny' THEN ' ' || array_to_string(d.rules, ' ') ELSE '' END ELSE '' END,
			COALESCE(r.policy_version || CASE r.outcome WHEN 'deny' THEN ' ' || array_to_string(r.rules, ' ') ELSE '' END, ''),
			COALESCE(r.approval_ref, s.approval_id, ''), CASE WHEN i.origin = 'agent' OR s.intent_id IS NOT NULL OR i.state <> 'routed' THEN i.state ELSE '' END, COALESCE(o.state, '')
		FROM execution.intent i LEFT JOIN execution.policy_decision d USING (intent_id)
			LEFT JOIN execution.routing_decision r USING (intent_id) LEFT JOIN execution.broker_order o USING (intent_id)
			LEFT JOIN execution.owner_sale s USING (intent_id)
		WHERE i.origin = 'agent' OR s.intent_id IS NOT NULL OR o.state IS NOT NULL OR i.state <> 'routed'
			OR EXISTS (SELECT FROM identity.audit_log l WHERE l.refs @> jsonb_build_array(jsonb_build_object('kind', 'intent', 'id', i.intent_id)))`)
	same("the fills", log.fills, 3, "SELECT i.fief_id, f.intent_id, f.execution_id FROM execution.fill f JOIN execution.intent i USING (intent_id)")
	same("the direct trades", log.outside, 2, "SELECT account_id, execution_id FROM execution.outside_fill")
	same("the fills kept aside", log.kept, 1, "SELECT execution_id, why FROM execution.unbooked_fill")
	same("the kills", log.kills, 2, "SELECT kill_id::text, scope_id FROM fiefs.kill")
	same("the kills cleared", log.cleared, 1, "SELECT kill_id::text, approval_ref FROM fiefs.kill_clear WHERE kill_id = seen_kill_id")
	held, approvals := make([]string, 0, len(log.fiefs)), []string{}
	for id, was := range log.fiefs {
		held = append(held, id+"|"+was.state+"|"+was.cause)
		for _, a := range was.approvals {
			approvals = append(approvals, id+"|"+a)
		}
	}
	same("the fiefs", held, 1, "SELECT fief_id, state, suspension || voided FROM fiefs.fief")
	same("the approvals of the fiefs", approvals, 1, "SELECT fief_id, approval_ref FROM fiefs.decision WHERE approval_ref <> ''")
}
