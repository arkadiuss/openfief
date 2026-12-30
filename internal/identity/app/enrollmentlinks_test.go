package app_test

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
)

// issuedLinks are the codes of links nobody used yet, by what the tests call
// them.
type issuedLinks map[string]string

// linksOf is one link of each kind: the command line's, and the owner's own and
// a viewer's invitation signed by each of two passkeys, the second of which is
// second.
func linksOf(t *testing.T, f *grantFixture, first *app.NewSession) (issuedLinks, identity.Passkey) {
	t.Helper()
	firstDev := f.dev
	dev, second, err := f.addPasskey(t, first.Token)
	must(t, "adding a passkey", err)
	links := issuedLinks{"command line's": f.link(t, devo, 0)}
	for name, by := range map[string]*virtual.Authenticator{"first": firstDev, "second": dev} {
		f.dev = by
		links["owner's by the "+name] = f.issued(t, first.Token, app.NewLink{Target: devo})
		links["invitation by the "+name] = f.issued(t, first.Token, app.NewLink{Viewer: &identity.ViewerInvite{Name: name}})
	}
	f.dev = firstDev
	return links, second
}

// issued is issue, returning the link's code.
func (f *authFixture) issued(t *testing.T, token string, spec app.NewLink) string {
	t.Helper()
	l, err := f.issue(t, token, spec)
	must(t, "issuing a link", err)
	_, code, _ := strings.Cut(l.URL, "#code=")
	return code
}

// wantCancelled checks which of links are cancelled, each with one entry in the
// audit log since skip, and that those left still open an enrollment.
func (f *authFixture) wantCancelled(t *testing.T, links issuedLinks, skip int, want ...string) {
	t.Helper()
	var refused, entered []string
	for name, code := range links {
		id := identity.EnrollmentCodeID(inviteID(t, code))
		stored := f.store.codes[id].code
		if _, err := f.auth.BeginRegistration(t.Context(), stored.Origin.String(), app.RegistrationGrant{EnrollmentCode: code}); errors.Is(err, identity.ErrEnrollmentCodeCancelled) {
			refused = append(refused, name)
		} else if err != nil {
			t.Errorf("the %s link: %v", name, err)
		}
		if slices.ContainsFunc(f.store.entries()[skip:], func(e identity.AuditEntry) bool {
			return e.Action == identity.ActionEnrollmentLinkCancelled && e.Refs[0].ID == string(id)
		}) {
			entered = append(entered, name)
		}
	}
	slices.Sort(refused)
	slices.Sort(entered)
	slices.Sort(want)
	if diff := cmp.Diff(want, refused); diff != "" {
		t.Errorf("links that no longer work (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(want, entered); diff != "" {
		t.Errorf("cancellations in the audit log (-want +got):\n%s", diff)
	}
}

// TestShuttingOutEndsUnusedLinks is how a thief kept a way back in: with a
// passkey and a session of the owner's they issued a link, kept it, and used it
// after the owner removed that passkey or signed out everywhere. Now each ends
// the owner's own links that a session issued, whoever signed them. An invitation
// ends with the passkey that signed it, and the command line's link stays.
func TestShuttingOutEndsUnusedLinks(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		shutOut func(t *testing.T, f *grantFixture, token string, second *identity.Passkey) error
		want    []string
	}{
		"removing the passkey": {func(t *testing.T, f *grantFixture, token string, second *identity.Passkey) error {
			t.Helper()
			_, err := f.auth.RemovePasskey(t.Context(), local, token, second.ID())
			return wrap(err)
		}, []string{"owner's by the first", "owner's by the second", "invitation by the second"}},
		"signing out everywhere": {func(t *testing.T, f *grantFixture, token string, _ *identity.Passkey) error {
			t.Helper()
			out, err := f.auth.SignOutEverywhere(t.Context(), local, token, false)
			if len(out.Invites) != 2 || slices.ContainsFunc(out.Invites, func(i app.Invite) bool { return i.Name == "" || i.ExpiresAt.IsZero() }) {
				t.Errorf("SignOutEverywhere leaves the invitations %+v, want 2, with who each is for and when it ends", out.Invites)
			}
			return wrap(err)
		}, []string{"owner's by the first", "owner's by the second"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGrantFixture(t, demoConfig{})
			_, first := f.enroll(t)
			links, second := linksOf(t, f, &first)
			used := f.issued(t, first.Token, app.NewLink{Target: devo})
			_, _, err := f.register(t, devo, app.RegistrationGrant{EnrollmentCode: used})
			must(t, "using a link", err)
			skip := len(f.store.entries())
			must(t, name, tt.shutOut(t, f, first.Token, &second))
			f.wantCancelled(t, links, skip, tt.want...)
			if got := f.store.codes[identity.EnrollmentCodeID(inviteID(t, used))].code; !got.CancelledAt.IsZero() {
				t.Error("a link that was used is marked cancelled")
			}
		})
	}
}

// TestShuttingOutWithoutItsEntries checks that the links stay, with the passkey
// and the sessions, when the audit log can't be written: all of it is one change.
func TestShuttingOutWithoutItsEntries(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	_, first := f.enroll(t)
	links, second := linksOf(t, f, &first)
	skip := len(f.store.entries())
	f.store.auditFail = errAuditDown
	if _, err := f.auth.RemovePasskey(t.Context(), local, first.Token, second.ID()); !errors.Is(err, errAuditDown) {
		t.Errorf("RemovePasskey = %v, want %v", err, errAuditDown)
	}
	if _, err := f.auth.SignOutEverywhere(t.Context(), local, first.Token, false); !errors.Is(err, errAuditDown) {
		t.Errorf("SignOutEverywhere = %v, want %v", err, errAuditDown)
	}
	f.store.auditFail = nil
	f.wantCancelled(t, links, skip)
}

// TestLinkBegunThenCancelled checks that a link opened before the owner signed
// out everywhere, and finished after, adds no passkey.
func TestLinkBegunThenCancelled(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	_, ns := f.enroll(t)
	code := f.issued(t, ns.Token, app.NewLink{})
	err := f.registerCancelling(t, code, func() {
		_, err := f.auth.SignOutEverywhere(t.Context(), local, ns.Token, false)
		must(t, "SignOutEverywhere", err)
	})
	if !errors.Is(err, app.ErrForbidden) || !errors.Is(err, app.ErrEnrollmentLink) || len(f.store.passkeys) != 1 {
		t.Errorf("finishing a cancelled link = %v with %d passkeys, want %v and the first one", err, len(f.store.passkeys), app.ErrForbidden)
	}
}

// TestListAndCancelLinks checks that the owner sees each of their own unused
// links that a session issued, with where it works and who signed it, and can
// cancel it; that neither an invitation nor the command line's link is among
// them; and that only an owner session does either.
func TestListAndCancelLinks(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{on: true, marked: true})
	_, first := f.enroll(t)
	links, second := linksOf(t, f, &first)
	got, err := f.auth.EnrollmentLinks(t.Context(), local, first.Token)
	must(t, "EnrollmentLinks", err)
	bySecond := inviteID(t, links["owner's by the second"])
	want := map[string]string{inviteID(t, links["owner's by the first"]): f.store.passkeys[0].ID(), bySecond: second.ID()}
	signers := map[string]string{}
	for i := range got {
		signers[string(got[i].ID)] = (&identity.Passkey{CredentialID: got[i].SignedBy}).ID()
		if got[i].Origin.String() != devo || got[i].ExpiresAt.Sub(got[i].CreatedAt) != identity.DefaultEnrollmentTTL {
			t.Errorf("listed %+v, want one for %s that lasts %s", got[i], devo, identity.DefaultEnrollmentTTL)
		}
	}
	if diff := cmp.Diff(want, signers); diff != "" {
		t.Errorf("links and who signed them (-want +got):\n%s", diff)
	}

	demo, err := f.auth.Login(t.Context(), f.auth.Demo(), local, app.Proof{})
	must(t, "demo login", err)
	if _, err := f.auth.EnrollmentLinks(t.Context(), local, demo.Token); !errors.Is(err, app.ErrForbidden) {
		t.Errorf("EnrollmentLinks of a demo session = %v, want %v", err, app.ErrForbidden)
	}
	if err := f.auth.CancelEnrollmentLink(t.Context(), local, demo.Token, bySecond); !errors.Is(err, app.ErrForbidden) {
		t.Errorf("CancelEnrollmentLink of a demo session = %v, want %v", err, app.ErrForbidden)
	}
	for _, name := range []string{"command line's", "invitation by the first"} {
		if err := f.auth.CancelEnrollmentLink(t.Context(), local, first.Token, inviteID(t, links[name])); !errors.Is(err, app.ErrNotFound) {
			t.Errorf("cancelling the %s as a link of the owner's = %v, want %v", name, err, app.ErrNotFound)
		}
	}
	if err := f.auth.CancelInvite(t.Context(), local, first.Token, bySecond); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("cancelling a link as an invitation = %v, want %v", err, app.ErrNotFound)
	}
	skip := len(f.store.entries())
	f.clock.set(f.clock.now().Add(10 * time.Minute)) // no passkey check is needed
	must(t, "CancelEnrollmentLink", f.auth.CancelEnrollmentLink(t.Context(), local, first.Token, bySecond))
	f.wantCancelled(t, links, skip, "owner's by the second")
}

// TestIssuedLinkNamesItsSigner checks that the entry of a link's issue names the
// passkey that signed it, and the command line's none.
func TestIssuedLinkNamesItsSigner(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	_, first := f.enroll(t)
	links, second := linksOf(t, f, &first)
	signer := map[string]string{"command line's": "", "owner's by the second": second.ID(), "invitation by the first": f.store.passkeys[0].ID()}
	got := maps.Clone(signer)
	for name := range got {
		for _, e := range f.store.entries() {
			if e.Action == identity.ActionEnrollmentLinkIssued && e.Refs[0].ID == inviteID(t, links[name]) {
				got[name] = ""
				if len(e.Refs) > 1 {
					got[name] = e.Refs[1].ID
				}
			}
		}
	}
	if diff := cmp.Diff(signer, got); diff != "" {
		t.Errorf("who signed the links in the audit log (-want +got):\n%s", diff)
	}
}

// TestRemovedPasskeyOpensNothing checks that a passkey removed between the check
// of its assertion and the change signs in no session, and refreshes none: its
// use and the session are one change (review finding 11).
func TestRemovedPasskeyOpensNothing(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	dev, ns := f.enroll(t)
	f.clock.set(f.clock.now().Add(time.Hour))
	proof := f.begunLogin(t, dev, local)
	check, err := f.auth.BeginPasskeyCheck(t.Context(), local, ns.Token)
	must(t, "BeginPasskeyCheck", err)
	f.store.forgetOnUse = true
	if _, err := f.auth.Login(t.Context(), f.auth.Passkey(), local, proof); !errors.Is(err, app.ErrAuthenticationFailed) {
		t.Errorf("a login with a passkey removed meanwhile = %v, want %v", err, app.ErrAuthenticationFailed)
	}
	last := f.store.entries()[len(f.store.entries())-1]
	if len(f.store.sessions) != 1 || last.Action != identity.ActionSignIn || last.Outcome != identity.OutcomeRefused {
		t.Errorf("%d sessions and the last entry %+v, want the first session and a refused sign-in", len(f.store.sessions), last)
	}
	proof = signed(t, dev, &check, local)
	if _, err := f.auth.FinishPasskeyCheck(t.Context(), local, ns.Token, proof.CeremonyID, proof.Credential); !errors.Is(err, app.ErrAuthenticationFailed) {
		t.Errorf("a passkey check with it = %v, want %v", err, app.ErrAuthenticationFailed)
	}
	f.store.forgetOnUse = false
	f.wantProtected(t, "after a refused check", ns.Token, app.ErrPasskeyCheckRequired)
}

// TestFailedLoginUsesNoPasskey checks that a login that can't store its session
// records no use of the passkey either.
func TestFailedLoginUsesNoPasskey(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	dev, _ := f.enroll(t)
	was := f.store.passkeys[0]
	proof := f.begunLogin(t, dev, local)
	f.store.auditFail = errAuditDown
	if _, err := f.auth.Login(t.Context(), f.auth.Passkey(), local, proof); !errors.Is(err, errAuditDown) {
		t.Errorf("Login = %v, want %v", err, errAuditDown)
	}
	if got := f.store.passkeys[0]; got.SignCount != was.SignCount || !got.LastUsedAt.Equal(was.LastUsedAt) {
		t.Errorf("the passkey's use is kept without a session: %+v", got)
	}
}
