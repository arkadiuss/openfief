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
	state    identity.ApprovalState
	do       func(t *testing.T, f *approvalFixture, id identity.ApprovalID) error
}

// ends are the ways a request for subject-1 ends without its change.
func ends() []end {
	expire := func(t *testing.T, f *approvalFixture, _ identity.ApprovalID) error {
		t.Helper()
		f.clock.set(authStart().Add(lifetime))
		_, err := f.approvals.ExpireDue(t.Context())
		return wrap(err)
	}
	return []end{
		{"denied", false, identity.ApprovalDenied, func(t *testing.T, f *approvalFixture, id identity.ApprovalID) error {
			t.Helper()
			_, err := f.auth.DenyApproval(t.Context(), local, f.token, id)
			return wrap(err)
		}},
		{"expired", false, identity.ApprovalExpired, expire},
		{"expired, approved", true, identity.ApprovalExpired, expire},
		{"superseded", true, identity.ApprovalSuperseded, func(t *testing.T, f *approvalFixture, _ identity.ApprovalID) error {
			t.Helper()
			_, err := f.approvals.Request(t.Context(), changeItem("subject-1", "c"), authStart().Add(lifetime))
			return wrap(err)
		}},
		{"withdrawn", true, identity.ApprovalWithdrawn, func(t *testing.T, f *approvalFixture, id identity.ApprovalID) error {
			t.Helper()
			return wrap(f.approvals.Withdraw(t.Context(), id))
		}},
		{"voided", false, identity.ApprovalWithdrawn, func(t *testing.T, f *approvalFixture, _ identity.ApprovalID) error {
			t.Helper()
			_, err := f.approvals.Void(t.Context(), identity.ApprovalSubject{Kind: kindChange, ID: "subject-1"})
			return wrap(err)
		}},
	}
}

// TestEveryEndReachesTheConsumer checks that the context that asked is told
// once of each request that ends without its change, and how, and that when it
// can't let go the request stays as it was, is not approved or used once it
// expired, and ends the next time.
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
			wantErr(t, "ending what the consumer can't let go", tt.do(t, f, id), errStuck)
			f.wantState(t, id, was)
			f.wantEntries(t, id, entries...)
			if tt.state == identity.ApprovalExpired {
				_, err := f.begin(t, local, f.token, id)
				wantErr(t, "approving it meanwhile", err, app.ErrApprovalNotOpen)
				f.wantUse(t, "it meanwhile", id, changeItem("subject-1", "b"), identity.ErrApprovalExpired)
			}

			f.ended.stuck = nil
			wantErr(t, "ending it again", tt.do(t, f, id), nil)
			f.wantState(t, id, tt.state)
			if want := []string{string(id) + " " + string(tt.state)}; !slices.Equal(f.ended.told, want) {
				t.Errorf("the consumer was told %q, want %q", f.ended.told, want)
			}
		})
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

// TestExpireDue checks that the sweep ends what expired, and nothing before,
// and that any number of requests that can't end don't keep the others from it.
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
	slices.Sort(good)
	f.ended.stuck = func(subject string) bool { return strings.HasPrefix(subject, "stuck") }
	f.clock.set(authStart().Add(lifetime - time.Microsecond))
	if ended, err := f.approvals.ExpireDue(t.Context()); err != nil || len(ended) != 0 {
		t.Errorf("ExpireDue before the expiry = %q, %v; want none", ended, err)
	}
	f.clock.set(authStart().Add(lifetime * 2))
	ended, err := f.approvals.ExpireDue(t.Context())
	if !slices.Equal(ended, good) || !errors.Is(err, errStuck) {
		t.Errorf("ExpireDue = %q, %v; want %q and %v", ended, err, good, errStuck)
	}
	f.wantEntries(t, good[0], "system approval_requested ok", "system approval_expired ok")
	f.ended.stuck = nil
	if ended, err = f.approvals.ExpireDue(t.Context()); err != nil || len(ended) != stuck {
		t.Errorf("ExpireDue once the consumer can = %d, %v; want %d", len(ended), err, stuck)
	}
}

// TestKindTheCoreDoesNotServe checks that a request of a kind whose context the
// core doesn't know is neither begun, denied nor ended by the sweep: nothing
// would let go of what that context holds.
func TestKindTheCoreDoesNotServe(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	id := f.request(t, changeItem("subject-1", "b"))
	f.serve(app.ApprovalKinds{kindTold: {}})
	_, err := f.begin(t, local, f.token, id)
	wantErr(t, "BeginApproval", err, identity.ErrUnknownApprovalKind)
	_, err = f.auth.DenyApproval(t.Context(), local, f.token, id)
	wantErr(t, "DenyApproval", err, identity.ErrUnknownApprovalKind)
	f.clock.set(authStart().Add(lifetime))
	_, err = f.approvals.ExpireDue(t.Context())
	wantErr(t, "ExpireDue", err, identity.ErrUnknownApprovalKind)
	f.wantState(t, id, identity.ApprovalOpen)
}
