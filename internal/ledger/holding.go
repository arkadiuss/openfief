package ledger

import (
	"sort"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// Holding is the quantity of one instrument in one account on a date,
// derived from postings.
type Holding struct {
	Account    AccountID
	Instrument Instrument
	Date       kernel.Date
	Quantity   kernel.Quantity
}

// HoldingOn returns account's holding of the instrument in at the end of
// on: the sum of the holding postings of the current versions of account's
// transactions dated on or before on.
func HoldingOn(log []VersionedTransaction, account AccountID, in Instrument, on kernel.Date) (Holding, error) {
	units, err := balanceOn(log, account, HoldingBook(in), on)
	if err != nil {
		return Holding{}, err
	}
	return Holding{Account: account, Instrument: in, Date: on, Quantity: kernel.NewQuantity(units)}, nil
}

// HoldingsOn returns every non-zero holding in account at the end of on,
// ordered by ISIN and then venue symbol.
func HoldingsOn(log []VersionedTransaction, account AccountID, on kernel.Date) ([]Holding, error) {
	txs, err := currentInAccount(log, account, on)
	if err != nil {
		return nil, err
	}
	units := map[Instrument]kernel.Quantity{}
	for i := range txs {
		for j := range txs[i].Postings {
			if p := &txs[i].Postings[j]; p.Book.Kind == BookHolding {
				units[p.Book.Instrument] = units[p.Book.Instrument].Add(p.Quantity)
			}
		}
	}
	out := make([]Holding, 0, len(units))
	for in, q := range units {
		if !q.IsZero() {
			out = append(out, Holding{Account: account, Instrument: in, Date: on, Quantity: q})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Instrument.String() < out[j].Instrument.String() })
	return out, nil
}

// EndedHolding is an instrument an account held and holds no more: Last is the
// day the last of it went, on which it was still held for a time, also when it
// had been bought that day.
type EndedHolding struct {
	Instrument Instrument
	Last       kernel.Date
}

// EndedHoldingsOn returns the instruments account held and holds none of at the
// end of on, ordered by ISIN and then venue symbol. One held again is none.
func EndedHoldingsOn(log []VersionedTransaction, account AccountID, on kernel.Date) ([]EndedHolding, error) {
	txs, err := currentInAccount(log, account, on)
	if err != nil {
		return nil, err
	}
	units, last := map[Instrument]kernel.Quantity{}, map[Instrument]kernel.Date{}
	for i := range txs { // in date order
		for j := range txs[i].Postings {
			if p := &txs[i].Postings[j]; p.Book.Kind == BookHolding {
				units[p.Book.Instrument] = units[p.Book.Instrument].Add(p.Quantity)
				last[p.Book.Instrument] = txs[i].Date
			}
		}
	}
	out := make([]EndedHolding, 0, len(units))
	for in, q := range units {
		if q.IsZero() {
			out = append(out, EndedHolding{Instrument: in, Last: last[in]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Instrument.String() < out[j].Instrument.String() })
	return out, nil
}

// currentInAccount returns the current versions of account's transactions
// dated on or before on, in date then key order.
func currentInAccount(log []VersionedTransaction, account AccountID, on kernel.Date) ([]Transaction, error) {
	all, err := CurrentTransactions(log)
	if err != nil {
		return nil, err
	}
	out := all[:0]
	for i := range all {
		if all[i].Account == account && !all[i].Date.After(on) {
			out = append(out, all[i])
		}
	}
	return out, nil
}
