package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// AskRuleChange asks for the approval of the rule set c.To of the active fief id, for an
// owner who saw version c.Seen of the one it has. One that loosens nothing needs none
// (Fiefs.TightenRules) and fails with ErrNoApprovalNeeded, and one decided on another
// version fails with ErrRulesChanged. A suspended fief gets a looser one with its
// reactivation (ReapprovalTerms.Rules).
func (a *Asking) AskRuleChange(ctx context.Context, owner OwnerSessionID, id fiefs.ID, c *fiefs.RuleChange) (RequestID, error) {
	out, err := ask(ctx, a, owner, a.ruleChange(id, c), a.requests.RequestRuleChange)
	if err != nil {
		return "", fmt.Errorf("asking for a looser rule set: %w", err)
	}
	return out, nil
}

// TakeRuleChange is TakeNewFief for a looser rule set.
func (a *Asking) TakeRuleChange(ctx context.Context, by fiefs.Approval, signed *RuleChange, approve func(context.Context, *RuleChange) error) error {
	if err := take(ctx, a, by, signed, a.ruleChange(signed.Fief, &signed.Change), approve); err != nil {
		return fmt.Errorf("taking the approval of a looser rule set: %w", err)
	}
	return nil
}

// ruleChange is the change c of the rule set of the fief id.
func (a *Asking) ruleChange(id fiefs.ID, c *fiefs.RuleChange) *asked[RuleChange] {
	return &asked[RuleChange]{
		// It takes no cash, so it holds the fief alone, as Fiefs.ChangeRules does.
		hold: func(ctx context.Context) (Record, error) { return a.fiefs.store.Lock(ctx, id) },
		content: func(ctx context.Context, r *Record) (*RuleChange, error) {
			now, err := RulesNow(ctx, a.fiefs.store, id)
			if err != nil {
				return nil, err
			}
			if now.Version != c.Seen {
				return nil, ErrRulesChanged
			}
			if !c.To.IsZero() && len(now.Rules.Loosened(&c.To)) == 0 {
				return nil, fmt.Errorf("%w: the rule set loosens nothing", ErrNoApprovalNeeded)
			}
			return &RuleChange{Leased: leased(r), Mode: r.Fief.Mode, Was: now.Rules, Change: *c}, nil
		},
		apply: func(ctx context.Context, c *RuleChange, by fiefs.Approval) error {
			return a.fiefs.ChangeRules(ctx, id, &c.Change, by)
		},
		same: (*RuleChange).Same,
	}
}
