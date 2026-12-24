package ui

import (
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestSettingsPage checks the owner's settings: passkeys with remove, a
// passkey on this host and an enrollment link; script tokens are on the Access
// page now.
func TestSettingsPage(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.serve(t, withSession(request(http.MethodGet, "/settings", ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec,
		"laptop", testHost, `action="/settings/passkeys/pk1/remove"`,
		`data-webauthn="enroll"`, `data-webauthn="enroll-confirm"`, "Step 1 of 2", "Step 2 of 2", `action="/settings/enrollment-links"`, `href="/access#tokens-title"`,
	)
	wantNoBody(t, rec, "backup-script", `action="/settings/tokens"`, `data-webauthn="sign"`)
}

// TestRemovePasskey checks removing a passkey, and that the core's refusal to
// remove the last passkey is shown on the settings page with its reason.
func TestRemovePasskey(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.serve(t, withSession(form("/settings/passkeys/pk1/remove", ""), ownerSession))
	wantStatus(t, rec, http.StatusSeeOther)
	if diff := cmp.Diff([]string{"pk1"}, seen(h.auth, func() []string { return h.auth.removed })); diff != "" {
		t.Errorf("removed (-want +got):\n%s", diff)
	}

	h.auth.locked(func() { h.auth.lastPasskey = true })
	rec = h.serve(t, withSession(form("/settings/passkeys/pk1/remove", ""), ownerSession))
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, "the last passkey can&#39;t be removed", "Passkeys")
}
