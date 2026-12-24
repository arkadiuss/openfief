package postgres_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// TestHungTakerNeverKeepsAPasskey has a consumer that approved and applied its
// change then hang, whatever its context says, idle or in a statement, while the
// passkey that signed is removed. The removal goes through soon, the approval is
// not taken, nothing the consumer wrote stays, not even when it returns after
// all and says it was, and the consumer's record is free for a kill.
func TestHungTakerNeverKeepsAPasskey(t *testing.T) {
	t.Parallel()
	for name, hangs := range map[string]func(ctx context.Context, w *approvalWorld, never <-chan struct{}) error{
		"idle": func(_ context.Context, _ *approvalWorld, never <-chan struct{}) error { <-never; return nil },
		"in a statement": func(ctx context.Context, w *approvalWorld, _ <-chan struct{}) error {
			return w.sql(context.WithoutCancel(ctx), `SELECT pg_sleep(60)`)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			w.addPasskey(t)
			w.serve(t, app.ApprovalKinds{"test.order": {Lifetime: time.Hour, Taker: w, TakerTimeout: 200 * time.Millisecond, Ender: w}})
			item, inside, never, returned := orderItem(), make(chan struct{}), make(chan struct{}), make(chan struct{})
			id := w.request(t, item)
			w.take = func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error) {
				defer close(returned)
				verdict, err := w.takes(item, nothing)(ctx, approve)
				close(inside)
				if hangErr := hangs(ctx, w, never); hangErr != nil {
					t.Logf("the consumer's statement: %v", hangErr) // which it ignores
				}
				return verdict, err
			}
			proof, finished := w.sign(t, id), make(chan error, 1)
			go func() { finished <- w.finish(t.Context(), proof) }()
			<-inside
			w.removeSoon(t, 5*time.Second)
			if err := <-finished; !errors.Is(err, app.ErrTakerTimeout) {
				t.Errorf("FinishApproval: %v, want %v", err, app.ErrTakerTimeout)
			}
			w.wantFiefFree(t)
			close(never)
			<-returned
			w.wantFiefFree(t)
			if got := w.wantApplied(t, id, identity.ApprovalOpen, 0); got.Signature != nil {
				t.Errorf("the signature is kept: %+v", got)
			}
		})
	}
}

// TestTimedOutApprovalEndsWhileTheAuditLogIsHeld has a taker run out of its time while
// something holds the audit log for good: the owner still gets an answer, and it says
// that the signature that was spent for nothing isn't in the log (app.LongestTaking).
func TestTimedOutApprovalEndsWhileTheAuditLogIsHeld(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	w.serve(t, app.ApprovalKinds{"test.order": {Lifetime: time.Hour, Taker: w, TakerTimeout: 200 * time.Millisecond, Ender: w}})
	id := w.request(t, orderItem())
	proof := w.sign(t, id)
	inside := make(chan struct{})
	w.take = func(ctx context.Context, _ app.Approve) (identity.ApprovalVerdict, error) {
		close(inside)
		<-ctx.Done()
		return identity.ApprovalVerdict{}, wrap(ctx.Err())
	}
	finished := make(chan error, 1)
	go func() { finished <- w.finish(t.Context(), proof) }()
	<-inside
	letGo := w.holdChain(t)
	defer letGo()
	select {
	case err := <-finished:
		if !errors.Is(err, app.ErrTakerTimeout) || !strings.Contains(err.Error(), "could not be audited") {
			t.Errorf("FinishApproval: %v, want %v and that it isn't in the audit log", err, app.ErrTakerTimeout)
		}
	case <-time.After(app.LongestTaking):
		letGo()
		t.Fatalf("no answer in %v: %v came once the audit log was free", app.LongestTaking, <-finished)
	}
	w.wantState(t, id, identity.ApprovalOpen)
}

// removeSoon removes the passkey that signs, one of two, and checks that it is
// gone within limit.
func (w *approvalWorld) removeSoon(t *testing.T, limit time.Duration) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), limit)
	defer cancel()
	if err := w.removeSigner(ctx); err != nil {
		t.Errorf("RemovePasskey within %v: %v", limit, err)
	}
	if keys, err := w.store.Passkeys(t.Context()); err != nil || len(keys) != 1 {
		t.Errorf("%d passkeys left, %v; want the other one", len(keys), err)
	}
}
