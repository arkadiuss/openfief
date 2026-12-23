package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
)

// A kill's lock is an advisory one, not its row's: PostgreSQL grants a waiting
// exclusive advisory lock before the shared ones asked for after it, while a row
// shared again and again could keep a kill waiting. Each scope has its own.
const (
	shareKill = "SELECT pg_advisory_xact_lock_shared(hashtextextended('fiefs kill ' || $1 || ' ' || $2, 0))"
	lockKill  = "SELECT pg_advisory_xact_lock(hashtextextended('fiefs kill ' || $1 || ' ' || $2, 0))"
)

// KillsOver takes the locks of the scopes the fief is in, shared and always in
// this order, then reads their kills.
func (s *Store) KillsOver(ctx context.Context, fief fiefs.ID) (app.Standing, error) {
	var agent, sleeve string
	// A fief never changes its agent or its sleeve.
	err := s.db.QueryRow(ctx, "SELECT agent_id, sleeve_id FROM fiefs.fief WHERE fief_id = $1", string(fief)).Scan(&agent, &sleeve)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, app.ErrUnknownFief
	}
	if err != nil {
		return nil, fmt.Errorf("reading the fief's scopes: %w", err)
	}
	for _, scope := range []app.Scope{{}, {Sleeve: app.SleeveID(sleeve)}, {Agent: app.AgentID(agent)}} {
		if _, err := s.db.Exec(ctx, shareKill, string(scope.Kind()), scope.ID()); err != nil {
			return nil, fmt.Errorf("sharing a kill's lock: %w", err)
		}
	}
	// A statement of its own, as in Lock.
	return s.standing(ctx, agent, []string{sleeve})
}

// KillsOnAgent reads the kills over the agent, and locks nothing.
func (s *Store) KillsOnAgent(ctx context.Context, agent app.AgentID) (app.Standing, error) {
	rows, err := s.db.Query(ctx, `
		SELECT DISTINCT sleeve_id FROM fiefs.fief WHERE agent_id = $1 AND state <> 'closed' AND handed_over_at IS NULL`, string(agent))
	if err != nil {
		return nil, fmt.Errorf("listing the agent's sleeves: %w", err)
	}
	sleeves, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("listing the agent's sleeves: %w", err)
	}
	return s.standing(ctx, string(agent), sleeves)
}

// standing returns those of the global kill, the agent's and the sleeves' that
// stand: what the last change of each says.
func (s *Store) standing(ctx context.Context, agent string, sleeves []string) (app.Standing, error) {
	rows, err := s.db.Query(ctx, `
		SELECT scope, scope_id FROM (
			SELECT DISTINCT ON (scope, scope_id) scope, scope_id, stands FROM fiefs.kill
			WHERE scope = 'global' OR (scope = 'agent' AND scope_id = $1) OR (scope = 'sleeve' AND scope_id = ANY($2))
			ORDER BY scope, scope_id, generation DESC) last
		WHERE stands ORDER BY scope, scope_id`, agent, sleeves)
	if err != nil {
		return nil, fmt.Errorf("reading the kills: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanScope)
	if err != nil {
		return nil, fmt.Errorf("reading the kills: %w", err)
	}
	return out, nil
}

// scanScope reads the scope of a kill.
func scanScope(row pgx.CollectableRow) (app.Scope, error) {
	var (
		kind app.ScopeKind
		id   string
	)
	if err := row.Scan(&kind, &id); err != nil {
		return app.Scope{}, fmt.Errorf("reading a kill's scope: %w", err)
	}
	switch kind {
	case app.ScopeAgent:
		return app.Scope{Agent: app.AgentID(id)}, nil
	case app.ScopeSleeve:
		return app.Scope{Sleeve: app.SleeveID(id)}, nil
	case app.ScopeGlobal:
	}
	return app.Scope{}, nil
}

// SetKill takes the scope's lock alone and adds a row for k.
func (s *Store) SetKill(ctx context.Context, k *app.KillChange) (bool, error) {
	kind, id := string(k.Scope.Kind()), k.Scope.ID()
	if _, err := s.db.Exec(ctx, lockKill, kind, id); err != nil {
		return false, fmt.Errorf("taking the kill's lock: %w", err)
	}
	var stands bool
	err := s.db.QueryRow(ctx, `
		SELECT COALESCE((SELECT stands FROM fiefs.kill WHERE scope = $1 AND scope_id = $2 ORDER BY generation DESC LIMIT 1), false)`, kind, id).Scan(&stands)
	if err != nil {
		return false, fmt.Errorf("reading the kill: %w", err)
	}
	if stands == k.Stands {
		return false, nil
	}
	if !k.Stands {
		if bad := s.noneActive(ctx, k.Scope); bad != nil {
			return false, bad
		}
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO fiefs.kill (scope, scope_id, generation, stands, approval_ref, at)
		SELECT $1, $2, COALESCE(max(generation), 0) + 1, $3, $4, $5::timestamptz FROM fiefs.kill WHERE scope = $1 AND scope_id = $2`,
		kind, id, k.Stands, string(k.Approval), k.At)
	if err != nil {
		return false, fmt.Errorf("storing the kill: %w", err)
	}
	return true, nil
}

// noneActive fails with app.ErrFiefActive while a fief in scope is active.
func (s *Store) noneActive(ctx context.Context, scope app.Scope) error {
	var active bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM fiefs.fief WHERE state = 'active' AND ($1 = '' OR agent_id = $1) AND ($2 = '' OR sleeve_id = $2))`,
		string(scope.Agent), string(scope.Sleeve)).Scan(&active)
	if err != nil {
		return fmt.Errorf("looking for an active fief: %w", err)
	}
	if active {
		return app.ErrFiefActive
	}
	return nil
}

// Halted returns the fiefs whose orders are to be cancelled, or of those only
// the one named: suspended or revoked and not handed over, or active under a
// kill that stands but couldn't suspend them. It reads names and states alone, so
// damage to the rest of a fief hides none, and holds nothing.
func (s *Store) Halted(ctx context.Context, fief fiefs.ID) ([]app.Owned, error) {
	rows, err := s.db.Query(ctx, `
		SELECT f.fief_id, f.agent_id, f.sleeve_id FROM fiefs.fief f
		WHERE ($1 = '' OR f.fief_id = $1) AND f.handed_over_at IS NULL AND (f.state IN ('suspended', 'revoked') OR (f.state = 'active' AND EXISTS (
			SELECT FROM (SELECT DISTINCT ON (scope, scope_id) scope, scope_id, stands FROM fiefs.kill ORDER BY scope, scope_id, generation DESC) k
			WHERE k.stands AND (k.scope = 'global' OR (k.scope = 'agent' AND k.scope_id = f.agent_id) OR (k.scope = 'sleeve' AND k.scope_id = f.sleeve_id)))))
		ORDER BY f.fief_id`, string(fief))
	if err != nil {
		return nil, fmt.Errorf("listing the halted fiefs: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[app.Owned])
	if err != nil {
		return nil, fmt.Errorf("listing the halted fiefs: %w", err)
	}
	return out, nil
}
