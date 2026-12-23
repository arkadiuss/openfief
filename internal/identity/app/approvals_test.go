package app_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
)

// Synthetic kinds: one with a lifetime, one whose consumer says when.
const (
	kindChange = identity.ApprovalKind("test.change")
	kindTold   = identity.ApprovalKind("test.told")
	lifetime   = 2 * time.Hour
)

var (
	errChange   = errors.New("the change failed")
	errAuditOff = errors.New("the audit log is down")
)

// approvalFixture is both sides of approvals over one in-memory store, with
// the owner signed in on localhost.
type approvalFixture struct {
	*authFixture

	approvals *app.Approvals
	dev       *virtual.Authenticator
	token     string
	// ended is the consumer's part in the end of requests of kindChange.
	ended *enders
}

func newApprovalFixture(t *testing.T) *approvalFixture {
	t.Helper()
	return approvalsOn(t, newAuthFixture(t, demoConfig{on: true, marked: true}))
}

// approvalsOn has the owner enroll on f and returns the approvals over it.
func approvalsOn(t *testing.T, f *authFixture) *approvalFixture {
	t.Helper()
	dev, ns := f.enroll(t)
	out := &approvalFixture{authFixture: f, dev: dev, token: ns.Token, ended: &enders{}}
	out.serve(app.ApprovalKinds{kindChange: {Lifetime: lifetime, Ender: out.ended}, kindTold: {}})
	return out
}

// serve has both sides serve kinds.
func (f *approvalFixture) serve(kinds app.ApprovalKinds) {
	app.WithApprovalKinds(kinds)(f.auth)
	f.approvals = app.NewApprovals(f.store, webauthn.New("OpenFief"), f.store, kinds, f.clock.now, nil)
}

// changeItem returns the item of a change of subject to to.
func changeItem(subject, to string) *identity.ApprovalItem {
	return &identity.ApprovalItem{
		Kind: kindChange, Subject: subject,
		Content: identity.ApprovalContent{Format: "test.change.v1", Bytes: fmt.Appendf(nil, `{"to":%q}`, to)},
	}
}

// request asks for the approval of item and returns its ID.
func (f *approvalFixture) request(t *testing.T, item *identity.ApprovalItem) identity.ApprovalID {
	t.Helper()
	r, err := f.approvals.Request(t.Context(), item, time.Time{})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	return r.ID
}

// begin starts signing the approval id in the session of token on origin.
func (f *approvalFixture) begin(t *testing.T, origin, token string, id identity.ApprovalID) (app.Started, error) {
	t.Helper()
	stored, err := f.store.Approval(t.Context(), id)
	if err != nil {
		t.Fatalf("Approval: %v", err)
	}
	shown := stored.Request.ShownDigest()
	st, err := f.auth.BeginApproval(t.Context(), origin, token, id, shown[:])
	return st, wrap(err)
}

// sign begins the approval id on localhost and returns the ceremony with the
// device's answer.
func (f *approvalFixture) sign(t *testing.T, id identity.ApprovalID) app.Proof {
	t.Helper()
	st, err := f.begin(t, local, f.token, id)
	if err != nil {
		t.Fatalf("BeginApproval: %v", err)
	}
	cred, err := f.dev.Get(st.Options, local)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	return app.Proof{CeremonyID: st.CeremonyID, Credential: cred}
}

// finish finishes the ceremony on localhost in the owner's session.
func (f *approvalFixture) finish(t *testing.T, proof app.Proof) (identity.Approval, error) {
	t.Helper()
	done, err := f.auth.FinishApproval(t.Context(), local, f.token, proof.CeremonyID, proof.Credential)
	return done.Approval, wrap(err)
}

// approve has the owner approve id.
func (f *approvalFixture) approve(t *testing.T, id identity.ApprovalID) identity.Approval {
	t.Helper()
	signed := f.sign(t, id)
	a, err := f.finish(t, signed)
	if err != nil {
		t.Fatalf("FinishApproval: %v", err)
	}
	return a
}

// use uses the approval id for item and reports whether the change ran.
func (f *approvalFixture) use(t *testing.T, id identity.ApprovalID, item *identity.ApprovalItem) (bool, error) {
	t.Helper()
	ran := false
	err := f.approvals.Use(t.Context(), id, item, func(context.Context) error {
		ran = true
		return nil
	})
	return ran, wrap(err)
}

// wantState checks the state the approval id is in.
func (f *approvalFixture) wantState(t *testing.T, id identity.ApprovalID, want identity.ApprovalState) {
	t.Helper()
	a, err := f.store.Approval(t.Context(), id)
	if err != nil || a.State != want {
		t.Errorf("approval %s is %q, %v; want %q", id, a.State, err, want)
	}
}

// approvalEntries returns the audit entries that name id, as "actor action
// outcome".
func (f *approvalFixture) approvalEntries(id identity.ApprovalID) []string {
	var out []string
	for _, e := range f.store.entries() {
		for _, r := range e.Refs {
			if r.Kind == identity.RefApproval && r.ID == string(id) {
				out = append(out, strings.Join([]string{string(e.Actor.Kind), string(e.Action), string(e.Outcome)}, " "))
			}
		}
	}
	return out
}

func (f *approvalFixture) wantEntries(t *testing.T, id identity.ApprovalID, want ...string) {
	t.Helper()
	if got := f.approvalEntries(id); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("audit entries of %s = %q, want %q", id, got, want)
	}
}

// wantUse uses the approval id for item and checks that it fails with want and
// runs no change, or, with no want, that it runs it.
func (f *approvalFixture) wantUse(t *testing.T, what string, id identity.ApprovalID, item *identity.ApprovalItem, want error) {
	t.Helper()
	if ran, err := f.use(t, id, item); ran != (want == nil) || !errors.Is(err, want) {
		t.Errorf("using %s: ran %t, %v; want %v", what, ran, err, want)
	}
}

// wantErr checks that what failed with want.
func wantErr(t *testing.T, what string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("%s = %v, want %v", what, err, want)
	}
}

// wantListed checks which requests the owner is shown.
func (f *approvalFixture) wantListed(t *testing.T, want ...identity.ApprovalID) {
	t.Helper()
	page, err := f.auth.ListApprovals(t.Context(), local, f.token, identity.ApprovalCursor{}, 0)
	must(t, "ListApprovals", err)
	got := make([]identity.ApprovalID, 0, len(page.Approvals))
	for i := range page.Approvals {
		got = append(got, page.Approvals[i].ID)
	}
	if !slices.Equal(got, want) {
		t.Errorf("listed approvals = %q, want %q", got, want)
	}
}

// TestApproveAndUse checks the whole path: the owner sees the content, signs
// it, and the change is made with it once; each step is audited by ID.
func TestApproveAndUse(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	f.wantListed(t, id)
	shown, err := f.auth.Approval(t.Context(), local, f.token, id)
	must(t, "Approval", err)
	if !shown.Request.Item.Content.Equal(&item.Content) || !shown.Request.ExpiresAt.Equal(authStart().Add(lifetime)) {
		t.Errorf("Approval = %+v, want the content asked for, expiring %s after it was made", shown, lifetime)
	}
	f.wantUse(t, "it before the owner approved", id, item, identity.ErrNotApproved)
	approved := f.approve(t, id)
	if approved.State != identity.ApprovalApproved || approved.DecidedIn == "" || !bytes.Equal(approved.Signature.CredentialID, f.dev.CredentialID()) {
		t.Errorf("approved = %+v", approved)
	}
	f.wantListed(t, id)
	f.wantUse(t, "it", id, item, nil)
	f.wantUse(t, "it again", id, item, identity.ErrNotApproved)
	f.wantEntries(t, id, "system approval_requested ok", "owner approval_approved ok", "system approval_used ok")
	f.wantListed(t)
}

// TestUseOnlyWhatWasSigned checks that the content about to be applied must be
// the content signed.
func TestUseOnlyWhatWasSigned(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	f.approve(t, id)
	for name, other := range map[string]*identity.ApprovalItem{
		"content": changeItem("subject-1", "c"), "subject": changeItem("subject-2", "b"),
		"kind": {Kind: kindTold, Subject: item.Subject, Content: item.Content},
	} {
		f.wantUse(t, "it for another "+name, id, other, identity.ErrApprovalMismatch)
	}
	f.wantUse(t, "no approval", "00000000000000ff", item, app.ErrUnknownApproval)
}

// TestFailedChangeKeepsTheApproval checks that a change that fails, or whose
// use can't be audited, leaves the approval to use.
func TestFailedChangeKeepsTheApproval(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	f.approve(t, id)
	wantErr(t, "Use with a change that fails", f.approvals.Use(t.Context(), id, item, func(context.Context) error { return errChange }), errChange)
	f.wantState(t, id, identity.ApprovalApproved)
	f.store.failAudit(errAuditOff)
	f.wantUse(t, "it without the audit log", id, item, errAuditOff)
	f.store.failAudit(nil)
	f.wantUse(t, "it after both", id, item, nil)
}

// TestUseVerifiesTheSignatureAgain checks that a record changed after the
// owner signed, as someone who writes to the database could, approves nothing,
// even when the content applied is changed the same way.
func TestUseVerifiesTheSignatureAgain(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	id := f.request(t, changeItem("subject-1", "b"))
	stored := f.approve(t, id)
	forged := changeItem("subject-1", "c")
	stored.Request.Item = *forged
	if err := f.store.AddApproval(t.Context(), &stored); err != nil {
		t.Fatalf("AddApproval: %v", err)
	}
	if ran, err := f.use(t, id, forged); ran || !errors.Is(err, identity.ErrNotApproved) || !errors.Is(err, app.ErrCredentialRefused) {
		t.Errorf("Use of a changed record: ran %t, %v; want %v", ran, err, identity.ErrNotApproved)
	}
	f.wantState(t, id, identity.ApprovalApproved)
}

// TestApprovalExpires checks the expiry at its boundary, for the owner and for
// the use.
func TestApprovalExpires(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	left, used := f.request(t, changeItem("subject-1", "b")), f.request(t, changeItem("subject-2", "b"))
	f.approve(t, used)
	f.clock.set(authStart().Add(lifetime - time.Second))
	signed := f.sign(t, left)
	f.clock.set(authStart().Add(lifetime))
	_, err := f.finish(t, signed)
	wantErr(t, "finishing at the expiry", err, identity.ErrApprovalExpired)
	wantErr(t, "finishing at the expiry", err, app.ErrApprovalNotOpen)
	_, err = f.begin(t, local, f.token, left)
	wantErr(t, "beginning at the expiry", err, identity.ErrApprovalExpired)
	_, err = f.auth.DenyApproval(t.Context(), local, f.token, left)
	wantErr(t, "denying at the expiry", err, identity.ErrApprovalExpired)
	f.wantUse(t, "it at the expiry", used, changeItem("subject-2", "b"), identity.ErrApprovalExpired)
	f.wantListed(t)
}

// TestRequestLifetimes checks that a consumer's own expiry counts and that an
// unknown kind is refused.
func TestRequestLifetimes(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	told := changeItem("subject-1", "b")
	told.Kind = kindTold
	until := authStart().Add(7 * time.Hour)
	if r, err := f.approvals.Request(t.Context(), told, until); err != nil || !r.ExpiresAt.Equal(until) {
		t.Errorf("Request until %s expires at %s, %v", until, r.ExpiresAt, err)
	}
	if _, err := f.approvals.Request(t.Context(), told, time.Time{}); !errors.Is(err, identity.ErrInvalidApproval) {
		t.Errorf("Request with no expiry at all = %v, want %v", err, identity.ErrInvalidApproval)
	}
	told.Kind = "test.unknown"
	if _, err := f.approvals.Request(t.Context(), told, until); !errors.Is(err, identity.ErrUnknownApprovalKind) {
		t.Errorf("Request of an unknown kind = %v, want %v", err, identity.ErrUnknownApprovalKind)
	}
}

// TestNewRequestSupersedes checks that a request takes the place of a pending
// one for the same subject and kind, open, being signed or approved, and of no
// other.
func TestNewRequestSupersedes(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	other := f.request(t, changeItem("subject-2", "b"))
	first := f.request(t, changeItem("subject-1", "b"))
	signed := f.sign(t, first)
	second := f.request(t, changeItem("subject-1", "c"))
	f.wantState(t, first, identity.ApprovalSuperseded)
	if _, err := f.finish(t, signed); !errors.Is(err, app.ErrApprovalNotOpen) {
		t.Errorf("finishing a superseded request = %v, want %v", err, app.ErrApprovalNotOpen)
	}
	f.approve(t, second)
	// The same content again is still another request: the approval of the
	// second does not carry over.
	third := f.request(t, changeItem("subject-1", "c"))
	for _, id := range []identity.ApprovalID{second, third} {
		if ran, err := f.use(t, id, changeItem("subject-1", "c")); ran || !errors.Is(err, identity.ErrNotApproved) {
			t.Errorf("using %s: ran %t, %v; want %v", id, ran, err, identity.ErrNotApproved)
		}
	}
	f.wantState(t, other, identity.ApprovalOpen)
	f.wantEntries(t, second, "system approval_requested ok", "owner approval_approved ok", "system approval_superseded ok")
}

// TestWithdraw checks that a withdrawn request can be neither approved nor
// used.
func TestWithdraw(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	f.approve(t, id)
	if err := f.approvals.Withdraw(t.Context(), id); err != nil {
		t.Fatalf("Withdraw: %v", err)
	}
	if ran, err := f.use(t, id, item); ran || !errors.Is(err, identity.ErrNotApproved) {
		t.Errorf("using a withdrawn approval: ran %t, %v; want %v", ran, err, identity.ErrNotApproved)
	}
	if err := f.approvals.Withdraw(t.Context(), id); !errors.Is(err, identity.ErrApprovalDecided) {
		t.Errorf("withdrawing again = %v, want %v", err, identity.ErrApprovalDecided)
	}
}

// TestDeny checks that a denial needs no passkey and is final.
func TestDeny(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	signed := f.sign(t, id)
	if a, err := f.auth.DenyApproval(t.Context(), local, f.token, id); err != nil || a.State != identity.ApprovalDenied {
		t.Fatalf("DenyApproval = %+v, %v", a, err)
	}
	if _, err := f.finish(t, signed); !errors.Is(err, app.ErrApprovalNotOpen) {
		t.Errorf("approving a denied request = %v, want %v", err, app.ErrApprovalNotOpen)
	}
	if _, err := f.auth.DenyApproval(t.Context(), local, f.token, id); !errors.Is(err, app.ErrApprovalNotOpen) {
		t.Errorf("denying again = %v, want %v", err, app.ErrApprovalNotOpen)
	}
	if ran, err := f.use(t, id, item); ran || !errors.Is(err, identity.ErrNotApproved) {
		t.Errorf("using a denied approval: ran %t, %v", ran, err)
	}
	f.wantEntries(t, id, "system approval_requested ok", "owner approval_denied ok")
	if _, err := f.auth.DenyApproval(t.Context(), local, f.token, "00000000000000ff"); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("denying no request = %v, want %v", err, app.ErrNotFound)
	}
}

// TestApprovalNeedsTheOwnersSession checks that nothing but a live owner
// session on its own host reads, approves or denies: no session, a demo
// session, a viewer's, a script token, a revoked session or one of another
// host.
func TestApprovalNeedsTheOwnersSession(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	id := f.request(t, changeItem("subject-1", "b"))
	demo, err := f.auth.Login(t.Context(), f.auth.Demo(), local, app.Proof{})
	if err != nil {
		t.Fatalf("demo login: %v", err)
	}
	_, script, err := f.auth.CreateScriptToken(t.Context(), local, f.token, app.NewToken{Name: "script", TTL: time.Hour})
	if err != nil {
		t.Fatalf("CreateScriptToken: %v", err)
	}
	fresh, err := f.login(t, f.dev, local)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if err := f.auth.Logout(t.Context(), local, fresh.Token); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	callers := map[string]struct {
		origin, token string
		want          error
	}{
		"no session":                 {local, "", app.ErrInvalidSession},
		"a demo session":             {local, demo.Token, app.ErrForbidden},
		"a script token":             {local, script, app.ErrInvalidSession},
		"a revoked session":          {local, fresh.Token, app.ErrInvalidSession},
		"another host":               {devo, f.token, app.ErrInvalidSession},
		"an origin off the list":     {"https://evil.example.com", f.token, app.ErrForbidden},
		"the host on another scheme": {"https://localhost:8080", f.token, app.ErrForbidden},
	}
	for name, c := range callers {
		calls := map[string]func() error{
			"list": func() error {
				_, err := f.auth.ListApprovals(t.Context(), c.origin, c.token, identity.ApprovalCursor{}, 0)
				return wrap(err)
			},
			"get": func() error { _, err := f.auth.Approval(t.Context(), c.origin, c.token, id); return wrap(err) },
			"begin": func() error {
				_, err := f.begin(t, c.origin, c.token, id)
				return err
			},
			"finish": func() error {
				signed := f.sign(t, id)
				_, err := f.auth.FinishApproval(t.Context(), c.origin, c.token, signed.CeremonyID, signed.Credential)
				return wrap(err)
			},
			"deny": func() error { _, err := f.auth.DenyApproval(t.Context(), c.origin, c.token, id); return wrap(err) },
			"withdraw": func() error {
				_, err := f.auth.WithdrawApproval(t.Context(), c.origin, c.token, id)
				return wrap(err)
			},
		}
		for call, do := range calls {
			if err := do(); !errors.Is(err, c.want) {
				t.Errorf("%s with %s = %v, want %v", call, name, err, c.want)
			}
		}
	}
	f.wantState(t, id, identity.ApprovalOpen)
}

// TestViewerApprovesNothing checks that a viewer's session reads and decides
// nothing, and that their passkey signs nothing in the owner's session.
func TestViewerApprovesNothing(t *testing.T) {
	t.Parallel()
	g := newGrantFixture(t, demoConfig{})
	f := approvalsOn(t, g.authFixture)
	viewerDev, viewer := g.enrollViewer(t, &app.NewSession{Token: f.token}, identity.Household())
	id := f.request(t, changeItem("subject-1", "b"))
	token := viewer.Session.Token
	if _, err := f.auth.ListApprovals(t.Context(), local, token, identity.ApprovalCursor{}, 0); !errors.Is(err, app.ErrForbidden) {
		t.Errorf("ListApprovals = %v, want %v", err, app.ErrForbidden)
	}
	if _, err := f.begin(t, local, token, id); !errors.Is(err, app.ErrForbidden) {
		t.Errorf("BeginApproval = %v, want %v", err, app.ErrForbidden)
	}
	if _, err := f.auth.DenyApproval(t.Context(), local, token, id); !errors.Is(err, app.ErrForbidden) {
		t.Errorf("DenyApproval = %v, want %v", err, app.ErrForbidden)
	}
	f.dev = viewerDev
	signed := f.sign(t, id)
	if _, err := f.finish(t, signed); !errors.Is(err, app.ErrAuthenticationFailed) {
		t.Errorf("FinishApproval with a viewer's passkey = %v, want %v", err, app.ErrAuthenticationFailed)
	}
	f.wantState(t, id, identity.ApprovalOpen)
}

// TestFinishApprovalRefuses checks each signature that must not approve: the
// request stays open, and a refused assertion is in the log.
func TestFinishApprovalRefuses(t *testing.T) {
	t.Parallel()
	const refused = "owner approval_approved refused"
	tests := []struct {
		name string
		// do returns the ceremony and the answer to finish the approval id with.
		do      func(*testing.T, *approvalFixture, identity.ApprovalID) app.Proof
		want    error
		audited bool
	}{
		{name: "an assertion replayed in its own ceremony", want: app.ErrCeremony, do: func(t *testing.T, f *approvalFixture, _ identity.ApprovalID) app.Proof {
			t.Helper()
			signed := f.sign(t, f.request(t, changeItem("subject-2", "b")))
			if _, err := f.finish(t, signed); err != nil {
				t.Fatalf("FinishApproval: %v", err)
			}
			return signed
		}},
		{name: "another request's assertion", want: app.ErrAuthenticationFailed, audited: true, do: func(t *testing.T, f *approvalFixture, id identity.ApprovalID) app.Proof {
			t.Helper()
			other := f.sign(t, f.request(t, changeItem("subject-2", "b")))
			return app.Proof{CeremonyID: f.sign(t, id).CeremonyID, Credential: other.Credential}
		}},
		{name: "an assertion of an earlier ceremony of the same request", want: app.ErrAuthenticationFailed, audited: true, do: func(t *testing.T, f *approvalFixture, id identity.ApprovalID) app.Proof {
			t.Helper()
			earlier := f.sign(t, id)
			return app.Proof{CeremonyID: f.sign(t, id).CeremonyID, Credential: earlier.Credential}
		}},
		{name: "a login's ceremony", want: app.ErrCeremony, do: func(t *testing.T, f *approvalFixture, _ identity.ApprovalID) app.Proof {
			t.Helper()
			return f.begunLogin(t, f.dev, local)
		}},
		{name: "a counter that went back", want: app.ErrAuthenticationFailed, audited: true, do: func(t *testing.T, f *approvalFixture, id identity.ApprovalID) app.Proof {
			t.Helper()
			f.dev.SignCount = 10
			f.approve(t, f.request(t, changeItem("subject-2", "b")))
			f.dev.SignCount = 3
			return f.sign(t, id)
		}},
		{name: "a passkey answering for another host", want: app.ErrAuthenticationFailed, audited: true, do: func(t *testing.T, f *approvalFixture, id identity.ApprovalID) app.Proof {
			t.Helper()
			f.dev.RPID = "dev.example.com"
			return f.sign(t, id)
		}},
		{name: "no user verification", want: app.ErrAuthenticationFailed, audited: true, do: func(t *testing.T, f *approvalFixture, id identity.ApprovalID) app.Proof {
			t.Helper()
			f.dev.Unverified = true
			return f.sign(t, id)
		}},
		{name: "a passkey removed meanwhile", want: app.ErrAuthenticationFailed, audited: true, do: func(t *testing.T, f *approvalFixture, id identity.ApprovalID) app.Proof {
			t.Helper()
			second, _, err := f.register(t, local, app.RegistrationGrant{SessionToken: f.token})
			if err != nil {
				t.Fatalf("adding a passkey: %v", err)
			}
			first := f.dev
			f.dev = second
			signed := f.sign(t, id)
			f.dev = first
			if err := f.store.DeletePasskey(t.Context(), second.CredentialID(), f.clock.now()); err != nil {
				t.Fatalf("DeletePasskey: %v", err)
			}
			return signed
		}},
		{name: "a passkey disabled meanwhile", want: app.ErrAuthenticationFailed, audited: true, do: func(t *testing.T, f *approvalFixture, id identity.ApprovalID) app.Proof {
			t.Helper()
			signed := f.sign(t, id)
			f.store.passkeys[0].DisabledAt = f.clock.now()
			return signed
		}},
		{name: "a ceremony that expired", want: app.ErrCeremony, do: func(t *testing.T, f *approvalFixture, id identity.ApprovalID) app.Proof {
			t.Helper()
			signed := f.sign(t, id)
			f.clock.set(f.clock.now().Add(identity.CeremonyTTL))
			return signed
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newApprovalFixture(t)
			id := f.request(t, changeItem("subject-1", "b"))
			proof := tt.do(t, f, id)
			if _, err := f.finish(t, proof); !errors.Is(err, tt.want) {
				t.Errorf("FinishApproval = %v, want %v", err, tt.want)
			}
			f.wantState(t, id, identity.ApprovalOpen)
			want := []string{"system approval_requested ok"}
			if tt.audited {
				want = append(want, refused)
			}
			f.wantEntries(t, id, want...)
		})
	}
}

// TestApprovalStaysInItsSession checks that only the session that began a
// signing finishes it.
func TestApprovalStaysInItsSession(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	id := f.request(t, changeItem("subject-1", "b"))
	other, err := f.login(t, f.dev, local)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	signed := f.sign(t, id)
	if _, err := f.auth.FinishApproval(t.Context(), local, other.Token, signed.CeremonyID, signed.Credential); !errors.Is(err, app.ErrCeremony) {
		t.Errorf("FinishApproval in another session = %v, want %v", err, app.ErrCeremony)
	}
	f.wantState(t, id, identity.ApprovalOpen)
}

// TestBeginApprovalChecksWhatIsShown checks that a page that shows another
// request than the one it names, or anything of it otherwise, can't begin.
func TestBeginApprovalChecksWhatIsShown(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	id := f.request(t, changeItem("subject-1", "b"))
	stored, err := f.store.Approval(t.Context(), id)
	must(t, "Approval", err)
	shows := func(edit func(r *identity.ApprovalRequest)) []byte {
		r := stored.Request
		edit(&r)
		digest := r.ShownDigest()
		return digest[:]
	}
	content := stored.Request.Item.Content.Hash()
	for name, shown := range map[string][]byte{
		"nothing": nil, "the content alone": content[:],
		"another content":   shows(func(r *identity.ApprovalRequest) { r.Item = *changeItem("subject-1", "c") }),
		"another subject":   shows(func(r *identity.ApprovalRequest) { r.Item = *changeItem("subject-2", "b") }),
		"another request":   shows(func(r *identity.ApprovalRequest) { r.ID = "00000000000000ff" }),
		"another kind":      shows(func(r *identity.ApprovalRequest) { r.Item.Kind = kindTold }),
		"a format it lacks": shows(func(r *identity.ApprovalRequest) { r.Item.Content.Format = "test.change.v0" }),
		"a later expiry":    shows(func(r *identity.ApprovalRequest) { r.ExpiresAt = r.ExpiresAt.Add(time.Hour) }),
	} {
		if _, err := f.auth.BeginApproval(t.Context(), local, f.token, id, shown); !errors.Is(err, app.ErrInvalidRequest) {
			t.Errorf("BeginApproval showing %s = %v, want %v", name, err, app.ErrInvalidRequest)
		}
	}
}

// TestApprovalWithoutItsAuditEntry checks that no step is taken when its entry
// can't be written (D-211).
func TestApprovalWithoutItsAuditEntry(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	id := f.request(t, changeItem("subject-1", "b"))
	signed := f.sign(t, id)
	f.store.failAudit(errAuditOff)
	if _, err := f.finish(t, signed); !errors.Is(err, errAuditOff) {
		t.Errorf("FinishApproval = %v, want %v", err, errAuditOff)
	}
	if _, err := f.auth.DenyApproval(t.Context(), local, f.token, id); !errors.Is(err, errAuditOff) {
		t.Errorf("DenyApproval = %v, want %v", err, errAuditOff)
	}
	if _, err := f.approvals.Request(t.Context(), changeItem("subject-1", "c"), time.Time{}); !errors.Is(err, errAuditOff) {
		t.Errorf("Request = %v, want %v", err, errAuditOff)
	}
	if err := f.approvals.Withdraw(t.Context(), id); !errors.Is(err, errAuditOff) {
		t.Errorf("Withdraw = %v, want %v", err, errAuditOff)
	}
	f.store.failAudit(nil)
	f.wantState(t, id, identity.ApprovalOpen)
}

// TestApprovalVerifiesAfterThePasskeyIsGone checks that the evidence outlives
// the passkey: its approval is used, and verifies, after the removal.
func TestApprovalVerifiesAfterThePasskeyIsGone(t *testing.T) {
	t.Parallel()
	f := newApprovalFixture(t)
	item := changeItem("subject-1", "b")
	id := f.request(t, item)
	f.approve(t, id)
	if _, _, err := f.register(t, local, app.RegistrationGrant{SessionToken: f.token}); err != nil {
		t.Fatalf("adding a passkey: %v", err)
	}
	if err := f.store.DeletePasskey(t.Context(), f.dev.CredentialID(), f.clock.now()); err != nil {
		t.Fatalf("DeletePasskey: %v", err)
	}
	stored, err := f.approvals.Approval(t.Context(), id)
	if err != nil {
		t.Fatalf("Approval: %v", err)
	}
	if err := webauthn.VerifyApproval(&stored.Request, stored.Signature); err != nil {
		t.Errorf("VerifyApproval after the passkey is gone: %v", err)
	}
	if ran, err := f.use(t, id, item); !ran || err != nil {
		t.Errorf("Use after the passkey is gone: ran %t, %v", ran, err)
	}
}
