package app_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
)

// TestAFiefIsRevokedOnItsOwnSignatureAlone checks which change a store takes: one that revokes the
// fief has the owner's whole signature of just that fief (D-239), and any other needs none.
func TestAFiefIsRevokedOnItsOwnSignatureAlone(t *testing.T) {
	t.Parallel()
	signed := func(fief fiefs.ID, change func(*app.OwnerSignature)) *app.SignedRevocation {
		r := &app.SignedRevocation{Fief: fief, Signature: signedKill().Signature}
		change(&r.Signature)
		return r
	}
	whole := func(*app.OwnerSignature) {}
	for name, tt := range map[string]struct {
		was, next fiefs.State
		by        *app.SignedRevocation
		want      error
	}{
		"its own":                {fiefs.StateActive, fiefs.StateRevoked, signed("fief-1", whole), nil},
		"none":                   {fiefs.StateSuspended, fiefs.StateRevoked, nil, app.ErrRevocationUnsigned},
		"another fief's":         {fiefs.StateActive, fiefs.StateRevoked, signed("fief-2", whole), app.ErrRevocationUnsigned},
		"no fief's":              {fiefs.StateActive, fiefs.StateRevoked, signed("", whole), app.ErrRevocationUnsigned},
		"one without a session":  {fiefs.StateActive, fiefs.StateRevoked, signed("fief-1", func(s *app.OwnerSignature) { s.Session = "" }), app.ErrRevocationUnsigned},
		"one without a nonce":    {fiefs.StateActive, fiefs.StateRevoked, signed("fief-1", func(s *app.OwnerSignature) { s.Nonce = nil }), app.ErrRevocationUnsigned},
		"a suspension":           {fiefs.StateActive, fiefs.StateSuspended, nil, nil},
		"a fill once it is over": {fiefs.StateRevoked, fiefs.StateRevoked, nil, nil},
	} {
		c := &app.Change{
			Was: &app.Record{Fief: fiefs.Fief{ID: "fief-1", State: tt.was}}, Next: fiefs.Fief{ID: "fief-1", State: tt.next}, Revocation: tt.by,
		}
		if err := c.CheckRevocation(); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", name, err, tt.want)
		}
	}
}
