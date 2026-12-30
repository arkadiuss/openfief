package attention

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// Errors of attention items.
var (
	// ErrInvalidCondition reports a condition without a valid kind or a
	// subject, or with a subject or detail that is too long.
	ErrInvalidCondition = errors.New("invalid attention condition")
	// ErrInvalidTransition reports an owner's action an item's state does
	// not allow, such as acknowledging a resolved item.
	ErrInvalidTransition error = &kernel.RefusalError{
		Text:   "invalid attention item transition",
		Public: "This item has changed since you opened it, so nothing was done. Reload the page.",
	}
	// ErrNotOwnerResolvable reports the owner resolving an item of a kind
	// that only clears when its condition does (OwnerResolves).
	ErrNotOwnerResolvable error = &kernel.RefusalError{
		Text:   "this kind of attention item resolves when its check clears",
		Public: "This item ends by itself when what it reports is fixed, so it can't be resolved by hand. You can acknowledge it.",
	}
)

// Limits of a condition's text.
const (
	// MaxSubjectLen caps a subject, in bytes.
	MaxSubjectLen = 300
	// MaxDetailLen caps a detail, in bytes.
	MaxDetailLen = 500
)

// kindPattern is what a kind looks like: lower-case words joined by
// hyphens, such as "price-check-flagged".
var kindPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// Kind says which check raised an item. Packages that raise items define
// their own kinds; the ones below are the checks the core has.
type Kind string

// The core's kinds of attention items (D-130, D-131).
const (
	// KindAssertionFlagged is a balance assertion that doesn't match the
	// balance derived from the log (D-18). Subject: the assertion.
	KindAssertionFlagged Kind = "balance-assertion-flagged"
	// KindPriceCheckFlagged is an instrument whose latest price check is
	// flagged and not acknowledged (D-110..D-112). Subject: the instrument.
	KindPriceCheckFlagged Kind = "price-check-flagged"
	// KindImportProblems is an import batch that left rows out because
	// OpenFief can't book them yet. Subject: the batch.
	KindImportProblems Kind = "import-problems"
	// KindBrokerAccountUnmapped is a broker account a connector reported
	// that no OpenFief account is mapped to, so its transactions are not
	// booked (D-72). Subject: the instance and the broker account.
	KindBrokerAccountUnmapped Kind = "broker-account-unmapped"
	// KindTickerUnconfirmed is a ticker whose ISIN the owner hasn't
	// confirmed, so its rows wait (D-116). Subject: the instance and the
	// ticker.
	KindTickerUnconfirmed Kind = "ticker-unconfirmed"
	// KindSettingMissing is an owner's setting a value needs and that is
	// not set, such as the marginal income tax rate for IKZE (D-78).
	// Subject: the setting.
	KindSettingMissing Kind = "setting-missing"
	// KindTransferBroken is a confirmed transfer whose legs no longer
	// match after a correction (D-131). Subject: the pair.
	KindTransferBroken Kind = "transfer-broken"
	// KindTransferSuggested is a transfer between the owner's own accounts
	// that is suggested and neither confirmed nor rejected yet (D-105):
	// until the owner decides, its legs count as money in and out.
	// Subject: the pair.
	KindTransferSuggested Kind = "transfer-suggested"
	// KindCashCheckpointMismatch is a cash checkpoint the owner entered
	// that the derived cash doesn't match (D-158): it resolves when the
	// owner books the difference or enters a checkpoint that matches.
	// Subject: the account, date and currency (ledger.CheckpointSubject).
	KindCashCheckpointMismatch Kind = "cash-checkpoint-mismatch"
	// KindInstrumentUnclassified is an instrument held in a wrapper with a
	// yearly tax that the jurisdiction pack can't classify for its
	// exemptions and the owner hasn't (D-132, D-148). It resolves once the
	// owner classifies it. Subject: the ISIN.
	KindInstrumentUnclassified Kind = "instrument-unclassified"
	// KindBondFeeAssumed is a held treasury bond series sold after the
	// month the reviewed early-redemption fee table was reviewed through,
	// whose fee is the table's latest for its bond type, carried forward
	// (D-97). It resolves once the owner confirms or overrides the fee.
	// Subject: the series' ISIN.
	KindBondFeeAssumed Kind = "bond-fee-assumed"
	// KindBondSeriesIncomplete is a treasury bond series an account has held
	// for seven days or more that is still without the registry's ISIN or
	// without terms, because the Ministry of Finance's data doesn't list it
	// yet (D-214). It resolves once both arrive or no account holds the
	// series. Subject: the ISIN it is held under, provisional or the
	// registry's.
	KindBondSeriesIncomplete Kind = "bond-series-incomplete"
	// KindViewPluginUngranted is an installed view plugin that holds no
	// grant (D-209) while the core answers from SpiceDB, so it can't read
	// anything (D-196). It resolves once the owner grants it accounts, or
	// the plugin is uninstalled. Subject: the instance.
	KindViewPluginUngranted Kind = "view-plugin-ungranted"
	// KindAuditLogBehind is a change whose audit entry has waited in the
	// outbox through several failed attempts to write it to the log (D-211,
	// D-196): the database is unwell, and the entries are only delayed, never
	// dropped, since River keeps retrying. It clears when no entry is that
	// stuck. Subject: "audit-log", the one log.
	KindAuditLogBehind Kind = "audit-log-behind"
	// KindPasskeyAdded is a passkey the owner got (D-183): the notice, outside
	// the page that added it, that whoever has it can sign in as the owner. It
	// stands for good, also after the passkey is removed, until the owner
	// resolves it from a session another passkey signed in. Subject: the record
	// of the added passkey, which names neither it nor its credential.
	KindPasskeyAdded Kind = "passkey-added"
)

// OwnerResolves reports whether the owner may resolve an item of kind k by
// hand: a flagged balance assertion the owner has explained, an import
// batch's left-out rows, a new passkey they know of, or something that happened in
// an account that agents trade on, such as a direct trade (tradingEvent). Every other
// kind resolves when its check clears, such as when the owner maps the broker account
// or sets the setting.
func OwnerResolves(k Kind) bool {
	return k == KindAssertionFlagged || k == KindImportProblems || k == KindPasskeyAdded || tradingEvent(k)
}

// OwnerOnly reports whether an item of kind k is for the owner's own signed-in
// sessions alone, not for viewers, demo sessions, tokens or view plugins: a new
// passkey, whose notice says on which hosts the owner signs in (D-183), and
// everything about agent trading (TradingKinds).
func OwnerOnly(k Kind) bool { return k == KindPasskeyAdded || slices.Contains(TradingKinds(), k) }

// ReadSubject returns the subject of an item of kind k as read access may
// see it (D-137): an unmapped broker account's item names only the
// connector instance, since read access never includes a broker account
// number (D-121); every other subject is returned as it is. The owner
// sees the broker account through the account service.
func ReadSubject(k Kind, subject string) string {
	if k == KindBrokerAccountUnmapped {
		instance, _, _ := strings.Cut(subject, "/")
		return instance
	}
	return subject
}

// Validate reports whether k is a kind: lower-case words joined by hyphens.
func (k Kind) Validate() error {
	if !kindPattern.MatchString(string(k)) {
		return fmt.Errorf("%w: kind %q", ErrInvalidCondition, k)
	}
	return nil
}

// Condition is what a check found that needs the owner: its kind, its
// subject, unique within the kind, and a short detail, such as the
// difference found. A changed detail of a standing condition opens its item
// again (Observe).
type Condition struct {
	Kind    Kind
	Subject string
	Detail  string
	// Count is how many things the condition is about, for one that only
	// matters more when there are more of them: while its item is
	// acknowledged, a count that isn't larger changes nothing (Observe).
	// The detail then starts with it, such as "5 instruments ...", which is
	// where the item keeps the count it was acknowledged at. Zero for a
	// condition whose every change matters.
	Count int
	// Part is how many of Count matter more, so an acknowledged item opens again for
	// more of them too. The detail then has it as the first number in parentheses, such as "5
	// instruments (2 held or targeted) ...".
	Part int
	// Loading says that nothing is wrong yet: data the condition misses is
	// still loading, and it clears by itself once that is done.
	Loading bool
}

// Validate reports whether c has a valid kind, a subject of at most
// MaxSubjectLen bytes and a detail of at most MaxDetailLen, which starts with
// its count when it has one.
func (c *Condition) Validate() error {
	if err := c.Kind.Validate(); err != nil {
		return err
	}
	switch {
	case c.Subject == "", len(c.Subject) > MaxSubjectLen:
		return fmt.Errorf("%w: %s: subject must have 1 to %d bytes", ErrInvalidCondition, c.Kind, MaxSubjectLen)
	case len(c.Detail) > MaxDetailLen:
		return fmt.Errorf("%w: %s: detail must have at most %d bytes", ErrInvalidCondition, c.Kind, MaxDetailLen)
	case (c.Count != 0 || c.Part != 0) && !c.startsWithCount():
		return fmt.Errorf("%w: %s: the detail must start with the count %d", ErrInvalidCondition, c.Kind, c.Count)
	}
	return nil
}

// startsWithCount reports whether c's detail starts with its count, a
// positive one, and has its part, if any.
func (c *Condition) startsWithCount() bool {
	n, ok := leadingCount(c.Detail)
	return ok && c.Count > 0 && n == c.Count && c.Part >= 0 && c.Part <= c.Count && partOf(c.Detail) == c.Part
}

// noMoreThan reports whether c counts something and counts no more of it
// than detail, an earlier detail of it, starts with, and no more of its part.
func (c *Condition) noMoreThan(detail string) bool {
	n, ok := leadingCount(detail)
	return c.Count > 0 && ok && c.Count <= n && c.Part <= partOf(detail)
}

// says reports whether cur says what c does: its detail, and whether data is
// still loading.
func (c *Condition) says(cur Change) bool { return c.Detail == cur.Detail && c.Loading == cur.Loading }

// alreadyIn reports whether cur, an item's current change, says all c would:
// its detail is c's, the owner acknowledged it with no smaller a count, or acknowledged that
// the data is missing and it is now loading, which is no worse.
func (c *Condition) alreadyIn(cur Change) bool {
	return c.says(cur) || (cur.State == StateAcknowledged && (c.noMoreThan(cur.Detail) || (c.Loading && !cur.Loading)))
}

// leadingCount reads the count a detail starts with, "5" of "5 instruments".
func leadingCount(detail string) (int, bool) {
	first, _, _ := strings.Cut(detail, " ")
	n, err := strconv.Atoi(first)
	return n, err == nil
}

// partOf reads the part of its count a detail names in parentheses, "2" of "5 instruments
// (2 held or targeted)", 0 for none.
func partOf(detail string) int {
	_, rest, _ := strings.Cut(detail, "(")
	n, ok := leadingCount(rest)
	if !ok {
		return 0
	}
	return n
}

// State is where an item stands.
type State int

// The states. The zero state is not a state.
const (
	// StateOpen means the item needs the owner.
	StateOpen State = iota + 1
	// StateAcknowledged means the owner has seen it and its condition
	// still stands.
	StateAcknowledged
	// StateResolved means its condition cleared, or the owner resolved it.
	StateResolved
)

// String returns "open", "acknowledged" or "resolved", or a placeholder for
// an invalid state.
func (s State) String() string {
	switch s {
	case StateOpen:
		return "open"
	case StateAcknowledged:
		return "acknowledged"
	case StateResolved:
		return "resolved"
	}
	return fmt.Sprintf("State(%d)", int(s))
}

// Reason says why an item changed.
type Reason int

// The reasons. The zero reason is not a reason.
const (
	// ReasonRaised: a check found a new condition.
	ReasonRaised Reason = iota + 1
	// ReasonChanged: the condition stands with another detail.
	ReasonChanged
	// ReasonReopened: a cleared condition came back.
	ReasonReopened
	// ReasonCleared: the check no longer finds the condition.
	ReasonCleared
	// ReasonAcknowledged: the owner acknowledged the item.
	ReasonAcknowledged
	// ReasonResolved: the owner resolved the item.
	ReasonResolved
)

// String returns the reason's name, such as "raised", or a placeholder for
// an invalid reason.
func (r Reason) String() string {
	switch r {
	case ReasonRaised:
		return "raised"
	case ReasonChanged:
		return "changed"
	case ReasonReopened:
		return "reopened"
	case ReasonCleared:
		return "cleared"
	case ReasonAcknowledged:
		return "acknowledged"
	case ReasonResolved:
		return "resolved"
	}
	return fmt.Sprintf("Reason(%d)", int(r))
}

// ByOwner reports whether r is the owner's action rather than a check's.
func (r Reason) ByOwner() bool { return r == ReasonAcknowledged || r == ReasonResolved }

// Change is one entry of an item's history: the state it moved to, why,
// the condition's detail then, and when. Seq numbers an item's changes
// from 1.
type Change struct {
	Seq    int
	State  State
	Reason Reason
	Detail string
	// Loading is the condition's then (Condition.Loading).
	Loading bool
	At      time.Time
}

// Item is an attention item with its history, oldest change first. ID is
// the store's; zero for an item not stored yet.
type Item struct {
	ID      int64
	Kind    Kind
	Subject string
	Changes []Change
}

// Current returns the item's latest change; the zero Change when it has
// none.
func (it *Item) Current() Change {
	if len(it.Changes) == 0 {
		return Change{}
	}
	return it.Changes[len(it.Changes)-1]
}

// State returns the item's current state.
func (it *Item) State() State { return it.Current().State }

// next returns the change after the item's current one, saying the same of
// its condition.
func (it *Item) next(state State, reason Reason, at time.Time) Change {
	cur := it.Current()
	return Change{Seq: cur.Seq + 1, State: state, Reason: reason, Detail: cur.Detail, Loading: cur.Loading, At: at}
}

// opened returns the change that opens the item, or opens it again, with what
// cond says.
func (it *Item) opened(reason Reason, cond *Condition, at time.Time) Change {
	return Change{Seq: it.Current().Seq + 1, State: StateOpen, Reason: reason, Detail: cond.Detail, Loading: cond.Loading, At: at}
}
