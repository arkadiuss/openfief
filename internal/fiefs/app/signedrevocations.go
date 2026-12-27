package app

import (
	"errors"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// ErrRevocationUnsigned reports the revoking of a fief without the owner's passkey signature
// (D-239). Nothing is revoked.
var ErrRevocationUnsigned = errors.New("revoking a fief needs the owner's passkey")

// SignedRevocation is the revoking of the fief as the owner signed it with their passkey (D-239).
// The signature is over the fief, the session, the origin, the expiry and the nonce, and is
// verified before one of these is made (identity's Auth.FinishRevocation): nothing here can. It
// is kept with the fief, so that it can be verified again.
type SignedRevocation struct {
	Fief      fiefs.ID
	Signature OwnerSignature
}

// Check fails with ErrRevocationUnsigned for one without a fief, or whose signature lacks a part.
// Whatever revokes asks it before it does anything.
func (r *SignedRevocation) Check() error {
	if r == nil || r.Fief == "" {
		return ErrRevocationUnsigned
	}
	return r.Signature.check(ErrRevocationUnsigned)
}
