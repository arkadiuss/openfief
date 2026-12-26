package main

import (
	"errors"
	"maps"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
)

// errNoApprovals reports trading without the approvals it needs: an order in approve-each mode
// would wait for an owner whom nobody asks.
var errNoApprovals = errors.New("the agents' trading has no approvals: nobody could ask the owner")

// tradingApprovals are the approvals of agent trading (D-244). The core's pools and the owner's
// side need their kinds before the trading is made, so they are made first and empty, and
// newTrading fills in what they act on, before anything is served.
type tradingApprovals struct {
	fiefs  *fiefApprovals
	orders *orderApprovals
}

// kinds returns every kind of approval of agent trading.
func (a *tradingApprovals) kinds() identityapp.ApprovalKinds {
	out := a.fiefs.kinds()
	maps.Copy(out, a.orders.kinds())
	return out
}

// offerApprovals has the core serve the approvals of agent trading, unless that is off. It is
// called before the pools are opened, which have a connection for each kind.
func (c *serveConfig) offerApprovals() {
	if c.Trading.Mode != tradingSimulated {
		return
	}
	c.Trading.Approvals = &tradingApprovals{fiefs: &fiefApprovals{}, orders: &orderApprovals{}}
	c.Auth.ApprovalKinds = c.Trading.Approvals.kinds()
}

// opened gives the parts the consumers' side of the approvals, over the same kinds as the owner's
// side in auth, which bounds their calls together.
func (a *tradingApprovals) opened(pool *pgxpool.Pool, auth *authConfig, now func() time.Time) error {
	if a == nil {
		return errNoApprovals
	}
	served, err := newApprovals(pool, auth.ApprovalKinds, auth.ApprovalCallbacks, now)
	if err != nil {
		return err
	}
	a.fiefs.approvals, a.orders.approvals = served, served
	return nil
}

// acts gives the parts what an approval changes: the fiefs f, their intents in l and their orders
// at the gateway, whose sessions end as calendars says.
func (a *tradingApprovals) acts(f *fiefsapp.Fiefs, theses *thesispg.Store, l *executionapp.BudgetLedger, calendars executionapp.Calendars, gateway *executionapp.Gateway) {
	a.fiefs.fiefs, a.orders.gateway = f, gateway
	a.fiefs.asking = fiefsapp.NewAsking(f, thesisVersions{theses}, fiefLedger{l}, a.fiefs)
	a.orders.asking = executionapp.NewOrderAsking(l, calendars, a.orders)
}
