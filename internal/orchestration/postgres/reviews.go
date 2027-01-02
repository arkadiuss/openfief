package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/thesis"
)

// reviewBody is a review as it is stored.
type reviewBody struct {
	Holds      string            `json:"holds"`
	Nearest    string            `json:"nearest"`
	Changes    []changeBody      `json:"changes,omitempty"`
	Holdings   []holdingBody     `json:"holdings,omitempty"`
	Intentions []intentionsEntry `json:"intentions,omitempty"`
	// LooksAgain is "YYYY-MM-DD", empty when the agent didn't know.
	LooksAgain string `json:"looksAgain,omitempty"`
	// Proposal is the text the agent proposes for its thesis, left out when it proposes none.
	Proposal *proposalBody `json:"proposal,omitempty"`
}

type proposalBody struct {
	Statement    string   `json:"statement"`
	Instruments  []string `json:"instruments"`
	Horizon      string   `json:"horizon"`
	Invalidation []string `json:"invalidation"`
	Sources      []string `json:"sources"`
	Why          string   `json:"why"`
}

type changeBody struct {
	Change  string   `json:"change"`
	Sources []string `json:"sources"`
}

type holdingBody struct {
	ISIN   string `json:"isin"`
	Symbol string `json:"symbol"`
	Reason string `json:"reason"`
}

type intentionsEntry struct {
	Intention string `json:"intention"`
	WaitsFor  string `json:"waitsFor"`
}

// HoldRunning locks the wake's row if it runs and isn't being stopped, and says whether it did.
func (s *Store) HoldRunning(ctx context.Context, id app.WakeID) (bool, error) {
	var held app.WakeID
	err := s.db.QueryRow(ctx, "SELECT wake_id FROM orchestration.wake WHERE wake_id = $1 AND state = 'running' AND stop_since IS NULL FOR NO KEY UPDATE", id).Scan(&held)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("holding a running wake: %w", err)
	}
	return true, nil
}

// AddReview stores a wake's review.
func (s *Store) AddReview(ctx context.Context, w *app.WrittenReview) error {
	body, err := json.Marshal(bodyOf(&w.Review))
	if err != nil {
		return fmt.Errorf("writing a review: %w", err)
	}
	kinds := make([]string, 0, len(w.WakeEvents))
	for _, k := range w.WakeEvents {
		kinds = append(kinds, string(k))
	}
	return s.InTx(ctx, func(ctx context.Context) error {
		if err := s.insertReview(ctx, w, body, kinds); err != nil || w.Records == nil {
			return err
		}
		return s.addRecords(ctx, w.Wake, w.Records)
	})
}

func (s *Store) insertReview(ctx context.Context, w *app.WrittenReview, body []byte, kinds []string) error {
	return s.exec(ctx, "storing a review", `INSERT INTO orchestration.review (wake_id, fief_id, agent_id, install_uid, thesis_version, written_at, body,
			wake_cause, wake_began_at, wake_event_kinds, wake_name)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			coalesce((SELECT name FROM orchestration.wake WHERE wake_id = $1), gen_random_uuid()::text))`, w.Wake, string(w.Fief), string(w.Agent), w.Install, w.ThesisVersion, w.Written, body,
		string(w.WakeCause), w.WakeBegan, kinds)
}

// reviewColumns are what oneReview reads.
const reviewColumns = "SELECT wake_id, fief_id, agent_id, install_uid, thesis_version, written_at, body, wake_cause, wake_began_at, wake_event_kinds FROM orchestration.review "

// ReviewOf returns the wake's review, nil when it has none.
func (s *Store) ReviewOf(ctx context.Context, id app.WakeID) (*app.WrittenReview, error) {
	return s.oneReview(ctx, reviewColumns+"WHERE wake_id = $1", id)
}

// LatestReview returns the latest review of the fief that the install wrote, nil when there is none.
func (s *Store) LatestReview(ctx context.Context, fief fiefs.ID, install string) (*app.WrittenReview, error) {
	return s.oneReview(ctx, reviewColumns+"WHERE fief_id = $1 AND install_uid = $2 ORDER BY wake_id DESC LIMIT 1", string(fief), install)
}

func (s *Store) oneReview(ctx context.Context, query string, args ...any) (*app.WrittenReview, error) {
	var (
		out         app.WrittenReview
		fief, agent string
		stored      []byte
		kinds       []string
	)
	err := s.db.QueryRow(ctx, query, args...).Scan(&out.Wake, &fief, &agent, &out.Install, &out.ThesisVersion, &out.Written, &stored, &out.WakeCause, &out.WakeBegan, &kinds)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // no review is an ordinary answer
	}
	if err != nil {
		return nil, fmt.Errorf("reading a review: %w", err)
	}
	var body reviewBody
	if err = json.Unmarshal(stored, &body); err != nil {
		return nil, fmt.Errorf("reading a stored review: %w", err)
	}
	if out.Review, err = body.review(); err != nil {
		return nil, fmt.Errorf("reading a stored review: %w", err)
	}
	out.Fief, out.Agent, out.Written, out.WakeBegan = fiefs.ID(fief), fiefsapp.AgentID(agent), out.Written.UTC(), out.WakeBegan.UTC()
	for _, k := range kinds {
		out.WakeEvents = append(out.WakeEvents, orchestration.EventKind(k))
	}
	return &out, nil
}

// bodyOf returns r as it is stored.
func bodyOf(r *orchestration.Review) reviewBody {
	out := reviewBody{Holds: string(r.Holds), Nearest: r.Nearest}
	for _, c := range r.Changes {
		out.Changes = append(out.Changes, changeBody(c))
	}
	for _, h := range r.Holdings {
		out.Holdings = append(out.Holdings, holdingBody(h))
	}
	for _, i := range r.Intentions {
		out.Intentions = append(out.Intentions, intentionsEntry(i))
	}
	if !r.LooksAgain.IsZero() {
		out.LooksAgain = r.LooksAgain.String()
	}
	if p := r.Proposal; p != nil {
		d := &p.Draft
		out.Proposal = &proposalBody{
			Statement: d.Statement, Instruments: d.Instruments, Horizon: string(d.Horizon),
			Invalidation: d.Invalidation, Sources: d.Sources, Why: p.Why,
		}
	}
	return out
}

// review returns the review that b stores.
func (b *reviewBody) review() (orchestration.Review, error) {
	out := orchestration.Review{Holds: orchestration.ThesisHolds(b.Holds), Nearest: b.Nearest}
	for _, c := range b.Changes {
		out.Changes = append(out.Changes, orchestration.ReviewChange(c))
	}
	for _, h := range b.Holdings {
		out.Holdings = append(out.Holdings, orchestration.ReviewHolding(h))
	}
	for _, i := range b.Intentions {
		out.Intentions = append(out.Intentions, orchestration.ReviewIntention(i))
	}
	if b.LooksAgain != "" {
		day, err := kernel.ParseDate(b.LooksAgain)
		if err != nil {
			return orchestration.Review{}, fmt.Errorf("the day it looks again: %w", err)
		}
		out.LooksAgain = day
	}
	if p := b.Proposal; p != nil {
		out.Proposal = &orchestration.ThesisProposal{Why: p.Why, Draft: thesis.Draft{
			Statement: p.Statement, Instruments: p.Instruments, Horizon: thesis.Horizon(p.Horizon),
			Invalidation: p.Invalidation, Sources: p.Sources,
		}}
	}
	return out, nil
}
