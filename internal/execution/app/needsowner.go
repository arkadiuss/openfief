package app

import (
	"context"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Trade is an order that filled, or is open, outside any fief: how many fills of it are
// booked on its account, and when the first of them was, or the open order was first
// seen. Side is empty for an order without a fill. One whose fills name no order of the
// broker's stands for one fill, under its execution ID.
type Trade struct {
	Account ledger.AccountID
	Order   string
	Side    execution.Side
	Symbol  string
	Fills   int
	First   time.Time
}

// Unaccounted says why nobody can say the end of an order.
type Unaccounted string

// The reasons, a closed set.
const (
	// UnaccountedNoAnswer: placing it was never answered, and the broker may have
	// forgotten it since (PlacementUnknown).
	UnaccountedNoAnswer Unaccounted = "no_answer"
	// UnaccountedForgotten: it is open here and the broker doesn't know it
	// (execution.DiffUnknownOrder).
	UnaccountedForgotten Unaccounted = "forgotten"
	// UnaccountedFills: the broker says it filled further than the fills it reported
	// (execution.DiffMissingFill).
	UnaccountedFills Unaccounted = "missing_fills"
)

// UnaccountedOrder is an order that the owner may have to settle (Gateway.SettleOrders).
type UnaccountedOrder struct {
	Account ledger.AccountID
	Intent  execution.IntentID
	Fief    fiefs.ID
	Why     Unaccounted
}

// HeldFill is a fill that is kept for one fief at least (Store.Unresolved). Damaged says
// that it waits for rows to be repaired, and no answer of the owner's ends that.
type HeldFill struct {
	Account ledger.AccountID
	Fill    fiefs.FillID
	Damaged bool
}

// LostReport is what the broker reported of an order, by its name, that can't be booked
// and that is no fief's: how many reports, and when the first came.
type LostReport struct {
	Account ledger.AccountID
	Order   string
	Reports int
	First   time.Time
}

// Compared is how the comparisons of an account go: when the last completed one began,
// zero for never, and which side the latest couldn't read, empty when it could.
type Compared struct {
	Account  ledger.AccountID
	Complete time.Time
	Failed   FailedSide
}

// UnsoldSale is a sale of the owner's own that ended with units unsold.
type UnsoldSale struct {
	Intent execution.IntentID
	Fief   fiefs.ID
	Symbol string
}

// OpenAt is how many orders of an account may be open at its broker.
type OpenAt struct {
	Account ledger.AccountID
	Orders  int
}

// StandingDifference is a difference that the last completed comparison of an account
// confirmed: in the order of the reference, or in the instrument's units or the currency's
// cash. It has no number.
type StandingDifference struct {
	Account  ledger.AccountID
	Kind     execution.DifferenceKind
	Ref      execution.ClientRef
	ISIN     string
	Symbol   string
	Currency string
}

// HeldTransaction is an imported transaction that may be the order of a fief's intent, and why
// the owner has to say whether it is (HandOrders.Answer).
type HeldTransaction struct {
	execution.HandMatch

	Why execution.HeldWhy
}

// MissingTransaction is an order the owner placed by hand, and the day they said, whose
// transaction the import should have by now and doesn't, or that of a part of it: Left is the units
// that nothing is matched to.
type MissingTransaction struct {
	Intent execution.IntentID
	Placed kernel.Date
	Left   kernel.Quantity
}

// NeedsOwner lists what of the orders, the fills and the comparisons only the owner can
// end, or has to know of. All of it is read from what is stored, whatever process stored
// it, so nothing of it is lost.
type NeedsOwner interface {
	// DirectTrades returns the trades and open orders that the gateway didn't send
	// (D-281), but for the fills that the owner answered aren't a fief's (NotTheFiefs).
	DirectTrades(ctx context.Context) ([]Trade, error)
	// OutsideFills returns the orders filled after their fief was over (WhyOutsideFief),
	// each named by its intent.
	OutsideFills(ctx context.Context) ([]Trade, error)
	// UnaccountedOrders returns the orders of the accounts whose end nobody can say, one
	// that wasn't answered for whatever account.
	UnaccountedOrders(ctx context.Context, accounts []ledger.AccountID) ([]UnaccountedOrder, error)
	// HeldFills returns the kept fills that hold back a fief.
	HeldFills(ctx context.Context) ([]HeldFill, error)
	// LostReports returns the reports that no fief can answer for: events that can't be
	// read, and kept fills of an order and an intent nobody knows.
	LostReports(ctx context.Context) ([]LostReport, error)
	// UnsoldSales returns the owner's sales that ended at their expiry or later with units
	// unsold (D-306), but for those the owner cancelled.
	UnsoldSales(ctx context.Context) ([]UnsoldSale, error)
	// OpenOrdersByAccount returns the accounts with orders that may be open at the broker:
	// those it took and hasn't ended, the owner's sales too, and those whose placing wasn't
	// answered yet or can't be any more.
	OpenOrdersByAccount(ctx context.Context) ([]OpenAt, error)
	// LastCompared returns how the comparisons of each of the accounts go.
	LastCompared(ctx context.Context, accounts []ledger.AccountID) ([]Compared, error)
	// StandingDifferences returns the confirmed differences of the accounts, but for
	// those the listings above have.
	StandingDifferences(ctx context.Context, accounts []ledger.AccountID) ([]StandingDifference, error)
}
