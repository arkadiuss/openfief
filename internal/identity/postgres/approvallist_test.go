package postgres_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/postgres"
)

// TestPendingApprovalsInTheStore checks that the store's pages give every
// pending approval once, in the order of expiry, with what a summary says.
func TestPendingApprovalsInTheStore(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	want := make([]identity.ApprovalSummary, 0, 5)
	for i := range 5 {
		id := w.approved(t, testItem("subject-"+strconv.Itoa(i), "b"))
		if i%2 == 0 {
			id = w.request(t, testItem("subject-"+strconv.Itoa(i), "c"))
		}
		stored, err := w.store.Approval(t.Context(), id)
		if err != nil {
			t.Fatalf("Approval: %v", err)
		}
		want = append(want, stored.Summary())
	}
	slices.SortFunc(want, func(a, b identity.ApprovalSummary) int { return a.Cursor().Compare(b.Cursor()) })
	got := make([]identity.ApprovalSummary, 0, len(want))
	var after identity.ApprovalCursor
	for range 3 {
		page, err := w.store.PendingApprovals(t.Context(), w.clock(), after, 2)
		if err != nil || len(page) == 0 {
			t.Fatalf("PendingApprovals = %d, %v", len(page), err)
		}
		got, after = append(got, page...), page[len(page)-1].Cursor()
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("PendingApprovals in pages (-want +got):\n%s", diff)
	}
}

// TestApprovalsByState checks the store's count of a kind's pending approvals,
// and which are approved and not used, both up to the expiry.
func TestApprovalsByState(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	w.request(t, testItem("subject-2", "b"))
	id := w.approved(t, testItem("subject-1", "b"))
	approved, err := w.store.ApprovedApprovals(t.Context(), w.clock())
	if err != nil || len(approved) != 1 || approved[0].Request.ID != id || approved[0].Signature == nil {
		t.Errorf("ApprovedApprovals = %d, %v; want %s with its signature", len(approved), err, id)
	}
	expiry := w.clock().Add(time.Hour)
	for _, tt := range []struct {
		kind identity.ApprovalKind
		at   time.Time
		want int
	}{{"test.change", w.clock(), 2}, {"test.order", w.clock(), 0}, {"test.change", expiry, 0}} {
		if n, err := w.store.CountPendingApprovals(t.Context(), tt.kind, tt.at); err != nil || n != tt.want {
			t.Errorf("CountPendingApprovals(%s) at %s = %d, %v; want %d", tt.kind, tt.at, n, err, tt.want)
		}
	}
	if left, err := w.store.ApprovedApprovals(t.Context(), expiry); err != nil || len(left) != 0 {
		t.Errorf("ApprovedApprovals at the expiry = %d, %v; want none", len(left), err)
	}
}

// TestSignOutEverywhereAgainstAnApprovalBeingFinished has the owner sign out
// everywhere, taking back what they approved, while an approval is stored but
// not committed: it waits, and takes that one back too.
func TestSignOutEverywhereAgainstAnApprovalBeingFinished(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	item := testItem("subject-1", "b")
	id := w.request(t, item)
	proof := w.sign(t, id)
	release := w.holdChain(t)
	finished, out := make(chan error, 1), make(chan error, 1)
	go func() { finished <- w.finish(t.Context(), proof) }()
	w.awaitBlocked(t)
	var ended app.SignedOut
	go func() {
		var err error
		ended, err = w.auth.SignOutEverywhere(t.Context(), localUI, w.session, true)
		out <- err
	}()
	w.awaitWaiting(t, 2)
	release()
	if err := errors.Join(<-finished, <-out); err != nil {
		t.Fatalf("finishing, then signing out: %v", err)
	}
	if ended.Approvals != 1 {
		t.Errorf("signing out took back %d approvals, want 1", ended.Approvals)
	}
	w.wantLetGo(t, id, identity.ApprovalWithdrawn, 1)
	if err := w.approvals.Use(t.Context(), id, item, w.apply); !errors.Is(err, identity.ErrNotApproved) {
		t.Errorf("Use = %v, want %v", err, identity.ErrNotApproved)
	}
}

// TestSignOutEverywhereAgainstAUse has a consumer use an approval as the owner
// takes back what they approved, each first once: either the change is made and
// the approval stands, or it is withdrawn and no change is made.
func TestSignOutEverywhereAgainstAUse(t *testing.T) {
	t.Parallel()
	for _, tt := range withdrawalOrders() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newApprovalWorld(t)
			w.againstAUse(t, tt, func(ctx context.Context) error {
				_, err := w.auth.SignOutEverywhere(ctx, localUI, w.session, true)
				return wrap(err)
			})
		})
	}
}

// withdrawalOrder is who comes first when an approval is used as it is taken
// back, and what becomes of it.
type withdrawalOrder struct {
	name     string
	useFirst bool
	state    identity.ApprovalState
	letGo    int
	useErr   error
}

func withdrawalOrders() []withdrawalOrder {
	return []withdrawalOrder{
		{name: "the use first", useFirst: true, state: identity.ApprovalUsed},
		{name: "the withdrawal first", state: identity.ApprovalWithdrawn, letGo: 1, useErr: identity.ErrNotApproved},
	}
}

// againstAUse has takeBack, which takes back what the owner approved, meet a
// consumer that uses an approval in its own transaction, in the order tt says.
// The consumer locks its fief, then uses the approval, as a kind that acts later
// does. It returns the approval.
func (w *approvalWorld) againstAUse(t *testing.T, tt withdrawalOrder, takeBack func(ctx context.Context) error) identity.ApprovalID {
	t.Helper()
	item := testItem("subject-1", "b")
	id := w.approved(t, item)
	inside, held := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(held) })
	defer release()
	wait := func() { close(inside); <-held }
	first, second := takeBack, w.usesUnderLock(id, item, func() {})
	if tt.useFirst {
		first, second = w.usesUnderLock(id, item, wait), takeBack
		// A context that fails, finding nothing left to let go of, keeps nobody
		// from taking back the rest.
		w.letGo = func(context.Context, *identity.Approval) error { return errConsumer }
	} else {
		w.letGo = func(context.Context, *identity.Approval) error { wait(); return nil }
	}
	firstDone, secondDone := make(chan error, 1), make(chan error, 1)
	go func() { firstDone <- first(t.Context()) }()
	select {
	case <-inside:
	case err := <-firstDone:
		t.Fatalf("the first ended without coming to the approval: %v", err)
	}
	go func() { secondDone <- second(t.Context()) }()
	w.awaitBlocked(t)
	release()
	if err := <-firstDone; err != nil {
		t.Errorf("the first: %v", err)
	}
	if err := <-secondDone; !errors.Is(err, tt.useErr) || (tt.useErr == nil && err != nil) {
		t.Errorf("the second: %v, want %v", err, tt.useErr)
	}
	w.wantLetGo(t, id, tt.state, tt.letGo)
	if n := w.lines(t, "applied"); n != 1-tt.letGo {
		t.Errorf("%d changes made, want %d", n, 1-tt.letGo)
	}
	return id
}

// usesUnderLock returns a consumer that locks its fief, uses the approval id for
// item, and calls last before it commits.
func (w *approvalWorld) usesUnderLock(id identity.ApprovalID, item *identity.ApprovalItem, last func()) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		return wrap(postgres.NewApprovals(w.db).Atomically(ctx, func(ctx context.Context) error {
			if err := w.lockFief(ctx); err != nil {
				return err
			}
			err := w.approvals.Use(ctx, id, item, w.apply)
			last()
			return wrap(err)
		}))
	}
}
