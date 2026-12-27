package approvals

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// The kind of approval of one order, and its content's format.
const (
	KindOrder   = "fief.order"
	FormatOrder = "fief.order.v1"
)

// The sides of an order.
const (
	SideBuy  = "buy"
	SideSell = "sell"
)

// Order is one limit order of a fief's agent as the owner approves it (D-244): whose it is
// and exactly what it trades.
type Order struct {
	Fief    string `json:"fief"`
	Agent   string `json:"agent"`
	Sleeve  string `json:"sleeve"`
	Thesis  string `json:"thesis"`
	Account string `json:"account"`
	// Intent is the intent's ID, quoted (Quote): what the agent called it, a dot, and what tells it
	// from another fief's or another install's of that name.
	Intent string `json:"intentQuoted"`
	// ThesisVersion is the version of the thesis that the agent says it acts on.
	ThesisVersion int    `json:"thesisVersion"`
	Side          string `json:"side"`
	ISIN          string `json:"isin"`
	// Symbol is the exchange's, quoted (Quote).
	Symbol string `json:"symbolQuoted"`
	Units  string `json:"units"`
	Limit  Amount `json:"limitPrice"`
	// Fee is what is reserved for the broker's fee. The agent has a say in it, and the broker
	// may charge another.
	Fee Amount `json:"feeReserved"`
	// ExpiresAt is when it is too late for the order, in UTC to the microsecond, and empty
	// for one with no expiry of its own.
	ExpiresAt string `json:"expiresAt"`
}

// OrderSubject returns the ID under which the order of the intent is put before the owner:
// the intent's own may be none that a request can name.
func OrderSubject(intent string) string {
	sum := sha256.Sum256([]byte(intent))
	return "order-" + hex.EncodeToString(sum[:])
}

// check fails with ErrContent unless every part of o is well formed.
func (o *Order) check() error {
	if !kernel.IsRecordID(o.ISIN) ||
		slices.ContainsFunc([]string{o.Fief, o.Agent, o.Sleeve, o.Thesis, o.Account}, func(s string) bool { return !kernel.IsRecordID(s) }) {
		return fmt.Errorf("%w: a part of it is no plain ID or word", ErrContent)
	}
	return errors.Join(o.checkNames(), o.checkTerms())
}

// checkNames fails unless the quoted names of o show whole.
func (o *Order) checkNames() error {
	if symbol, err := Unquote(o.Symbol); err != nil || !plainSymbol(symbol) {
		return fmt.Errorf("%w: an order names no symbol that shows whole", ErrContent)
	}
	intent, err := Unquote(o.Intent)
	if err != nil || intent == "" {
		return fmt.Errorf("%w: an order names no intent", ErrContent)
	}
	return nil
}

// checkTerms fails unless o says what is traded, for how much and until when.
func (o *Order) checkTerms() error {
	if o.Side != SideBuy && o.Side != SideSell {
		return fmt.Errorf("%w: an order neither buys nor sells", ErrContent)
	}
	if o.ExpiresAt != "" {
		if _, err := ReadMoment(o.ExpiresAt); err != nil {
			return err
		}
	}
	if strings.HasPrefix(o.Fee.Amount, "-") || o.Fee.Currency != o.Limit.Currency {
		return fmt.Errorf("%w: an order's fee is no fee", ErrContent)
	}
	return errors.Join(checkNumber(o.Units), checkAmount(o.Limit), checkAmount(o.Fee))
}
