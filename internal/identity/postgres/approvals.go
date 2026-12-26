package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

var (
	_ app.ApprovalStore = (*Store)(nil)
	_ app.ApprovalStore = (*Approvals)(nil)
)

// DB is what Approvals runs its statements on: a pool that joins the
// transaction a context carries, as the core's does, so the use of an approval
// commits with the change it is for. A bare *pgxpool.Pool isn't one.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	// Join returns ctx carrying tx, which the statements run with it join.
	Join(ctx context.Context, tx pgx.Tx) context.Context
}

// Approvals is the approvals in the identity schema for the contexts that ask
// for them (app.Approvals), in the transactions of those contexts. Store is the
// owner's side of the same table.
type Approvals struct {
	approvalTable

	pool DB
}

// NewApprovals returns the approvals over db. Run Migrate first.
func NewApprovals(db DB) *Approvals {
	return &Approvals{pool: db, approvalTable: approvalTable{on: func(context.Context) executor { return executor{db} }}}
}

// Atomically runs fn in one transaction, which every store on the same DB
// joins through the context it hands on. Inside another one it is a savepoint.
func (a *Approvals) Atomically(ctx context.Context, fn func(ctx context.Context) error) error {
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error { return fn(a.pool.Join(ctx, tx)) })
	if err != nil {
		return fmt.Errorf("in a transaction: %w", inForce(err))
	}
	return nil
}

// inForceCheck is the constraint that an approval being given or used is still in
// force as its transaction commits (migration 0020).
const inForceCheck = "approvals_in_force"

// inForce returns err, saying what is gone when it is that an approval was no
// longer in force: identity.ErrNotApproved, with app.ErrUnknownPasskey or
// app.ErrUnknownSession.
func inForce(err error) error {
	refused, ok := errors.AsType[*pgconn.PgError](err)
	if !ok || refused.ConstraintName != inForceCheck {
		return err
	}
	gone := app.ErrUnknownSession
	if refused.Detail == "passkey" {
		gone = app.ErrUnknownPasskey
	}
	return fmt.Errorf("%w: %w: %w", identity.ErrNotApproved, gone, err)
}

// JoinedTaker is a taker for app.WithApprovalKinds over this package's Store: the
// context it hands on also carries the approval's transaction to db, so the
// stores of the context that asks, which run on db, write in it.
type JoinedTaker struct {
	db   DB
	next app.ApprovalTaker
}

// NewJoinedTaker returns taker, joined to the approval's transaction on db.
func NewJoinedTaker(db DB, taker app.ApprovalTaker) *JoinedTaker {
	return &JoinedTaker{db: db, next: taker}
}

// JoinedKinds returns kinds for the owner's side (app.WithApprovalKinds over this
// package's Store): each taker, ender and voider, and Unacted, with the Store's transaction
// joined on db. The consumers' side (NewApprovals over db) is given kinds as they are,
// since its transactions are on db already.
func JoinedKinds(db DB, kinds app.ApprovalKinds) app.ApprovalKinds {
	out := make(app.ApprovalKinds, len(kinds))
	for kind := range kinds {
		rules := kinds[kind]
		if rules.Taker != nil {
			rules.Taker = NewJoinedTaker(db, rules.Taker)
		}
		if rules.Ender != nil {
			rules.Ender = &joinedEnder{db: db, next: rules.Ender}
		}
		if rules.Voider != nil {
			rules.Voider = &joinedEnder{db: db, next: rules.Voider}
		}
		if rules.Unacted != nil {
			rules.Unacted = joinedUnacted(db, rules.Unacted)
		}
		out[kind] = rules
	}
	return out
}

// joinedEnder is to an ender what JoinedTaker is to a taker.
type joinedEnder struct {
	db   DB
	next app.ApprovalEnder
}

// ApprovalEnded has the ender act in the transaction ctx carries.
func (j *joinedEnder) ApprovalEnded(ctx context.Context, ended *identity.Approval) error {
	c, ok := ctx.Value(txKey{}).(*change)
	if !ok {
		return errNoTransaction
	}
	if err := j.next.ApprovalEnded(j.db.Join(ctx, c), ended); err != nil {
		return fmt.Errorf("in the transaction that ends the approval: %w", err)
	}
	return nil
}

// joinedUnacted has unacted read in the transaction ctx carries.
func joinedUnacted(db DB, unacted func(context.Context) ([]identity.ApprovalID, error)) func(context.Context) ([]identity.ApprovalID, error) {
	return func(ctx context.Context) ([]identity.ApprovalID, error) {
		c, ok := ctx.Value(txKey{}).(*change)
		if !ok {
			return nil, errNoTransaction
		}
		return unacted(db.Join(ctx, c))
	}
}

// errNoTransaction reports a taker or an ender called outside the store's transaction.
var errNoTransaction = errors.New("no transaction to join")

// TakeApproval has the taker act in the transaction ctx carries.
func (j *JoinedTaker) TakeApproval(ctx context.Context, request *identity.ApprovalRequest, approve app.Approve) (identity.ApprovalVerdict, error) {
	c, ok := ctx.Value(txKey{}).(*change)
	if !ok {
		return identity.ApprovalVerdict{}, errNoTransaction
	}
	verdict, err := j.next.TakeApproval(j.db.Join(ctx, c), request, approve)
	if err != nil {
		return identity.ApprovalVerdict{}, fmt.Errorf("in the approval's transaction: %w", err)
	}
	return verdict, nil
}

// approvalTable is identity.approvals, on whatever on says a context's
// statements run on.
type approvalTable struct {
	on func(ctx context.Context) executor
}

// approvalColumns are the columns scanApproval reads, in its order.
const approvalColumns = `id, kind, subject, content_format, content, requested_at, expires_at, state, decided_at, decided_in,
	nonce, signed_origin, credential_id, public_key, authenticator_data, client_data_json, signature, ended_at, refused_by`

// AddApproval stores a new open approval.
func (t approvalTable) AddApproval(ctx context.Context, a *identity.Approval) error {
	r := &a.Request
	_, err := t.on(ctx).Exec(ctx, `
		INSERT INTO identity.approvals (id, kind, subject, content_format, content, requested_at, expires_at, state)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		string(r.ID), string(r.Item.Kind), r.Item.Subject, r.Item.Content.Format, r.Item.Content.Bytes, r.RequestedAt, r.ExpiresAt, string(a.State))
	if err != nil {
		return fmt.Errorf("storing approval %s: %w", r.ID, err)
	}
	return nil
}

// Approval returns the approval id, or an error wrapping
// app.ErrUnknownApproval.
func (t approvalTable) Approval(ctx context.Context, id identity.ApprovalID) (identity.Approval, error) {
	return t.one(ctx, `SELECT `+approvalColumns+` FROM identity.approvals WHERE id = $1`, string(id))
}

// HoldApproval is Approval with the row locked until the transaction ends.
func (t approvalTable) HoldApproval(ctx context.Context, id identity.ApprovalID) (identity.Approval, error) {
	return t.one(ctx, `SELECT `+approvalColumns+` FROM identity.approvals WHERE id = $1 FOR NO KEY UPDATE`, string(id))
}

// ApprovalEntered reports whether the audit log holds the owner's approval of a
// in the session and with the passkey a names. The core's role can add to the
// log but not change it, and its chain shows what was added by hand.
func (t approvalTable) ApprovalEntered(ctx context.Context, a *identity.Approval) (bool, error) {
	if a.Signature == nil {
		return false, nil
	}
	key := identity.Passkey{CredentialID: a.Signature.CredentialID}
	var entered bool
	err := t.on(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT FROM identity.audit_log
		WHERE action = 'approval_approved' AND outcome = 'ok' AND actor_kind = 'owner' AND actor_id = $1
			AND refs @> jsonb_build_array(jsonb_build_object('kind', 'approval', 'id', $2::text), jsonb_build_object('kind', 'passkey', 'id', $3::text)))`,
		string(a.DecidedIn), string(a.Request.ID), key.ID()).Scan(&entered)
	if err != nil {
		return false, fmt.Errorf("reading the audit entry of approval %s: %w", a.Request.ID, err)
	}
	return entered, nil
}

// PendingApproval returns the pending approval of kind for subject, or an error
// wrapping app.ErrUnknownApproval. It takes the pair's advisory lock, then the
// row's, until the transaction ends: the first so two first requests for one
// subject don't meet at the unique index, the second so the owner's decision
// or a use waits.
func (t approvalTable) PendingApproval(ctx context.Context, kind identity.ApprovalKind, subject string) (identity.Approval, error) {
	if _, err := t.on(ctx).Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('identity approval ' || $1 || ' ' || $2, 0))`, string(kind), subject); err != nil {
		return identity.Approval{}, fmt.Errorf("locking the approvals of a subject: %w", err)
	}
	return t.one(ctx, `SELECT `+approvalColumns+` FROM identity.approvals
		WHERE kind = $1 AND subject = $2 AND state IN ('open', 'approved') FOR NO KEY UPDATE`, string(kind), subject)
}

// MoveApproval stores next if the approval is still in the state was, or fails
// with an error wrapping app.ErrApprovalMoved. The conditions are the UPDATE's
// own: one that waited for another transaction's step checks them against the
// row that transaction left, so of two steps from one state one finds nothing
// to update.
func (t approvalTable) MoveApproval(ctx context.Context, was identity.ApprovalState, next *identity.Approval) error {
	content := next.Request.Item.Content.Hash()
	var before *time.Time // the step's time, when it must be before the expiry
	switch next.State {
	case identity.ApprovalApproved, identity.ApprovalDenied:
		before = &next.DecidedAt
	case identity.ApprovalUsed, identity.ApprovalRefused:
		before = &next.EndedAt
	case identity.ApprovalOpen, identity.ApprovalExpired, identity.ApprovalSuperseded, identity.ApprovalWithdrawn:
	}
	sig := signatureColumns(next.Signature)
	tag, err := t.on(ctx).Exec(ctx, `
		UPDATE identity.approvals SET state = $4, decided_at = $5, decided_in = $6, ended_at = $7,
			nonce = $8, signed_origin = $9, credential_id = $10, public_key = $11, authenticator_data = $12, client_data_json = $13, signature = $14, refused_by = $16
		WHERE id = $1 AND state = $2 AND content_sha256 = $3 AND ($15::timestamptz IS NULL OR expires_at > $15)`,
		string(next.Request.ID), string(was), content[:], string(next.State), timeOrNull(next.DecidedAt), textOrNull(string(next.DecidedIn)), timeOrNull(next.EndedAt),
		sig.nonce, sig.origin, sig.credential, sig.key, sig.authenticator, sig.client, sig.signature, before, textOrNull(next.RefusedBy))
	if err != nil {
		return fmt.Errorf("storing the next step of approval %s: %w", next.Request.ID, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %s", app.ErrApprovalMoved, next.Request.ID)
	}
	return nil
}

// pendingAt holds for the approvals the owner can still do something about at $1.
const pendingAt = `state IN ('open', 'approved') AND expires_at > $1`

// PendingApprovals returns up to limit approvals that are pending at at, in the
// order of their cursors, from the one that follows after. It reads no content.
func (t approvalTable) PendingApprovals(ctx context.Context, at time.Time, after identity.ApprovalCursor, limit int) ([]identity.ApprovalSummary, error) {
	return t.summaries(ctx, `SELECT `+summaryColumns+` FROM identity.approvals
		WHERE `+pendingAt+` AND (expires_at, id) > ($2, $3) ORDER BY expires_at, id LIMIT $4`,
		at, after.ExpiresAt, string(after.ID), limit)
}

// CountPendingApprovals returns how many approvals of kind are pending at at.
func (t approvalTable) CountPendingApprovals(ctx context.Context, kind identity.ApprovalKind, at time.Time) (int, error) {
	var n int
	if err := t.on(ctx).QueryRow(ctx, `SELECT count(*) FROM identity.approvals WHERE `+pendingAt+` AND kind = $2`, at, string(kind)).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting approvals: %w", err)
	}
	return n, nil
}

// CountApprovalRequests returns how many approvals of kind were requested for
// subject since since.
func (t approvalTable) CountApprovalRequests(ctx context.Context, kind identity.ApprovalKind, subject string, since time.Time) (int, error) {
	var n int
	if err := t.on(ctx).QueryRow(ctx, `SELECT count(*) FROM identity.approvals WHERE kind = $1 AND subject = $2 AND requested_at > $3`,
		string(kind), subject, since).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting the requests for a subject: %w", err)
	}
	return n, nil
}

// standing holds for an approved approval a that may still be used: its passkey
// works, and its round runs.
const standing = `EXISTS (SELECT FROM identity.passkeys p WHERE p.credential_id = a.credential_id AND p.disabled_at IS NULL)
	AND a.round = (SELECT round FROM identity.approval_round)`

// ApprovalStands reports whether the passkey that signed the approval id still
// works, and the round it was given in still runs. It locks nothing.
func (t approvalTable) ApprovalStands(ctx context.Context, id identity.ApprovalID) (bool, error) {
	var stands bool
	err := t.on(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT FROM identity.approvals a WHERE a.id = $1 AND `+standing+`)`, string(id)).Scan(&stands)
	if err != nil {
		return false, fmt.Errorf("checking that approval %s stands: %w", id, err)
	}
	return stands, nil
}

// VoidApprovals returns every approval approved and not used that no longer
// stands, and every open request that waited as the last round ended, whatever
// its expiry, and locks it. It passes over one that another transaction holds.
func (t approvalTable) VoidApprovals(ctx context.Context) ([]identity.Approval, error) {
	return t.many(ctx, `SELECT `+approvalColumns+` FROM identity.approvals a
		WHERE (state = 'approved' AND NOT (`+standing+`))
			OR (state = 'open' AND EXISTS (SELECT FROM identity.approval_requests_void v WHERE v.approval_id = a.id))
		ORDER BY kind, subject FOR NO KEY UPDATE OF a SKIP LOCKED`)
}

// UsedApprovals returns every used approval that the passkey credentialID signed and whose
// end isn't owed, by kind and subject. It reads no content and locks nothing.
func (t approvalTable) UsedApprovals(ctx context.Context, credentialID []byte) ([]identity.ApprovalSummary, error) {
	return t.summaries(ctx, `SELECT `+summaryColumns+` FROM identity.approvals
		WHERE state = 'used' AND credential_id = $1 AND NOT EXISTS (SELECT FROM identity.approval_ends_owed WHERE approval_id = id)
		ORDER BY kind, subject, decided_at`, credentialID)
}

// UsedInEndedRound returns every used approval given in the round that ended last and whose
// end isn't owed, by kind and subject. It reads no content and locks nothing.
func (t approvalTable) UsedInEndedRound(ctx context.Context) ([]identity.ApprovalSummary, error) {
	return t.summaries(ctx, `SELECT `+summaryColumns+` FROM identity.approvals
		WHERE state = 'used' AND round = (SELECT round - 1 FROM identity.approval_round)
			AND NOT EXISTS (SELECT FROM identity.approval_ends_owed WHERE approval_id = id)
		ORDER BY kind, subject, decided_at`)
}

// TakenBack reports whether the round that the approval id was given in ended while the
// passkey that signed it still works. It locks nothing.
func (t approvalTable) TakenBack(ctx context.Context, id identity.ApprovalID) (bool, error) {
	var back bool
	err := t.on(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT FROM identity.approvals a WHERE a.id = $1 AND a.round <> (SELECT round FROM identity.approval_round)
		AND EXISTS (SELECT FROM identity.passkeys p WHERE p.credential_id = a.credential_id AND p.disabled_at IS NULL))`, string(id)).Scan(&back)
	if err != nil {
		return false, fmt.Errorf("checking whether approval %s was taken back: %w", id, err)
	}
	return back, nil
}

// HoldSigner locks the row of the passkey that signed the used approval id against its
// removal until the transaction ends, or fails with an error wrapping app.ErrUnknownPasskey
// when it is gone or disabled, or there is no such approval. After it the round that the
// approval was given in is locked against its end, or it fails with app.ErrTakenBack.
func (t approvalTable) HoldSigner(ctx context.Context, id identity.ApprovalID) error {
	tag, err := t.on(ctx).Exec(ctx, `SELECT FROM identity.passkeys WHERE disabled_at IS NULL
		AND credential_id = (SELECT credential_id FROM identity.approvals WHERE id = $1 AND state = 'used') FOR SHARE`, string(id))
	if err != nil {
		return fmt.Errorf("holding a passkey: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return app.ErrUnknownPasskey
	}
	tag, err = t.on(ctx).Exec(ctx, `SELECT FROM identity.approval_round WHERE round = (SELECT round FROM identity.approvals WHERE id = $1) FOR SHARE`, string(id))
	if err != nil {
		return fmt.Errorf("holding the round of approvals: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return app.ErrTakenBack
	}
	return nil
}

// DueApprovals returns up to limit pending approvals whose expiry has come by
// at, in the order of their cursors, from the one that follows after.
func (t approvalTable) DueApprovals(ctx context.Context, at time.Time, after identity.ApprovalCursor, limit int) ([]identity.Approval, error) {
	return t.many(ctx, `SELECT `+approvalColumns+` FROM identity.approvals
		WHERE state IN ('open', 'approved') AND expires_at <= $1 AND (expires_at, id) > ($2, $3) ORDER BY expires_at, id LIMIT $4`,
		at, after.ExpiresAt, string(after.ID), limit)
}

// summaryColumns are what scanSummary reads.
const summaryColumns = `id, kind, subject, content_format, requested_at, expires_at, state, decided_at`

// summaries returns the approvals that sql, which selects summaryColumns, finds.
func (t approvalTable) summaries(ctx context.Context, sql string, args ...any) ([]identity.ApprovalSummary, error) {
	rows, err := t.on(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("listing approvals: %w", err)
	}
	found, err := pgx.CollectRows(rows, scanSummary)
	if err != nil {
		return nil, fmt.Errorf("listing approvals: %w", err)
	}
	return found, nil
}

// one returns the approval sql finds, or an error wrapping
// app.ErrUnknownApproval.
func (t approvalTable) one(ctx context.Context, sql string, args ...any) (identity.Approval, error) {
	found, err := t.many(ctx, sql, args...)
	if err != nil {
		return identity.Approval{}, err
	}
	if len(found) == 0 {
		return identity.Approval{}, app.ErrUnknownApproval
	}
	return found[0], nil
}

// many returns the approvals sql finds.
func (t approvalTable) many(ctx context.Context, sql string, args ...any) ([]identity.Approval, error) {
	rows, err := t.on(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("reading approvals: %w", err)
	}
	found, err := pgx.CollectRows(rows, scanApproval)
	if err != nil {
		return nil, fmt.Errorf("reading approvals: %w", err)
	}
	return found, nil
}

// evidenceColumns are the columns of a signature, all null without one.
type evidenceColumns struct {
	nonce, credential, key, authenticator, client, signature []byte
	origin                                                   *string
}

// signatureColumns returns the columns of s, which may be nil.
func signatureColumns(s *identity.ApprovalSignature) evidenceColumns {
	if s == nil {
		return evidenceColumns{}
	}
	return evidenceColumns{
		nonce: s.Nonce, origin: textOrNull(s.Origin.String()), credential: s.CredentialID, key: s.PublicKey,
		authenticator: s.AuthenticatorData, client: s.ClientDataJSON, signature: s.Signature,
	}
}

// scanApproval reads a row of approvalColumns.
func scanApproval(row pgx.CollectableRow) (identity.Approval, error) {
	var (
		a              identity.Approval
		r              = &a.Request
		state          string
		decided, ended *time.Time
		session        *string
		refused        *string
		e              evidenceColumns
	)
	err := row.Scan(&r.ID, &r.Item.Kind, &r.Item.Subject, &r.Item.Content.Format, &r.Item.Content.Bytes, &r.RequestedAt, &r.ExpiresAt, &state, &decided, &session,
		&e.nonce, &e.origin, &e.credential, &e.key, &e.authenticator, &e.client, &e.signature, &ended, &refused)
	if err != nil {
		return identity.Approval{}, fmt.Errorf("scanning an approval: %w", err)
	}
	r.RequestedAt, r.ExpiresAt = r.RequestedAt.UTC(), r.ExpiresAt.UTC()
	if a.State, err = identity.ParseApprovalState(state); err != nil {
		return identity.Approval{}, fmt.Errorf("approval %s: %w", r.ID, err)
	}
	if decided != nil {
		a.DecidedAt = decided.UTC()
	}
	if session != nil {
		a.DecidedIn = identity.SessionID(*session)
	}
	if refused != nil {
		a.RefusedBy = *refused
	}
	if ended != nil {
		a.EndedAt = ended.UTC()
	}
	if e.origin != nil {
		origin, err := identity.ParseOrigin(*e.origin)
		if err != nil {
			return identity.Approval{}, errors.Join(errBadRow, fmt.Errorf("approval %s: %w", r.ID, err))
		}
		a.Signature = &identity.ApprovalSignature{
			Nonce: e.nonce, Origin: origin, CredentialID: e.credential, PublicKey: e.key,
			AuthenticatorData: e.authenticator, ClientDataJSON: e.client, Signature: e.signature,
		}
	}
	return a, nil
}

// scanSummary reads a row of summaryColumns.
func scanSummary(row pgx.CollectableRow) (identity.ApprovalSummary, error) {
	var (
		s       identity.ApprovalSummary
		state   string
		decided *time.Time
	)
	if err := row.Scan(&s.ID, &s.Kind, &s.Subject, &s.Format, &s.RequestedAt, &s.ExpiresAt, &state, &decided); err != nil {
		return identity.ApprovalSummary{}, fmt.Errorf("scanning an approval: %w", err)
	}
	var err error
	if s.State, err = identity.ParseApprovalState(state); err != nil {
		return identity.ApprovalSummary{}, fmt.Errorf("approval %s: %w", s.ID, err)
	}
	s.RequestedAt, s.ExpiresAt = s.RequestedAt.UTC(), s.ExpiresAt.UTC()
	if decided != nil {
		s.DecidedAt = decided.UTC()
	}
	return s, nil
}

// timeOrNull returns at, or nil when it is zero.
func timeOrNull(at time.Time) *time.Time {
	if at.IsZero() {
		return nil
	}
	return &at
}

// textOrNull returns s, or nil when it is empty.
func textOrNull(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// UsePasskey stores used, the passkey was after one use, unless it was
// removed, disabled or used meanwhile: then it fails with an error wrapping
// app.ErrUnknownPasskey.
func (s *Store) UsePasskey(ctx context.Context, was, used *identity.Passkey) error {
	tag, err := s.db(ctx).Exec(ctx, `UPDATE identity.passkeys SET sign_count = $3, backup_state = $4, last_used_at = $5
		WHERE credential_id = $1 AND sign_count = $2 AND person_id = $6 AND disabled_at IS NULL`,
		was.CredentialID, int64(was.SignCount), int64(used.SignCount), used.BackupState, used.LastUsedAt, was.Person())
	if err != nil {
		return fmt.Errorf("recording the use of passkey %s: %w", was.ID(), err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w, or used meanwhile: %s", app.ErrUnknownPasskey, was.ID())
	}
	return nil
}

// EndApprovalRound ends the round of approvals: none given before and not used
// by then can be used any more, and no request that is open can be approved.
func (s *Store) EndApprovalRound(ctx context.Context) error {
	if _, err := s.db(ctx).Exec(ctx, `UPDATE identity.approval_round SET round = round + 1`); err != nil {
		return fmt.Errorf("ending the round of approvals: %w", err)
	}
	if _, err := s.db(ctx).Exec(ctx, `INSERT INTO identity.approval_requests_void (approval_id)
		SELECT id FROM identity.approvals WHERE state = 'open' ON CONFLICT DO NOTHING`); err != nil {
		return fmt.Errorf("ending the open requests: %w", err)
	}
	return nil
}

// MoveApproval is the table's, and has Atomically check an approval given or used
// before it appends the audit entries.
func (s *Store) MoveApproval(ctx context.Context, was identity.ApprovalState, next *identity.Approval) error {
	if c, ok := ctx.Value(txKey{}).(*change); ok && (next.State == identity.ApprovalApproved || next.State == identity.ApprovalUsed) {
		c.approved = true
	}
	return s.approvalTable.MoveApproval(ctx, was, next)
}

// HoldPasskey locks the row of the passkey id against its removal until the
// transaction ends, or fails with an error wrapping app.ErrUnknownPasskey when it is
// gone or disabled.
func (s *Store) HoldPasskey(ctx context.Context, id []byte) error {
	tag, err := s.db(ctx).Exec(ctx, `SELECT FROM identity.passkeys WHERE credential_id = $1 AND disabled_at IS NULL FOR SHARE`, id)
	if err != nil {
		return fmt.Errorf("holding a passkey: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return app.ErrUnknownPasskey
	}
	return nil
}

// HoldSession locks the row of the session id against a revocation until the
// transaction ends, or fails with an error wrapping app.ErrUnknownSession when
// it is revoked.
func (s *Store) HoldSession(ctx context.Context, id identity.SessionID) error {
	tag, err := s.db(ctx).Exec(ctx, `SELECT FROM identity.sessions WHERE id = $1 AND revoked_at IS NULL FOR SHARE`, string(id))
	if err != nil {
		return fmt.Errorf("holding session %s: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %s is revoked", app.ErrUnknownSession, id)
	}
	return nil
}
