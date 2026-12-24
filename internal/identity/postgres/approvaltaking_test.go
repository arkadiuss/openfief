package postgres_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
)

// auditChainLock is the store's own (auditchain.go): holding it keeps a change
// from committing after all its other writes.
const auditChainLock int64 = 0x6175646974

// TakeApproval is the consumer's part in an approval of test.order.
func (w *approvalWorld) TakeApproval(ctx context.Context, _ *identity.ApprovalRequest, approve app.Approve) (identity.ApprovalVerdict, error) {
	return w.take(ctx, approve)
}

func orderItem() *identity.ApprovalItem {
	item := testItem("subject-1", "b")
	item.Kind = "test.order"
	return item
}

// lockFief locks the consumer's fief, as its every change does first.
func (w *approvalWorld) lockFief(ctx context.Context) error {
	_, err := w.db.Exec(ctx, `SELECT FROM consumer_fief FOR UPDATE`)
	return err
}

// takes is a consumer that locks its fief, then applies item, then does last.
func (w *approvalWorld) takes(item *identity.ApprovalItem, last func() error) func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
	return func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error) {
		err := w.lockFief(ctx)
		for _, step := range []func() error{
			func() error { return approve(ctx, item) }, func() error { return w.apply(ctx) }, last,
		} {
			if err == nil {
				err = step()
			}
		}
		return identity.ApprovalVerdict{Outcome: identity.ApprovalTaken}, err
	}
}

// kill suspends the consumer's fief and voids item's approval, then waits for
// hold before it commits.
func (w *approvalWorld) kill(ctx context.Context, item *identity.ApprovalItem, hold func()) ([]identity.ApprovalID, error) {
	var voided []identity.ApprovalID
	err := postgres.NewApprovals(w.db).Atomically(ctx, func(ctx context.Context) error {
		err := w.lockFief(ctx)
		if err == nil {
			voided, err = w.approvals.Void(ctx, identity.ApprovalSubject{Kind: item.Kind, ID: item.Subject})
		}
		hold()
		return wrap(err)
	})
	return voided, wrap(err)
}

func nothing() error { return nil }

// finish finishes the ceremony of proof.
func (w *approvalWorld) finish(ctx context.Context, proof app.Proof) error {
	_, err := w.auth.FinishApproval(ctx, localUI, w.session, proof.CeremonyID, proof.Credential)
	return wrap(err)
}

// TestConsumerRollbackLeavesTheRequestOpen checks that when the consumer fails
// after it approved and applied, or can't take the approval, nothing of the
// approval stays, its ceremony is spent, and the owner approves again.
func TestConsumerRollbackLeavesTheRequestOpen(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name  string
		take  func(w *approvalWorld, item *identity.ApprovalItem) func(context.Context, app.Approve) (identity.ApprovalVerdict, error)
		fails error
	}{
		{"it fails", func(w *approvalWorld, item *identity.ApprovalItem) func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
			return w.takes(item, func() error { return errConsumer })
		}, errConsumer},
		{"it can't check a rule", func(w *approvalWorld, item *identity.ApprovalItem) func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
			return func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error) {
				_, err := w.takes(item, nothing)(ctx, approve)
				return identity.ApprovalVerdict{Outcome: identity.ApprovalNotTaken, Rule: "price.band", Reason: "no_quote"}, err
			}
		}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			item := orderItem()
			id := w.request(t, item)
			w.take = tt.take(w, item)
			old := w.sign(t, id)
			if err := w.finish(t.Context(), old); !errors.Is(err, tt.fails) {
				t.Fatalf("FinishApproval: %v, want %v", err, tt.fails)
			}
			if got := w.wantApplied(t, id, identity.ApprovalOpen, 0); got.Signature != nil {
				t.Errorf("the signature is kept: %+v", got)
			}
			w.take = w.takes(item, nothing)
			w.approveAgain(t, id, old)
		})
	}
}

// approveAgain checks that the ceremony of old is spent, and that a new one
// approves id, whose change is then made once.
func (w *approvalWorld) approveAgain(t *testing.T, id identity.ApprovalID, old app.Proof) {
	t.Helper()
	if err := w.finish(t.Context(), old); !errors.Is(err, app.ErrCeremony) {
		t.Errorf("the spent ceremony again: %v, want %v", err, app.ErrCeremony)
	}
	if err := w.finish(t.Context(), w.sign(t, id)); err != nil {
		t.Fatalf("approving again: %v", err)
	}
	got := w.wantApplied(t, id, identity.ApprovalUsed, 1)
	if err := webauthn.VerifyApproval(&got.Request, got.Signature); err != nil {
		t.Errorf("VerifyApproval: %v", err)
	}
}

// wantApplied checks the state of the approval id, which it returns, and how
// many changes the consumer made.
func (w *approvalWorld) wantApplied(t *testing.T, id identity.ApprovalID, state identity.ApprovalState, changes int) identity.Approval {
	t.Helper()
	w.wantState(t, id, state)
	if n := w.lines(t, "applied"); n != changes {
		t.Errorf("%d changes made, want %d", n, changes)
	}
	got, err := w.store.Approval(t.Context(), id)
	if err != nil {
		t.Fatalf("Approval: %v", err)
	}
	return got
}

// TestRuleRefusalStored checks that a refusal by a rule is stored with the
// rule and what the consumer wrote with it, and no signature.
func TestRuleRefusalStored(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	id := w.request(t, orderItem())
	w.take = func(ctx context.Context, _ app.Approve) (identity.ApprovalVerdict, error) {
		_, err := w.db.Exec(ctx, `INSERT INTO consumer_log (line) VALUES ('released')`)
		return identity.ApprovalVerdict{Outcome: identity.ApprovalRuledOut, Rule: "price.band"}, err
	}
	if err := w.finish(t.Context(), w.sign(t, id)); err != nil {
		t.Fatalf("FinishApproval: %v", err)
	}
	got, err := w.store.Approval(t.Context(), id)
	if err != nil || got.State != identity.ApprovalRefused || got.RefusedBy != "price.band" || got.Signature != nil {
		t.Errorf("Approval = %+v, %v", got, err)
	}
	if n := w.lines(t, "released"); n != 1 {
		t.Errorf("the consumer's release is there %d times, want 1", n)
	}
}

// TestRuleRefusalAfterItsSignerIsGone has a rule refuse an approval whose passkey was
// removed, or whose session was signed out, while the taker looked: nothing the taker
// wrote is kept, and the request stays open.
func TestRuleRefusalAfterItsSignerIsGone(t *testing.T) {
	t.Parallel()
	for name, wantErr := range map[string]error{"removing the passkey": app.ErrAuthenticationFailed, "signing out": app.ErrInvalidSession} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			w.addPasskey(t)
			id := w.request(t, orderItem())
			beside := func() error { return ownerActs(w)[name].do(t.Context()) } // not in the taker's transaction
			w.take = func(ctx context.Context, _ app.Approve) (identity.ApprovalVerdict, error) {
				_, err := w.db.Exec(ctx, `INSERT INTO consumer_log (line) VALUES ('released')`)
				return identity.ApprovalVerdict{Outcome: identity.ApprovalRuledOut, Rule: "price.band"}, errors.Join(err, beside())
			}
			if err := w.finish(t.Context(), w.sign(t, id)); !errors.Is(err, wantErr) {
				t.Errorf("FinishApproval = %v, want %v", err, wantErr)
			}
			w.wantState(t, id, identity.ApprovalOpen)
			if n := w.lines(t, "released"); n != 0 {
				t.Errorf("the consumer's release is there %d times, want 0", n)
			}
		})
	}
}

// TestKillAgainstAnApprovalBeingTaken has a kill and an approval of one
// subject meet, each coming first once: either the change is made and the kill
// finds nothing to void, or the kill voids the request and no change is made.
// Neither waits for the other in a circle.
func TestKillAgainstAnApprovalBeingTaken(t *testing.T) {
	t.Parallel()
	t.Run("the approval first", func(t *testing.T) {
		t.Parallel()
		w := newApprovalWorld(t)
		item := orderItem()
		id := w.request(t, item)
		inside, held := make(chan struct{}), make(chan struct{})
		release := sync.OnceFunc(func() { close(held) })
		defer release()
		w.take = w.takes(item, func() error { close(inside); <-held; return nil })
		proof, finished := w.sign(t, id), make(chan error, 1)
		go func() { finished <- w.finish(t.Context(), proof) }()
		<-inside
		killed := make(chan error, 1)
		var voided []identity.ApprovalID
		go func() {
			var err error
			voided, err = w.kill(t.Context(), item, func() {})
			killed <- err
		}()
		w.awaitBlocked(t)
		release()
		if err := errors.Join(<-finished, <-killed); err != nil || len(voided) != 0 {
			t.Errorf("the kill voided %q, %v; want nothing", voided, err)
		}
		w.wantState(t, id, identity.ApprovalUsed)
		if n := w.lines(t, "applied"); n != 1 {
			t.Errorf("%d changes, want 1", n)
		}
	})
	t.Run("the kill first", func(t *testing.T) {
		t.Parallel()
		w := newApprovalWorld(t)
		item := orderItem()
		w.take = w.takes(item, nothing)
		w.killFirst(t, item)
	})
}

// killFirst has a kill of item's subject hold its transaction while the owner
// finishes the approval, which must then fail and change nothing.
func (w *approvalWorld) killFirst(t *testing.T, item *identity.ApprovalItem) {
	t.Helper()
	id := w.request(t, item)
	proof, inside, held := w.sign(t, id), make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(held) })
	defer release()
	killed := make(chan error, 1)
	go func() {
		_, err := w.kill(t.Context(), item, func() { close(inside); <-held })
		killed <- err
	}()
	<-inside
	finished := make(chan error, 1)
	go func() { finished <- w.finish(t.Context(), proof) }()
	w.awaitBlocked(t)
	release()
	if err := <-killed; err != nil {
		t.Fatalf("the kill: %v", err)
	}
	if err := <-finished; !errors.Is(err, app.ErrApprovalNotOpen) {
		t.Errorf("FinishApproval against the kill: %v, want %v", err, app.ErrApprovalNotOpen)
	}
	w.wantState(t, id, identity.ApprovalWithdrawn)
	if n := w.lines(t, "applied"); n != 0 {
		t.Errorf("%d changes after the kill, want none", n)
	}
}

// holdChain holds the audit chain's lock, so a change is stored and then waits
// to commit, until the returned function is called.
func (w *approvalWorld) holdChain(t *testing.T) func() {
	t.Helper()
	chain, err := w.db.Pool.Begin(t.Context())
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if _, err := chain.Exec(t.Context(), `SELECT pg_advisory_xact_lock($1)`, auditChainLock); err != nil {
		t.Fatalf("holding the audit chain: %v", err)
	}
	return sync.OnceFunc(func() {
		if err := chain.Rollback(context.WithoutCancel(t.Context())); err != nil {
			t.Errorf("letting the audit chain go: %v", err)
		}
	})
}

// TestWithdrawAgainstAnApprovalBeingFinished checks that a withdrawal that meets
// an approval about to commit waits for it and ends it: it never says that
// nothing is left while an approval can still be used.
func TestWithdrawAgainstAnApprovalBeingFinished(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	item := testItem("subject-1", "b")
	id := w.request(t, item)
	proof := w.sign(t, id)
	release := w.holdChain(t)
	defer release()
	finished, withdrawn := make(chan error, 1), make(chan error, 1)
	go func() { finished <- w.finish(t.Context(), proof) }()
	w.awaitBlocked(t)
	go func() { withdrawn <- w.approvals.Withdraw(t.Context(), id) }()
	w.awaitWaiting(t, 2)
	release()
	if err := errors.Join(<-finished, <-withdrawn); err != nil {
		t.Errorf("finishing and withdrawing: %v", err)
	}
	w.wantState(t, id, identity.ApprovalWithdrawn)
	if err := w.approvals.Use(t.Context(), id, item, w.apply); !errors.Is(err, identity.ErrNotApproved) || w.lines(t, "applied") != 0 {
		t.Errorf("Use after the withdrawal: %v, with %d changes", err, w.lines(t, "applied"))
	}
}

// TestKillAgainstAnApprovalToUseLater is the same for a kind that is used later:
// an approval that commits while the kill waits for it is voided, and one that
// comes after the kill is refused.
func TestKillAgainstAnApprovalToUseLater(t *testing.T) {
	t.Parallel()
	t.Run("the approval first", func(t *testing.T) {
		t.Parallel()
		w := newApprovalWorld(t)
		item := testItem("subject-1", "b")
		id := w.request(t, item)
		proof := w.sign(t, id)
		release := w.holdChain(t)
		defer release()
		finished, killed := make(chan error, 1), make(chan error, 1)
		go func() { finished <- w.finish(t.Context(), proof) }()
		w.awaitBlocked(t)
		var voided []identity.ApprovalID
		go func() {
			var err error
			voided, err = w.kill(t.Context(), item, func() {})
			killed <- err
		}()
		w.awaitWaiting(t, 2)
		release()
		if err := errors.Join(<-finished, <-killed); err != nil || len(voided) != 1 {
			t.Errorf("the kill voided %q, %v; want the approval", voided, err)
		}
		w.wantState(t, id, identity.ApprovalWithdrawn)
		if err := w.approvals.Use(t.Context(), id, item, w.apply); !errors.Is(err, identity.ErrNotApproved) || w.lines(t, "applied") != 0 {
			t.Errorf("Use after the kill: %v, with %d changes", err, w.lines(t, "applied"))
		}
	})
	t.Run("the kill first", func(t *testing.T) {
		t.Parallel()
		w := newApprovalWorld(t)
		w.killFirst(t, testItem("subject-1", "b"))
	})
}

// TestTakerThatWaitedPastTheExpiry has a taker approve while something else holds
// the request until it expired: nothing is taken.
func TestTakerThatWaitedPastTheExpiry(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	w.serve(t, app.ApprovalKinds{"test.order": {Lifetime: time.Hour, Taker: w, TakerTimeout: 30 * time.Second, Ender: w}})
	item := orderItem()
	id := w.request(t, item)
	w.take = w.takes(item, nothing)
	proof, finished := w.sign(t, id), make(chan error, 1)
	release := w.holding(t, `SELECT FROM identity.approvals FOR UPDATE`)
	defer release()
	go func() { finished <- w.finish(t.Context(), proof) }()
	w.awaitBlocked(t)
	w.set(issuedAt().Add(time.Hour))
	release()
	if err := <-finished; !errors.Is(err, app.ErrApprovalNotOpen) {
		t.Errorf("FinishApproval = %v, want %v", err, app.ErrApprovalNotOpen)
	}
	w.wantApplied(t, id, identity.ApprovalOpen, 0)
}

// TestLostCommitAnswer has the connection drop after the approval committed and
// before the core heard so: the owner is told it is approved, and the log doesn't
// say it wasn't.
func TestLostCommitAnswer(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	id := w.request(t, testItem("subject-1", "b"))
	proof := w.sign(t, id)
	w.loseCommit(t)
	got, err := w.auth.FinishApproval(t.Context(), localUI, w.session, proof.CeremonyID, proof.Credential)
	if err != nil || got.Approval.State != identity.ApprovalApproved {
		t.Errorf("FinishApproval = %+v, %v; want it approved", got, err)
	}
	w.wantState(t, id, identity.ApprovalApproved)
	var n int
	if err := w.db.QueryRow(t.Context(), `SELECT count(*) FROM identity.audit_log WHERE action = 'approval_not_taken'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d entries say it was not taken, %v", n, err)
	}
}

// loseCommit has w run on connections of its own from now on, of which the first
// that commits an approval loses the database's answer to that, once.
func (w *approvalWorld) loseCommit(t *testing.T) {
	t.Helper()
	var lost atomic.Bool
	w.onPool(t, func(cfg *pgxpool.Config) {
		cfg.ConnConfig.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
			conn, err := (&net.Dialer{}).DialContext(ctx, network, addr)
			return &losingConn{Conn: conn, lost: &lost}, wrap(err)
		}
	})
	w.store = postgres.New(w.db.Pool) // it is the owner's side that commits it
	w.serve(t, app.ApprovalKinds{"test.change": {Lifetime: time.Hour, Ender: w}})
	t.Cleanup(func() {
		if !lost.Load() {
			t.Error("no commit lost its answer")
		}
	})
}

// losingConn is a connection that breaks as the answer to the commit of an
// approval comes, unless another one did.
type losingConn struct {
	net.Conn

	approved, losing bool
	lost             *atomic.Bool
}

func (c *losingConn) Write(b []byte) (int, error) {
	switch {
	case bytes.Contains(b, []byte("SET CONSTRAINTS identity.approvals_in_force")):
		c.approved = true
	case c.approved && bytes.Contains(b, []byte("commit")):
		c.losing = c.lost.CompareAndSwap(false, true)
	}
	n, err := c.Conn.Write(b)
	return n, wrap(err)
}

func (c *losingConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b) // the answer: it is committed
	if c.losing {
		return 0, wrap(errors.Join(io.ErrUnexpectedEOF, c.Close()))
	}
	return n, wrap(err)
}
