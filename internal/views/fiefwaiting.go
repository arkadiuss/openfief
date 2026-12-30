package views

import (
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// MaxFiefWaiting is how many of each kind FiefWaiting has at the most.
const MaxFiefWaiting = 50

// FiefWaiting is what of a fief waits for the owner besides its own approval and the orders that
// wait for theirs. The reasons in it are the words the execution context keeps them by.
type FiefWaiting struct {
	KeptFills []FiefKeptFill
	Held      []FiefHeldTransaction
	Missing   []FiefMissingTransaction
	Changed   []FiefChangedTransaction
	// Unaccounted are the orders whose end nobody can say, for the owner to settle.
	Unaccounted []FiefOrder
	// Unwatched are the other orders that may be open at a broker the core has no trading
	// connection to: nothing cancels them or books what fills.
	Unwatched []FiefOrder
	// OwnSales are the sales the owner ordered that may still be filled, which they can cancel. They
	// wait for nobody.
	OwnSales []FiefOrder
	// Inbox are the open attention items about the fief or an order of it, then those of its account.
	Inbox []FiefInboxItem
	// Connected says that the core trades on the fief's account.
	Connected bool
	// More says that there are more of any kind than these.
	More bool
}

// FiefInboxItem is an attention item that needs the owner, by its ID and kind. OfAccount says that
// it is about the fief's whole account, and names no fief.
type FiefInboxItem struct {
	ID        int64
	Kind      string
	OfAccount bool
}

// FiefKeptFill is a fill the broker reported that isn't booked to the fief (D-294). Order is the
// intent its report named, empty for none.
type FiefKeptFill struct {
	ID, Reason, Order string
	// AwaitsRepair says that only a repair of OpenFief's own records ends it.
	AwaitsRepair bool
	// OtherAccount says that its report names another account than the fief's.
	OtherAccount bool
	// Said is what the report said was traded, nil when that can't be read.
	Said *FiefSaid
}

// FiefSaid is what a broker's report says was traded. Side is "buy" or "sell", and empty, as
// Instrument is zero and At is, when it doesn't say.
type FiefSaid struct {
	Side       string
	Instrument ledger.Instrument
	Quantity   kernel.Quantity
	Price, Fee kernel.Money
	At         time.Time
}

// FiefHeldTransaction is an imported transaction that may be the order Order of a fief in manual
// mode, for the owner to say (D-291). Trade is nil for one the import doesn't have now.
type FiefHeldTransaction struct {
	ID, Reason, Order string
	Trade             *FiefTrade
}

// FiefTrade is a trade as an import has it: Total is what the units cost or brought, before the
// fee.
type FiefTrade struct {
	Sale       bool
	Instrument ledger.Instrument
	Quantity   kernel.Quantity
	Total, Fee kernel.Money
	Dated      kernel.Date
}

// FiefMissingTransaction is an order the owner placed by hand on the day Placed whose
// transaction the import should have by now, or that of the Left units of it.
type FiefMissingTransaction struct {
	Order  string
	Placed kernel.Date
	Left   kernel.Quantity
}

// FiefChangedTransaction is a transaction booked as the fill of the order Order, placed by hand, of
// which the import says something else now. Now is empty for one it doesn't have any more.
type FiefChangedTransaction struct {
	ID, Order string
	Booked    FiefTrade
	Now       []FiefTrade
}

// CutFiefWaiting returns at most MaxFiefWaiting of rows, and whether there are more.
func CutFiefWaiting[T any](rows []T) ([]T, bool) {
	if len(rows) <= MaxFiefWaiting {
		return rows, false
	}
	return rows[:MaxFiefWaiting], true
}
