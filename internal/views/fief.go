package views

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// The page sizes of the lists about fiefs. They are smaller than the other
// lists', since each fief and each order is read whole.
const (
	// DefaultFiefPageSize is the page size when none is asked for.
	DefaultFiefPageSize = 20
	// MaxFiefPageSize is the largest page size that may be asked for.
	MaxFiefPageSize = 100
)

// FiefPageSize returns the size of a page of a list about fiefs when size is
// asked for, 0 being the default.
func FiefPageSize(size int) (int, error) {
	switch {
	case size == 0:
		return DefaultFiefPageSize, nil
	case size < 0 || size > MaxFiefPageSize:
		return 0, fmt.Errorf("%w: %d", ErrInvalidPageSize, size)
	}
	return size, nil
}

// Fief is a fief as its page shows it (docs/DESIGN.md D-55). Its state, mode,
// gains setting and reasons are the words the fiefs context keeps them by: this
// context decides nothing about a fief, it only shows one.
type Fief struct {
	ID    string
	State string
	// Since is when it came to its state, zero when it isn't recorded.
	Since time.Time
	// Unreadable says that the fief's record can't be read: only the fields above
	// are set then.
	Unreadable bool

	Agent       string
	Sleeve      string
	SleeveName  string
	Account     ledger.AccountID
	AccountName string

	Mode          string
	Lease         kernel.Money
	Gains         string
	Ceiling       *kernel.Money
	DrawdownLimit *kernel.Decimal
	Usage         FiefUsage
	// Value is by prices that aren't too old to raise the peak, nil without them.
	Value *FiefValue
	// Latest is by the latest prices. While the lease is open, either it or Unvalued, which says
	// why there is none, is set.
	Latest   *FiefLatestValue
	Unvalued *FiefValueUnknown
	// Disputed are the prices its value needs that are disputed, the newest first.
	Disputed []FiefDisputedPrice

	Thesis FiefThesis
	// ThesisWithheld says that whoever asks may not read the thesis: Thesis is empty then.
	ThesisWithheld bool
	Holdings       []FiefHolding
	Reservations   []FiefReservation
	// Tradable are the instruments it may trade; only a fief read alone has them.
	Tradable []FiefTradable
	// AgentImage is the image its agent was seen to run last, and AgentImageSince since when;
	// only a fief read alone has them, while it is leased.
	AgentImage      string
	AgentImageSince time.Time
	// AgentInstalled is whether the install that ran it is still there, nil while nobody can say.
	AgentInstalled *bool
	// Rules are the rules that hold and RulesVersion which of the fief's rule sets they are, nil
	// and 0 while it has none; Connected is whether its account has a trading connection. Only a
	// fief read alone has them.
	Rules        *FiefRules
	RulesVersion int
	Connected    bool
	// OpenOrders is how many of its agent's orders are open and stay so: a kill would cancel them, and
	// nobody asked for it yet. It is nil when nobody can say. Only a fief read alone has it.
	OpenOrders *int
	// ExitLacks is what the exit-fee reserves of its holdings lack, nil for nothing.
	ExitLacks *kernel.Money

	// Suspension is why it is suspended, and Voided why an approval of it was
	// voided; empty otherwise. FiefVoidedWithheld is for a reader.
	Suspension   string
	Voided       string
	Kills        []FiefKill
	HandedOverAt time.Time
}

// Over says whether the fief is no more: closed, revoked or handed over.
func (f *Fief) Over() bool {
	return f.State == "closed" || f.State == "revoked" || !f.HandedOverAt.IsZero()
}

// FiefTradable is an instrument a fief may trade (D-240). Priced says that a recent
// close of it is stored.
type FiefTradable struct {
	Instrument ledger.Instrument
	Priced     bool
}

// FiefUsage is what uses a fief's lease (D-236), and Left what may still be
// reserved.
type FiefUsage struct {
	Reserved, Cost, ExitReserve, Shortfall, Total, Left kernel.Money
}

// ErrNoLease reports a lease that nothing can be a share of.
var ErrNoLease = errors.New("the lease is not above zero")

// FiefShares are the parts of a fief's usage in percent of its lease.
type FiefShares struct {
	Reserved, Cost, ExitReserve, Shortfall, Total kernel.Decimal
}

// Shares returns the parts of u in percent of lease, or ErrNoLease when it is not
// above zero.
func (u *FiefUsage) Shares(lease kernel.Money) (FiefShares, error) {
	var out FiefShares
	for _, p := range []struct {
		part kernel.Money
		to   *kernel.Decimal
	}{
		{u.Reserved, &out.Reserved},
		{u.Cost, &out.Cost},
		{u.ExitReserve, &out.ExitReserve},
		{u.Shortfall, &out.Shortfall},
		{u.Total, &out.Total},
	} {
		if !p.part.Currency().Equal(lease.Currency()) {
			return FiefShares{}, &kernel.CurrencyMismatchError{Left: lease.Currency(), Right: p.part.Currency()}
		}
		share, ok, err := percentOf(p.part.Amount(), lease.Amount())
		if err != nil {
			return FiefShares{}, err
		}
		if !ok {
			return FiefShares{}, ErrNoLease
		}
		*p.to = share
	}
	return out, nil
}

// FiefValue is what a fief is worth: its value, its peak, and how far it is
// below it in percent of the peak (D-246, D-272).
type FiefValue struct {
	Value, Peak kernel.Money
	Fall        kernel.Decimal
}

// FiefLatestValue is what a fief is worth by the latest prices however old they are, which its
// drawdown limit is checked by. Oldest is the day of the oldest of them, zero for a fief that
// holds only cash.
type FiefLatestValue struct {
	FiefValue

	Oldest kernel.Date
}

// FiefValueUnknown is why nothing says what a fief is worth, and the instrument it is for, zero
// when it is for none. Why is the fiefs context's word, or one of the two below.
type FiefValueUnknown struct {
	Why        string
	Instrument ledger.Instrument
	// Day is the day the figure was for, kept with a review's records; zero elsewhere.
	Day kernel.Date
}

// Why a core has no value of a fief beside the reasons the fiefs context has.
const (
	// FiefNotValued: this core values no fief.
	FiefNotValued = "not_valued"
	// FiefValueFailed: working it out failed.
	FiefValueFailed = "failed"
	// FiefNotOpen: the fief wasn't open, which only a review's records say.
	FiefNotOpen = "not_open"
)

// FiefDisputedPrice is the price of an instrument on a day that another source disputes, until
// the owner acknowledges it (D-112).
type FiefDisputedPrice struct {
	Instrument ledger.Instrument
	Day        kernel.Date
}

// FiefThesis is the thesis on a fief's page, with the text the fief follows, which is the
// latest. Its version is 0 when the thesis can't be read, and only its ID is known
// then. Approved is the version the owner read as they approved the fief.
type FiefThesis struct {
	ID       string
	Text     FiefThesisVersion
	Approved int
	Latest   int
	// Versions are all of its versions, the oldest first.
	Versions []FiefThesisVersion
}

// FiefThesisVersion is a version of a thesis.
type FiefThesisVersion struct {
	Version                            int
	Statement, Horizon                 string
	Instruments, Invalidation, Sources []string
}

// NewFiefThesis returns what the page shows of the thesis id, whose versions are
// the oldest first, for a fief approved with the version approved, 0 when that
// isn't recorded.
func NewFiefThesis(id string, versions []FiefThesisVersion, approved int) FiefThesis {
	out := FiefThesis{ID: id, Approved: approved, Versions: versions}
	if len(versions) == 0 {
		return out
	}
	out.Text = versions[len(versions)-1]
	out.Latest = out.Text.Version
	return out
}

// FiefHolding is what a fief holds of an instrument, and what of the lease is
// kept for the fees of selling it.
type FiefHolding struct {
	Instrument  ledger.Instrument
	Quantity    kernel.Quantity
	Cost        kernel.Money
	ExitReserve kernel.Money
}

// FiefReservation is what an open order holds of a fief's lease (D-241). Owners says that the order is a
// sale the owner ordered themselves (D-271), which only the fief's own page asks.
type FiefReservation struct {
	ID         string
	Sale       bool
	Owners     bool
	Instrument ledger.Instrument
	Quantity   kernel.Quantity
	Limit      kernel.Money
	Held       kernel.Money
}

// FiefKill is a kill the owner hasn't cleared: of everything when both Sleeve
// and Agent are empty, or of the one that is named (D-245).
type FiefKill struct {
	Sleeve, Agent string
	At            time.Time
	// Unfinished says that the core still goes on with it.
	Unfinished bool
	// Uncertain says that nobody can tell whether it reaches the fief, whose agent and
	// sleeve can't be read.
	Uncertain bool
}

// Reaches says whether the kill is over the fiefs of agent in sleeve.
func (k *FiefKill) Reaches(agent, sleeve string) bool {
	return (k.Agent == "" || k.Agent == agent) && (k.Sleeve == "" || k.Sleeve == sleeve)
}

// FiefOrder is what a fief's agent asked to trade and what became of it (D-249).
// Status is the state of the order at the broker once there is one, and the
// intent's before.
type FiefOrder struct {
	ID          string
	Status      string
	SubmittedAt time.Time
	// Unreadable says that the rest of its record can't be read.
	Unreadable bool

	// Owners says that it is a sale of the owner's own (D-266), and ByHand that the
	// owner places it (D-235).
	Owners, ByHand bool
	Sale           bool
	Instrument     ledger.Instrument
	Quantity       kernel.Quantity
	Limit          kernel.Money
	ThesisVersion  int
	ExpiresAt      time.Time
	Decision       FiefDecision
	// Routing is the rules' second decision, nil when there was none.
	Routing *FiefDecision
	Fills   []FiefFill

	// Unaccounted is why nobody can say how it ended (D-292), empty while somebody can, and
	// SettledAt when the owner settled it on their word, zero when they didn't.
	Unaccounted string
	SettledAt   time.Time

	// Wake is the core's number of the wake the agent sent it in, 0 for none; it is given to nobody. WakeID
	// and Review mark the order for the caller (MarkFiefOrders), both empty where that wasn't asked.
	Wake   int64
	WakeID string
	Review FiefWakeReview
}

// Filled returns how many units of o are filled.
func (o *FiefOrder) Filled() kernel.Quantity {
	var q kernel.Quantity
	for i := range o.Fills {
		q = q.Add(o.Fills[i].Quantity)
	}
	return q
}

// FiefDecision is a decision of the rules on an order: the rules that matched,
// the version of the rules, and the price they compared the order's with, nil
// when they compared none (D-242, D-278).
type FiefDecision struct {
	Allowed bool
	Rules   []string
	Version string
	Quote   *FiefQuote
}

// FiefQuote is a price the rules judged an order by, what it is, and how many
// trading days old it was.
type FiefQuote struct {
	Price kernel.Money
	Basis string
	Age   int
}

// FiefFill is a fill of an order.
type FiefFill struct {
	ID       string
	Quantity kernel.Quantity
	Price    kernel.Money
	Fee      kernel.Money
	At       time.Time
}

// FiefHistoryEntry is one thing that happened to a fief. One of Transition,
// Terms, Breach and Upgrade is set.
type FiefHistoryEntry struct {
	At         time.Time
	Transition *FiefTransition
	Terms      *FiefTerms
	Breach     *FiefBreach
	Upgrade    *FiefAgentUpgrade
}

// FiefAgentUpgrade is an upgrade of a fief's agent under the same install, from one image to
// another.
type FiefAgentUpgrade struct{ From, To string }

// FiefTransition is a change of a fief's state (D-239): From is empty for its
// proposal, and Suspension and Voided say why.
type FiefTransition struct {
	From, To           string
	Suspension, Voided string
}

// FiefTerms are a decision on a fief's mode, settings or lease, with all of them
// as they were after it (D-244, D-265). Unreadable says that they can't be read:
// only Event is known then.
type FiefTerms struct {
	Event         string
	Approved      bool
	Unreadable    bool
	Mode          string
	Lease         kernel.Money
	Gains         string
	Ceiling       *kernel.Money
	DrawdownLimit kernel.Decimal
}

// FiefBreach is a breach that a fill raised (D-247).
type FiefBreach struct {
	Kind string
	Fill string
}

// The most a fief's cursor may hold of an ID: more is no cursor of ours.
const maxFiefCursorID = 512

// EncodeFiefCursor returns the ID of the last row of a page, a fief's or an
// order's, as an opaque, URL-safe string.
func EncodeFiefCursor(id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(id))
}

// ParseFiefCursor reads a cursor that EncodeFiefCursor wrote; "" is the first
// page's.
func ParseFiefCursor(s string) (string, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidCursor, err)
	}
	id := string(b)
	if (s != "" && id == "") || len(id) > maxFiefCursorID || strings.ToValidUTF8(id, "") != id || strings.ContainsRune(id, 0) {
		return "", fmt.Errorf("%w: no ID", ErrInvalidCursor)
	}
	return id, nil
}

// FiefHistoryCursor marks the last entry of a page of a fief's history.
type FiefHistoryCursor struct {
	At   time.Time `json:"a"`
	Kind string    `json:"k"`
	Seq  int64     `json:"n"`
}

// Encode returns c as an opaque, URL-safe string that ParseFiefHistoryCursor
// reads back.
func (c *FiefHistoryCursor) Encode() string {
	b, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// ParseFiefHistoryCursor reads a cursor that Encode wrote; "" is the first
// page's, which is nil.
func ParseFiefHistoryCursor(s string) (*FiefHistoryCursor, error) {
	if s == "" {
		return nil, nil //nolint:nilnil // no cursor is the first page, not a failure
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidCursor, err)
	}
	var c FiefHistoryCursor
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidCursor, err)
	}
	if c.At.IsZero() || c.Kind == "" || strings.ContainsRune(c.Kind, 0) {
		return nil, fmt.Errorf("%w: no entry", ErrInvalidCursor)
	}
	return &c, nil
}
