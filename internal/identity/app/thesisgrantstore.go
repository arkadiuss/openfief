package app

import (
	"context"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// ThesisGrantStore keeps the grants of the fiefs' theses, reviews and conversations,
// apart from the accounts' grants. *identity/postgres.Store implements it.
type ThesisGrantStore interface {
	Atomic
	Auditor
	// SaveThesisGrant, RevokeThesisGrants, ThesisGrants and RevokeReplacedTheses do what
	// GrantStore's SaveGrant, RevokeGrants, Grants and RevokeReplaced do, over the thesis
	// grants.
	SaveThesisGrant(ctx context.Context, g *identity.Grant) (bool, error)
	RevokeThesisGrants(ctx context.Context, m identity.GrantMatch, at time.Time) ([]identity.Grant, error)
	ThesisGrants(ctx context.Context, m identity.GrantMatch, inForceOnly bool) ([]identity.Grant, error)
	RevokeReplacedTheses(ctx context.Context, holder identity.GrantHolder, install identity.PluginInstall, at time.Time) ([]identity.Grant, error)
}

// ThesisGrantReader is GrantReader over the thesis grants of Store, as
// GrantPolicy.WithFiefs takes them.
type ThesisGrantReader struct{ Store ThesisGrantStore }

var _ GrantReader = ThesisGrantReader{}

// Grants implements GrantReader.
func (r ThesisGrantReader) Grants(ctx context.Context, m identity.GrantMatch, inForceOnly bool) ([]identity.Grant, error) {
	return r.Store.ThesisGrants(ctx, m, inForceOnly) //nolint:wrapcheck // the store says what it was doing
}
