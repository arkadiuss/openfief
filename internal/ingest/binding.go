package ingest

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Binding is a connector binding: connector instance Instance may write
// to account Account.
type Binding struct {
	Instance string
	Account  ledger.AccountID
}

// ErrAccountNotBound reports a delivery that names an account its connector
// instance is not bound to.
var ErrAccountNotBound error = &kernel.RefusalError{
	Text:   "account not bound to the connector instance",
	Public: "The connector isn't connected to an account this belongs to, so nothing was booked. Connect them on the Accounts page.",
}

// UnboundAccountsError reports the accounts a connector instance's delivery
// names without a connector binding to them. The whole delivery is refused.
type UnboundAccountsError struct {
	Instance string
	Accounts []ledger.AccountID
}

// Error names the instance and the accounts.
func (e *UnboundAccountsError) Error() string {
	ids := make([]string, len(e.Accounts))
	for i, a := range e.Accounts {
		ids[i] = string(a)
	}
	return fmt.Sprintf("connector instance %s is not bound to account %s", e.Instance, strings.Join(ids, ", "))
}

// Unwrap returns ErrAccountNotBound.
func (e *UnboundAccountsError) Unwrap() error { return ErrAccountNotBound }

// CheckBound reports whether every transaction, balance assertion and ticker entry of m
// is in an account of bound, the accounts the connector instance has a
// connector binding to. Otherwise it returns an *UnboundAccountsError
// listing each other account once, in ID order.
func CheckBound(instance string, bound []ledger.AccountID, m *Mapping) error {
	var unbound []ledger.AccountID
	check := func(a ledger.AccountID) {
		if !slices.Contains(bound, a) && !slices.Contains(unbound, a) {
			unbound = append(unbound, a)
		}
	}
	for i := range m.Transactions {
		check(m.Transactions[i].Account)
	}
	for i := range m.Assertions {
		check(m.Assertions[i].Account)
	}
	for i := range m.TickerEntries {
		check(m.TickerEntries[i].Header.Account)
	}
	for i := range m.TickerAssertions {
		check(m.TickerAssertions[i].Account)
	}
	if len(unbound) == 0 {
		return nil
	}
	slices.Sort(unbound)
	return &UnboundAccountsError{Instance: instance, Accounts: unbound}
}

// ErrInvalidInstanceName reports a connector instance name that is not a
// plugin's name.
var ErrInvalidInstanceName error = &kernel.RefusalError{
	Text:   "invalid connector instance name",
	Public: "This isn't the name of a connector, so nothing was saved. Choose one from the list.",
}

// maxInstanceNameLen is the longest name of a plugin instance (D-48), so
// that its Service name, "plugin-<name>", fits in a DNS label.
const maxInstanceNameLen = 56

// ValidateInstanceName reports whether name can name a connector instance:
// a lower-case DNS label of at most 56 characters that starts with a
// letter and has no two hyphens in a row, as a Plugin's name must be (D-89).
func ValidateInstanceName(name string) error {
	if len(name) > maxInstanceNameLen || !instanceName.MatchString(name) {
		return fmt.Errorf("%w: %q", ErrInvalidInstanceName, name)
	}
	return nil
}

// instanceName matches a lower-case DNS label that starts with a letter and
// has no "--", which separates an instance from a Secret role (D-89).
var instanceName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
