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
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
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
	wantErr(t, "withdrawing", withdraw(), nil)
	f.wantUse(t, "it", id, item, identity.ErrNotApproved)
	f.wantListed(t)
	f.wantEntries(t, id, "system approval_requested ok", "owner approval_approved ok", "owner approval_withdrawn ok")
	f.wantTold(t, string(id)+" withdrawn")
	wantErr(t, "withdrawing again", withdraw(), app.ErrApprovalNotOpen)

	id = f.request(t, item)
	f.approve(t, id)
	f.wantUse(t, "it", id, item, nil)
	wantErr(t, "withdrawing a used one", withdraw(), app.ErrApprovalNotOpen)
	id = "00000000000000ff"
	wantErr(t, "withdrawing none", withdraw(), app.ErrNotFound)
}

// TestSignOutEverywhereWithdraws checks that signing out everywhere takes back
// what was approved and not used, and ends what is open, only when it is asked to
// (D-276).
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
	if out, err := signOut(false); err != nil || out.Sessions != 2 || out.Approvals != 0 || len(out.Invites) != 0 {
		t.Errorf("SignOutEverywhere = %+v, %v; want 2 sessions", out, err)
	}
	f.wantState(t, approved, identity.ApprovalApproved)
	f.wantState(t, open, identity.ApprovalOpen)
	if out, err := signOut(true); err != nil || out.Approvals != 2 {
		t.Errorf("SignOutEverywhere that withdraws = %+v, %v; want 1 approval and 1 request", out, err)
	}
	f.wantState(t, approved, identity.ApprovalWithdrawn)
	f.wantState(t, used, identity.ApprovalUsed)
	f.wantState(t, open, identity.ApprovalWithdrawn)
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

// TestRepeatedRequestIsOne checks that asking again for exactly what is open stores
// nothing and returns that request; and that one that would outlive the new one,
// one for something else and one the owner approved are superseded.
func TestRepeatedRequestIsOne(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	first := f.request(t, changeItem("subject-1", "b"))
	f.clock.set(f.clock.now().Add(time.Minute))
	if again := f.request(t, changeItem("subject-1", "b")); again != first {
		t.Errorf("asking again gave %s, want %s", again, first)
	}
	f.wantEntries(t, first, "system approval_requested ok")

	r, err := f.approvals.Request(t.Context(), changeItem("subject-1", "b"), f.clock.now().Add(time.Minute))
	if err != nil || r.ID == first || !r.ExpiresAt.Equal(f.clock.now().Add(time.Minute)) {
		t.Errorf("asking for less time = %+v, %v; want another request", r, err)
	}
	f.wantState(t, first, identity.ApprovalSuperseded)
	if next := f.request(t, changeItem("subject-1", "c")); next == r.ID {
		t.Error("another content has the same request")
	}
	f.wantState(t, r.ID, identity.ApprovalSuperseded)

	approved := f.request(t, changeItem("subject-2", "b"))
	f.approve(t, approved)
	if again := f.request(t, changeItem("subject-2", "b")); again == approved {
		t.Error("the owner's yes to one request was given to a later one")
	}
	f.wantState(t, approved, identity.ApprovalSuperseded)
}

// TestRequestsForASubjectAreFew checks that a subject has no more requests in an
// hour than its kind lets it, though each takes the place of the last: the one
// that waits then stays, for the owner to sign.
func TestRequestsForASubjectAreFew(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ rule, want int }{"the kind's bound": {3, 3}, "the default": {0, app.DefaultMaxPerHour}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newApprovalFixture(t)
			f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, MaxPerHour: tt.rule, Ender: f.ended}})
			var last identity.ApprovalID
			for i := range tt.want {
				last = f.request(t, changeItem("subject-1", strconv.Itoa(i)))
			}
			told := len(f.ended.told)
			_, err := f.approvals.Request(t.Context(), changeItem("subject-1", "more"), time.Time{})
			wantErr(t, "one more", err, app.ErrTooManyApprovals)
			f.request(t, changeItem("subject-2", "b"))
			if again := f.request(t, changeItem("subject-1", strconv.Itoa(tt.want-1))); again != last {
				t.Errorf("asking again for what waits gave %s, want %s", again, last)
			}
			if len(f.ended.told) != told {
				t.Error("the refused request had the consumer let go of the one that waits")
			}
			f.clock.set(f.clock.now().Add(time.Hour))
			f.request(t, changeItem("subject-1", "more"))
		})
	}
}

// TestContentOfAKind checks that a request holds only what its kind's rules let
// it: ASCII unless they say otherwise, and no more bytes than they say.
func TestContentOfAKind(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, MaxContent: 12}, kindTold: {Lifetime: lifetime, Text: identity.ApprovalTextUnicode}})
	for _, tt := range []struct {
		kind identity.ApprovalKind
		to   string
		want error
	}{
		{kindChange, "bbb", nil},
		{kindChange, "bbbb", identity.ErrInvalidApproval},
		{kindChange, "\u05d0", identity.ErrInvalidApproval},
		{kindTold, "\u05d0", nil},
	} {
		item := &identity.ApprovalItem{Kind: tt.kind, Subject: "subject-1", Content: identity.ApprovalContent{Format: "test.change.v1", Bytes: []byte(`{"to":"` + tt.to + `"}`)}}
		_, err := f.approvals.Request(t.Context(), item, time.Time{})
		wantErr(t, string(tt.kind)+" of "+tt.to, err, tt.want)
	}
}

// TestKindThatNeedsATaker checks that the core doesn't start with a kind that is
// checked again as the owner approves and has nothing to check it.
func TestKindThatNeedsATaker(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	start := func(rules app.ApprovalRules) error {
		_, err := app.NewAuth(f.store, webauthn.New("OpenFief"), app.NewTokens(newMemStore(), f.clock.now, nil), nil,
			app.AuthConfig{Origins: f.origins, Sessions: identity.DefaultSessionPolicy()}, f.clock.now, nil,
			app.WithApprovalKinds(app.ApprovalKinds{kindChange: rules}, app.NewCallbacks(1, 1, nil)))
		return wrap(err)
	}
	wantErr(t, "a kind without a taker", start(app.ApprovalRules{RecheckAtApproval: true}), app.ErrKindWithoutTaker)
	must(t, "a kind with one", start(app.ApprovalRules{RecheckAtApproval: true, Taker: &taker{}}))
	must(t, "a kind that isn't checked again", start(app.ApprovalRules{}))
}
