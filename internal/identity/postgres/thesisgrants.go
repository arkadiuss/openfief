package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

var _ app.ThesisGrantStore = (*Store)(nil)

// SaveThesisGrant stores g as in force and reports true, or false, with nothing
// stored, when a thesis grant of g's target to g's holder is in force already:
// the index thesis_grants_in_force decides.
func (s *Store) SaveThesisGrant(ctx context.Context, g *identity.Grant) (bool, error) {
	if err := g.Validate(); err != nil {
		return false, fmt.Errorf("saving a thesis grant: %w", err)
	}
	tag, err := s.db(ctx).Exec(ctx, `
		INSERT INTO identity.thesis_grants (holder_kind, holder_id, target_kind, target_id, created_at, holder_uid)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6::text, ''))
		ON CONFLICT (holder_kind, holder_id, target_kind, target_id) WHERE revoked_at IS NULL DO NOTHING`,
		string(g.Holder.Kind), g.Holder.ID, string(g.Target.Kind), g.Target.ID, g.CreatedAt, g.HolderUID)
	if err != nil {
		return false, fmt.Errorf("saving a thesis grant: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// RevokeThesisGrants ends, as of at, every thesis grant in force that m selects,
// and returns them as ended, in creation order. An ending never precedes the
// grant's own creation.
func (s *Store) RevokeThesisGrants(ctx context.Context, m identity.GrantMatch, at time.Time) ([]identity.Grant, error) {
	return s.queryTheses(ctx, "revoking thesis grants", `
		WITH ended AS (
			UPDATE identity.thesis_grants SET revoked_at = GREATEST($5, created_at)
			WHERE revoked_at IS NULL AND `+grantFilter+`
			RETURNING *)
		SELECT `+grantColumns+` FROM ended ORDER BY created_at, id`, m, at)
}

// ThesisGrants returns the thesis grants m selects, oldest first: those in force
// only, or the ended ones too.
func (s *Store) ThesisGrants(ctx context.Context, m identity.GrantMatch, inForceOnly bool) ([]identity.Grant, error) {
	return s.queryTheses(ctx, "listing thesis grants", `
		SELECT `+grantColumns+` FROM identity.thesis_grants
		WHERE `+grantFilter+` AND (NOT $5::boolean OR revoked_at IS NULL)
		ORDER BY created_at, id`, m, inForceOnly)
}

// RevokeReplacedTheses is RevokeReplaced over the thesis grants.
func (s *Store) RevokeReplacedTheses(ctx context.Context, holder identity.GrantHolder, install identity.PluginInstall, at time.Time) ([]identity.Grant, error) {
	return s.revokeReplaced(ctx, "identity.thesis_grants", holder, install, at)
}

// queryTheses returns the rows of query, whose arguments are m's sides and arg.
func (s *Store) queryTheses(ctx context.Context, doing, query string, m identity.GrantMatch, arg any) ([]identity.Grant, error) {
	rows, err := s.db(ctx).Query(ctx, query, string(m.Holder.Kind), m.Holder.ID, string(m.Target.Kind), m.Target.ID, arg)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", doing, err)
	}
	grants, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (identity.Grant, error) { return scanGrant(row) })
	if err != nil {
		return nil, fmt.Errorf("%s: %w", doing, err)
	}
	return grants, nil
}
