package app_test

import (
	"context"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// enderFunc is an app.ApprovalEnder.
type enderFunc func(ctx context.Context) error

func (f enderFunc) ApprovalEnded(ctx context.Context, _ *identity.Approval) error { return f(ctx) }

// brokenEnders are the ways a context fails to let go, and what is said of each.
// hang is what those that hang wait for.
func brokenEnders(hang <-chan struct{}) map[string]struct {
	ender enderFunc
	want  error
} {
	return map[string]struct {
		ender enderFunc
		want  error
	}{
		"fails":          {func(context.Context) error { return errStuck }, errStuck},
		"panics":         {func(context.Context) error { panic("a reservation") }, app.ErrEnderPanicked},
		"waits too long": {func(ctx context.Context) error { <-ctx.Done(); return wrap(ctx.Err()) }, context.DeadlineExceeded},
		"never returns":  {func(context.Context) error { <-hang; return nil }, app.ErrEnderTimeout},
	}
}

// TestBrokenEnderKeepsNothingInForce checks that whatever the context that asked
// does as the owner ends its approval, or its passkey, the end stands: the
// approval can't be approved or used, and the context is asked again until it
// lets go, once.
func TestBrokenEnderKeepsNothingInForce(t *testing.T) {
	t.Parallel()
	hang := make(chan struct{})
	t.Cleanup(func() { close(hang) })
	for name, broken := range brokenEnders(hang) {
		for _, tt := range ownerEnds() {
			t.Run(name+"/"+tt.name, func(t *testing.T) {
				t.Parallel()
				testBrokenEnder(t, broken.ender, broken.want, &tt)
			})
		}
	}
}

// testBrokenEnder has tt end an approval whose context lets go with ender, which
// fails with want, and then with one that works.
func testBrokenEnder(t *testing.T, ender enderFunc, want error, tt *end) {
	t.Helper()
	f := newApprovalFixture(t)
	f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, Ender: ender, EnderTimeout: 10 * time.Millisecond}})
	id := f.request(t, changeItem("subject-1", "b"))
	if tt.approved {
		f.approve(t, id)
	}
	must(t, "ending it", tt.do(t, f, id))
	f.wantState(t, id, tt.state)
	f.wantUse(t, "it afterwards", id, changeItem("subject-1", "b"), identity.ErrNotApproved)
	failed := f.settle(t)
	if len(failed) != 1 || failed[0].ID != id || failed[0].Attempts != 1 {
		t.Fatalf("SettleEnds left %+v, want %s after one try", failed, id)
	}
	wantErr(t, "why it is left", failed[0].Err, want)

	f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, Ender: f.ended}})
	if left := f.settle(t); len(left) != 0 {
		t.Errorf("SettleEnds left %+v once the context can let go", left)
	}
	f.settle(t)
	f.wantTold(t, string(id)+" "+string(tt.state))
}

// TestBrokenEnderFailsItsOwnContext checks that a context that panics or hangs
// as it lets go in its own call has that call fail, and nothing else.
func TestBrokenEnderFailsItsOwnContext(t *testing.T) {
	t.Parallel()
	hang := make(chan struct{})
	t.Cleanup(func() { close(hang) })
	for name, broken := range brokenEnders(hang) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newApprovalFixture(t)
			f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, Ender: broken.ender, EnderTimeout: 10 * time.Millisecond}})
			id := f.request(t, changeItem("subject-1", "b"))
			_, err := f.approvals.Void(t.Context(), identity.ApprovalSubject{Kind: kindChange, ID: "subject-1"})
			wantErr(t, "Void", err, broken.want)
			f.wantState(t, id, identity.ApprovalOpen)
		})
	}
}

// TestNewRequestSettlesTheOldOne checks that a new request comes only once the
// context let go of what it held for the subject's last one, so letting go late
// can't take what is held for the new one.
func TestNewRequestSettlesTheOldOne(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	id := f.request(t, changeItem("subject-1", "b"))
	f.ended.stuck = func(string) bool { return true }
	_, err := f.auth.DenyApproval(t.Context(), local, f.token, id)
	must(t, "DenyApproval", err)
	_, err = f.approvals.Request(t.Context(), changeItem("subject-1", "c"), time.Time{})
	wantErr(t, "Request while it is still held", err, errStuck)
	f.request(t, changeItem("told", "b"))
	f.ended.stuck = nil
	f.request(t, changeItem("subject-1", "c"))
	f.wantTold(t, string(id)+" denied")
	f.settle(t)
	f.wantTold(t, string(id)+" denied")
}
