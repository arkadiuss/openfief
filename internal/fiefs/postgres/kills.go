package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
)

// The barrier's lock is an advisory one: PostgreSQL grants a waiting exclusive one
// before the shared ones asked for after it, so changes that keep coming can't keep
// a kill waiting. Each scope has its own.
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

// standing returns those of the scopes, everything, the agent and the sleeves, that
// have a kill not cleared.
func (s *Store) standing(ctx context.Context, agent string, sleeves []string) (app.Standing, error) {
	rows, err := s.db.Query(ctx, `
		SELECT DISTINCT k.scope, k.scope_id FROM fiefs.kill k
		WHERE (k.scope = 'global' OR (k.scope = 'agent' AND k.scope_id = $1) OR (k.scope = 'sleeve' AND k.scope_id = ANY($2)))
			AND NOT EXISTS (SELECT FROM fiefs.kill_clear c WHERE c.kill_id = k.kill_id)
		ORDER BY k.scope, k.scope_id`, agent, sleeves)
	if err != nil {
		return nil, fmt.Errorf("reading the kills: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanScope)
	if err != nil {
		return nil, fmt.Errorf("reading the kills: %w", err)
	}
	return out, nil
}

// CountKills counts the kills of the scopes the fief is in, cleared or not.
func (s *Store) CountKills(ctx context.Context, fief fiefs.ID) (int, error) {
	var n int
	err := s.db.QueryRow(ctx, `
		SELECT count(*) FROM fiefs.kill k JOIN fiefs.fief f ON f.fief_id = $1
		WHERE k.scope = 'global' OR (k.scope = 'agent' AND k.scope_id = f.agent_id) OR (k.scope = 'sleeve' AND k.scope_id = f.sleeve_id)`,
		string(fief)).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("counting the kills: %w", err)
	}
	return n, nil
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
	return scopeOf(kind, id), nil
}

// scopeOf returns the scope of a kind, of the agent or the sleeve id.
func scopeOf(kind app.ScopeKind, id string) app.Scope {
	switch kind {
	case app.ScopeAgent:
		return app.Scope{Agent: app.AgentID(id)}
	case app.ScopeSleeve:
		return app.Scope{Sleeve: app.SleeveID(id)}
	case app.ScopeGlobal:
	}
	return app.Scope{}
}

// StandingKills reads the kills with no row that clears them.
func (s *Store) StandingKills(ctx context.Context) ([]app.StandingKill, error) {
	rows, err := s.db.Query(ctx, `
		SELECT k.kill_id, k.scope, k.scope_id, k.at,
			EXISTS (SELECT FROM fiefs.kill_step p WHERE p.kill_id = k.kill_id AND p.step = 'told'),
			EXISTS (SELECT FROM fiefs.kill_step p WHERE p.kill_id = k.kill_id AND p.step = 'finished')
		FROM fiefs.kill k WHERE NOT EXISTS (SELECT FROM fiefs.kill_clear c WHERE c.kill_id = k.kill_id)
		ORDER BY k.kill_id`)
	if err != nil {
		return nil, fmt.Errorf("listing the kills: %w", err)
	}
	var (
		out  []app.StandingKill
		k    app.StandingKill
		kind app.ScopeKind
		id   string
	)
	_, err = pgx.ForEachRow(rows, []any{&k.ID, &kind, &id, &k.At, &k.Told, &k.Finished}, func() error {
		k.Scope, k.At = scopeOf(kind, id), k.At.UTC()
		out = append(out, k)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("listing the kills: %w", err)
	}
	return out, nil
}

// RecordKill adds a row, whose ID no other insert can hold, and its signature's: it waits for
// nobody, but for another insert of the same signature.
func (s *Store) RecordKill(ctx context.Context, k *app.SignedKill) (app.KillID, bool, error) {
	if err := k.Check(); err != nil {
		return 0, false, err //nolint:wrapcheck // the caller says what failed
	}
	var (
		id  app.KillID
		sig = &k.Signature
	)
	err := s.db.QueryRow(ctx, "SELECT kill_id FROM fiefs.kill_signature WHERE nonce = $1", []byte(sig.Nonce)).Scan(&id)
	if err == nil {
		return id, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, fmt.Errorf("looking for the kill's signature: %w", err)
	}
	err = s.db.QueryRow(ctx, `
		WITH recorded AS (
			INSERT INTO fiefs.kill (scope, scope_id, stood, at)
			SELECT $1::text, $2::text, ARRAY(
				SELECT k.kill_id FROM fiefs.kill k
				WHERE k.scope = $1 AND k.scope_id = $2 AND NOT EXISTS (SELECT FROM fiefs.kill_clear c WHERE c.kill_id = k.kill_id)
				ORDER BY k.kill_id), COALESCE($12::timestamptz, clock_timestamp())
			RETURNING kill_id)
		INSERT INTO fiefs.kill_signature
			(kill_id, session_id, origin, expires_at, nonce, credential_id, public_key, authenticator_data, client_data_json, signature)
		SELECT kill_id, $3, $4, $5, $6, $7, $8, $9, $10, $11 FROM recorded
		RETURNING kill_id`,
		string(k.Scope.Kind()), k.Scope.ID(), string(sig.Session), sig.Origin, sig.ExpiresAt, []byte(sig.Nonce), []byte(sig.CredentialID),
		[]byte(sig.PublicKey), []byte(sig.AuthenticatorData), []byte(sig.ClientDataJSON), []byte(sig.Assertion), s.played()).Scan(&id)
	if err != nil {
		return 0, false, fmt.Errorf("recording the kill: %w", err)
	}
	return id, true, nil
}

// SignedKill reads the kill id with its signature, to verify it again.
func (s *Store) SignedKill(ctx context.Context, id app.KillID) (app.SignedKill, error) {
	var (
		kind app.ScopeKind
		of   string
		sig  app.OwnerSignature
	)
	err := s.db.QueryRow(ctx, `
		SELECT k.scope, k.scope_id, s.session_id, s.origin, s.expires_at, s.nonce, s.credential_id, s.public_key, s.authenticator_data,
			s.client_data_json, s.signature
		FROM fiefs.kill k JOIN fiefs.kill_signature s USING (kill_id) WHERE k.kill_id = $1`, int64(id)).
		Scan(&kind, &of, &sig.Session, &sig.Origin, &sig.ExpiresAt, (*[]byte)(&sig.Nonce), (*[]byte)(&sig.CredentialID), (*[]byte)(&sig.PublicKey),
			(*[]byte)(&sig.AuthenticatorData), (*[]byte)(&sig.ClientDataJSON), (*[]byte)(&sig.Assertion))
	if err != nil {
		return app.SignedKill{}, fmt.Errorf("reading the kill's signature: %w", err)
	}
	sig.ExpiresAt = sig.ExpiresAt.UTC()
	return app.SignedKill{Scope: scopeOf(kind, of), Signature: sig}, nil
}

// addStep records that the kills came as far as step, at the time given or else the database's,
// and how many weren't there.
const addStep = `
	INSERT INTO fiefs.kill_step (kill_id, step, at) SELECT id, $2, COALESCE($3::timestamptz, clock_timestamp()) FROM unnest($1::bigint[]) AS id ORDER BY id ON CONFLICT DO NOTHING`

// TellKill adds the kill's row of the step told.
func (s *Store) TellKill(ctx context.Context, id app.KillID) (bool, error) {
	tag, err := s.db.Exec(ctx, addStep, []int64{int64(id)}, "told", s.played())
	if err != nil {
		return false, fmt.Errorf("recording that the kill is told: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// PassBarrier takes the scope's lock alone, once no transaction shares it any more.
func (s *Store) PassBarrier(ctx context.Context, scope app.Scope) error {
	if _, err := s.db.Exec(ctx, lockKill, string(scope.Kind()), scope.ID()); err != nil {
		return fmt.Errorf("waiting for the changes under way: %w", err)
	}
	return nil
}

// FinishKills adds the kills' rows of the step finished.
func (s *Store) FinishKills(ctx context.Context, scope app.Scope, ids []app.KillID) error {
	if err := s.noneMissed(ctx, scope); err != nil {
		return err
	}
	of := make([]int64, 0, len(ids))
	for _, id := range ids {
		of = append(of, int64(id))
	}
	if _, err := s.db.Exec(ctx, addStep, of, "finished", s.played()); err != nil {
		return fmt.Errorf("recording that the kill is finished: %w", err)
	}
	return nil
}

// ClearKill adds a row for the kill c.Seen and for each that stood when it was
// recorded and still does. Clears of one kill wait for each other on its row; nothing else does.
func (s *Store) ClearKill(ctx context.Context, c *app.KillClear) (bool, error) {
	tag, err := s.db.Exec(ctx, "SELECT FROM fiefs.kill WHERE kill_id = $1 AND scope = $2 AND scope_id = $3 FOR UPDATE",
		int64(c.Seen), string(c.Scope.Kind()), c.Scope.ID())
	if err != nil {
		return false, fmt.Errorf("locking the kill: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return false, app.ErrKillChanged
	}
	repeated, err := s.clearable(ctx, c)
	if err != nil || repeated {
		return false, err
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO fiefs.kill_clear (kill_id, seen_kill_id, approval_ref, at)
		SELECT k.kill_id, $1, $2, $3 FROM fiefs.kill k
		WHERE (k.kill_id = $1 OR k.kill_id = ANY((SELECT seen.stood FROM fiefs.kill seen WHERE seen.kill_id = $1)::bigint[]))
			AND NOT EXISTS (SELECT FROM fiefs.kill_clear c WHERE c.kill_id = k.kill_id)`,
		int64(c.Seen), string(c.Approval), c.At)
	if violates(err, "kill_clear_approval") {
		return false, app.ErrApprovalUsed
	}
	if err != nil {
		return false, fmt.Errorf("clearing the kill: %w", err)
	}
	return true, nil
}

// clearable says whether c is stored already and its scope clear since, or fails when
// it can't be stored.
func (s *Store) clearable(ctx context.Context, c *app.KillClear) (bool, error) {
	var repeated, stands, newest, finished bool
	err := s.db.QueryRow(ctx, `
		WITH standing AS (
			SELECT k.kill_id FROM fiefs.kill k
			WHERE k.scope = $2 AND k.scope_id = $3 AND NOT EXISTS (SELECT FROM fiefs.kill_clear c WHERE c.kill_id = k.kill_id))
		SELECT EXISTS (SELECT FROM fiefs.kill_clear WHERE kill_id = $1 AND seen_kill_id = $1 AND approval_ref = $4),
			EXISTS (SELECT FROM standing),
			COALESCE((SELECT max(kill_id) FROM standing) = $1, false),
			NOT EXISTS (SELECT FROM standing s WHERE NOT EXISTS (SELECT FROM fiefs.kill_step p WHERE p.kill_id = s.kill_id AND p.step = 'finished'))`,
		int64(c.Seen), string(c.Scope.Kind()), c.Scope.ID(), string(c.Approval)).Scan(&repeated, &stands, &newest, &finished)
	switch {
	case err != nil:
		return false, fmt.Errorf("reading the kill: %w", err)
	case repeated && stands:
		return false, app.ErrApprovalSpent
	case repeated:
		return true, nil
	case !newest:
		return false, app.ErrKillChanged
	case !finished:
		return false, app.ErrKillUnfinished
	}
	return false, s.noneMissed(ctx, c.Scope)
}

// noneMissed fails with app.ErrKillUnfinished while a fief in scope is active, or
// approved and could be activated.
func (s *Store) noneMissed(ctx context.Context, scope app.Scope) error {
	var missed bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM fiefs.fief WHERE state IN ('approved', 'active') AND ($1 = '' OR agent_id = $1) AND ($2 = '' OR sleeve_id = $2))`,
		string(scope.Agent), string(scope.Sleeve)).Scan(&missed)
	if err != nil {
		return fmt.Errorf("looking for a fief the kill missed: %w", err)
	}
	if missed {
		return app.ErrKillUnfinished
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
			SELECT FROM fiefs.kill k
			WHERE (k.scope = 'global' OR (k.scope = 'agent' AND k.scope_id = f.agent_id) OR (k.scope = 'sleeve' AND k.scope_id = f.sleeve_id))
				AND NOT EXISTS (SELECT FROM fiefs.kill_clear c WHERE c.kill_id = k.kill_id))))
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
