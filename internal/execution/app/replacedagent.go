package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// An agent whose plugin is installed again is another agent (D-307): what the earlier install
// sent and no broker has is refused, and what it held is released. An order at the broker, or
// one the owner placed by hand, stays, and so does the owner's own sale.

// replaced says whether the agent that sent an intent of the fief of r is gone or another one by
// now, install being the UID of the install that sent it. The owner's own sale has none, and it
// is the one intent that isn't asked. While nobody can tell it fails with ErrUnavailable.
func (l *BudgetLedger) replaced(ctx context.Context, r *fiefsapp.Record, from execution.Origin, install string) (bool, error) {
	if from == execution.OriginSellAll {
		return false, nil
	}
	err := l.money.SentBy(ctx, r, install)
	switch {
	case err == nil:
		return false, nil
	case errors.Is(err, fiefsapp.ErrAgentReplaced), errors.Is(err, fiefsapp.ErrAgentNotInstalled):
		return true, nil
	case errors.Is(err, fiefsapp.ErrAgentUnknown):
		return false, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return false, fmt.Errorf("whether the intent's agent is still the fief's: %w", err)
}

// unfit returns the rule by which the agent that sent p may send no order now, empty for none: it
// is gone or another one, or was upgraded to a version that may only draft orders (D-256). While
// nobody can tell it fails with ErrUnavailable.
func (l *BudgetLedger) unfit(ctx context.Context, r *fiefsapp.Record, p *Placed) (execution.RuleID, error) {
	gone, err := l.replaced(ctx, r, p.Intent.Origin, p.Install)
	if err != nil {
		return "", err
	}
	if gone {
		return execution.RuleAgentReplaced, nil
	}
	if p.Intent.Origin == execution.OriginSellAll {
		return "", nil
	}
	err = l.money.MayTrade(ctx, r, r.Fief.Mode)
	switch {
	case err == nil:
		return "", nil
	case errors.Is(err, fiefsapp.ErrNotEvaluated):
		return execution.RuleAgentEval, nil
	case errors.Is(err, fiefsapp.ErrAgentUnknown):
		return "", fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return "", fmt.Errorf("whether the fief's agent may trade: %w", err)
}

// endUnfit ends p, which is no order yet, if the agent that sent it may send none now (unfit), and
// says whether it did.
func (l *BudgetLedger) endUnfit(ctx context.Context, s *step, p *Placed) (bool, error) {
	rule, err := l.unfit(ctx, s.was, p)
	if err != nil || rule == "" {
		return false, err
	}
	return true, l.endBy(ctx, s, p, rule)
}

// endBy ends p, which is no order yet, by the rule.
func (l *BudgetLedger) endBy(ctx context.Context, s *step, p *Placed, rule execution.RuleID) error {
	s.judged = true
	return l.endUnheld(ctx, s, p, func(i *execution.Intent) (execution.Intent, error) { return i.AgentUnfit(rule) })
}

// EndReplaced ends an intent that is no order yet and whose agent is gone or another one by now,
// and releases its reservation. It changes nothing for any other. While a transaction is held for
// the intent it fails with ErrHeldForOwner, as Expire does.
func (l *BudgetLedger) EndReplaced(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, l.change, func(ctx context.Context, s *step, p *Placed) error {
		gone, err := l.replaced(ctx, s.was, p.Intent.Origin, p.Install)
		if err != nil || !gone {
			s.same = true
			return err
		}
		return l.endBy(ctx, s, p, execution.RuleAgentReplaced)
	})
}

// maySend refuses the submission of an agent that may send the fief of rec no order now: with
// fiefsapp.ErrAgentReplaced or fiefsapp.ErrAgentNotInstalled from another install than the fief's,
// and with fiefs.ErrDraftOnly from a version that may only draft (D-256). While nobody can tell it
// fails with ErrUnavailable.
func (l *BudgetLedger) maySend(ctx context.Context, rec *fiefsapp.Record, install string) error {
	err := l.money.SentBy(ctx, rec, install)
	if err == nil {
		err = l.money.MayTrade(ctx, rec, rec.Fief.Mode)
	}
	switch {
	case errors.Is(err, fiefsapp.ErrNotEvaluated):
		return fmt.Errorf("%w: %w", fiefs.ErrDraftOnly, err)
	case errors.Is(err, fiefsapp.ErrAgentUnknown):
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	case err != nil:
		return fmt.Errorf("whether the agent may send an intent: %w", err)
	}
	return nil
}

// sender is the install of an agent that sent intents of a fief.
type sender struct {
	fief    fiefs.ID
	install string
}

// goneSenders returns those of the installs that sent the waiting intents whose agent is gone or
// another one by now. One nobody can tell of now isn't among them, and neither is that of a fief
// that can't be read: EndReplaced ends nothing of theirs.
func (l *BudgetLedger) goneSenders(ctx context.Context, waiting []*Waiting) map[sender]bool {
	out := map[sender]bool{}
	for _, w := range waiting {
		from := sender{fief: w.Fief, install: w.Install}
		if _, known := out[from]; known || w.Origin == execution.OriginSellAll {
			continue
		}
		rec, err := l.fiefs.Read(ctx, w.Fief)
		if err == nil {
			out[from], err = l.replaced(ctx, &rec, w.Origin, w.Install)
		}
		if err != nil {
			out[from] = false
		}
	}
	return out
}
