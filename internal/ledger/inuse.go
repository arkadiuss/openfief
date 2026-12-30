package ledger

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// ErrAccountHasTransactions reports an account with current transactions,
// which therefore can't be deleted (D-120).
var ErrAccountHasTransactions error = &kernel.RefusalError{
	Text:   "the account holds transactions",
	Public: "This account still has transactions, so it can't be deleted. If they are bond lots entered by mistake, delete the lots first.",
}

// AccountInUseError is ErrAccountHasTransactions of one account, with how
// many current transactions it has.
type AccountInUseError struct {
	Account      AccountID
	Transactions int
}

// Error names the account and the number of transactions.
func (e *AccountInUseError) Error() string {
	return fmt.Sprintf("account %s: %v: %d", e.Account, ErrAccountHasTransactions, e.Transactions)
}

// PublicText says how many transactions keep the account, and what to do.
func (e *AccountInUseError) PublicText() kernel.PublicText {
	if e.Transactions == 1 {
		return "This account still has 1 transaction, so it can't be deleted. If it's a bond lot entered by mistake, delete the lot first."
	}
	return kernel.PublicText(fmt.Sprintf("This account still has %d transactions, so it can't be deleted. If they are bond lots entered by mistake, delete the lots first.", e.Transactions))
}

// Unwrap returns ErrAccountHasTransactions.
func (e *AccountInUseError) Unwrap() error { return ErrAccountHasTransactions }

// Removal is what deleting an account does to its row (D-120).
type Removal int

// The removals. The zero removal is not one.
const (
	// RemovalErase erases the row: the log never named the account.
	RemovalErase Removal = iota + 1
	// RemovalHide keeps the row, marked removed: the log keeps the
	// account's history (D-18), all of it superseded.
	RemovalHide
)

// DecideRemoval decides how account is deleted (D-120), given how many
// current transactions it has and whether anything stored names it: a
// superseded version, a deletion or a balance assertion. An account with a
// current transaction is refused with an *AccountInUseError. Balance
// assertions don't keep an account: they are checked against its
// transactions, so with none left they check nothing.
func DecideRemoval(account AccountID, current int, history bool) (Removal, error) {
	switch {
	case current > 0:
		return 0, &AccountInUseError{Account: account, Transactions: current}
	case history:
		return RemovalHide, nil
	}
	return RemovalErase, nil
}

// accountRoundMark separates an account ID from the number of an account
// created again after a removal, such as "bonds_2". An ID made from a name
// never holds it, so no name makes the ID of another account's round.
const accountRoundMark = "_"

// firstRound is the number of the second account of a name.
const firstRound = 2

// NewAccountID returns the ID of a new account whose name makes the ID
// named, given the IDs of the removed accounts: named itself, or, when a
// removed account had it, named with the first free number, such as
// "bonds_2". Transaction keys are scoped by the account's ID, so an account
// created again shares none with the removed one, whose history stays
// apart.
func NewAccountID(named AccountID, removed []AccountID) AccountID {
	id := named
	for n := firstRound; slices.Contains(removed, id); n++ {
		id = named + AccountID(accountRoundMark+strconv.Itoa(n))
	}
	return id
}

// Named returns the ID the account's name made: id without the number
// NewAccountID gave an account created again.
func (id AccountID) Named() AccountID {
	named, round, found := strings.Cut(string(id), accountRoundMark)
	if n, err := strconv.Atoi(round); !found || err != nil || n < firstRound {
		return id
	}
	return AccountID(named)
}
