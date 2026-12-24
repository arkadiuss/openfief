package app_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// TestTakerThatFailsItsTime checks that an approval whose taker panics or
// doesn't return in its time isn't taken, even when the taker approved and says
// so later: the request stays open with no signature, its ceremony is spent, and
// the owner approves again.
func TestTakerThatFailsItsTime(t *testing.T) {
	t.Parallel()
	item := changeItem("subject-1", "b")
	for name, tt := range map[string]struct {
		last func(ctx context.Context) error
		want error
	}{
		"panics":         {func(context.Context) error { panic("a reservation") }, app.ErrTakerPanicked},
		"waits too long": {func(ctx context.Context) error { <-ctx.Done(); return wrap(ctx.Err()) }, app.ErrTakerTimeout},
		"returns late":   {func(ctx context.Context) error { <-ctx.Done(); return nil }, app.ErrTakerTimeout},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, k := newTakenFixture(t)
			f.limitTaker(k, 10*time.Millisecond)
			id := f.request(t, item)
			k.take = func(ctx context.Context, approve app.Approve) (identity.ApprovalVerdict, error) {
				if err := approve(ctx, item); err != nil {
					return identity.ApprovalVerdict{}, err
				}
				return identity.ApprovalVerdict{Outcome: identity.ApprovalTaken}, tt.last(ctx)
			}
			old := f.sign(t, id)
			_, err := f.finish(t, old)
			wantErr(t, "FinishApproval", err, tt.want)
			f.wantNotTaken(t, id)
			f.limitTaker(k, 0)
			k.take = takes(item)
			f.approveAgain(t, id, old)
		})
	}
}

// TestTakerLeavesTheUITime checks that no kind gives its taker more than the default,
// and that the longest an approval keeps the owner waiting for one leaves the built-in
// UI, whose calls end after half a minute (plugins/ui), time for the answer.
func TestTakerLeavesTheUITime(t *testing.T) {
	t.Parallel()
	const uiPatience = 30 * time.Second
	if app.LongestTaking > uiPatience-3*time.Second {
		t.Errorf("an approval may take %v of the UI's %v", app.LongestTaking, uiPatience)
	}
	f, k := newTakenFixture(t)
	f.limitTaker(k, time.Hour)
	id := f.request(t, changeItem("subject-1", "b"))
	k.take = func(ctx context.Context, _ app.Approve) (identity.ApprovalVerdict, error) {
		if by, ok := ctx.Deadline(); !ok || time.Until(by) > app.DefaultTakerTimeout {
			t.Errorf("a taker that asks for an hour has until %v", by)
		}
		return identity.ApprovalVerdict{}, errChange
	}
	_, err := f.finish(t, f.sign(t, id))
	wantErr(t, "FinishApproval", err, errChange)
}

// limitTaker gives k limit.
func (f *approvalFixture) limitTaker(k *taker, limit time.Duration) {
	f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, Taker: k, TakerTimeout: limit, Ender: f.ended}})
}

// wantNotTaken checks that the request id is open, and keeps no signature.
func (f *approvalFixture) wantNotTaken(t *testing.T, id identity.ApprovalID) {
	t.Helper()
	f.wantState(t, id, identity.ApprovalOpen)
	if stored, err := f.store.Approval(t.Context(), id); err != nil || stored.Signature != nil {
		t.Errorf("the request holds %+v, %v", stored, err)
	}
}

// TestHungTakerIsNotAskedAgain checks that a taker that never returns ends the
// owner's wait, that another approval of the request doesn't call it a second
// time meanwhile, and that one does once it returned.
func TestHungTakerIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	f, k := newTakenFixture(t)
	f.limitTaker(k, 10*time.Millisecond)
	item, hang, asked := changeItem("subject-1", "b"), make(chan struct{}), make(chan struct{}, 9)
	id := f.request(t, item)
	k.take = func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
		asked <- struct{}{}
		<-hang
		return identity.ApprovalVerdict{}, errChange
	}
	for range 2 {
		_, err := f.finish(t, f.sign(t, id))
		wantErr(t, "FinishApproval", err, app.ErrTakerTimeout)
		f.wantNotTaken(t, id)
	}
	if len(asked) != 1 {
		t.Errorf("the taker was asked %d times while it hung, want 1", len(asked))
	}
	close(hang)
	for deadline := time.Now().Add(10 * time.Second); len(asked) < 2 && time.Now().Before(deadline); {
		_, err := f.finish(t, f.sign(t, id))
		if err == nil {
			t.Fatal("approved by a taker that fails")
		}
	}
	if len(asked) != 2 {
		t.Errorf("the taker was asked %d times, want again once it returned", len(asked))
	}
}

// TestSlowCommitIsWaitedFor checks that the answer of a taker that returned in
// time is waited for, however long the commit takes: the owner is never told
// that an approval wasn't taken when it was.
func TestSlowCommitIsWaitedFor(t *testing.T) {
	t.Parallel()
	f, k := newTakenFixture(t)
	f.limitTaker(k, 500*time.Millisecond)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	k.take = takes(item)
	proof := f.sign(t, id)
	held := make(chan struct{})
	release := sync.OnceFunc(func() { close(held) })
	defer release()
	f.store.beforeCommit = func() { <-held }
	finished := make(chan error, 1)
	go func() {
		got, err := f.finish(t, proof)
		if err == nil && got.State != identity.ApprovalUsed {
			err = errChange
		}
		finished <- err
	}()
	select {
	case err := <-finished:
		t.Fatalf("FinishApproval answered %v before the commit", err)
	case <-time.After(2 * time.Second): // past the taker's limit and its grace
	}
	release()
	must(t, "FinishApproval", <-finished)
}
