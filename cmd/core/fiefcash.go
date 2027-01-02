package main

import (
	"context"
	"fmt"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/portfolio"
)

// sleeveRegistry reads the sleeves and the accounts in them: *portfoliopg.Store.
type sleeveRegistry interface {
	Sleeves(ctx context.Context) ([]portfolio.Sleeve, error)
	AccountSleeves(ctx context.Context) (map[ledger.AccountID]portfolio.SleeveID, error)
}

// sleeveFacts tells the fiefs a sleeve's role and accounts, from the portfolio's records and
// the trading connections.
type sleeveFacts struct {
	sleeves     sleeveRegistry
	connections tradingConnections
}

var _ fiefsapp.Sleeves = (*sleeveFacts)(nil)

// SleeveRole returns the sleeve's role.
func (f *sleeveFacts) SleeveRole(ctx context.Context, sleeve fiefsapp.SleeveID) (fiefs.SleeveRole, error) {
	sleeves, err := f.sleeves.Sleeves(ctx)
	if err != nil {
		return "", fmt.Errorf("reading the sleeves: %w", err)
	}
	for i := range sleeves {
		if string(sleeves[i].ID) == string(sleeve) {
			return fiefs.SleeveRole(sleeves[i].Role.String()), nil
		}
	}
	return "", nil
}

// InSleeve returns the accounts in the sleeve.
func (f *sleeveFacts) InSleeve(ctx context.Context, sleeve fiefsapp.SleeveID) ([]fiefs.SleeveAccount, error) {
	in, err := f.sleeves.AccountSleeves(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the sleeve's accounts: %w", err)
	}
	var out []fiefs.SleeveAccount
	for account, s := range in {
		if string(s) != string(sleeve) {
			continue
		}
		a := fiefs.SleeveAccount{ID: account, Connection: fiefs.ConnectionNone}
		if f.connections.has(account) {
			a.Connection = fiefs.ConnectionTrading
		}
		out = append(out, a)
	}
	return out, nil
}

// accountsCash are what the accounts have, for the fiefs and the gateway.
type accountsCash struct {
	figures  *executionapp.AccountFigures
	accounts *fiefsapp.LeaseAccounts
	sleeve   *fiefsapp.SleeveCash
}

// newAccountsCash wires what the accounts have over the ledger, the booked fills, the fiefs'
// store, which tells what they spent, and the portfolio's sleeves.
func newAccountsCash(books executionapp.AccountTransactions, fills executionapp.BookedFills, spent fiefsapp.HoldingCost,
	sleeves sleeveRegistry, connections tradingConnections, today func() kernel.Date,
) *accountsCash {
	figures := executionapp.NewAccountFigures(books, fills, connections.accounts, today)
	accounts := fiefsapp.NewLeaseAccounts(&sleeveFacts{sleeves: sleeves, connections: connections}, figures)
	return &accountsCash{figures: figures, accounts: accounts, sleeve: fiefsapp.NewSleeveCash(accounts, spent)}
}
