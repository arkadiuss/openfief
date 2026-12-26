package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var _ app.AccessStore = (*Store)(nil)

// readAccess reads app.Access. A decision is never changed or deleted, so the owner's
// approvals of a fief, and the versions they signed, stay in fiefs.decision whatever
// becomes of the fief. A proposed fief's own version is never read
// (0004_thesis_version.sql).
const readAccess = `
	SELECT f.fief_id, f.agent_id, f.thesis_id, f.account_id, f.state,
		CASE WHEN f.state = 'proposed' THEN 0 ELSE COALESCE(f.thesis_version, 0) END,
		ARRAY(SELECT DISTINCT d.thesis_version FROM fiefs.decision d WHERE d.fief_id = f.fief_id AND d.thesis_version IS NOT NULL ORDER BY 1),
		COALESCE((SELECT max(d.decided_at) FROM fiefs.decision d WHERE d.fief_id = f.fief_id AND d.event IN ('approve', 'reapprove')), '0001-01-01 00:00:00+00'),
		COALESCE((SELECT d.agent_uid FROM fiefs.decision d WHERE d.fief_id = f.fief_id AND d.event IN ('approve', 'reapprove') ORDER BY d.decision_id DESC LIMIT 1), ''),
		ARRAY(SELECT t.at FROM fiefs.transition t WHERE t.fief_id = f.fief_id AND t.to_state IN ('approved', 'active', 'suspended') ORDER BY t.transition_id),
		ARRAY(SELECT n.until FROM (
			SELECT t.transition_id, t.to_state, lead(t.at) OVER (ORDER BY t.transition_id) AS until FROM fiefs.transition t WHERE t.fief_id = f.fief_id) n
			WHERE n.to_state IN ('approved', 'active', 'suspended') ORDER BY n.transition_id),
		COALESCE(i.image, ''), COALESCE(i.generation, 0), COALESCE(i.seen_at, '0001-01-01 00:00:00+00')
	FROM fiefs.fief f LEFT JOIN LATERAL (
		SELECT g.agent_uid, g.image, g.generation, g.seen_at FROM fiefs.agent_image g WHERE g.fief_id = f.fief_id ORDER BY g.seen_id DESC LIMIT 1) i
		ON i.agent_uid = (SELECT d.agent_uid FROM fiefs.decision d WHERE d.fief_id = f.fief_id AND d.event IN ('approve', 'reapprove') ORDER BY d.decision_id DESC LIMIT 1)`

// keepAgentImage stores an image that a fief's agent was seen to run.
const keepAgentImage = `
	INSERT INTO fiefs.agent_image (fief_id, agent_uid, image, generation, upgraded, seen_at) VALUES ($1, $2, $3, $4, $5, $6)`

// KeepAgentImage implements app.AgentImages.
func (s *Store) KeepAgentImage(ctx context.Context, id fiefs.ID, now *app.RunningAgent, upgraded bool, at time.Time) error {
	if _, err := s.db.Exec(ctx, keepAgentImage, string(id), now.UID, now.Image, now.Generation, upgraded, at); err != nil {
		return fmt.Errorf("keeping the image of the fief's agent: %w", err)
	}
	return nil
}

// AccessOf implements app.AccessStore.
func (s *Store) AccessOf(ctx context.Context, id fiefs.ID) (app.Access, error) {
	found, err := s.access(ctx, " WHERE f.fief_id = $1", string(id))
	if err != nil {
		return app.Access{}, err
	}
	if len(found) == 0 {
		return app.Access{}, app.ErrUnknownFief
	}
	return found[0], nil
}

// AccessOfAll implements app.AccessStore.
func (s *Store) AccessOfAll(ctx context.Context) ([]app.Access, error) {
	return s.access(ctx, " ORDER BY f.fief_id")
}

// AccessByThesis implements app.AccessStore.
func (s *Store) AccessByThesis(ctx context.Context, thesis string) ([]app.Access, error) {
	return s.access(ctx, " WHERE f.thesis_id = $1 ORDER BY f.fief_id", thesis)
}

// EverApprovedOn implements app.AccessStore.
func (s *Store) EverApprovedOn(ctx context.Context, account ledger.AccountID) (bool, error) {
	var ever bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM fiefs.fief f JOIN fiefs.decision d USING (fief_id)
			WHERE f.account_id = $1 AND f.account_id <> '' AND d.event IN ('approve', 'reapprove'))`, string(account)).Scan(&ever)
	if err != nil {
		return false, fmt.Errorf("looking for the account's fiefs: %w", err)
	}
	return ever, nil
}

// access returns the fiefs that which, the rest of the statement, selects.
func (s *Store) access(ctx context.Context, which string, args ...any) ([]app.Access, error) {
	rows, err := s.db.Query(ctx, readAccess+which, args...)
	if err != nil {
		return nil, fmt.Errorf("reading who may reach the fiefs: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanAccess)
	if err != nil {
		return nil, fmt.Errorf("reading who may reach the fiefs: %w", err)
	}
	return out, nil
}

// scanAccess reads one row of readAccess.
func scanAccess(row pgx.CollectableRow) (app.Access, error) {
	var (
		a     app.Access
		from  []time.Time
		until []*time.Time
	)
	if err := row.Scan(&a.ID, &a.Agent, &a.Thesis, &a.Account, &a.State, &a.Version, &a.Followed, &a.ApprovedAt, &a.AgentUID, &from, &until, &a.Runs.Image, &a.Runs.Generation, &a.Runs.At); err != nil {
		return app.Access{}, fmt.Errorf("scanning a fief: %w", err)
	}
	for i := range from {
		s := app.Span{From: from[i]}
		if until[i] != nil {
			s.Until = *until[i]
		}
		a.Leases = append(a.Leases, s)
	}
	return a, nil
}
