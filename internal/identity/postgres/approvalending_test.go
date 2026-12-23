package postgres_test

import (
	"context"
	"errors"
	"strconv"
	"sync"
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

// TestEndCommitsWithTheConsumersPart checks that a denial, which the owner's
// side stores, and an expiry, which the consumers' does, commit with what the
// consumer writes, and leave neither when the consumer fails.
func TestEndCommitsWithTheConsumersPart(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		state identity.ApprovalState
		end   func(ctx context.Context, w *approvalWorld, id identity.ApprovalID) error
	}{
		"denied": {identity.ApprovalDenied, func(ctx context.Context, w *approvalWorld, id identity.ApprovalID) error {
			_, err := w.auth.DenyApproval(ctx, localUI, w.session, id)
			return wrap(err)
		}},
		"expired": {identity.ApprovalExpired, func(ctx context.Context, w *approvalWorld, _ identity.ApprovalID) error {
			w.set(issuedAt().Add(time.Hour))
			_, err := w.approvals.ExpireDue(ctx)
			return wrap(err)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			id := w.request(t, testItem("subject-1", "b"))
			w.letGo = func(context.Context, *identity.Approval) error { return errConsumer }
			if err := tt.end(t.Context(), w, id); !errors.Is(err, errConsumer) {
				t.Errorf("ending it with the consumer failing: %v, want %v", err, errConsumer)
			}
			w.wantLetGo(t, id, identity.ApprovalOpen, 0)
			w.letGo = nil
			if err := tt.end(t.Context(), w, id); err != nil {
				t.Errorf("ending it: %v", err)
			}
			w.wantLetGo(t, id, tt.state, 1)
		})
	}
}

// TestTwoReplicasExpire has two sweeps read the same expired requests before
// either ends one: each request ends once, with one release.
func TestTwoReplicasExpire(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	const n = 8
	ids := make([]identity.ApprovalID, 0, n)
	for i := range n {
		ids = append(ids, w.request(t, testItem("subject-"+strconv.Itoa(i), "b")))
	}
	w.set(issuedAt().Add(time.Hour))
	hold, err := w.db.Pool.Begin(t.Context())
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if _, err := hold.Exec(t.Context(), `SELECT FROM consumer_fief FOR UPDATE`); err != nil {
		t.Fatalf("holding the fief: %v", err)
	}
	counts, errs := make(chan int, 2), make(chan error, 2)
	for range 2 {
		go func() {
			ended, err := w.approvals.ExpireDue(t.Context())
			counts <- len(ended)
			errs <- err
		}()
	}
	w.awaitWaiting(t, 2)
	if err := hold.Rollback(t.Context()); err != nil {
		t.Fatalf("Rollback: %v", err)
	}
	if err := errors.Join(<-errs, <-errs); err != nil {
		t.Errorf("ExpireDue: %v", err)
	}
	if total := <-counts + <-counts; total != len(ids) {
		t.Errorf("the two sweeps ended %d requests, want %d", total, len(ids))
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
		inside, held := make(chan struct{}), make(chan struct{})
		release := sync.OnceFunc(func() { close(held) })
		defer release()
		w.letGo = func(context.Context, *identity.Approval) error { close(inside); <-held; return nil }
		w.set(expiry)
		swept, finished := make(chan error, 1), make(chan error, 1)
		go func() {
			_, err := w.approvals.ExpireDue(t.Context())
			swept <- err
		}()
		<-inside
		w.set(expiry.Add(-time.Microsecond))
		go func() { finished <- w.finish(t.Context(), proof) }()
		w.awaitBlocked(t)
		release()
		if err := <-swept; err != nil {
			t.Errorf("ExpireDue: %v", err)
		}
		if err := <-finished; !errors.Is(err, app.ErrApprovalNotOpen) {
			t.Errorf("FinishApproval against the sweep: %v, want %v", err, app.ErrApprovalNotOpen)
		}
		w.wantApplied(t, id, identity.ApprovalExpired, 0)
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
