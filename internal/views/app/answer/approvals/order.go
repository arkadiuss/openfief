package approvals

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"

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
	// Intent is the ID the agent gave its intent, quoted (Quote), since that may be any text.
	Intent string `json:"intentQuoted"`
	// ThesisVersion is the version of the thesis that the agent says it acts on.
	ThesisVersion int    `json:"thesisVersion"`
	Side          string `json:"side"`
	ISIN          string `json:"isin"`
	Symbol        string `json:"symbol"`
	Units         string `json:"units"`
	Limit         Amount `json:"limitPrice"`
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
	if !kernel.IsRecordID(o.ISIN) || !plainSymbol(o.Symbol) ||
		slices.ContainsFunc([]string{o.Fief, o.Agent, o.Sleeve, o.Thesis, o.Account}, func(s string) bool { return !kernel.IsRecordID(s) }) {
		return fmt.Errorf("%w: a part of it is no plain ID or word", ErrContent)
	}
	if o.Side != SideBuy && o.Side != SideSell {
		return fmt.Errorf("%w: an order neither buys nor sells", ErrContent)
	}
	intent, err := Unquote(o.Intent)
	if err != nil || intent == "" {
		return fmt.Errorf("%w: an order names no intent", ErrContent)
	}
	if o.ExpiresAt != "" {
		if _, err := ReadMoment(o.ExpiresAt); err != nil {
			return err
		}
	}
	return errors.Join(checkNumber(o.Units), checkAmount(o.Limit))
}
