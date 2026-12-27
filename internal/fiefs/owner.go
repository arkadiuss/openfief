package fiefs

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// ErrOwnerNeeded reports a step only the owner may take that names no owner.
var ErrOwnerNeeded = errors.New("only the owner may do this")

// sessionIDLen is how long a session's ID is: 8 bytes in hex, as the identity
// context makes it (identity.IDBytes).
const sessionIDLen = 16

// OwnerActor is the owner, acting in a session, as the actor of a step that only
// they may take and that is no approval of a request: Fief.Revoke, whose signature
// is checked outside this package (D-239), Fief.Close and settling an order at what
// is booked (execution.Order.SettleAtBooked). It is who the step's audit entry names
// (D-250), and no Approval.
//
// An agent isn't one: it has no session. The type has no exported field, so
// only NewOwnerActor makes one, and its zero value is refused with
// ErrOwnerNeeded. This package can't check that an ID is a live session's and
// the owner's, and a script token's ID has the same shape: the caller builds
// the actor from the owner's session it authenticated, and from nothing else.
type OwnerActor struct {
	session string
}

// NewOwnerActor returns the owner acting in the session with ID session, which
// the caller has authenticated as the owner's. Anything that isn't shaped as a
// session's ID fails with ErrOwnerNeeded.
func NewOwnerActor(session string) (OwnerActor, error) {
	if _, err := hex.DecodeString(session); err != nil || len(session) != sessionIDLen || strings.ToLower(session) != session {
		return OwnerActor{}, fmt.Errorf("%w: they are named by their session's ID", ErrOwnerNeeded)
	}
	return OwnerActor{session: session}, nil
}

// Session returns the ID of the session the owner acts in, for the audit entry.
func (o OwnerActor) Session() string { return o.session }

// check fails with ErrOwnerNeeded for the zero OwnerActor, which is nobody.
func (o OwnerActor) check() error {
	if o.session == "" {
		return ErrOwnerNeeded
	}
	return nil
}
