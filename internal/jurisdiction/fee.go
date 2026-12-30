package jurisdiction

import (
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// ErrInvalidFeeRule reports a fee rule whose rates are not fractions from 0
// up to 1, or whose minimum is negative or has no currency.
var ErrInvalidFeeRule error = &kernel.RefusalError{
	Text:   "invalid fee rule",
	Public: "The sale fee rule can't be right, so nothing was saved. Rates are from 0% to below 100%, and a minimum is an amount with its currency.",
}

// ErrFeeCurrency reports a fee rule's minimum in another currency than the
// value it is charged on.
var ErrFeeCurrency = errors.New("the fee rule's minimum is in another currency than the value")

// FeeRulePlaces is how many decimal places a sale cost is rounded to, half
// up: the minor unit of the pack's tax currency (grosze for PLN).
const FeeRulePlaces = 2

// FeeRule is how an account's broker charges a sale (D-78): Rate of the
// value sold, at least Minimum, plus ConversionRate of the value for an
// instrument in a foreign currency, which the sale's proceeds are converted
// from. Rates are fractions: 0.29% is 0.0029. The zero rule charges nothing.
// An account whose rule the owner never set is valued with it too, but a fief
// there isn't approved (D-291), so a store says whether a rule is set.
type FeeRule struct {
	Rate           kernel.Decimal
	Minimum        kernel.Money
	ConversionRate kernel.Decimal
}

// IsZero reports whether r charges nothing.
func (r *FeeRule) IsZero() bool {
	return r.Rate.IsZero() && r.Minimum.IsZero() && r.ConversionRate.IsZero()
}

// Validate reports whether both rates are fractions from 0 up to but not
// including 1 and the minimum is not negative, with a currency unless it
// is zero.
func (r *FeeRule) Validate() error {
	one := kernel.NewDecimal(1, 0)
	switch {
	case r.Rate.Sign() < 0 || r.Rate.Cmp(one) >= 0:
		return fmt.Errorf("%w: rate %s is not from 0 to below 1", ErrInvalidFeeRule, r.Rate)
	case r.ConversionRate.Sign() < 0 || r.ConversionRate.Cmp(one) >= 0:
		return fmt.Errorf("%w: conversion rate %s is not from 0 to below 1", ErrInvalidFeeRule, r.ConversionRate)
	case r.Minimum.Sign() < 0:
		return fmt.Errorf("%w: minimum %s is negative", ErrInvalidFeeRule, r.Minimum)
	case !r.Minimum.IsZero() && r.Minimum.Currency().IsZero():
		return fmt.Errorf("%w: minimum %s has no currency", ErrInvalidFeeRule, r.Minimum.Amount())
	}
	return nil
}

// SaleCost returns what selling a holding worth gross would cost under r:
// the commission, Rate of gross but at least the minimum, plus, when
// foreign, ConversionRate of gross; rounded half up to FeeRulePlaces.
// minimum is r.Minimum converted into gross's currency by the caller, who
// knows the rates. Nothing is charged on a gross value that is not
// positive, and the zero rule charges nothing.
func (r *FeeRule) SaleCost(gross, minimum kernel.Money, foreign bool) (kernel.Money, error) {
	exact, err := r.charge(gross, minimum, foreign)
	if err != nil {
		return kernel.Money{}, err
	}
	cost, err := exact.Amount().Round(FeeRulePlaces, kernel.RoundHalfUp)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("sale cost: %w", err)
	}
	return kernel.NewMoney(cost, gross.Currency()), nil
}

// In fails with ErrFeeCurrency unless r can charge a value in the currency: its minimum, if it
// has one, is in it.
func (r *FeeRule) In(currency kernel.Currency) error {
	if !r.Minimum.IsZero() && !r.Minimum.Currency().Equal(currency) {
		return fmt.Errorf("%w: %s, not %s", ErrFeeCurrency, r.Minimum, currency)
	}
	return nil
}

// OrderFee returns what executing an order worth notional costs under r, a buy or a sale (D-291):
// what SaleCost charges with the rule's own minimum, which has to be in notional's currency, since the
// rate the broker would convert it at isn't known. It isn't rounded: a broker may round its fee up, so
// whoever compares it with one rounds it up as well.
func (r *FeeRule) OrderFee(notional kernel.Money, foreign bool) (kernel.Money, error) {
	return r.charge(notional, r.Minimum, foreign)
}

// charge returns what SaleCost rounds.
func (r *FeeRule) charge(gross, minimum kernel.Money, foreign bool) (kernel.Money, error) {
	zero := kernel.NewMoney(kernel.Decimal{}, gross.Currency())
	if gross.Sign() <= 0 || r.IsZero() {
		return zero, nil
	}
	if !minimum.IsZero() && !minimum.Currency().Equal(gross.Currency()) {
		return kernel.Money{}, fmt.Errorf("%w: %s, not %s", ErrFeeCurrency, minimum, gross.Currency())
	}
	commission := gross.Amount().Mul(r.Rate)
	if commission.Cmp(minimum.Amount()) < 0 {
		commission = minimum.Amount()
	}
	if foreign {
		commission = commission.Add(gross.Amount().Mul(r.ConversionRate))
	}
	return kernel.NewMoney(commission, gross.Currency()), nil
}
