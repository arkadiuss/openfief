package app_test

import (
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
)

// TestRemovedPasskeyTakesItsUnusedApprovals checks that removing a passkey takes
// back every approval it signed that wasn't used, by the owner, with the context
// that asked letting go, and no other; that the passkey goes also when that
// context can't; and that one used before stands, with evidence that still
// verifies.
func TestRemovedPasskeyTakesItsUnusedApprovals(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	first := f.dev
	unused, used, others := f.request(t, changeItem("subject-1", "b")), f.request(t, changeItem("subject-2", "b")), f.request(t, changeItem("subject-3", "b"))
	open := f.request(t, changeItem("subject-4", "b"))
	f.approve(t, unused)
	f.approve(t, used)
	f.wantUse(t, "one before the removal", used, changeItem("subject-2", "b"), nil)
	second, _, err := f.addPasskey(t, f.token)
	must(t, "adding a passkey", err)
	session, err := f.login(t, second, local)
	must(t, "signing in with it", err)
	f.dev, f.token = second, session.Token
	f.approve(t, others)
	remove := func() error {
		_, err := f.auth.RemovePasskey(t.Context(), local, f.token, (&identity.Passkey{CredentialID: first.CredentialID()}).ID())
		return wrap(err)
	}

	f.ended.stuck = func(string) bool { return true }
	must(t, "removing it when the context can't let go", remove())
	if keys, keysErr := f.store.Passkeys(t.Context()); keysErr != nil || len(keys) != 1 {
		t.Errorf("%d passkeys, %v; want the other one", len(keys), keysErr)
	}
	f.wantTold(t)
	f.ended.stuck = nil
	f.clock.set(f.clock.now().Add(time.Minute))
	if failed, settleErr := f.approvals.SettleEnds(t.Context()); settleErr != nil || len(failed) != 0 {
		t.Errorf("SettleEnds left %d, %v; want none", len(failed), settleErr)
	}
	for id, want := range map[identity.ApprovalID]identity.ApprovalState{
		unused: identity.ApprovalWithdrawn, used: identity.ApprovalUsed, others: identity.ApprovalApproved, open: identity.ApprovalOpen,
	} {
		f.wantState(t, id, want)
	}
	f.wantUse(t, "one of the removed passkey", unused, changeItem("subject-1", "b"), identity.ErrNotApproved)
	f.wantUse(t, "one of the other passkey", others, changeItem("subject-3", "b"), nil)
	f.wantEntries(t, unused, "system approval_requested ok", "owner approval_approved ok", "owner approval_withdrawn ok")
	f.wantTold(t, string(unused)+" withdrawn")
	for _, id := range []identity.ApprovalID{unused, used} {
		stored, err := f.approvals.Approval(t.Context(), id)
		must(t, "Approval", err)
		if err := webauthn.VerifyApproval(&stored.Request, stored.Signature); err != nil {
			t.Errorf("VerifyApproval of %s after its passkey is gone: %v", id, err)
		}
	}
}

// TestDisabledPasskeyTakesItsUnusedApprovals checks the same for the passkeys a
// revoked person loses. Only the owner's sign approvals, so the test gives a
// viewer's passkey one that no call would.
func TestDisabledPasskeyTakesItsUnusedApprovals(t *testing.T) {
	t.Parallel()
	g := newGrantFixture(t, demoConfig{})
	f := approvalsOn(t, g.authFixture)
	viewerDev, viewer := g.enrollViewer(t, &app.NewSession{Token: f.token}, identity.Household())
	id, others := f.request(t, changeItem("subject-1", "b")), f.request(t, changeItem("subject-2", "b"))
	stored := f.approve(t, id)
	f.approve(t, others)
	signature := *stored.Signature
	signature.CredentialID = viewerDev.CredentialID()
	stored.Signature = &signature
	must(t, "AddApproval", f.store.AddApproval(t.Context(), &stored))
	if _, err := f.auth.RevokePerson(t.Context(), local, f.token, viewer.Passkey.Person()); err != nil {
		t.Fatalf("RevokePerson: %v", err)
	}
	f.wantUse(t, "one of the disabled passkey", id, changeItem("subject-1", "b"), identity.ErrNotApproved)
	f.withdrawVoid(t, id)
	f.wantState(t, id, identity.ApprovalWithdrawn)
	f.wantState(t, others, identity.ApprovalApproved)
}

// TestAnotherPasskeyLeavesApprovals checks that enrolling anew, as the owner
// does to recover, ends no passkey and so no approval: the lost one is removed,
// which does.
func TestAnotherPasskeyLeavesApprovals(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	id := f.request(t, changeItem("subject-1", "b"))
	f.approve(t, id)
	f.enroll(t)
	if keys, err := f.store.Passkeys(t.Context()); err != nil || len(keys) != 2 {
		t.Errorf("%d passkeys, %v; want both", len(keys), err)
	}
	f.wantState(t, id, identity.ApprovalApproved)
}

// withdrawVoid has the job withdraw what no longer stands, which want are.
func (f *approvalFixture) withdrawVoid(t *testing.T, want ...identity.ApprovalID) {
	t.Helper()
	got, err := f.approvals.WithdrawVoid(t.Context())
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("WithdrawVoid = %q, %v; want %q", got, err, want)
	}
}

// TestVoidApprovalHeldElsewhere checks that an approval something else holds as
// the owner takes it back can't be used from then on, isn't counted, and is
// withdrawn by the job once it is free, with the context that asked letting go.
func TestVoidApprovalHeldElsewhere(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]func(t *testing.T, f *approvalFixture) error{
		"its passkey removed": func(t *testing.T, f *approvalFixture) error {
			t.Helper()
			_, _, err := f.addPasskey(t, f.token)
			must(t, "adding a passkey", err)
			_, err = f.auth.RemovePasskey(t.Context(), local, f.token, (&identity.Passkey{CredentialID: f.dev.CredentialID()}).ID())
			return wrap(err)
		},
		"signed out everywhere": func(t *testing.T, f *approvalFixture) error {
			t.Helper()
			out, err := f.auth.SignOutEverywhere(t.Context(), local, f.token, true)
			if out.Approvals != 0 {
				t.Errorf("signing out says it withdrew %d approvals, want none yet", out.Approvals)
			}
			return wrap(err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newApprovalFixture(t)
			item := changeItem("subject-1", "b")
			id := f.request(t, item)
			f.approve(t, id)
			f.store.held[id] = true
			must(t, "ending it", tt(t, f))
			f.wantState(t, id, identity.ApprovalApproved)
			f.wantUse(t, "it", id, item, identity.ErrNotApproved)
			f.withdrawVoid(t)
			delete(f.store.held, id)
			f.withdrawVoid(t, id)
			f.wantState(t, id, identity.ApprovalWithdrawn)
			f.settle(t)
			f.wantTold(t, string(id)+" withdrawn")
		})
	}
}
