package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

var _ app.Auditor = (*Store)(nil)

// refJSON is how a reference is stored in the refs column.
type refJSON struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// AppendAudit adds e to the audit log, at the end of its chain (D-250). In a
// transaction (see Atomically) it is written when that transaction is about to
// commit, with it or not at all, and e.Seq is set then; without one, it is
// written now. It validates e first and fails without writing when it is no
// record the domain accepts. The table gives the core's role INSERT and SELECT
// only (migration 0004).
func (s *Store) AppendAudit(ctx context.Context, e *identity.AuditEntry) error {
	if err := e.Validate(); err != nil {
		return fmt.Errorf("appending an audit entry: %w", err)
	}
	p := pendingAudit{entry: *e, seq: &e.Seq}
	if c, ok := ctx.Value(txKey{}).(*change); ok {
		c.entries = append(c.entries, p)
		return nil
	}
	return s.appendNow(ctx, &p)
}

// AppendAuditOnce adds e to the audit log under key, the ID of the River job
// that carries it, and reports whether it did: an entry already written under
// key is left as it is, so a worker that runs twice, or whose commit was not
// acknowledged, writes the entry once (D-211). e keeps the time of the change
// it records. It validates e first and fails without writing when it is no
// record the domain accepts; e.Seq is set when the entry was written. It is a
// transaction of its own.
func (s *Store) AppendAuditOnce(ctx context.Context, key int64, e *identity.AuditEntry) (bool, error) {
	if err := e.Validate(); err != nil {
		return false, fmt.Errorf("appending an audit entry: %w", err)
	}
	var seq int64
	if err := s.appendNow(ctx, &pendingAudit{entry: *e, seq: &seq, job: &key}); err != nil {
		return false, err
	}
	if seq == 0 {
		return false, nil
	}
	e.Seq = seq
	return true, nil
}

// OutboxEntry is an entry with the ID of the River job that carries it.
type OutboxEntry struct {
	Job   int64
	Entry identity.AuditEntry
}

// AppendAuditBatch adds the entries to the audit log in their order, each as
// AppendAuditOnce does, in one transaction: all of them or, when it fails, none.
func (s *Store) AppendAuditBatch(ctx context.Context, entries []OutboxEntry) error {
	var seq int64
	pending := make([]pendingAudit, len(entries))
	for i := range entries {
		e := &entries[i]
		if err := e.Entry.Validate(); err != nil {
			return fmt.Errorf("appending an audit entry: %w", err)
		}
		pending[i] = pendingAudit{entry: e.Entry, seq: &seq, job: &e.Job}
	}
	if err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return appendChained(ctx, tx, pending) }); err != nil {
		return fmt.Errorf("appending audit entries: %w", err)
	}
	return nil
}

// AuditReady returns nil when an entry could be appended now: the log is there, this role
// may append to it, and nobody has locked it against that. It appends nothing.
func (s *Store) AuditReady(ctx context.Context) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "LOCK TABLE identity.audit_log IN ROW EXCLUSIVE MODE NOWAIT"); err != nil {
			return fmt.Errorf("asking whether the audit log takes entries: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("in a transaction: %w", err)
	}
	return nil
}

// AuditEntries returns the page of entries f selects, newest first, and the
// cursor of the next page (zero on the last). The filter must be valid.
func (s *Store) AuditEntries(ctx context.Context, f *identity.AuditFilter) (app.AuditPage, error) {
	if err := f.Validate(); err != nil {
		return app.AuditPage{}, fmt.Errorf("listing audit entries: %w", err)
	}
	size := f.PageSize()
	q := auditQuery(f)
	rows, err := s.db(ctx).Query(ctx, q.text, q.args...)
	if err != nil {
		return app.AuditPage{}, fmt.Errorf("listing audit entries: %w", err)
	}
	entries, err := pgx.CollectRows(rows, scanAudit)
	if err != nil {
		return app.AuditPage{}, fmt.Errorf("listing audit entries: %w", err)
	}
	page := app.AuditPage{Entries: entries}
	if len(entries) > size {
		page.Entries = entries[:size]
		page.Next = entries[size-1].Seq
	}
	return page, nil
}

// auditSQL is a statement and its arguments.
type auditSQL struct {
	text string
	args []any
}

// auditQuery returns the SELECT for the page f asks for. The conditions are
// fixed text with numbered placeholders; the values only ever travel as
// arguments.
func auditQuery(f *identity.AuditFilter) auditSQL {
	var (
		where []string
		args  []any
	)
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(cond, "$$", "$"+strconv.Itoa(len(args))))
	}
	if f.ActorKind != "" {
		add("actor_kind = $$", string(f.ActorKind))
	}
	if f.ActorID != "" {
		add("actor_id = $$", f.ActorID)
	}
	addWhat(f, add)
	if !f.From.IsZero() {
		add("at >= $$", f.From)
	}
	if !f.To.IsZero() {
		add("at < $$", f.To)
	}
	if f.Before != 0 {
		add("id < $$", f.Before)
	}
	query := `SELECT id, at, actor_kind, actor_id, action, outcome, refs FROM identity.audit_log`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	// One more than the page, to know whether another follows.
	args = append(args, f.PageSize()+1)
	return auditSQL{text: query + " ORDER BY id DESC LIMIT $" + strconv.Itoa(len(args)), args: args}
}

// addWhat adds, through add, the conditions of the action, the set of actions
// and the outcome f selects.
func addWhat(f *identity.AuditFilter, add func(cond string, v any)) {
	if f.Action != "" {
		add("action = $$", string(f.Action))
	}
	if len(f.Actions) > 0 {
		names := make([]string, 0, len(f.Actions))
		for _, a := range f.Actions {
			names = append(names, string(a))
		}
		add("action = ANY($$)", names)
	}
	if f.Outcome != "" {
		add("outcome = $$", string(f.Outcome))
	}
}

// scanAudit reads a row of the audit_log columns AuditEntries selects.
func scanAudit(row pgx.CollectableRow) (identity.AuditEntry, error) {
	var (
		e                          identity.AuditEntry
		actorKind, action, outcome string
		blob                       []byte
		at                         time.Time
	)
	if err := row.Scan(&e.Seq, &at, &actorKind, &e.Actor.ID, &action, &outcome, &blob); err != nil {
		return identity.AuditEntry{}, fmt.Errorf("scanning an audit entry: %w", err)
	}
	var refs []refJSON
	if err := json.Unmarshal(blob, &refs); err != nil {
		return identity.AuditEntry{}, fmt.Errorf("%w: audit entry %d: refs", errBadRow, e.Seq)
	}
	e.At, e.Actor.Kind = at.UTC(), identity.ActorKind(actorKind)
	e.Action, e.Outcome = identity.AuditAction(action), identity.AuditOutcome(outcome)
	for _, r := range refs {
		e.Refs = append(e.Refs, identity.Ref{Kind: identity.RefKind(r.Kind), ID: r.ID})
	}
	if err := e.Validate(); err != nil {
		return identity.AuditEntry{}, fmt.Errorf("%w: audit entry %d: %w", errBadRow, e.Seq, err)
	}
	return e, nil
}
