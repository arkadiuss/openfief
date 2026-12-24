package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

var (
	// ErrNoRuleSet reports a fief without a rule set the owner approved it with. It
	// isn't activated, and none of its intents can be checked.
	ErrNoRuleSet = errors.New("the fief has no rule set")
	// ErrRuleSetExpired reports a new fief whose rule set would allow nothing from the
	// start, since its expiry has come.
	ErrRuleSetExpired = errors.New("the rule set has expired already")
)

// EventChangeRules is the event of a decision on a fief's rule set. It is no event of
// the lifecycle: a fief's rules change as its settings do (fiefs.EventChangeSettings).
const EventChangeRules fiefs.Event = "change_rules"

// StoredRuleSet is a rule set of a fief as the store keeps it.
type StoredRuleSet struct {
	Rules fiefs.RuleSet
	// Version counts the fief's rule sets, from 1. The latest is the one that holds.
	Version int
	// Approval is the owner's approval of it, empty for one that only tightened.
	Approval fiefs.Approval
	SetAt    time.Time
}

// RuleSets keeps every rule set of each fief. None is ever changed.
type RuleSets interface {
	// RuleSet returns the fief's latest rule set, or fails with ErrNoRuleSet, and with
	// ErrCorrupt for one that isn't well formed.
	RuleSet(ctx context.Context, fief fiefs.ID) (StoredRuleSet, error)
	// RuleSetVersion returns the version of the fief's latest rule set alone, or fails
	// with ErrNoRuleSet.
	RuleSetVersion(ctx context.Context, fief fiefs.ID) (int, error)
	// AddRuleSet stores the fief's next rule set, or fails with ErrStale when its
	// version is taken. The caller holds the fief.
	AddRuleSet(ctx context.Context, fief fiefs.ID, r *StoredRuleSet) error
}

// RuleSet returns the rule set that holds for the fief, or fails with ErrNoRuleSet.
func (s *Fiefs) RuleSet(ctx context.Context, id fiefs.ID) (StoredRuleSet, error) {
	r, err := s.store.RuleSet(ctx, id)
	if err != nil {
		return StoredRuleSet{}, fmt.Errorf("reading the fief's rule set: %w", err)
	}
	return r, nil
}

// ApproveWithRules approves a proposed fief as Approve does and gives it the rule set
// rules, both on the one approval in terms, which has to cover both, and in one
// transaction. It is the only approval a fief can be activated after (Activate). Rules
// that aren't well formed for the fief's lease fail with fiefs.ErrInvalidRuleSet, and
// ones whose expiry has come with ErrRuleSetExpired.
//
// The approval is used once, as Approve says: again with the same terms and rules it
// changes nothing, with other rules it fails with ErrApprovalUsed, and with
// ErrApprovalSpent once another rule set holds.
func (s *Fiefs) ApproveWithRules(ctx context.Context, id fiefs.ID, terms *fiefs.Terms, rules *fiefs.RuleSet) error {
	r, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if rules.IsZero() || !rules.Currency().Equal(r.Fief.Budget.Lease().Currency()) {
		return fmt.Errorf("approving a fief: %w: it needs one in its lease's currency", fiefs.ErrInvalidRuleSet)
	}
	return s.inTx(ctx, fiefs.EventApprove, func(ctx context.Context) error {
		// Approve takes the same locks in the same order. Held from here, they keep another
		// use of the approval from coming between this look and it.
		if err := s.lockCash(ctx, id, r.Sleeve, terms.Account); err != nil {
			return err
		}
		before, err := s.store.Decided(ctx, terms.Approval)
		if err != nil {
			return fmt.Errorf("reading what the approval decided: %w", err)
		}
		if err := s.Approve(ctx, id, terms); err != nil {
			return err
		}
		if before != nil {
			return s.approvedRules(ctx, id, terms.Approval, rules)
		}
		return s.addRules(ctx, id, rules, terms.Approval)
	})
}

// approvedRules says whether the approval by, used before for the fief, gave it rules,
// and nil when it did and they still hold.
func (s *Fiefs) approvedRules(ctx context.Context, id fiefs.ID, by fiefs.Approval, rules *fiefs.RuleSet) error {
	now, err := s.store.RuleSet(ctx, id)
	switch {
	case errors.Is(err, ErrNoRuleSet):
		// It approved the fief without any.
		return ErrApprovalUsed
	case err != nil:
		return fmt.Errorf("reading the rule set: %w", err)
	case now.Approval != by:
		return ErrApprovalSpent
	case !now.Rules.Equal(rules):
		return ErrApprovalUsed
	}
	return nil
}

// addRules stores the rule set a new fief is approved with. The caller holds the fief.
func (s *Fiefs) addRules(ctx context.Context, id fiefs.ID, rules *fiefs.RuleSet, by fiefs.Approval) error {
	at, err := s.now(ctx)
	if err != nil {
		return err
	}
	if spec := rules.Spec(); !at.Before(spec.Expires) {
		return ErrRuleSetExpired
	}
	// A fief approved again after its approval was voided has the voided one's.
	version, err := s.store.RuleSetVersion(ctx, id)
	if err != nil && !errors.Is(err, ErrNoRuleSet) {
		return fmt.Errorf("reading the rule set's version: %w", err)
	}
	return s.addRuleSet(ctx, id, &StoredRuleSet{Rules: *rules, Version: version + 1, Approval: by, SetAt: at})
}

// addRuleSet stores r.
func (s *Fiefs) addRuleSet(ctx context.Context, id fiefs.ID, r *StoredRuleSet) error {
	if err := s.store.AddRuleSet(ctx, id, r); err != nil {
		return fmt.Errorf("storing the rule set: %w", err)
	}
	return nil
}

// hasApprovedRules fails with ErrNoRuleSet unless the approval that the approved fief id
// has now gave it its rule set: one from an approval voided since doesn't count.
func (s *Fiefs) hasApprovedRules(ctx context.Context, id fiefs.ID) error {
	r, err := s.store.RuleSet(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the rule set: %w", err)
	}
	d, err := s.store.Decided(ctx, r.Approval)
	switch {
	case err != nil:
		return fmt.Errorf("reading what the approval decided: %w", err)
	case d == nil || d.Fief != id || d.Event != fiefs.EventApprove || d.Replaced:
		return fmt.Errorf("%w: the approval of the one it had was voided", ErrNoRuleSet)
	}
	return nil
}

// ChangeRules replaces the rule set of an active or suspended fief with to, whole, on
// the owner's approval by, which one that loosens any parameter needs
// (fiefs.Fief.ChangeRules). The approval is used once, as Approve says. The new rules
// hold for every intent checked from then on, one that already waits included, and touch
// no order already routed.
func (s *Fiefs) ChangeRules(ctx context.Context, id fiefs.ID, to *fiefs.RuleSet, by fiefs.Approval) error {
	if by == "" {
		return fmt.Errorf("changing a fief's rule set: %w", fiefs.ErrApprovalNeeded)
	}
	return s.changeRules(ctx, id, to, &Event{Approval: by})
}

// TightenRules replaces the rule set of an active or suspended fief with to, whole,
// without an approval, and fails with fiefs.ErrApprovalNeeded when that loosens any
// parameter. Only the owner sets a fief's rules: ownerSession is the ID of their session,
// which the caller authenticated (OwnerSessionID), and it fails with fiefs.ErrOwnerNeeded
// without. The rule set the fief has already changes nothing.
func (s *Fiefs) TightenRules(ctx context.Context, id fiefs.ID, to *fiefs.RuleSet, ownerSession OwnerSessionID) error {
	if _, err := ownerSession.Actor(); err != nil {
		return fmt.Errorf("tightening a fief's rule set: %w", err)
	}
	return s.changeRules(ctx, id, to, &Event{Session: ownerSession})
}

// changeRules stores to as the fief's rule set, with the event e, which names the
// approval or the session behind it.
func (s *Fiefs) changeRules(ctx context.Context, id fiefs.ID, to *fiefs.RuleSet, e *Event) error {
	e.Kind = "fief." + string(EventChangeRules)
	hash := sha256.Sum256([]byte(to.Canonical()))
	d := &Decision{Event: EventChangeRules, Approval: e.Approval, Asked: Asked(fiefs.RuleSetFormat, hex.EncodeToString(hash[:]))}
	err := s.inTx(ctx, EventChangeRules, func(ctx context.Context) error {
		return s.apply(ctx, id, e, d, func(ctx context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
			was, err := s.store.RuleSet(ctx, id)
			if err != nil && !errors.Is(err, ErrNoRuleSet) {
				return fiefs.Fief{}, nil, fmt.Errorf("reading the rule set: %w", err)
			}
			next, err := r.Fief.ChangeRules(&was.Rules, to, e.Approval)
			if err != nil {
				return fiefs.Fief{}, nil, err //nolint:wrapcheck // the caller says which change failed
			}
			if e.Approval == "" && was.Rules.Equal(to) {
				return fiefs.Fief{}, nil, errSameRules
			}
			at, err := s.now(ctx)
			if err != nil {
				return fiefs.Fief{}, nil, err
			}
			return next, nil, s.addRuleSet(ctx, id, &StoredRuleSet{Rules: *to, Version: was.Version + 1, Approval: e.Approval, SetAt: at})
		})
	})
	if errors.Is(err, errSameRules) {
		return nil
	}
	return err
}

// errSameRules ends a change to the rule set the fief has already, which stores nothing.
var errSameRules = errors.New("the fief has that rule set")
