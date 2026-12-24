package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
)

var errConsumer = errors.New("the consumer's change failed")

// consumerTx is the context key of the transaction of a consumerDB.
type consumerTx struct{}

// consumerDB is a pool that joins the transaction a context carries, as the
// core's joinedPool, and the audit queue, a table written in the same
// transaction, as the core's outbox is.
type consumerDB struct{ *pgxpool.Pool }

func (d consumerDB) Begin(ctx context.Context) (pgx.Tx, error) {
	tx, err := d.on(ctx).Begin(ctx)
	return tx, wrap(err)
}

func (d consumerDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	tag, err := d.on(ctx).Exec(ctx, sql, args...)
	return tag, wrap(err)
}

func (d consumerDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	rows, err := d.on(ctx).Query(ctx, sql, args...)
	return rows, wrap(err)
}

func (d consumerDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return d.on(ctx).QueryRow(ctx, sql, args...)
}

func (consumerDB) Join(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, consumerTx{}, tx)
}

func (d consumerDB) Enqueue(ctx context.Context, e *identity.AuditEntry) error {
	_, err := d.Exec(ctx, `INSERT INTO consumer_log (line) VALUES ($1)`, string(e.Action)+" "+e.Refs[0].ID)
	return err
}

// on returns what ctx's statements run on.
func (d consumerDB) on(ctx context.Context) interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
} {
	if tx, ok := ctx.Value(consumerTx{}).(pgx.Tx); ok {
		return tx
	}
	return d.Pool
}

// wrap keeps an error's chain, said to be the test database's.
func wrap(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("consumer database: %w", err)
}

// approvalWorld is both sides of approvals over one database, with the owner
// signed in. Its clock is fixed until a test moves it.
type approvalWorld struct {
	db        consumerDB
	store     *postgres.Store
	auth      *app.Auth
	approvals *app.Approvals
	kinds     app.ApprovalKinds
	dev       *virtual.Authenticator
	session   string
	// take is the consumer's part in the approvals of test.order.
	take func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error)
	// letGo is the consumer's part in the end of any request; nil notes it.
	letGo func(ctx context.Context, ended *identity.Approval) error

	mu  sync.Mutex
	now time.Time
}

func (w *approvalWorld) clock() time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.now
}

func (w *approvalWorld) set(t time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.now = t
}

// newApprovalWorld runs the migrations and the store as the app's own role,
// without superuser rights.
func newApprovalWorld(t *testing.T) *approvalWorld {
	t.Helper()
	pool := newPool(t, true)
	if _, err := pool.Exec(t.Context(), `CREATE TABLE consumer_log (n bigserial, line text NOT NULL);
		CREATE TABLE consumer_fief (killed boolean NOT NULL); INSERT INTO consumer_fief VALUES (false)`); err != nil {
		t.Fatalf("the consumer's table: %v", err)
	}
	w := &approvalWorld{db: consumerDB{pool}, store: postgres.New(pool), now: issuedAt()}
	origins, err := identity.NewOrigins([]string{localUI})
	if err != nil {
		t.Fatalf("NewOrigins: %v", err)
	}
	w.serve(t, app.ApprovalKinds{"test.change": {Lifetime: time.Hour, Ender: w}, "test.order": {Lifetime: time.Hour, Taker: w, Ender: w}})
	l, err := app.IssueEnrollmentLink(t.Context(), w.store, nil, w.clock(), origins, localOrigin(t), 0, identity.Actor{Kind: identity.ActorSystem, ID: identity.SystemActorID})
	if err != nil {
		t.Fatalf("IssueEnrollmentLink: %v", err)
	}
	owner := enrollOver(t, w.auth, l.URL[len(localUI+identity.EnrollPath+"#code="):])
	w.dev, w.session = owner.dev, owner.session
	return w
}

// serve has both sides serve kinds.
func (w *approvalWorld) serve(t *testing.T, kinds app.ApprovalKinds) {
	t.Helper()
	origins, err := identity.NewOrigins([]string{localUI})
	if err != nil {
		t.Fatalf("NewOrigins: %v", err)
	}
	calls, err := app.CallbacksOf(int(w.db.Config().MaxConns), len(kinds), nil)
	if err != nil {
		t.Fatalf("CallbacksOf: %v", err)
	}
	ceremonies := webauthn.New("OpenFief")
	cfg := app.AuthConfig{Origins: origins, Sessions: identity.DefaultSessionPolicy()}
	if w.auth, err = app.NewAuth(w.store, ceremonies, app.NewTokens(w.store, w.clock, nil), nil, cfg, w.clock, nil,
		app.WithApprovalKinds(postgres.JoinedKinds(w.db, kinds), calls), app.WithContextStore(postgres.New(w.db.Pool))); err != nil {
		t.Fatalf("NewAuth: %v", err)
	}
	w.approvals, w.kinds = app.NewApprovals(postgres.NewApprovals(w.db), ceremonies, w.db, kinds, calls, w.clock, nil), kinds
}

// replica returns the consumers' side of another core on the same database.
func (w *approvalWorld) replica() *app.Approvals {
	return app.NewApprovals(postgres.NewApprovals(w.db), webauthn.New("OpenFief"), w.db, w.kinds, nil, w.clock, nil)
}

func testItem(subject, to string) *identity.ApprovalItem {
	return &identity.ApprovalItem{
		Kind: "test.change", Subject: subject,
		Content: identity.ApprovalContent{Format: "test.change.v1", Bytes: fmt.Appendf(nil, `{"to":%q}`, to)},
	}
}

func (w *approvalWorld) request(t *testing.T, item *identity.ApprovalItem) identity.ApprovalID {
	t.Helper()
	r, err := w.approvals.Request(t.Context(), item, time.Time{})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	return r.ID
}

// sign begins the approval id and returns the ceremony with the
// device's answer.
func (w *approvalWorld) sign(t *testing.T, id identity.ApprovalID) app.Proof {
	t.Helper()
	stored, err := w.auth.Approval(t.Context(), localUI, w.session, id)
	if err != nil {
		t.Fatalf("Approval: %v", err)
	}
	shown := stored.Request.ShownDigest()
	st, err := w.auth.BeginApproval(t.Context(), localUI, w.session, id, shown[:])
	if err != nil {
		t.Fatalf("BeginApproval: %v", err)
	}
	cred, err := w.dev.Get(st.Options, localUI)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	return app.Proof{CeremonyID: st.CeremonyID, Credential: cred}
}

// approved returns the ID of a request for item that the owner approved.
func (w *approvalWorld) approved(t *testing.T, item *identity.ApprovalItem) identity.ApprovalID {
	t.Helper()
	id := w.request(t, item)
	signed := w.sign(t, id)
	if _, err := w.auth.FinishApproval(t.Context(), localUI, w.session, signed.CeremonyID, signed.Credential); err != nil {
		t.Fatalf("FinishApproval: %v", err)
	}
	return id
}

func (w *approvalWorld) wantState(t *testing.T, id identity.ApprovalID, want identity.ApprovalState) {
	t.Helper()
	got, err := w.store.Approval(t.Context(), id)
	if err != nil || got.State != want {
		t.Errorf("approval %s is %q, %v; want %q", id, got.State, err, want)
	}
}

// lines returns how many lines of the consumer's table are line.
func (w *approvalWorld) lines(t *testing.T, line string) int {
	t.Helper()
	var n int
	if err := w.db.QueryRow(t.Context(), `SELECT count(*) FROM consumer_log WHERE line = $1`, line).Scan(&n); err != nil {
		t.Fatalf("counting: %v", err)
	}
	return n
}

// apply is a consumer's change: a line in its own table.
func (w *approvalWorld) apply(ctx context.Context) error {
	_, err := w.db.Exec(ctx, `INSERT INTO consumer_log (line) VALUES ('applied')`)
	return err
}

// awaitBlocked returns once a statement in the test's database waits for a
// lock.
func (w *approvalWorld) awaitBlocked(t *testing.T) {
	t.Helper()
	w.awaitWaiting(t, 1)
}

// awaitWaiting returns once n statements in the test's database wait for locks.
func (w *approvalWorld) awaitWaiting(t *testing.T, n int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	for waiting := 0; waiting < n; {
		err := w.db.QueryRow(ctx, `SELECT count(*) FROM pg_locks JOIN pg_stat_activity USING (pid), pg_sleep(0.01)
			WHERE datname = current_database() AND NOT granted`).Scan(&waiting)
		if err != nil {
			t.Fatalf("no statement came to wait for a lock: %v", err)
		}
	}
}

// TestApprovalStoredWhole checks that the store gives back what the owner
// signed with all its evidence, which verifies from the record alone, also after
// the passkey and its session are gone.
func TestApprovalStoredWhole(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	id := w.request(t, testItem("subject-1", "b"))
	signed := w.sign(t, id)
	done, err := w.auth.FinishApproval(t.Context(), localUI, w.session, signed.CeremonyID, signed.Credential)
	if err != nil {
		t.Fatalf("FinishApproval: %v", err)
	}
	if _, err := w.db.Exec(t.Context(), `DELETE FROM identity.passkeys`); err != nil {
		t.Fatalf("removing the passkey: %v", err)
	}
	for name, store := range map[string]app.ApprovalStore{"owner's side": w.store, "consumer's side": postgres.NewApprovals(w.db)} {
		got, err := store.Approval(t.Context(), id)
		if err != nil {
			t.Fatalf("Approval on the %s: %v", name, err)
		}
		if diff := cmp.Diff(done.Approval, got, cmp.AllowUnexported(identity.Origin{})); diff != "" {
			t.Errorf("Approval on the %s (-want +got):\n%s", name, diff)
		}
		if err := webauthn.VerifyApproval(&got.Request, got.Signature); err != nil {
			t.Errorf("VerifyApproval on the %s: %v", name, err)
		}
	}
	if _, err := w.store.Approval(t.Context(), "00000000000000ff"); !errors.Is(err, app.ErrUnknownApproval) {
		t.Errorf("Approval of none = %v, want %v", err, app.ErrUnknownApproval)
	}
}

// TestApprovalUsedInTheConsumersTransaction checks that the use, its audit
// entry and the change commit or roll back together.
func TestApprovalUsedInTheConsumersTransaction(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	item := testItem("subject-1", "b")
	id := w.approved(t, item)
	outer := postgres.NewApprovals(w.db)
	err := outer.Atomically(t.Context(), func(ctx context.Context) error {
		if err := w.approvals.Use(ctx, id, item, w.apply); err != nil {
			return wrap(err)
		}
		return errConsumer // after the use, in the consumer's own transaction
	})
	if !errors.Is(err, errConsumer) {
		t.Fatalf("the consumer's transaction = %v, want %v", err, errConsumer)
	}
	w.wantState(t, id, identity.ApprovalApproved)
	if n, m := w.lines(t, "applied"), w.lines(t, "approval_used "+string(id)); n != 0 || m != 0 {
		t.Errorf("a rolled back use left %d changes and %d entries", n, m)
	}
	if err := w.approvals.Use(t.Context(), id, item, w.apply); err != nil {
		t.Fatalf("Use: %v", err)
	}
	w.wantState(t, id, identity.ApprovalUsed)
	if n, m := w.lines(t, "applied"), w.lines(t, "approval_used "+string(id)); n != 1 || m != 1 {
		t.Errorf("a use left %d changes and %d entries, want 1 of each", n, m)
	}
}

// TestUseThatWaitedPastTheExpiry has a second consumer ask to use an approval
// before it expires, and wait for a first one that fails after that: it makes no
// change.
func TestUseThatWaitedPastTheExpiry(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	item := testItem("subject-1", "b")
	id := w.approved(t, item)
	inside, held := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(held) })
	defer release()
	first, second := make(chan error, 1), make(chan error, 1)
	go func() {
		first <- w.approvals.Use(t.Context(), id, item, func(context.Context) error { close(inside); <-held; return errConsumer })
	}()
	<-inside
	go func() { second <- w.approvals.Use(t.Context(), id, item, w.apply) }()
	w.awaitBlocked(t)
	w.set(issuedAt().Add(time.Hour))
	release()
	if err := <-first; !errors.Is(err, errConsumer) {
		t.Errorf("the first: %v, want %v", err, errConsumer)
	}
	if err := <-second; !errors.Is(err, identity.ErrApprovalExpired) || w.lines(t, "applied") != 0 {
		t.Errorf("the second: %v with %d changes, want %v", err, w.lines(t, "applied"), identity.ErrApprovalExpired)
	}
}

// TestApprovalUsedOnceByTwoConsumers has a second consumer use an approval
// while the first one's transaction is open: it waits, and is refused when the
// first commits, or makes its change when the first rolls back. Exactly one
// change is made either way.
func TestApprovalUsedOnceByTwoConsumers(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name          string
		first, second error
	}{
		{name: "the first commits", second: identity.ErrNotApproved},
		{name: "the first rolls back", first: errConsumer},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			item := testItem("subject-1", "b")
			id := w.approved(t, item)
			inside, held := make(chan struct{}), make(chan struct{})
			release := sync.OnceFunc(func() { close(held) })
			defer release()
			use := func(change func(context.Context) error) <-chan error {
				result := make(chan error, 1)
				go func() { result <- w.approvals.Use(t.Context(), id, item, change) }()
				return result
			}
			first := use(func(ctx context.Context) error {
				close(inside)
				<-held
				return errors.Join(tt.first, w.apply(ctx))
			})
			<-inside
			second := use(w.apply)
			w.awaitBlocked(t)
			release()
			if err := <-first; !errors.Is(err, tt.first) {
				t.Errorf("the first consumer: %v, want %v", err, tt.first)
			}
			if err := <-second; !errors.Is(err, tt.second) {
				t.Errorf("the second consumer: %v, want %v", err, tt.second)
			}
			if n := w.lines(t, "applied"); n != 1 {
				t.Errorf("%d changes made with one approval, want 1", n)
			}
			w.wantState(t, id, identity.ApprovalUsed)
		})
	}
}

// TestApprovalStoreRefusesLateSteps checks the store's own conditions, for a
// caller whose clock or read was behind: no decision or use at or after the
// expiry, no step from a state it is not in, and none with another content.
func TestApprovalStoreRefusesLateSteps(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	item := testItem("subject-1", "b")
	id := w.approved(t, item)
	stored, err := w.store.Approval(t.Context(), id)
	if err != nil {
		t.Fatalf("Approval: %v", err)
	}
	late := stored
	late.State, late.EndedAt = identity.ApprovalUsed, stored.Request.ExpiresAt
	other := stored
	other.State, other.EndedAt = identity.ApprovalUsed, stored.DecidedAt
	other.Request.Item = *testItem("subject-1", "c")
	used, err := stored.Use(w.clock(), item)
	if err != nil {
		t.Fatalf("Use: %v", err)
	}
	for name, step := range map[string]struct {
		was  identity.ApprovalState
		next *identity.Approval
	}{
		"at the expiry": {identity.ApprovalApproved, &late}, "another content": {identity.ApprovalApproved, &other}, "another state": {identity.ApprovalOpen, &used},
	} {
		if err := w.store.MoveApproval(t.Context(), step.was, step.next); !errors.Is(err, app.ErrApprovalMoved) {
			t.Errorf("MoveApproval %s = %v, want %v", name, err, app.ErrApprovalMoved)
		}
	}
	if err := w.store.MoveApproval(t.Context(), identity.ApprovalApproved, &used); err != nil {
		t.Errorf("MoveApproval: %v", err)
	}
}

// TestApprovalRecordNeverChanges checks that the table refuses to change a
// request or its evidence, to reopen a finished approval and to delete one,
// even to the core's own role.
func TestApprovalRecordNeverChanges(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	id := w.approved(t, testItem("subject-1", "b"))
	open := w.request(t, testItem("subject-2", "b"))
	for name, sql := range map[string]string{
		"content":           `UPDATE identity.approvals SET content = 'x' WHERE id = $1`,
		"expiry":            `UPDATE identity.approvals SET expires_at = expires_at + interval '1 hour' WHERE id = $1`,
		"signature":         `UPDATE identity.approvals SET signature = 'x' WHERE id = $1`,
		"public key":        `UPDATE identity.approvals SET public_key = 'x' WHERE id = $1`,
		"partial evidence":  `UPDATE identity.approvals SET nonce = NULL WHERE id = $1`,
		"the row":           `DELETE FROM identity.approvals WHERE id = $1`,
		"approval by hand":  `UPDATE identity.approvals SET state = 'approved' WHERE id = '` + string(open) + `' AND $1 <> ''`,
		"use without a yes": `UPDATE identity.approvals SET state = 'used', ended_at = requested_at WHERE id = '` + string(open) + `' AND $1 <> ''`,
		"use at the expiry": `UPDATE identity.approvals SET state = 'used', ended_at = expires_at WHERE id = $1`,
	} {
		if _, err := w.db.Exec(t.Context(), sql, string(id)); err == nil {
			t.Errorf("the table let %s change", name)
		}
	}
	if _, err := w.db.Exec(t.Context(), `TRUNCATE identity.approvals CASCADE`); err == nil {
		t.Error("the table let itself be emptied")
	}
	if err := w.approvals.Withdraw(t.Context(), id); err != nil {
		t.Fatalf("Withdraw: %v", err)
	}
	if _, err := w.db.Exec(t.Context(), `UPDATE identity.approvals SET state = 'approved', ended_at = NULL WHERE id = $1`, string(id)); err == nil {
		t.Error("the table let a finished approval come back")
	}
}

// TestApprovalWrittenByHand checks that an approval is good only as the store's
// own steps leave it: no row begins approved, and one that was moved there with
// a signature that verifies, but without the entry of the owner's approval in
// the audit log, makes no change.
func TestApprovalWrittenByHand(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	good := w.approved(t, testItem("subject-1", "b"))
	if _, err := w.db.Exec(t.Context(), `INSERT INTO identity.approvals (id, kind, subject, content_format, content, requested_at, expires_at, state,
			decided_at, decided_in, nonce, signed_origin, credential_id, public_key, authenticator_data, client_data_json, signature)
		SELECT '00112233445566ff', kind, 'subject-2', content_format, content, requested_at, expires_at, state,
			decided_at, decided_in, nonce, signed_origin, credential_id, public_key, authenticator_data, client_data_json, signature
		FROM identity.approvals WHERE id = $1`, string(good)); err == nil {
		t.Error("the table let a row begin approved")
	}

	item := testItem("subject-3", "b")
	id := w.request(t, item)
	forged := w.signBesideTheCore(t, id)
	if err := w.store.MoveApproval(t.Context(), identity.ApprovalOpen, &forged); err != nil {
		t.Fatalf("MoveApproval: %v", err)
	}
	if err := webauthn.VerifyApproval(&forged.Request, forged.Signature); err != nil {
		t.Fatalf("VerifyApproval: %v, want a signature that is good by itself", err)
	}
	if err := w.approvals.Use(t.Context(), id, item, w.apply); !errors.Is(err, identity.ErrNotApproved) || w.lines(t, "applied") != 0 {
		t.Errorf("Use of an approval the log doesn't know = %v, with %d changes; want %v", err, w.lines(t, "applied"), identity.ErrNotApproved)
	}
}

// signBesideTheCore returns the request id approved with a signature of the
// owner's device that no FinishApproval saw.
func (w *approvalWorld) signBesideTheCore(t *testing.T, id identity.ApprovalID) identity.Approval {
	t.Helper()
	keys, err := w.store.Passkeys(t.Context())
	if err != nil {
		t.Fatalf("Passkeys: %v", err)
	}
	owner, err := w.store.Owner(t.Context())
	if err != nil {
		t.Fatalf("Owner: %v", err)
	}
	stored, err := w.store.Approval(t.Context(), id)
	if err != nil {
		t.Fatalf("Approval: %v", err)
	}
	c, nonce, person := webauthn.New("OpenFief"), make([]byte, identity.SigningNonceBytes), identity.OwnerPerson(&owner)
	options, err := c.BeginApproval(localOrigin(t), keys, &stored.Request, nonce)
	if err != nil {
		t.Fatalf("BeginApproval: %v", err)
	}
	cred, err := w.dev.Get(options, localUI)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	_, sig, err := c.FinishApproval(localOrigin(t), &person, keys, &stored.Request, nonce, cred)
	if err != nil {
		t.Fatalf("FinishApproval: %v", err)
	}
	session, _, err := identity.ParseSessionToken(w.session)
	if err != nil {
		t.Fatalf("ParseSessionToken: %v", err)
	}
	next, err := stored.Approve(w.clock(), session, &sig)
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}
	return next
}

// TestRequestsForOneSubject checks that requests made at once for one subject
// leave one pending, and the rest superseded.
func TestRequestsForOneSubject(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	const n = 6
	errs := make(chan error, n)
	for i := range n {
		go func() {
			_, err := w.approvals.Request(t.Context(), testItem("subject-1", strconv.Itoa(i)), time.Time{})
			errs <- err
		}()
	}
	for range n {
		if err := <-errs; err != nil {
			t.Errorf("Request: %v", err)
		}
	}
	open, err := w.store.PendingApprovals(t.Context(), w.clock(), identity.ApprovalCursor{}, n)
	if err != nil || len(open) != 1 {
		t.Errorf("%d open requests, %v; want 1", len(open), err)
	}
}

// TestExpireDueInTheStore checks the expiry's boundary in the store's own
// queries.
func TestExpireDueInTheStore(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	id := w.request(t, testItem("subject-1", "b"))
	approved := w.approved(t, testItem("subject-2", "b"))
	expiry := w.clock().Add(time.Hour)
	w.set(expiry.Add(-time.Microsecond))
	if expired, err := w.approvals.ExpireDue(t.Context()); err != nil || len(expired) != 0 {
		t.Errorf("ExpireDue before the expiry = %d, %v; want 0", len(expired), err)
	}
	w.set(expiry)
	if open, err := w.store.PendingApprovals(t.Context(), expiry, identity.ApprovalCursor{}, 10); err != nil || len(open) != 0 {
		t.Errorf("PendingApprovals at the expiry = %d, %v; want 0", len(open), err)
	}
	if expired, err := w.approvals.ExpireDue(t.Context()); err != nil || len(expired) != 2 {
		t.Errorf("ExpireDue at the expiry = %d, %v; want 2", len(expired), err)
	}
	w.wantState(t, id, identity.ApprovalExpired)
	w.wantState(t, approved, identity.ApprovalExpired)
}

// TestUsePasskeyOnce checks the conditional write of a passkey's use: a counter
// used already, and a passkey disabled after it was read, are refused.
func TestUsePasskeyOnce(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	keys, err := w.store.Passkeys(t.Context())
	if err != nil || len(keys) != 1 {
		t.Fatalf("Passkeys = %d, %v", len(keys), err)
	}
	was, used := keys[0], keys[0]
	used.SignCount, used.LastUsedAt = was.SignCount+1, w.clock()
	if useErr := w.store.UsePasskey(t.Context(), &was, &used); useErr != nil {
		t.Fatalf("UsePasskey: %v", useErr)
	}
	if useErr := w.store.UsePasskey(t.Context(), &was, &used); !errors.Is(useErr, app.ErrUnknownPasskey) {
		t.Errorf("UsePasskey from a counter already used = %v, want %v", useErr, app.ErrUnknownPasskey)
	}
	if _, execErr := w.db.Exec(t.Context(), `UPDATE identity.passkeys SET disabled_at = created_at`); execErr != nil {
		t.Fatalf("disabling the passkey: %v", execErr)
	}
	if useErr := w.store.UsePasskey(t.Context(), &used, &used); !errors.Is(useErr, app.ErrUnknownPasskey) {
		t.Errorf("UsePasskey of a disabled one = %v, want %v", useErr, app.ErrUnknownPasskey)
	}
}

// TestHoldSession checks that a revoked session is not held.
func TestHoldSession(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	id, _, err := identity.ParseSessionToken(w.session)
	if err != nil {
		t.Fatalf("ParseSessionToken: %v", err)
	}
	if holdErr := w.store.HoldSession(t.Context(), id); holdErr != nil {
		t.Errorf("HoldSession: %v", holdErr)
	}
	if revokeErr := w.store.RevokeSession(t.Context(), id, w.clock()); revokeErr != nil {
		t.Fatalf("RevokeSession: %v", revokeErr)
	}
	if holdErr := w.store.HoldSession(t.Context(), id); !errors.Is(holdErr, app.ErrUnknownSession) {
		t.Errorf("HoldSession of a revoked one = %v, want %v", holdErr, app.ErrUnknownSession)
	}
}

// TestFinishApprovalOnce finishes two ceremonies of one request at once: one
// approves it, the other finds it decided or its passkey's counter used.
func TestFinishApprovalOnce(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	id := w.request(t, testItem("subject-1", "b"))
	errs := make(chan error, 2)
	for _, signed := range []app.Proof{w.sign(t, id), w.sign(t, id)} {
		go func() {
			_, err := w.auth.FinishApproval(t.Context(), localUI, w.session, signed.CeremonyID, signed.Credential)
			errs <- err
		}()
	}
	failed := 0
	for range 2 {
		if err := <-errs; err != nil {
			failed++
			if !errors.Is(err, app.ErrApprovalNotOpen) && !errors.Is(err, app.ErrAuthenticationFailed) {
				t.Errorf("FinishApproval: %v", err)
			}
		}
	}
	if failed != 1 {
		t.Errorf("%d of 2 finish steps failed, want 1", failed)
	}
	w.wantState(t, id, identity.ApprovalApproved)
}
