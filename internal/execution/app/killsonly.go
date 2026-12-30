package app

import (
	"context"
	"errors"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// errKillsOnly reports a question that only trading asks.
var errKillsOnly = errors.New("trading is off")

// KillsOnly kills while trading is off: it does all a kill does but cancel at a broker, since
// there is no connection to one. It holds a budget ledger and gives nobody the rest of it.
type KillsOnly struct{ ledger *BudgetLedger }

// NewKillsOnly returns the kills over the two stores, with what waits for the owner ended by
// requests and the events put in outbox, as New's.
func NewKillsOnly(f Fiefs, store Store, requests Requests, outbox fiefsapp.Outbox) *KillsOnly {
	// A kill asks neither the sources nor for money.
	return &KillsOnly{ledger: New(f, store, nil, noMoney{}, requests, outbox)}
}

// Kill is Gateway.Kill without a broker. Orders the ledger has open stay open there: the
// outcomes list them, and so does the sales' list for the owner's own.
func (k *KillsOnly) Kill(ctx context.Context, signed *fiefsapp.SignedKill) (Killed, error) {
	out := map[fiefs.ID]Outcome{}
	var err error
	for range killTries {
		err = k.ledger.KillEach(ctx, signed, func(fief fiefs.ID, o Outcome) { out[fief] = o })
		if !errors.Is(err, fiefsapp.ErrKillUnrecorded) {
			break
		}
	}
	return Killed{Fiefs: out, Sales: openSales(out, nil)}, err
}

// ResumeKills goes on with the kills that stand and didn't stop every fief yet
// (BudgetLedger.ResumeKills).
func (k *KillsOnly) ResumeKills(ctx context.Context) error {
	return k.ledger.ResumeKills(ctx, func(fiefs.ID, Outcome) {})
}

// noMoney answers nothing about money.
type noMoney struct{}

var _ Money = noMoney{}

// Valuation fails.
func (noMoney) Valuation(context.Context, *fiefsapp.Record) (fiefs.Valuation, error) {
	return fiefs.Valuation{}, errKillsOnly
}

// ValueFlows fails.
func (noMoney) ValueFlows(context.Context, fiefs.ID) error { return errKillsOnly }

// Connection fails.
func (noMoney) Connection(context.Context, *fiefsapp.Record) (fiefs.Connection, error) {
	return "", errKillsOnly
}

// LockCash fails.
func (noMoney) LockCash(context.Context, fiefs.ID) error { return errKillsOnly }

// AgentInstall fails.
func (noMoney) AgentInstall(context.Context, *fiefsapp.Record, string) (fiefsapp.AgentInstall, error) {
	return fiefsapp.AgentInstall{}, errKillsOnly
}

// AgentsOn fails.
func (noMoney) AgentsOn(context.Context) error { return errKillsOnly }

// ServesMode fails.
func (noMoney) ServesMode(fiefs.Mode) error { return errKillsOnly }

// MayTrade fails.
func (noMoney) MayTrade(context.Context, *fiefsapp.Record, fiefs.Mode) error { return errKillsOnly }

// SentBy fails.
func (noMoney) SentBy(context.Context, *fiefsapp.Record, string) error { return errKillsOnly }

// SameAgent fails.
func (noMoney) SameAgent(context.Context, *fiefsapp.Record) error { return errKillsOnly }

// CheckReapproval fails.
func (noMoney) CheckReapproval(context.Context, *fiefsapp.Record, *fiefs.Fief, bool) error {
	return errKillsOnly
}
