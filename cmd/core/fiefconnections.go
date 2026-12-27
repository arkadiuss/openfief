package main

import (
	"context"
	"errors"
	"fmt"
	"slices"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// errNoFees reports a fief whose account has no trading connection, so that nothing knows
// what its broker charges.
var errNoFees = errors.New("no fee schedule: the fief's account has no trading connection")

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

// fiefFees tell what a fief's broker charges, by the account the fief names
// (executionapp.Sources.Fees).
type fiefFees struct {
	fiefs       executionapp.FiefAccounts
	connections tradingConnections
}

// Fees returns the fee schedule of the fief's broker, or fails with errNoFees for a fief on
// an account without a trading connection: what the owner's broker charges there is told by
// nothing, and it is never guessed.
func (f *fiefFees) Fees(ctx context.Context, fief fiefs.ID) (fiefs.FeeSchedule, error) { //nolint:ireturn // the port's own type
	account, _, err := f.fiefs.Account(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("reading the fief's account: %w", err)
	}
	c := f.connections.find(account)
	if c == nil || c.fees == nil {
		return nil, errNoFees
	}
	return c.fees, nil
}
