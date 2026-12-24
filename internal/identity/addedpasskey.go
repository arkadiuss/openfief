package identity

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"time"
)

// ErrInvalidAddedPasskey reports a record of an added passkey that lacks a part.
var ErrInvalidAddedPasskey = errors.New("invalid record of an added passkey")

// PasskeyWay is how a passkey of the owner's was added.
type PasskeyWay string

// The ways a passkey is added.
const (
	// WaySession: in a signed-in session, signed by a passkey the owner already
	// had on that host (D-183).
	WaySession PasskeyWay = "session"
	// WayOwnerLink: with an enrollment link issued in a signed-in session.
	WayOwnerLink PasskeyWay = "owner-link"
	// WayCommandLine: with the command line's one-time link, for the first
	// passkey and for recovery (D-60).
	WayCommandLine PasskeyWay = "command-line"
	// WayLink: with an enrollment link from before the core kept who issued it.
	WayLink PasskeyWay = "link"
)

// Validate reports whether w is one of the ways.
func (w PasskeyWay) Validate() error {
	if !slices.Contains([]PasskeyWay{WaySession, WayOwnerLink, WayCommandLine, WayLink}, w) {
		return fmt.Errorf("%w: way %q", ErrInvalidAddedPasskey, string(w))
	}
	return nil
}

// AddedPasskey records that the owner got a new passkey (D-183). It is kept for
// good, also after the passkey is removed, so adding one and taking it away
// again doesn't go unseen.
type AddedPasskey struct {
	// ID is random hex, and says nothing of the passkey.
	ID string
	// CredentialID, Name and Host are the passkey's when it was added.
	CredentialID []byte
	Name         string
	Host         string
	Way          PasskeyWay
	AddedAt      time.Time
}

// NewAddedPasskey returns the record id of p, just added in way.
func NewAddedPasskey(id string, p *Passkey, way PasskeyWay) (AddedPasskey, error) {
	if !isHexID(id) {
		return AddedPasskey{}, fmt.Errorf("%w: bad ID", ErrInvalidAddedPasskey)
	}
	if err := way.Validate(); err != nil {
		return AddedPasskey{}, err
	}
	if err := p.Validate(); err != nil {
		return AddedPasskey{}, fmt.Errorf("%w: %w", ErrInvalidAddedPasskey, err)
	}
	return AddedPasskey{
		ID: id, CredentialID: slices.Clone(p.CredentialID), Name: p.Name, Host: p.RPID, Way: way, AddedAt: p.CreatedAt.UTC(),
	}, nil
}

// DismissableBy reports whether a session that the passkey with credential ID
// signedIn signed in may dismiss the notice of a; keys are the owner's passkeys
// that work now. Whoever added a passkey must not be able to hide it with that
// passkey, nor with one they added after it:
//
//   - a passkey older than a's may;
//   - while the owner has an older one, no other may;
//   - without an older one, any may but a's own, which may only when it is the
//     owner's only passkey.
func (a *AddedPasskey) DismissableBy(signedIn []byte, keys []Passkey) bool {
	i := slices.IndexFunc(keys, func(k Passkey) bool { return len(signedIn) > 0 && bytes.Equal(k.CredentialID, signedIn) })
	if i < 0 {
		return false
	}
	older := func(k Passkey) bool {
		return !bytes.Equal(k.CredentialID, a.CredentialID) && k.CreatedAt.Before(a.AddedAt)
	}
	switch {
	case older(keys[i]):
		return true
	case slices.ContainsFunc(keys, older):
		return false
	case bytes.Equal(signedIn, a.CredentialID):
		return len(keys) == 1
	}
	return true
}
