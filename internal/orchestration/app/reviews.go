package app

import (
	"context"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/orchestration"
)

// WrittenReview is a review as the store keeps it, with what the core recorded of it.
type WrittenReview struct {
	Wake  WakeID
	Fief  fiefs.ID
	Agent fiefsapp.AgentID
	// Install is the UID of the install of the agent's plugin that wrote it: a reinstalled one
	// is another agent (D-307).
	Install string
	// ThesisVersion is the version of the thesis the fief followed when it was written (D-301).
	ThesisVersion int
	Written       time.Time
	Review        orchestration.Review
}

// ReviewStore keeps the agents' reviews, which are never changed or deleted (D-298).
type ReviewStore interface {
	// HoldRunning says whether the wake runs and isn't being stopped, and holds it until the
	// transaction ends, so that it doesn't end meanwhile and no other review of it is stored.
	HoldRunning(ctx context.Context, id WakeID) (bool, error)
	// AddReview stores the review of a wake that has none.
	AddReview(ctx context.Context, w *WrittenReview) error
	// ReviewOf returns the wake's review, nil when it has none.
	ReviewOf(ctx context.Context, id WakeID) (*WrittenReview, error)
	// LatestReview returns the latest review of the fief that the install wrote, nil when there
	// is none.
	LatestReview(ctx context.Context, fief fiefs.ID, install string) (*WrittenReview, error)
}
