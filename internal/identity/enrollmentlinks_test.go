package identity_test

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/identity"
)

// TestLinksThatEndWithAPasskey checks which unused links end when the owner
// removes a passkey, or signs out everywhere.
func TestLinksThatEndWithAPasskey(t *testing.T) {
	t.Parallel()
	mine, other := []byte{1, 2}, []byte{3}
	invite := &identity.ViewerInvite{Name: "Alice"}
	for name, tt := range map[string]struct {
		code                               identity.EnrollmentCode
		listed, withPasskey, withEverybody bool
	}{
		"the owner's, signed by it":        {identity.EnrollmentCode{IssuedBy: identity.ActorOwner, SignedBy: mine}, true, true, true},
		"the owner's, signed by another":   {identity.EnrollmentCode{IssuedBy: identity.ActorOwner, SignedBy: other}, true, true, true},
		"from before the core kept issuer": {identity.EnrollmentCode{}, true, true, true},
		"the command line's":               {identity.EnrollmentCode{IssuedBy: identity.ActorAdmin}, false, false, false},
		"the installation's":               {identity.EnrollmentCode{IssuedBy: identity.ActorSystem}, false, false, false},
		"an invitation signed by it":       {identity.EnrollmentCode{IssuedBy: identity.ActorOwner, SignedBy: mine, Viewer: invite}, false, true, false},
		"an invitation signed by another":  {identity.EnrollmentCode{IssuedBy: identity.ActorOwner, SignedBy: other, Viewer: invite}, false, false, false},
		"an invitation nobody signed":      {identity.EnrollmentCode{IssuedBy: identity.ActorOwner, Viewer: invite}, false, false, false},
	} {
		if got := tt.code.OwnersOwn(); got != tt.listed {
			t.Errorf("%s: OwnersOwn = %t, want %t", name, got, tt.listed)
		}
		if got := tt.code.EndsWith(mine); got != tt.withPasskey {
			t.Errorf("%s: EndsWith its passkey = %t, want %t", name, got, tt.withPasskey)
		}
		if got := tt.code.EndsWith(nil); got != tt.withEverybody {
			t.Errorf("%s: EndsWith signing out everywhere = %t, want %t", name, got, tt.withEverybody)
		}
	}
}
