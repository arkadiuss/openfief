package main

import (
	"context"
	"errors"
	"fmt"
	"slices"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/jurisdiction"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// errNoFees reports a fief without an account, or on a connected one whose fees nothing tells.
var errNoFees = errors.New("no fee schedule: nothing knows what the fief's broker charges")

// tradingConnection is an account kept for agents (D-280), with what its broker charges.
type tradingConnection struct {
	account ledger.AccountID
	fees    fiefs.FeeSchedule
	// simulated says that the account is the simulated broker's.
	simulated bool
}

// tradingConnections are the core's trading connections, as they were when it started. They
// are held in memory, since a kill asks which there are when the database is gone (D-248).
type tradingConnections []tradingConnection

// accounts returns the accounts with a trading connection (executionapp.Accounts.Trading).
func (c tradingConnections) accounts() []ledger.AccountID {
	out := make([]ledger.AccountID, 0, len(c))
	for i := range c {
		out = append(out, c[i].account)
	}
	return out
}

// has says whether the account has a trading connection.
func (c tradingConnections) has(account ledger.AccountID) bool { return c.find(account) != nil }

// find returns the account's connection, nil for none.
func (c tradingConnections) find(account ledger.AccountID) *tradingConnection {
	i := slices.IndexFunc(c, func(t tradingConnection) bool { return t.account == account })
	if i < 0 {
		return nil
	}
	return &c[i]
}

// feeRuleStore keeps the fee rule the owner set on an account (D-78): *valuationpg.Store.
type feeRuleStore interface {
	// FeeRule returns the rule, and false when the owner never set one.
	FeeRule(ctx context.Context, account ledger.AccountID) (jurisdiction.FeeRule, bool, error)
}

// ownersRules tell a fief's fees on an account without a trading connection by the rule the
// owner set there (D-291, fiefsapp.FeeRules).
type ownersRules struct {
	store feeRuleStore
	// home is the reporting currency: what is priced in another is converted, which the rule
	// has a rate for.
	home kernel.Currency
}

var _ fiefsapp.FeeRules = (*ownersRules)(nil)

// FeesKnown fails unless the account's rule tells the fees of a fief with a lease in the currency.
func (o *ownersRules) FeesKnown(ctx context.Context, account ledger.AccountID, lease kernel.Currency) error {
	fees, err := o.of(ctx, account)
	if err != nil {
		return err
	}
	if err := fees.rule.In(lease); err != nil {
		return fmt.Errorf("%w: %w", fiefsapp.ErrFeeRuleCurrency, err)
	}
	return nil
}

// of returns the account's rule, or fails with fiefsapp.ErrNoFeeRule: a rule that was never set
// isn't one that charges nothing.
func (o *ownersRules) of(ctx context.Context, account ledger.AccountID) (*ownersFees, error) {
	rule, set, err := o.store.FeeRule(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("reading the account's fee rule: %w", err)
	}
	if !set {
		return nil, fiefsapp.ErrNoFeeRule
	}
	return &ownersFees{rule: rule, home: o.home}, nil
}

// ownersFees is the owner's rule as a fief's fee schedule.
type ownersFees struct {
	rule jurisdiction.FeeRule
	home kernel.Currency
}

var _ fiefs.OwnersRule = (*ownersFees)(nil)

// Fee returns what the rule charges for an order of units at price, a buy's as a sale's.
func (o *ownersFees) Fee(units kernel.Quantity, price kernel.Money) (kernel.Money, error) {
	fee, err := o.rule.OrderFee(price.Mul(units.Decimal()), !price.Currency().Equal(o.home))
	if err != nil {
		return kernel.Money{}, fmt.Errorf("the owner's fee rule: %w", err)
	}
	return fee, nil
}

// SetByOwner says that the owner set it.
func (*ownersFees) SetByOwner() bool { return true }

// fiefFees tell what a fief's broker charges, by the account the fief names
// (executionapp.Sources.Fees).
type fiefFees struct {
	fiefs       executionapp.FiefAccounts
	connections tradingConnections
	rules       *ownersRules
}

// Fees returns the fee schedule of the fief's broker, and for a fief on an account without a
// trading connection the owner's rule (D-291), or fails with executionapp.ErrOwnersFees when that
// one can't be read, and with executionapp.ErrFiefUnread when the fief can't. A fief without an account, or on a connected one whose fees nothing tells,
// has none (errNoFees): they are never guessed.
func (f *fiefFees) Fees(ctx context.Context, fief fiefs.ID) (fiefs.FeeSchedule, error) { //nolint:ireturn // the port's own type
	account, _, err := f.fiefs.Account(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("%w: its account: %w", executionapp.ErrFiefUnread, err)
	}
	if c := f.connections.find(account); c != nil && c.fees != nil {
		return c.fees, nil
	} else if c != nil || account == "" {
		return nil, errNoFees
	}
	rule, err := f.rules.of(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", executionapp.ErrOwnersFees, err)
	}
	return rule, nil
}
