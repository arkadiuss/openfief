// Package simulatedbroker is the connector of the simulated broker (docs/DESIGN.md D-300): it reads
// the broker's statement of an account's fills and maps each to a buy or a sale of the ledger,
// so the fills of a demo's agent reach the portfolio as any institution's transactions do.
//
// A trade is keyed by the fill's execution ID, under which the gateway booked it, so the core
// knows the two for one (execution.BesidesFills). The fee is part of its trade.
package simulatedbroker

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// SourcePrefix starts the source of every transaction key this connector writes; the ledger
// account ID follows it.
const SourcePrefix = "simulated-broker:"

// maxStatement is the largest statement read, in bytes: some 100,000 fills.
const maxStatement = 32 << 20

var (
	// ErrMode reports a mode other than ingest.ModeTransactions: the statement has no opening
	// balances.
	ErrMode = errors.New("the simulated broker's statement has transactions alone")
	// ErrStatement reports a statement that can't be read whole. None of it is mapped.
	ErrStatement = errors.New("not a statement of the simulated broker")

	errSide = errors.New("a side that is neither buy nor sell")
)

// The sides of a fill.
const (
	Buy  = "buy"
	Sell = "sell"
)

// Statement is what the broker says of one account: every fill, in any order.
type Statement struct {
	Fills []Fill `json:"fills"`
}

// Fill is one execution, with its numbers as exact decimals.
type Fill struct {
	// ID is the execution ID.
	ID       string `json:"id"`
	Day      string `json:"day"`
	ISIN     string `json:"isin"`
	Symbol   string `json:"symbol"`
	Side     string `json:"side"`
	Quantity string `json:"quantity"`
	// Amount is what the units cost or brought before the fee.
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Fee      string `json:"fee"`
}

// Mapper maps a statement to the transactions of Account.
type Mapper struct {
	Account ledger.AccountID
}

// Map reads a statement and returns its fills as transactions. The broker is OpenFief's own, so
// a fill that can't be read is a fault, and the whole statement fails with ErrStatement.
func (m Mapper) Map(src io.Reader, mode ingest.Mode) (ingest.Mapping, error) {
	if mode != ingest.ModeTransactions {
		return ingest.Mapping{}, fmt.Errorf("%w, asked for %s", ErrMode, mode)
	}
	raw, err := io.ReadAll(io.LimitReader(src, maxStatement+1))
	if err != nil {
		return ingest.Mapping{}, fmt.Errorf("%w: %w", ErrStatement, err)
	}
	if len(raw) > maxStatement {
		return ingest.Mapping{}, fmt.Errorf("%w: it is longer than %d bytes", ErrStatement, maxStatement)
	}
	var s Statement
	if err := json.Unmarshal(raw, &s); err != nil {
		return ingest.Mapping{}, fmt.Errorf("%w: %w", ErrStatement, err)
	}
	var out ingest.Mapping
	for i := range s.Fills {
		t, err := m.trade(&s.Fills[i])
		if err != nil {
			return ingest.Mapping{}, fmt.Errorf("%w: fill %d: %w", ErrStatement, i+1, err)
		}
		out.Transactions = append(out.Transactions, t)
	}
	return out, nil
}

// trade returns the fill as a transaction.
func (m Mapper) trade(f *Fill) (ledger.Transaction, error) {
	day, dayErr := kernel.ParseDate(f.Day)
	isin, isinErr := ledger.ParseISIN(f.ISIN)
	units, unitsErr := kernel.ParseQuantity(f.Quantity)
	c, currencyErr := kernel.ParseCurrency(f.Currency)
	amount, amountErr := kernel.ParseDecimal(f.Amount)
	fee, feeErr := kernel.ParseDecimal(f.Fee)
	if err := errors.Join(dayErr, isinErr, unitsErr, currencyErr, amountErr, feeErr); err != nil {
		return ledger.Transaction{}, err
	}
	h := ledger.TransactionHeader{
		Key: ledger.TransactionKey{Source: SourcePrefix + string(m.Account), ExternalID: f.ID}, Account: m.Account, Date: day,
	}
	in := ledger.Instrument{ISIN: isin, Symbol: f.Symbol}
	book := ledger.NewBuy
	switch f.Side {
	case Buy:
	case Sell:
		book = ledger.NewSell
	default:
		return ledger.Transaction{}, errSide
	}
	t, err := book(h, in, units, kernel.NewMoney(amount, c), kernel.NewMoney(fee, c))
	if err != nil {
		return ledger.Transaction{}, fmt.Errorf("booking it: %w", err)
	}
	return t, nil
}
