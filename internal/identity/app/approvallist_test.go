package app_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// TestListApprovalsInPages checks that the pages give every approval once, in
// the order they expire, and that a size out of range is refused.
func TestListApprovalsInPages(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	made := make([]identity.ApprovalCursor, 0, 5)
	for i := range 5 { // pairs that expire at the same moment
		r, err := f.approvals.Request(t.Context(), changeItem("subject-"+strconv.Itoa(i), "b"), authStart().Add(time.Duration(5-i/2)*time.Minute))
		must(t, "Request", err)
		made = append(made, r.Cursor())
	}
	slices.SortFunc(made, identity.ApprovalCursor.Compare)
	want := make([]identity.ApprovalID, 0, len(made))
	for _, c := range made {
		want = append(want, c.ID)
	}
	got := make([]identity.ApprovalID, 0, len(want))
	var after identity.ApprovalCursor
	for range 3 {
		page, err := f.auth.ListApprovals(t.Context(), local, f.token, after, 2)
		must(t, "ListApprovals", err)
		for i := range page.Approvals {
			got = append(got, page.Approvals[i].ID)
		}
		after = page.Next
	}
	if !slices.Equal(got, want) || after != (identity.ApprovalCursor{}) {
		t.Errorf("three pages of two = %q, then %v; want %q and no more", got, after, want)
	}
	for _, size := range []int{-1, 201} {
		_, err := f.auth.ListApprovals(t.Context(), local, f.token, identity.ApprovalCursor{}, size)
		wantErr(t, "ListApprovals of a page of "+strconv.Itoa(size), err, app.ErrInvalidRequest)
	}
}

// TestPendingRequestsAreBounded checks that a kind has no more pending requests
// than its rules let it: one more is refused and changes nothing, one that takes
// the place of another is not, nor one of another kind, and an end makes room.
func TestPendingRequestsAreBounded(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, MaxPending: 2, Ender: f.ended}, kindTold: {Lifetime: lifetime}})
	first := f.request(t, changeItem("subject-1", "b"))
	f.approve(t, first)
	f.request(t, changeItem("subject-2", "b"))
	_, err := f.approvals.Request(t.Context(), changeItem("subject-3", "b"), time.Time{})
	wantErr(t, "one more than the kind may have", err, app.ErrTooManyApprovals)
	f.wantState(t, first, identity.ApprovalApproved)
	f.request(t, changeItem("subject-2", "c"))
	other := changeItem("subject-3", "b")
	other.Kind = kindTold
	f.request(t, other)
	must(t, "Withdraw", f.approvals.Withdraw(t.Context(), first))
	f.request(t, changeItem("subject-3", "b"))
	f.clock.set(authStart().Add(lifetime)) // expired, whether or not they ended
	f.request(t, changeItem("subject-4", "b"))
}

// TestPendingRequestsAreBoundedByDefault checks the bound of a kind whose rules
// name none.
func TestPendingRequestsAreBoundedByDefault(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	for i := range app.DefaultMaxPending {
		f.request(t, changeItem("subject-"+strconv.Itoa(i), "b"))
	}
	_, err := f.approvals.Request(t.Context(), changeItem("one-more", "b"), time.Time{})
	wantErr(t, "one more than the default", err, app.ErrTooManyApprovals)
}

// TestOwnerWithdraws checks that the owner takes back an approval that wasn't
// used, with the context that asked letting go, and nothing else.
func TestOwnerWithdraws(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	withdraw := func() error {
		_, err := f.auth.WithdrawApproval(t.Context(), local, f.token, id)
		return wrap(err)
	}
	wantErr(t, "withdrawing an open request", withdraw(), app.ErrApprovalNotOpen)
	f.approve(t, id)
	f.ended.stuck = func(string) bool { return true }
	wantErr(t, "withdrawing what the context can't let go", withdraw(), errStuck)
	f.wantState(t, id, identity.ApprovalApproved)
	f.ended.stuck = nil
	wantErr(t, "withdrawing", withdraw(), nil)
	f.wantUse(t, "it", id, item, identity.ErrNotApproved)
	f.wantListed(t)
	f.wantEntries(t, id, "system approval_requested ok", "owner approval_approved ok", "owner approval_withdrawn ok")
	if want := []string{string(id) + " withdrawn"}; !slices.Equal(f.ended.told, want) {
		t.Errorf("the consumer was told %q, want %q", f.ended.told, want)
	}
	wantErr(t, "withdrawing again", withdraw(), app.ErrApprovalNotOpen)

	id = f.request(t, item)
	f.approve(t, id)
	f.wantUse(t, "it", id, item, nil)
	wantErr(t, "withdrawing a used one", withdraw(), app.ErrApprovalNotOpen)
	id = "00000000000000ff"
	wantErr(t, "withdrawing none", withdraw(), app.ErrNotFound)
}

// TestSignOutEverywhereWithdraws checks that signing out everywhere takes back
// what was approved and not used only when it is asked to, all or nothing with
// the sessions, and leaves what is open to the next session.
func TestSignOutEverywhereWithdraws(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	item := changeItem("subject-1", "b")
	approved, used, open := f.request(t, item), f.request(t, changeItem("subject-2", "b")), f.request(t, changeItem("subject-3", "b"))
	f.approve(t, approved)
	f.approve(t, used)
	f.wantUse(t, "one", used, changeItem("subject-2", "b"), nil)
	signOut := func(withdraw bool) (app.SignedOut, error) {
		again, err := f.login(t, f.dev, local)
		must(t, "login", err)
		f.token = again.Token
		out, err := f.auth.SignOutEverywhere(t.Context(), local, again.Token, withdraw)
		return out, wrap(err)
	}
	if out, err := signOut(false); err != nil || out != (app.SignedOut{Sessions: 2}) {
		t.Errorf("SignOutEverywhere = %+v, %v; want 2 sessions", out, err)
	}
	f.wantState(t, approved, identity.ApprovalApproved)
	f.ended.stuck = func(string) bool { return true }
	_, err := signOut(true)
	wantErr(t, "signing out with what the context can't let go", err, errStuck)
	f.wantState(t, approved, identity.ApprovalApproved)
	f.ended.stuck = nil
	if out, err := signOut(true); err != nil || out.Approvals != 1 {
		t.Errorf("SignOutEverywhere that withdraws = %+v, %v; want 1 approval", out, err)
	}
	f.wantState(t, approved, identity.ApprovalWithdrawn)
	f.wantState(t, used, identity.ApprovalUsed)
	f.wantState(t, open, identity.ApprovalOpen)
	f.wantUse(t, "it", approved, item, identity.ErrNotApproved)
}

// TestUseOfAKindTheCoreDoesNotServe checks that an approval of a kind that is no
// longer configured makes no change.
func TestUseOfAKindTheCoreDoesNotServe(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	f.approve(t, id)
	f.serve(app.ApprovalKinds{})
	if err := f.approvals.Use(t.Context(), id, item, func(context.Context) error { return errChange }); !errors.Is(err, identity.ErrUnknownApprovalKind) {
		t.Errorf("Use = %v, want %v", err, identity.ErrUnknownApprovalKind)
	}
}
