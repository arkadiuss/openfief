package app_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// errStuck is a consumer that can't let go of what it holds.
var errStuck = errors.New("the consumer can't let go")

// enders is an app.ApprovalEnder that notes the ends it is told of, and fails
// for the subjects in stuck.
type enders struct {
	told  []string
	stuck func(subject string) bool
}

func (e *enders) ApprovalEnded(_ context.Context, ended *identity.Approval) error {
	if e.stuck != nil && e.stuck(ended.Request.Item.Subject) {
		return errStuck
	}
	e.told = append(e.told, string(ended.Request.ID)+" "+string(ended.State))
	return nil
}

// end is one way a request ends without its change, of a request or of an
// approval not used yet.
type end struct {
	name     string
	approved bool
	// own is whether the context that asked ends it itself, in its transaction.
	own   bool
	state identity.ApprovalState
	do    func(t *testing.T, f *approvalFixture, id identity.ApprovalID) error
}

// ownerEnds are the ways the owner ends the approval of subject-1. Whatever
// follows, none may leave it in force.
func ownerEnds() []end {
	return []end{
		{name: "denied", state: identity.ApprovalDenied, do: func(t *testing.T, f *approvalFixture, id identity.ApprovalID) error {
			t.Helper()
			_, err := f.auth.DenyApproval(t.Context(), local, f.token, id)
			return wrap(err)
		}},
		{name: "withdrawn by the owner", approved: true, state: identity.ApprovalWithdrawn, do: func(t *testing.T, f *approvalFixture, id identity.ApprovalID) error {
			t.Helper()
			_, err := f.auth.WithdrawApproval(t.Context(), local, f.token, id)
			return wrap(err)
		}},
		{name: "signed out everywhere", approved: true, state: identity.ApprovalWithdrawn, do: func(t *testing.T, f *approvalFixture, _ identity.ApprovalID) error {
			t.Helper()
			out, err := f.auth.SignOutEverywhere(t.Context(), local, f.token, true)
			if err == nil && out.Approvals != 1 {
				t.Errorf("signing out took back %d approvals, want 1", out.Approvals)
			}
			return wrap(err)
		}},
		{name: "asked, and signed out everywhere", state: identity.ApprovalWithdrawn, do: func(t *testing.T, f *approvalFixture, _ identity.ApprovalID) error {
			t.Helper()
			out, err := f.auth.SignOutEverywhere(t.Context(), local, f.token, true)
			if err == nil && out.Approvals != 1 {
				t.Errorf("signing out ended %d requests, want 1", out.Approvals)
			}
			return wrap(err)
		}},
		{name: "its passkey removed", approved: true, state: identity.ApprovalWithdrawn, do: func(t *testing.T, f *approvalFixture, _ identity.ApprovalID) error {
			t.Helper()
			if _, _, err := f.addPasskey(t, f.token); err != nil {
				t.Fatalf("adding a passkey: %v", err)
			}
			if _, err := f.auth.RemovePasskey(t.Context(), local, f.token, (&identity.Passkey{CredentialID: f.dev.CredentialID()}).ID()); err != nil {
				return wrap(err)
			}
			if keys, err := f.store.Passkeys(t.Context()); err != nil || len(keys) != 1 {
				t.Errorf("%d passkeys, %v; want the other one alone", len(keys), err)
			}
			return nil
		}},
	}
}

// ends are all the ways a request for subject-1 ends without its change.
func ends() []end {
	expire := func(t *testing.T, f *approvalFixture, _ identity.ApprovalID) error {
		t.Helper()
		f.clock.set(authStart().Add(lifetime))
		_, err := f.approvals.ExpireDue(t.Context())
		if err == nil {
			_, err = f.approvals.SettleEnds(t.Context())
		}
		return wrap(err)
	}
	return append(ownerEnds(), []end{
		{name: "expired", state: identity.ApprovalExpired, do: expire},
		{name: "expired, approved", approved: true, state: identity.ApprovalExpired, do: expire},
		{name: "superseded", approved: true, own: true, state: identity.ApprovalSuperseded, do: func(t *testing.T, f *approvalFixture, _ identity.ApprovalID) error {
			t.Helper()
			_, err := f.approvals.Request(t.Context(), changeItem("subject-1", "c"), authStart().Add(lifetime))
			return wrap(err)
		}},
		{name: "withdrawn", approved: true, own: true, state: identity.ApprovalWithdrawn, do: func(t *testing.T, f *approvalFixture, id identity.ApprovalID) error {
			t.Helper()
			return wrap(f.approvals.Withdraw(t.Context(), id))
		}},
		{name: "voided", own: true, state: identity.ApprovalWithdrawn, do: func(t *testing.T, f *approvalFixture, _ identity.ApprovalID) error {
			t.Helper()
			_, err := f.approvals.Void(t.Context(), identity.ApprovalSubject{Kind: kindChange, ID: "subject-1"})
			return wrap(err)
		}},
	}...)
}

// TestEveryEndReachesTheConsumer checks that the context that asked is told
// once of each request that ends without its change, and how. When it can't let
// go, what it ends itself stays as it was and ends the next time; what the owner
// or the clock ends is ended all the same, and it is told later.
func TestEveryEndReachesTheConsumer(t *testing.T) {
	t.Parallel()
	for _, tt := range ends() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newApprovalFixture(t)
			id, was := f.request(t, changeItem("subject-1", "b")), identity.ApprovalOpen
			if tt.approved {
				was = f.approve(t, id).State
			}
			entries := f.approvalEntries(id)
			f.ended.stuck = func(string) bool { return true }
			if tt.own {
				wantErr(t, "ending what the consumer can't let go", tt.do(t, f, id), errStuck)
				f.wantState(t, id, was)
				f.wantEntries(t, id, entries...)
				f.ended.stuck = nil
				wantErr(t, "ending it again", tt.do(t, f, id), nil)
			} else {
				must(t, "ending what the consumer can't let go", tt.do(t, f, id))
				f.wantState(t, id, tt.state)
				f.ended.stuck = nil
				f.settle(t)
			}
			f.wantState(t, id, tt.state)
			f.wantTold(t, string(id)+" "+string(tt.state))
			f.settle(t)
			f.wantTold(t, string(id)+" "+string(tt.state))
		})
	}
}

// settle moves the clock to the next try of every owed end, and has the contexts
// let go of what they can. It returns what failed.
func (f *approvalFixture) settle(t *testing.T) []app.FailedEnd {
	t.Helper()
	f.clock.set(f.clock.now().Add(time.Hour))
	failed, err := f.approvals.SettleEnds(t.Context())
	must(t, "SettleEnds", err)
	return failed
}

// wantTold checks which ends the consumer was told of.
func (f *approvalFixture) wantTold(t *testing.T, want ...string) {
	t.Helper()
	if !slices.Equal(f.ended.told, want) {
		t.Errorf("the consumer was told %q, want %q", f.ended.told, want)
	}
}

// TestChangeMadeIsNoEnd checks that the context that asked is not told of an
// end when its change was made, or when its own taker said a rule denies.
func TestChangeMadeIsNoEnd(t *testing.T) {
	t.Parallel()
	f, k := newTakenFixture(t)
	item := changeItem("subject-1", "b")
	k.take = takes(item)
	f.approve(t, f.request(t, item))
	k.take = func(context.Context, app.Approve) (identity.ApprovalVerdict, error) {
		return identity.ApprovalVerdict{Outcome: identity.ApprovalRuledOut, Rule: "price.band"}, nil
	}
	f.approve(t, f.request(t, item))
	if len(f.ended.told) != 0 {
		t.Errorf("the consumer was told %q, want nothing", f.ended.told)
	}
}

// wantExpired runs the sweep and checks how many requests it ends.
func (f *approvalFixture) wantExpired(t *testing.T, want int) {
	t.Helper()
	if ended, err := f.approvals.ExpireDue(t.Context()); err != nil || len(ended) != want {
		t.Errorf("ExpireDue = %d, %v; want %d", len(ended), err, want)
	}
}

// wantLeft has the contexts let go and checks how many can't.
func (f *approvalFixture) wantLeft(t *testing.T, want int) {
	t.Helper()
	failed, err := f.approvals.SettleEnds(t.Context())
	if err != nil || len(failed) != want {
		t.Errorf("SettleEnds left %d, %v; want %d", len(failed), err, want)
	}
	for _, end := range failed {
		wantErr(t, "why it is left", end.Err, errStuck)
	}
}

// TestExpireDue checks that the sweep ends what expired, and nothing before,
// and that any number of contexts that can't let go keep neither the requests
// from ending nor the other contexts from letting go, and are asked again only
// after a pause.
func TestExpireDue(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	const stuck = 130
	f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, MaxPending: 2 * stuck, Ender: f.ended}})
	for i := range stuck { // more than the sweep reads at a time, all before the others
		f.request(t, changeItem("stuck-"+strconv.Itoa(i), "b"))
	}
	f.clock.set(authStart().Add(time.Microsecond))
	good := []identity.ApprovalID{f.request(t, changeItem("subject-1", "b")), f.request(t, changeItem("subject-2", "b"))}
	f.ended.stuck = func(subject string) bool { return strings.HasPrefix(subject, "stuck") }
	f.clock.set(authStart().Add(lifetime - time.Microsecond))
	f.wantExpired(t, 0)
	f.clock.set(authStart().Add(lifetime * 2))
	f.wantExpired(t, stuck+len(good))
	f.wantEntries(t, good[0], "system approval_requested ok", "system approval_expired ok")

	f.wantLeft(t, stuck)
	f.wantLeft(t, 0) // none is due again at the same moment: a pause comes first
	if len(f.ended.told) != len(good) {
		t.Errorf("the consumer was told %q, want of %q", f.ended.told, good)
	}
	f.ended.stuck = nil
	if failed := f.settle(t); len(failed) != 0 || len(f.ended.told) != stuck+len(good) {
		t.Errorf("once the consumer can: %d left, %d let go; want 0 and %d", len(failed), len(f.ended.told), stuck+len(good))
	}
}

// TestKindTheCoreDoesNotServe checks that a request of a kind whose context the
// core doesn't know can't be approved, that the owner and a kill can end it all
// the same, and that the context is told once the core serves the kind again.
func TestKindTheCoreDoesNotServe(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	id, voided := f.request(t, changeItem("subject-1", "b")), f.request(t, changeItem("subject-2", "b"))
	f.serve(app.ApprovalKinds{kindTold: {}})
	_, err := f.begin(t, local, f.token, id)
	wantErr(t, "BeginApproval", err, identity.ErrUnknownApprovalKind)
	_, err = f.auth.DenyApproval(t.Context(), local, f.token, id)
	must(t, "DenyApproval", err)
	_, err = f.approvals.Void(t.Context(), identity.ApprovalSubject{Kind: kindChange, ID: "subject-2"})
	must(t, "Void", err)
	f.wantState(t, id, identity.ApprovalDenied)
	f.wantState(t, voided, identity.ApprovalWithdrawn)
	failed := f.settle(t)
	if len(failed) != 2 {
		t.Errorf("%d ends left, want 2", len(failed))
	}
	for _, end := range failed {
		wantErr(t, "why it is left", end.Err, identity.ErrUnknownApprovalKind)
	}
	f.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, Ender: f.ended}})
	if failed := f.settle(t); len(failed) != 0 || len(f.ended.told) != 2 {
		t.Errorf("once it is served: %d left, told %q", len(failed), f.ended.told)
	}
}
