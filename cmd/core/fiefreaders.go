package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
)

// fiefReaders says who reads the fiefs by a session that is not the owner's (D-297): a viewer
// by theirs, and a demo's visitor by a demo session. A script token is no session, so it reads
// none.
type fiefReaders struct {
	auth    sessions
	origins identity.Origins
}

var _ fiefview.Readers = fiefReaders{}

// Reader implements fiefview.Readers.
func (r fiefReaders) Reader(ctx context.Context, origin, sessionToken string) (identity.Caller, error) {
	allowed, err := r.origins.Allowed(origin)
	if err != nil {
		return identity.Caller{}, fmt.Errorf("%w: %w", fiefview.ErrNotOwner, err)
	}
	s, err := r.auth.Session(ctx, allowed, sessionToken, identity.SessionScopeRead)
	if errors.Is(err, identityapp.ErrInvalidSession) {
		return identity.Caller{}, fmt.Errorf("%w: %w", fiefview.ErrNoSession, err)
	}
	if err != nil {
		return identity.Caller{}, fmt.Errorf("checking a session: %w", err)
	}
	c := identityapp.PrincipalOfSession(&s).Caller()
	if c.Holder != identity.HolderViewer && c.Holder != identity.HolderDemoSession {
		return identity.Caller{}, fmt.Errorf("%w: no reader's session", fiefview.ErrNotOwner)
	}
	return c, nil
}
