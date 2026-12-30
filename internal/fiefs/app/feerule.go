package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var (
	// ErrNoFeeRule reports a fief on an account without a trading connection whose fee rule
	// the owner hasn't set, if only to zero (D-291): a rule that was never set isn't one
	// that charges nothing.
	ErrNoFeeRule error = &kernel.RefusalError{
		Text: "the account has no trading connection and no fee rule",
		Public: "OpenFief can't trade on this account, so a fief there needs to know what your broker charges, and the account has no fee rule. " +
			"Set one on the account, 0 if your broker charges nothing, and try again.",
	}
	// ErrFeeRuleCurrency reports such an account's rule whose minimum is in another currency
	// than the fief's lease. It isn't converted, since what the broker would convert it at
	// isn't known.
	ErrFeeRuleCurrency error = &kernel.RefusalError{
		Text: "the minimum of the account's fee rule is in another currency than the fief's lease",
		Public: "The minimum in the account's fee rule is in another currency than the fief's lease, so OpenFief can't tell the fief's fees by it. " +
			"Set the minimum in the lease's currency, and try again.",
	}
	// ErrFeeRuleUnknown reports that the account's fee rule can't be read now.
	ErrFeeRuleUnknown error = &kernel.RefusalError{
		Text:   "the account's fee rule can't be read now",
		Public: "OpenFief can't read the account's fee rule now. Try again in a moment.",
	}
)

// FeeRules know what the owner said the broker of an account charges (D-78).
type FeeRules interface {
	// FeesKnown fails with ErrNoFeeRule unless the owner set the account's rule, and with
	// ErrFeeRuleCurrency when it can't give a fee in the currency of a lease.
	FeesKnown(ctx context.Context, account ledger.AccountID, lease kernel.Currency) error
}

// WithFeeRules returns s taking the fees of a fief on an account without a trading connection
// from rules. Without it no such fief is approved.
func (s *Fiefs) WithFeeRules(rules FeeRules) *Fiefs {
	out := *s
	out.feeRules = rules
	return &out
}

// feesKnown fails unless the fees of a fief with a lease in the currency can be estimated on the
// account on: by its broker's table where it has a trading connection, else by the owner's rule.
func (s *Fiefs) feesKnown(ctx context.Context, on *fiefs.SleeveAccount, currency kernel.Currency) error {
	if on.Connection != fiefs.ConnectionNone {
		return nil
	}
	if s.feeRules == nil {
		return ErrNoFeeRule
	}
	err := s.feeRules.FeesKnown(ctx, on.ID, currency)
	if err == nil || errors.Is(err, ErrNoFeeRule) || errors.Is(err, ErrFeeRuleCurrency) {
		return err //nolint:wrapcheck // one of this package's own
	}
	return fmt.Errorf("%w: %w", ErrFeeRuleUnknown, err)
}
