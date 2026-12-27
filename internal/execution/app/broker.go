package app

import (
	"context"
	"errors"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

var (
	// ErrBrokerRejected reports an order the broker refused: there is none, and
	// never will be. Every other error of Broker.Place leaves that open.
	ErrBrokerRejected = errors.New("the broker rejected the order")
	// ErrNoConnection reports a manual fief whose account has no trading connection, so
	// its orders are the owner's to place and cancel by hand (D-269). It is final: a
	// fief that trades by a connection which isn't there now has ErrAccountMissing, and
	// a Broker returns neither.
	ErrNoConnection = errors.New("the account has no trading connection")
	// ErrAccountMissing reports a fief that isn't manual, whose account isn't among those
	// with a trading connection (Accounts.Trading). One in approve_each or autotrade had
	// a connection, which may be there again later. A draft_only one may never have had
	// any (D-269): what refuses its intents is its mode (BudgetLedger.Submit).
	ErrAccountMissing = errors.New("the account is missing from the trading connections")
	// ErrOddFigures reports what the broker says of an account with a number no account
	// has, too long to be stored.
	ErrOddFigures = errors.New("the broker's figures have a number that can't be stored")
	// ErrNotReconciled reports a fief whose account wasn't compared with the
	// broker lately, or whose own share differs (D-248).
	ErrNotReconciled = errors.New("the account isn't reconciled with the broker")
)

// Broker is a trading connection to the owner's accounts, the only thing that
// holds the credentials for them (D-234). It promises no more than brokers keep:
//
//   - A call may fail without saying whether the broker did what was asked. Only
//     ErrBrokerRejected says that Place made no order.
//   - A call ends when its context does, and an order it may still have made by
//     then is one Orders shows within GatewayParams.Settle.
//   - The broker knows an order it took for as long as it is open, and once it is
//     done until it forgets it, which may be at a time of day and so right after.
//     So an order Orders doesn't find doesn't exist only if Remembers says that it
//     would still find it. Orders needn't show one the broker rejected.
//   - Events come at least once, in any order, and maybe long after the calls. One
//     may never come.
//   - Orders, OpenOrders, Holdings and Cash are read one after another, not at one
//     moment, and what they say of an order or the account may lag behind the
//     events by GatewayParams.Lag.
//
// The connection repeats our reference with everything it says of an order, and
// leaves it empty for an order that isn't ours. It reports the fills of those too, each
// with its instrument and side: somebody traded on the account directly (D-281). Nothing relies on the broker
// refusing a reference it has already.
type Broker interface {
	// Place asks for a limit order, and returns once the broker took it or
	// refused it.
	Place(ctx context.Context, o *PlaceOrder) (execution.BrokerOrderID, error)
	// Cancel asks for the rest of the order to be cancelled. That it returns no
	// error says only that the broker got the request: the confirmation is an
	// event, and Orders says what became of the order. One the broker doesn't know
	// or is done with is no error.
	Cancel(ctx context.Context, account ledger.AccountID, ref execution.ClientRef) error
	// Orders returns every order the broker knows under the references, open or
	// not, two if it has two under one.
	Orders(ctx context.Context, account ledger.AccountID, refs []execution.ClientRef) ([]execution.ReportedOrder, error)
	// Remembers says whether Orders still finds every order of the account that was
	// open at since or later, those that are done too. Only the connection can tell,
	// from what its broker forgets when. In doubt it says no: then an order nobody
	// finds is the owner's to settle, and none is placed twice.
	Remembers(ctx context.Context, account ledger.AccountID, since time.Time) (bool, error)
	// OpenOrders returns every open order of the account, the owner's own too.
	OpenOrders(ctx context.Context, account ledger.AccountID) ([]execution.ReportedOrder, error)
	// Holdings returns the units of everything the account holds.
	Holdings(ctx context.Context, account ledger.AccountID) (map[ledger.Instrument]kernel.Quantity, error)
	// Cash returns the account's cash in each currency, by trade date: a fill
	// changes it at once, not when it settles.
	Cash(ctx context.Context, account ledger.AccountID) (map[kernel.Currency]kernel.Money, error)
	// Events returns what happened to the account's orders after the cursor, which
	// is empty the first time, and the cursor to go on from. The cursor is the
	// connection's own, and one whose broker can't replay from it returns what the
	// broker still knows: an event that comes again changes nothing.
	Events(ctx context.Context, account ledger.AccountID, after string) ([]BrokerEvent, string, error)
}

// PlaceOrder is an order as the gateway asks for it.
type PlaceOrder struct {
	Ref        execution.ClientRef
	Account    ledger.AccountID
	Instrument ledger.Instrument
	Side       execution.Side
	Quantity   kernel.Quantity
	Limit      kernel.Money
}

// BrokerEventKind says what the broker reports of an order.
type BrokerEventKind string

// The kinds of event, a closed set.
const (
	// EventAccepted: the broker took the order.
	EventAccepted BrokerEventKind = "accepted"
	// EventRejected: the broker refused the order, so there never was one. One it
	// gives up after taking it is cancelled. It doesn't say which attempt at
	// placing the order it is of.
	EventRejected BrokerEventKind = "rejected"
	// EventFill: one execution of the order.
	EventFill BrokerEventKind = "fill"
	// EventCancelled: the rest of the order is cancelled, whoever asked for it.
	EventCancelled BrokerEventKind = "cancelled"
)

// BrokerEvent is one thing the broker reports of one order, which it names by
// our reference and its own ID, with its quantity and limit price.
type BrokerEvent struct {
	Kind     BrokerEventKind
	Ref      execution.ClientRef
	BrokerID execution.BrokerOrderID
	Quantity kernel.Quantity
	Limit    kernel.Money
	// Fill is the execution, of a fill, and Instrument and Side say what it traded.
	Fill       execution.Fill
	Instrument ledger.Instrument
	Side       execution.Side
	// Filled is how many units a cancel's confirmation says were filled in all,
	// Reference names the confirmation, and At is the broker's own time of it, zero
	// where it gives none (execution.Confirmation).
	Filled    kernel.Quantity
	Reference string
	At        time.Time

	// Attempt is the gateway's own: the attempt at placing the order that its
	// answer is of. The broker names none in its events.
	Attempt int
}

// AccountLedger tells what an account's ledger has besides the fills the gateway booked
// (D-280): the cash it had when it was connected, and since then the transfers, the
// dividends and the corporate actions.
type AccountLedger interface {
	// BesidesFills returns all of it together. Where the ledger has the booked fills too, from
	// an import, it is what is left once they are taken off (execution.BesidesFills).
	BesidesFills(ctx context.Context, account ledger.AccountID) (execution.Amounts, error)
}

// Accounts tells which accounts the gateway trades on.
type Accounts interface {
	// Account returns the account a fief trades on, also while Trading lacks it, or
	// fails with ErrNoConnection for a manual fief whose account has no connection.
	// A fief trades on one account for good.
	Account(ctx context.Context, fief fiefs.ID) (ledger.AccountID, error)
	// Trading returns every account with a trading connection. It reads no
	// database, since a kill asks it when there is none.
	Trading() []ledger.AccountID
}
