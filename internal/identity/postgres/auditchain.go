package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

var _ app.AuditChain = (*Store)(nil)

// auditChainLock is the advisory lock key that serializes the writers of the
// audit log, across transactions and processes, until each has committed:
// "audit" in ASCII.
const auditChainLock int64 = 0x6175646974

// auditChainBatch is how many entries AuditChain reads at once.
const auditChainBatch = 1000

// errAuditSequence reports a sequence of entry IDs that is behind the log, as
// after a restore that left it out: an entry under such an ID would not be the
// newest.
var errAuditSequence = errors.New("the sequence of audit entry IDs is behind the log")

// pendingAudit is an entry to append: where to put the ID it gets, and the
// outbox job that carried it, if any.
type pendingAudit struct {
	entry identity.AuditEntry
	seq   *int64
	job   *int64
}

// appendNow appends p in a transaction of its own.
func (s *Store) appendNow(ctx context.Context, p *pendingAudit) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return appendChained(ctx, tx, []pendingAudit{*p}) })
	if err != nil {
		return fmt.Errorf("in a transaction: %w", err)
	}
	return nil
}

// appendChained appends entries to the audit log in tx, each after the one
// before it in the chain (D-250). It takes the chain's lock, which tx holds
// until it ends, so the newest entry it then reads stays the newest until its
// own are visible, and two writers can't both follow the same one. An entry
// whose outbox job is in the log already is left out, and gets no ID.
func appendChained(ctx context.Context, tx pgx.Tx, entries []pendingAudit) error {
	if len(entries) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", auditChainLock); err != nil {
		return fmt.Errorf("appending an audit entry: waiting for the chain: %w", err)
	}
	// A statement of its own: it sees what the last holder of the lock
	// committed.
	head, ids, err := newestAudit(ctx, tx, len(entries))
	if err != nil {
		return fmt.Errorf("appending an audit entry: %w", err)
	}
	for i := range entries {
		p := &entries[i]
		if ids[i] <= head.ID {
			return fmt.Errorf("appending an audit entry (%s): %w", p.entry.Action, errAuditSequence)
		}
		c, chainErr := head.Chain(&p.entry, ids[i], p.job)
		if chainErr != nil {
			return fmt.Errorf("appending an audit entry (%s): %w", p.entry.Action, chainErr)
		}
		wrote, insertErr := insertChained(ctx, tx, &c)
		if insertErr != nil {
			return fmt.Errorf("appending an audit entry (%s): %w", p.entry.Action, insertErr)
		}
		if wrote {
			head = identity.AuditHead{ID: c.Seq, Hash: c.Hash}
			*p.seq = c.Seq
		}
	}
	return nil
}

// AuditHead returns the newest entry's ID and hash as they are stored, zero for
// an empty log. It checks nothing (see app.VerifyAuditChain) and doesn't wait
// for writers.
func (s *Store) AuditHead(ctx context.Context) (identity.AuditHead, error) {
	h, _, err := newestAudit(ctx, s.db(ctx), 0)
	if err != nil {
		return identity.AuditHead{}, fmt.Errorf("the audit log's head: %w", err)
	}
	return h, nil
}

// newestAudit returns the newest entry's ID and hash, zero for an empty log,
// and the IDs of the next n entries.
func newestAudit(ctx context.Context, q querier, n int) (identity.AuditHead, []int64, error) {
	var (
		id   *int64
		hash []byte
		ids  []int64
	)
	err := q.QueryRow(ctx, `
		SELECT newest.id, newest.entry_hash, ARRAY(SELECT nextval('identity.audit_log_id_seq') FROM generate_series(1, $1::int))
		FROM (SELECT) AS one LEFT JOIN (SELECT id, entry_hash FROM identity.audit_log ORDER BY id DESC LIMIT 1) AS newest ON true`, n).
		Scan(&id, &hash, &ids)
	if err != nil {
		return identity.AuditHead{}, nil, fmt.Errorf("reading the newest: %w", err)
	}
	if id == nil {
		return identity.AuditHead{}, ids, nil
	}
	h, ok := hashOf(hash)
	if !ok {
		return identity.AuditHead{}, nil, fmt.Errorf("%w: audit entry %d: hash", errBadRow, *id)
	}
	return identity.AuditHead{ID: *id, Hash: h}, ids, nil
}

// insertChained inserts c and reports whether it did: not when the entry of
// its outbox job is there already.
func insertChained(ctx context.Context, tx pgx.Tx, c *identity.ChainedAuditEntry) (bool, error) {
	refs := make([]refJSON, 0, len(c.Refs))
	for _, r := range c.Refs {
		refs = append(refs, refJSON{Kind: string(r.Kind), ID: r.ID})
	}
	blob, err := json.Marshal(refs)
	if err != nil {
		return false, fmt.Errorf("references: %w", err)
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO identity.audit_log (id, at, actor_kind, actor_id, action, outcome, refs, outbox_job_id,
			chain_version, chained_by_upgrade, prev_hash, entry_hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (outbox_job_id) DO NOTHING`,
		c.Seq, c.At, string(c.Actor.Kind), c.Actor.ID, string(c.Action), string(c.Outcome), blob, c.OutboxJob,
		c.Version, c.ChainedByUpgrade, c.Previous[:], c.Hash[:])
	if err != nil {
		return false, fmt.Errorf("inserting: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// AuditChain calls visit with every entry of the log as it is stored, oldest
// first, from one snapshot in a read-only transaction, a batch at a time, so
// that a long log needs no long statement and writers don't wait. It stops at
// visit's first error, and returns it wrapped. A row that is no entry fails
// with an *identity.AuditChainError.
func (s *Store) AuditChain(ctx context.Context, visit func(e *identity.ChainedAuditEntry) error) error {
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			DECLARE audit_chain NO SCROLL CURSOR FOR
			SELECT id, at, actor_kind, actor_id, action, outcome, refs, outbox_job_id, chain_version, chained_by_upgrade, prev_hash, entry_hash
			FROM identity.audit_log ORDER BY id`); err != nil {
			return fmt.Errorf("opening the log: %w", err)
		}
		for {
			rows, err := tx.Query(ctx, "FETCH "+strconv.Itoa(auditChainBatch)+" FROM audit_chain")
			if err != nil {
				return fmt.Errorf("reading a batch: %w", err)
			}
			n, err := visitChain(rows, visit)
			if err != nil || n == 0 {
				return err
			}
		}
	})
	if err != nil {
		return fmt.Errorf("reading the audit chain: %w", err)
	}
	return nil
}

// visitChain calls visit with the entry of each of rows, which it closes, and
// returns how many there were.
func visitChain(rows pgx.Rows, visit func(e *identity.ChainedAuditEntry) error) (int, error) {
	defer rows.Close()
	n := 0
	for ; rows.Next(); n++ {
		var r chainRow
		if err := rows.Scan(&r.id, &r.at, &r.actorKind, &r.actorID, &r.action, &r.outcome, &r.refs, &r.job, &r.version, &r.upgraded, &r.previous, &r.hash); err != nil {
			return n, fmt.Errorf("scanning an audit entry: %w", err)
		}
		e, ok := r.entry()
		if !ok {
			return n, &identity.AuditChainError{Entry: r.id, Damage: identity.DamageUnreadable}
		}
		if err := visit(&e); err != nil {
			return n, err
		}
	}
	if err := rows.Err(); err != nil {
		return n, fmt.Errorf("reading a batch: %w", err)
	}
	return n, nil
}

// chainRow is a row of the log as it may be after someone changed it: any
// column but its ID may be NULL, whatever the table's constraints say.
type chainRow struct {
	id                                  int64
	at                                  pgtype.Timestamptz
	actorKind, actorID, action, outcome *string
	refs                                []byte
	job                                 *int64
	version                             *int16
	upgraded                            *bool
	previous, hash                      []byte
}

// entry returns the entry r holds, and whether it holds one. It does not ask
// whether the domain would accept it: its hash says whether it is the one that
// was written.
func (r *chainRow) entry() (identity.ChainedAuditEntry, bool) {
	refs, refsOK := refsOf(r.refs)
	previous, previousOK := hashOf(r.previous)
	hash, hashOK := hashOf(r.hash)
	if !r.complete() || !refsOK || !previousOK || !hashOK {
		return identity.ChainedAuditEntry{}, false
	}
	return identity.ChainedAuditEntry{
		AuditEntry: identity.AuditEntry{
			Seq: r.id, At: r.at.Time.UTC(), Actor: identity.Actor{Kind: identity.ActorKind(*r.actorKind), ID: *r.actorID},
			Action: identity.AuditAction(*r.action), Outcome: identity.AuditOutcome(*r.outcome), Refs: refs,
		},
		Version: int(*r.version), OutboxJob: r.job, ChainedByUpgrade: *r.upgraded, Previous: previous, Hash: hash,
	}, true
}

// complete reports whether r has a value in every column that must have one, a
// real time among them; refs and the hashes are read apart.
func (r *chainRow) complete() bool {
	texts := []*string{r.actorKind, r.actorID, r.action, r.outcome}
	return !slices.Contains(texts, nil) && r.version != nil && r.upgraded != nil &&
		r.at.Valid && r.at.InfinityModifier == pgtype.Finite
}

// refsOf reads the refs column strictly: an array of objects with a kind and
// an ID, both text, and nothing else. A key someone added would not be in the
// hash, so it makes the row no entry.
func refsOf(blob []byte) ([]identity.Ref, bool) {
	var raw []map[string]any
	if err := json.Unmarshal(blob, &raw); err != nil || raw == nil {
		return nil, false
	}
	refs := make([]identity.Ref, 0, len(raw))
	for _, r := range raw {
		kind, kindOK := r["kind"].(string)
		id, idOK := r["id"].(string)
		if !kindOK || !idOK || len(r) != 2 {
			return nil, false
		}
		refs = append(refs, identity.Ref{Kind: identity.RefKind(kind), ID: id})
	}
	return refs, true
}

// hashOf returns b as a hash, and whether it is one.
func hashOf(b []byte) (identity.AuditHash, bool) {
	if len(b) != len(identity.AuditHash{}) {
		return identity.AuditHash{}, false
	}
	return identity.AuditHash(b), true
}
