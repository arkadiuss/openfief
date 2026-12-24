package postgres_test

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/postgres"
)

// ApprovalEnded is the consumer's part in the end of a request: it locks its
// fief and lets go of what it holds, one line in its own table.
func (w *approvalWorld) ApprovalEnded(ctx context.Context, ended *identity.Approval) error {
	err := w.lockFief(ctx)
	if err == nil {
		_, err = w.db.Exec(ctx, `INSERT INTO consumer_log (line) VALUES ($1)`, endedLine(ended.Request.ID))
	}
	if err == nil && w.letGo != nil {
		err = w.letGo(ctx, ended)
	}
	return err
}

func endedLine(id identity.ApprovalID) string { return "let go of " + string(id) }

// wantLetGo checks that the approval id is in state and that the consumer let
// go of what it held for it times times.
func (w *approvalWorld) wantLetGo(t *testing.T, id identity.ApprovalID, state identity.ApprovalState, times int) {
	t.Helper()
	w.wantState(t, id, state)
	if n := w.lines(t, endedLine(id)); n != times {
		t.Errorf("the consumer let go of %s %d times, want %d", id, n, times)
	}
}

// settle has the consumer let go a minute later, and checks how many ends it
// leaves owed.
func (w *approvalWorld) settle(t *testing.T, want int) {
	t.Helper()
	w.set(w.clock().Add(time.Minute))
	if failed, err := w.approvals.SettleEnds(t.Context()); err != nil || len(failed) != want {
		t.Errorf("SettleEnds left %+v, %v; want %d", failed, err, want)
	}
}

// TestConsumersOwnEndIsWhole checks that a kill, which voids an approval in the
// consumer's own transaction, commits with what the consumer lets go of, and
// leaves nothing when the consumer can't.
func TestConsumersOwnEndIsWhole(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	item := testItem("subject-1", "b")
	id := w.approved(t, item)
	w.letGo = func(context.Context, *identity.Approval) error { return errConsumer }
	if _, err := w.kill(t.Context(), item, func() {}); !errors.Is(err, errConsumer) {
		t.Errorf("the kill with the consumer failing: %v, want %v", err, errConsumer)
	}
	w.wantLetGo(t, id, identity.ApprovalApproved, 0)
	w.letGo = nil
	if _, err := w.kill(t.Context(), item, func() {}); err != nil {
		t.Errorf("the kill: %v", err)
	}
	w.wantLetGo(t, id, identity.ApprovalWithdrawn, 1)
}

// holdLog keeps the consumers' side from writing audit entries, so what it ends
// is stored and then waits to commit, until the returned function is called.
func (w *approvalWorld) holdLog(t *testing.T) func() {
	t.Helper()
	return w.holding(t, `LOCK TABLE consumer_log IN SHARE MODE`)
}

// holdFief has everything of the consumer wait until the returned function is
// called.
func (w *approvalWorld) holdFief(t *testing.T) func() {
	t.Helper()
	return w.holding(t, `SELECT FROM consumer_fief FOR UPDATE`)
}

// holding runs sql in a transaction, which the returned function ends.
func (w *approvalWorld) holding(t *testing.T, sql string) func() {
	t.Helper()
	tx, err := w.db.Pool.Begin(t.Context())
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if _, err := tx.Exec(t.Context(), sql); err != nil {
		t.Fatalf("taking the lock: %v", err)
	}
	return sync.OnceFunc(func() {
		if err := tx.Rollback(context.WithoutCancel(t.Context())); err != nil {
			t.Errorf("letting the lock go: %v", err)
		}
	})
}

// twice runs run on two replicas at once, which both wait for a lock before
// release is called.
func (w *approvalWorld) twice(t *testing.T, release func(), run func(core *app.Approvals) (int, error)) int {
	t.Helper()
	defer release()
	counts, errs := make(chan int, 2), make(chan error, 2)
	for range 2 {
		replica := w.replica()
		go func() {
			n, err := run(replica)
			counts <- n
			errs <- err
		}()
	}
	w.awaitWaiting(t, 2)
	release()
	if err := errors.Join(<-errs, <-errs); err != nil {
		t.Errorf("the two replicas: %v", err)
	}
	return <-counts + <-counts
}

// TestTwoReplicasExpire has two sweeps read the same expired requests before
// either ends one, and then two have the consumer let go: each request ends once,
// and the consumer is asked once for each.
func TestTwoReplicasExpire(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	const n = 8
	ids := make([]identity.ApprovalID, 0, n)
	for i := range n {
		ids = append(ids, w.request(t, testItem("subject-"+strconv.Itoa(i), "b")))
	}
	w.set(issuedAt().Add(time.Hour))
	if total := w.twice(t, w.holdLog(t), func(core *app.Approvals) (int, error) {
		ended, err := core.ExpireDue(t.Context())
		return len(ended), wrap(err)
	}); total != n {
		t.Errorf("the two sweeps ended %d requests, want %d", total, n)
	}
	var asked atomic.Int32
	w.letGo = func(context.Context, *identity.Approval) error { asked.Add(1); return nil }
	if left := w.twice(t, w.holdFief(t), func(core *app.Approvals) (int, error) {
		failed, err := core.SettleEnds(t.Context())
		return len(failed), wrap(err)
	}); left != 0 || asked.Load() != n {
		t.Errorf("%d ends left, the consumer asked %d times; want 0 and %d", left, asked.Load(), n)
	}
	for _, id := range ids {
		w.wantLetGo(t, id, identity.ApprovalExpired, 1)
	}
}

// TestExpiryAgainstAnApprovalBeingTaken has the sweep, at the expiry, meet an
// approval that a replica whose clock is just before it finishes, each first
// once: either the change is made and nothing is let go, or the request ends,
// is let go of, and no change is made.
func TestExpiryAgainstAnApprovalBeingTaken(t *testing.T) {
	t.Parallel()
	expiry := issuedAt().Add(time.Hour)
	t.Run("the approval first", func(t *testing.T) {
		t.Parallel()
		w := newApprovalWorld(t)
		item := orderItem()
		id := w.request(t, item)
		w.set(expiry.Add(-time.Minute))
		inside, held := make(chan struct{}), make(chan struct{})
		release := sync.OnceFunc(func() { close(held) })
		defer release()
		w.take = w.takes(item, func() error { close(inside); <-held; return nil })
		proof, finished := w.sign(t, id), make(chan error, 1)
		go func() { finished <- w.finish(t.Context(), proof) }()
		<-inside
		w.set(expiry)
		swept := make(chan error, 1)
		var ended []identity.ApprovalID
		go func() {
			var err error
			ended, err = w.approvals.ExpireDue(t.Context())
			swept <- err
		}()
		w.awaitBlocked(t)
		release()
		if err := errors.Join(<-finished, <-swept); err != nil || len(ended) != 0 {
			t.Errorf("the sweep ended %q, %v; want nothing", ended, err)
		}
		w.wantApplied(t, id, identity.ApprovalUsed, 1)
		w.wantLetGo(t, id, identity.ApprovalUsed, 0)
	})
	t.Run("the sweep first", func(t *testing.T) {
		t.Parallel()
		w := newApprovalWorld(t)
		item := orderItem()
		id := w.request(t, item)
		w.take = w.takes(item, nothing)
		w.set(expiry.Add(-time.Minute))
		proof := w.sign(t, id)
		release := w.holdLog(t)
		defer release()
		w.set(expiry)
		swept, finished := make(chan error, 1), make(chan error, 1)
		go func() {
			_, err := w.approvals.ExpireDue(t.Context())
			swept <- err
		}()
		w.awaitBlocked(t)
		w.set(expiry.Add(-time.Microsecond))
		go func() { finished <- w.finish(t.Context(), proof) }()
		w.awaitWaiting(t, 2)
		release()
		if err := <-swept; err != nil {
			t.Errorf("ExpireDue: %v", err)
		}
		if err := <-finished; !errors.Is(err, app.ErrApprovalNotOpen) {
			t.Errorf("FinishApproval against the sweep: %v, want %v", err, app.ErrApprovalNotOpen)
		}
		w.wantApplied(t, id, identity.ApprovalExpired, 0)
		w.settle(t, 0)
		w.wantLetGo(t, id, identity.ApprovalExpired, 1)
	})
}

// TestJoinedKindsNeedTheStoresTransaction checks that a taker and an ender
// joined to the Store refuse to act outside its transaction, where what they
// write would stay whatever becomes of the approval.
func TestJoinedKindsNeedTheStoresTransaction(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	rules := postgres.JoinedKinds(w.db, app.ApprovalKinds{"test.order": {Taker: w, Ender: w}})["test.order"]
	if _, err := rules.Taker.TakeApproval(t.Context(), nil, nil); err == nil {
		t.Error("the taker acted outside a transaction")
	}
	if err := rules.Ender.ApprovalEnded(t.Context(), &identity.Approval{}); err == nil {
		t.Error("the ender acted outside a transaction")
	}
}
