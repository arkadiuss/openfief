package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrNotEvaluated reports a fief whose agent runs a version that hasn't passed the agent eval
// (D-256): that version trades in draft_only mode alone. Another version may have passed it.
var ErrNotEvaluated = errors.New("the version that the fief's agent runs hasn't passed the agent eval: it can only draft orders")

// AgentEvals says which versions of an agent may trade beyond draft_only mode (D-256). It is
// asked in the transaction of the change, so it makes no network call.
type AgentEvals interface {
	// MayTrade says whether the image, which an agent runs, may trade on the account.
	MayTrade(ctx context.Context, image string, account ledger.AccountID) (bool, error)
}

// WithAgentEvals returns s asking evals which versions of an agent may trade beyond draft_only
// mode. Without it none may.
func (s *Fiefs) WithAgentEvals(evals AgentEvals) *Fiefs {
	out := *s
	out.evals = evals
	return &out
}

// MayTrade fails with ErrNotEvaluated unless the version that the agent of the fief r runs now may
// trade in mode on the fief's account: in draft_only every version may (D-256). An upgrade needs no
// new approval of the fief (D-307), so it is asked anew each time. While nobody can tell what the
// agent runs, or whether that may trade, it fails with ErrAgentUnknown, also while it runs no version,
// as in the middle of an upgrade: an order that waits is held then, and not refused for good.
func (s *Fiefs) MayTrade(ctx context.Context, r *Record, mode fiefs.Mode) error {
	if mode == fiefs.ModeDraftOnly {
		return nil
	}
	now, err := s.installed(ctx, r, "")
	if err != nil {
		return err
	}
	return s.evaluated(ctx, &now, r.Fief.Account, mode)
}

// evaluated is MayTrade for the install agent and a fief on the account.
func (s *Fiefs) evaluated(ctx context.Context, agent *AgentInstall, account ledger.AccountID, mode fiefs.Mode) error {
	if mode == fiefs.ModeDraftOnly {
		return nil
	}
	if s.evals == nil {
		return ErrNotEvaluated
	}
	if agent.Image == "" {
		// Its version is being replaced or stopped: what it will run may be evaluated.
		return fmt.Errorf("%w: %w", ErrAgentUnknown, ErrAgentNotRunning)
	}
	may, err := s.evals.MayTrade(ctx, agent.Image, account)
	if err != nil {
		return fmt.Errorf("%w: whether it passed the agent eval: %w", ErrAgentUnknown, err)
	}
	if !may {
		return ErrNotEvaluated
	}
	return nil
}
