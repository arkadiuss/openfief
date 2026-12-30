package app

import (
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// MissingInput is why a holding has no valuation on a day: the input it
// lacks and, for an index reading, which one.
type MissingInput struct {
	Instrument ledger.Instrument
	Date       kernel.Date
	Reason     valuation.MissingReason
	// Reading is the missing index reading; none for another reason, or
	// when the stored valuation doesn't name it.
	Reading valuation.ReadingMonth
	// Source is where a missing index reading comes from, the connector
	// instance of its series; empty before one delivered any, and for
	// another reason.
	Source string
	// Loading says that Source is catching up, so the reading is on its
	// way. The store leaves it false; the views set it.
	Loading bool
}

// ValuationStatus is how current one account's stored valuations are, for
// the read API (D-36): the date it is valued through and whether a
// revaluation is pending or running.
type ValuationStatus struct {
	Account ledger.AccountID
	// ValuedThrough is the last day whose holdings all have a valuation; zero
	// when the account was never revalued.
	ValuedThrough kernel.Date
	// Missing are the holdings without a valuation on the day after
	// ValuedThrough, in instrument order: why the account is valued no
	// further. None when nothing is missing.
	Missing []MissingInput
	// Pending reports a revaluation waiting to run: a change not yet picked
	// up, or a failed run waiting to be retried.
	Pending bool
	// Running reports a revaluation running now.
	Running bool
}
