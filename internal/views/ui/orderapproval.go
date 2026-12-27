package ui

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// errOtherOrder reports a content about another order than its request is.
var errOtherOrder = errors.New("the content is about another order")

// orderWords puts one order in words.
func orderWords(subject string, o *approvals.Order) (ApprovalWords, error) {
	intent, err := approvals.Unquote(o.Intent)
	if err != nil {
		return ApprovalWords{}, fmt.Errorf("%w: %w", errUnreadableApproval, err)
	}
	if subject != approvals.OrderSubject(intent) {
		return ApprovalWords{}, errOtherOrder
	}
	symbol, err := approvals.Unquote(o.Symbol)
	if err != nil {
		return ApprovalWords{}, fmt.Errorf("%w: %w", errUnreadableApproval, err)
	}
	total, err := orderTotal(o)
	if err != nil {
		return ApprovalWords{}, err
	}
	side, err := sideWords(o.Side)
	if err != nil {
		return ApprovalWords{}, err
	}
	worth := "At most " + total + ", and the broker's fee besides"
	if o.Side == approvals.SideSell {
		worth = "At least " + total + " if all of it is sold, less the broker's fee"
	}
	until := "None of its own"
	if o.ExpiresAt != "" {
		at, err := approvals.ReadMoment(o.ExpiresAt)
		if err != nil {
			return ApprovalWords{}, fmt.Errorf("%w: when the order expires: %w", errUnreadableApproval, err)
		}
		until = at.Format("2006-01-02 15:04:05.000000") + " UTC"
	}
	listed := approvals.Listed{ISIN: o.ISIN, Symbol: symbol}
	return ApprovalWords{
		Asks: "Send an agent's order to the broker", About: side + " " + o.Units + " of " + o.Symbol + ", for " + o.Fief,
		Facts: []ApprovalFact{
			{"Side", side},
			{"Instrument", instrumentWords(o.ISIN, o.Symbol)},
			{"Units", o.Units},
			{"Limit price", amountWords(o.Limit)},
			{"Money it is about", worth},
			{"Set aside for the fee", amountWords(o.Fee) + ", from the fief's lease. The broker may charge another fee"},
			{"Order expires", until},
			{"The fief", o.Fief},
			{"Agent", o.Agent},
			{"Sleeve", o.Sleeve},
			{"Thesis", o.Thesis + ", written under version " + strconv.Itoa(o.ThesisVersion)},
			{"Account", o.Account},
			{"The order's ID, which begins with the agent's name for it", o.Intent},
		},
		written:     &writtenUnder{o.Thesis, o.ThesisVersion},
		Instruments: []approvals.Listed{listed},
		Does: "The fief's rules check the order once more. If they allow it, it goes to the broker at once. " +
			"If one denies it, the order ends. If a rule can't be checked, nothing happens and the request keeps waiting. If you deny it, the order ends.",
	}, nil
}

// orderTotal returns the units of o at its limit price, with the currency.
func orderTotal(o *approvals.Order) (string, error) {
	units, unitsErr := kernel.ParseDecimal(o.Units)
	currency, currencyErr := kernel.ParseCurrency(o.Limit.Currency)
	if err := errors.Join(unitsErr, currencyErr); err != nil {
		return "", fmt.Errorf("%w: %w", errUnreadableApproval, err)
	}
	limit, err := kernel.ParseMoney(o.Limit.Amount, currency)
	if err != nil {
		return "", fmt.Errorf("%w: %w", errUnreadableApproval, err)
	}
	return limit.Mul(units).Amount().String() + " " + o.Limit.Currency, nil
}
