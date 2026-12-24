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

// TestPendingApprovalsOfAKind checks the store's count of a kind's pending
// approvals, up to the expiry.
func TestPendingApprovalsOfAKind(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	w.request(t, testItem("subject-2", "b"))
	w.approved(t, testItem("subject-1", "b"))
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
}

// TestShutOutTakesWhatExpiredHere has the owner sign out on a replica whose clock
// says that an approval expired already: it is ended for good all the same,
// since another replica's clock may still let it be used.
func TestShutOutTakesWhatExpiredHere(t *testing.T) {
	t.Parallel()
	w := newApprovalWorld(t)
	item := testItem("subject-1", "b")
	id := w.approved(t, item)
	w.set(issuedAt().Add(time.Hour))
	out, err := w.auth.SignOutEverywhere(t.Context(), localUI, w.session, true)
	if err != nil || out.Approvals != 1 {
		t.Errorf("SignOutEverywhere = %+v, %v; want 1 approval", out, err)
	}
	w.wantLetGo(t, id, identity.ApprovalExpired, 1)
	w.set(issuedAt())
	if err := w.approvals.Use(t.Context(), id, item, w.apply); !errors.Is(err, identity.ErrApprovalExpired) {
		t.Errorf("Use on a slower clock = %v, want %v", err, identity.ErrApprovalExpired)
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
// takes back what they approved, each first to commit once: either the change is
// made and the approval stands, or it is withdrawn and no change is made.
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
	// waiting is how many statements wait once both are on their way.
	waiting int
}

func withdrawalOrders() []withdrawalOrder {
	return []withdrawalOrder{
		{name: "the use first", useFirst: true, state: identity.ApprovalUsed, waiting: 1},
		{name: "the withdrawal first", state: identity.ApprovalWithdrawn, letGo: 1, useErr: identity.ErrNotApproved, waiting: 2},
	}
}

// againstAUse has takeBack, which takes back what the owner approved, meet a
// consumer that uses an approval in its own transaction, each about to commit
// first once, as tt says. The consumer locks its fief, then uses the approval, as
// a kind that acts later does. It returns the approval.
func (w *approvalWorld) againstAUse(t *testing.T, tt withdrawalOrder, takeBack func(ctx context.Context) error) identity.ApprovalID {
	t.Helper()
	item := testItem("subject-1", "b")
	id := w.approved(t, item)
	inside, held := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(held) })
	defer release()
	first, second := takeBack, w.usesUnderLock(id, item, func(context.Context) error { return nil })
	if tt.useFirst {
		first, second = w.usesUnderLock(id, item, func(ctx context.Context) error {
			defer func() { close(inside); <-held }()
			return w.sql(ctx, `SET CONSTRAINTS identity.approvals_in_force IMMEDIATE`) // the check of its commit
		}), takeBack
	} else {
		release = w.holdChain(t) // it is stored, and waits to commit
		defer release()
	}
	firstDone, secondDone := make(chan error, 1), make(chan error, 1)
	go func() { firstDone <- first(t.Context()) }()
	if tt.useFirst {
		<-inside
	} else {
		w.awaitBlocked(t)
	}
	go func() { secondDone <- second(t.Context()) }()
	w.awaitWaiting(t, tt.waiting)
	release()
	if err := <-firstDone; err != nil {
		t.Errorf("the first: %v", err)
	}
	if err := <-secondDone; !errors.Is(err, tt.useErr) || (tt.useErr == nil && err != nil) {
		t.Errorf("the second: %v, want %v", err, tt.useErr)
	}
	w.withdrawVoid(t)
	w.wantLetGo(t, id, tt.state, tt.letGo)
	if n := w.lines(t, "applied"); n != 1-tt.letGo {
		t.Errorf("%d changes made, want %d", n, 1-tt.letGo)
	}
	return id
}

// withdrawVoid has the job withdraw what no longer stands and let go of it.
func (w *approvalWorld) withdrawVoid(t *testing.T) {
	t.Helper()
	if _, err := w.approvals.WithdrawVoid(t.Context()); err != nil {
		t.Errorf("WithdrawVoid: %v", err)
	}
	if failed, err := w.approvals.SettleEnds(t.Context()); err != nil || len(failed) != 0 {
		t.Errorf("SettleEnds left %+v, %v", failed, err)
	}
}

// usesUnderLock returns a consumer that locks its fief, uses the approval id for
// item, and calls last before it commits.
func (w *approvalWorld) usesUnderLock(id identity.ApprovalID, item *identity.ApprovalItem, last func(ctx context.Context) error) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		return wrap(postgres.NewApprovals(w.db).Atomically(ctx, func(ctx context.Context) error {
			if err := w.lockFief(ctx); err != nil {
				return err
			}
			if err := w.approvals.Use(ctx, id, item, w.apply); err != nil {
				return wrap(err)
			}
			return last(ctx)
		}))
	}
}
