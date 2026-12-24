package postgres_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// brokenParts are the ways the consumer's part in an end goes wrong after it
// wrote in the transaction it was given. never is what the one that never
// returns waits for.
func (w *approvalWorld) brokenParts(never <-chan struct{}) map[string]func(ctx context.Context) error {
	return map[string]func(ctx context.Context) error{
		"it fails":            func(context.Context) error { return errConsumer },
		"it panics":           func(context.Context) error { panic("a reservation") },
		"it waits too long":   func(ctx context.Context) error { return w.sql(ctx, `SELECT pg_sleep(60)`) },
		"it never returns":    func(context.Context) error { <-never; return nil },
		"it meets a deadlock": func(ctx context.Context) error { return w.sql(ctx, `DO $$ BEGIN RAISE deadlock_detected; END $$`) },
		"it breaks the transaction and says nothing": func(ctx context.Context) error {
			if err := w.sql(ctx, `SELECT 1/0`); err == nil {
				return errConsumer
			}
			return nil
		},
	}
}

// sql runs sql in the consumer's transaction.
func (w *approvalWorld) sql(ctx context.Context, sql string) error {
	_, err := w.db.Exec(ctx, sql)
	return err
}

// TestBrokenConsumerNeverKeepsAPasskey checks that a passkey is gone, and what it
// approved unusable, whatever the consumer's part does; that nothing it wrote
// stays; and that it is asked again after a pause until it lets go, once.
func TestBrokenConsumerNeverKeepsAPasskey(t *testing.T) {
	t.Parallel()
	for name := range (*approvalWorld)(nil).brokenParts(nil) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			w.addPasskey(t)
			kinds := app.ApprovalKinds{"test.change": {Lifetime: time.Hour, Ender: w, EnderTimeout: 200 * time.Millisecond}}
			w.serve(t, kinds)
			var (
				never  = make(chan struct{})
				broken = w.brokenParts(never)[name]
				works  atomic.Bool
				asked  atomic.Int32
			)
			w.letGo = func(ctx context.Context, _ *identity.Approval) error {
				asked.Add(1)
				if works.Load() {
					return nil
				}
				return broken(ctx)
			}
			id := w.approved(t, testItem("subject-1", "b"))
			w.wantContained(t, id)
			w.wantFiefFree(t)
			if failed, err := w.approvals.SettleEnds(t.Context()); err != nil || len(failed) != 0 || asked.Load() != 1 {
				t.Errorf("SettleEnds at once left %+v, %v, asking %d times; want a pause first", failed, err, asked.Load())
			}
			w.settle(t, 1)
			w.wantLetGo(t, id, identity.ApprovalWithdrawn, 0)

			works.Store(true)
			close(never)      // what it wrote then must not stay
			w.serve(t, kinds) // a core started anew, which asks it again
			w.settle(t, 0)    // too early: two minutes come after the second try
			w.wantLetGo(t, id, identity.ApprovalWithdrawn, 0)
			w.settle(t, 0)
			w.settle(t, 0)
			w.wantLetGo(t, id, identity.ApprovalWithdrawn, 1)
			want := int32(3)
			if name == "it never returns" {
				want = 2 // the job doesn't ask it while the removal's call hangs
			}
			if n := asked.Load(); n != want {
				t.Errorf("the consumer was asked %d times, want %d", n, want)
			}
		})
	}
}

// wantFiefFree checks that the consumer's record, which its part locked, is
// soon free for a kill, though that part may still run.
func (w *approvalWorld) wantFiefFree(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if _, err := w.kill(ctx, testItem("another", "b"), func() {}); err != nil {
		t.Errorf("a kill of another subject: %v", err)
	}
}

// wantContained removes the passkey that signed the approval id and checks that
// it is gone, and that the approval can't be used and nothing was let go of.
func (w *approvalWorld) wantContained(t *testing.T, id identity.ApprovalID) {
	t.Helper()
	if err := w.removeSigner(t.Context()); err != nil {
		t.Fatalf("RemovePasskey: %v", err)
	}
	if keys, err := w.store.Passkeys(t.Context()); err != nil || len(keys) != 1 {
		t.Errorf("%d passkeys left, %v; want the other one", len(keys), err)
	}
	w.wantLetGo(t, id, identity.ApprovalWithdrawn, 0)
	if err := w.approvals.Use(t.Context(), id, testItem("subject-1", "b"), w.apply); !errors.Is(err, identity.ErrNotApproved) || w.lines(t, "applied") != 0 {
		t.Errorf("Use = %v, want %v", err, identity.ErrNotApproved)
	}
}

// TestKindNobodyServesNeverKeepsAPasskey checks the same for a kind the core no
// longer serves: its consumer is told once the core serves it again.
func TestKindNobodyServesNeverKeepsAPasskey(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	w.addPasskey(t)
	id := w.approved(t, testItem("subject-1", "b"))
	w.serve(t, app.ApprovalKinds{})
	w.wantContained(t, id)
	w.settle(t, 1)
	w.serve(t, app.ApprovalKinds{"test.change": {Lifetime: time.Hour, Ender: w}})
	w.settle(t, 0)
	w.settle(t, 0)
	w.wantLetGo(t, id, identity.ApprovalWithdrawn, 1)
}

// TestNewRequestAgainstTheJob has the consumer ask again for a subject while the
// job is having it let go of the last request: it lets go once, before the new
// request, whichever comes first.
func TestNewRequestAgainstTheJob(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	old := w.request(t, testItem("subject-1", "b"))
	w.set(issuedAt().Add(time.Hour))
	if _, err := w.approvals.ExpireDue(t.Context()); err != nil {
		t.Fatalf("ExpireDue: %v", err)
	}
	release, settled := w.holdFief(t), make(chan error, 1)
	defer release()
	go func() {
		failed, err := w.approvals.SettleEnds(t.Context())
		if len(failed) != 0 {
			err = errors.Join(err, failed[0].Err)
		}
		settled <- err
	}()
	w.awaitBlocked(t)
	asked := make(chan error, 1)
	go func() {
		_, err := w.approvals.Request(t.Context(), testItem("subject-1", "c"), time.Time{})
		asked <- err
	}()
	w.awaitWaiting(t, 2)
	release()
	if err := errors.Join(<-asked, <-settled); err != nil {
		t.Errorf("asking again against the job: %v", err)
	}
	w.wantLetGo(t, old, identity.ApprovalExpired, 1)
}
