// Package simbroker is the simulated broker of the paper trading that D-233 asks
// for: a trading connection (app.Broker) whose account and market are made up. It
// belongs to the product, not to its tests, and it is a broker outside the ledger:
// it keeps its own cash, holdings, orders, fills and events (Store), and reads
// nothing of the ledger's or the gateway's.
//
// The rules exist here once. Book holds those of the account, a cash account
// without margin that takes limit orders only. FirstReached and State.Pass hold
// those of the market: a buy fills on the first trading day whose price is at or
// under its limit, a sale on the first at or above it, from the day it was placed
// on, whole, at that day's price, with a flat fee. Broker puts them behind the
// gateway's port. The prices (Closes) and the clock are the caller's.
//
// The broker of the tests (internal/execution/brokertest), whose fills and faults a
// test scripts, keeps its account by the same Book.
package simbroker
