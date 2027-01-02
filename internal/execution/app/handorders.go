package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// The orders that the owner places by hand at an institution OpenFief has no trading
// connection to, and the import's transactions that are their fills (D-291).

var (
	// ErrPlacedDay reports an order marked as placed on a day before its agent sent it, or on
	// one still to come.
	ErrPlacedDay = errors.New("the order can't have been placed on that day")
	// ErrPlacedAlready reports an order marked as placed on another day than before, which
	// HandOrders.CorrectDay is for.
	ErrPlacedAlready = errors.New("the order is marked as placed on another day")
	// ErrNotByHand reports an intent with no order to place or to cancel by hand: its account has
	// a trading connection, it doesn't wait for the owner, or it is over.
	ErrNotByHand = errors.New("the intent has no such order placed by hand")
	// ErrMatched reports a cancel, or a day, for an order that a transaction is matched to: it
	// is filled.
	ErrMatched = errors.New("a transaction of the import is the order's fill already")
	// ErrNotHeld reports an answer for a transaction that isn't held for the intent any more:
	// it is another order's fill, or the import lost it.
	ErrNotHeld = errors.New("the transaction isn't held for the intent")
	// ErrRestUntold reports a yes to a transaction as lost fills and more of the order
	// (execution.HeldMerged) of which nobody can tell what the units beyond them cost, or their
	// fee: it cost no more than the lost ones, or its fee is in another currency than theirs.
	ErrRestUntold error = &kernel.RefusalError{
		Text:   "what the transaction has besides the lost fills can't be told",
		Public: "Some of this transaction's units are booked already, and OpenFief can't tell what the others cost or their fee. Nothing was booked. You can cancel what is left of the order: the fief then keeps what is booked, and this transaction counts as your own trade.",
	}
	// ErrHeldForOwner reports an intent that its agent or its expiry can't end, since a
	// transaction is held for it until the owner has answered.
	ErrHeldForOwner = errors.New("a transaction may be the intent's order, and the owner hasn't answered yet")
)

// Imports tells what an account's import has; the ledger implements it. It is read in the
// transaction that ctx carries, so its store must join that one: each change of an account's
// matches would need a second connection otherwise, and could see an older import.
type Imports interface {
	// CurrentTransactions returns the account's transactions as they are now.
	CurrentTransactions(ctx context.Context, account ledger.AccountID) ([]ledger.Transaction, error)
	// LatestRecord returns the day of the latest transaction or balance assertion that an import
	// brought for the account, zero when it has none. What the owner entered doesn't count.
	LatestRecord(ctx context.Context, account ledger.AccountID) (kernel.Date, error)
}

// PlacedByHand is the owner's word that they placed an intent's order at the institution on a
// day.
type PlacedByHand struct {
	Intent  execution.IntentID
	Fief    fiefs.ID
	Account ledger.AccountID
	On      kernel.Date
	Session fiefsapp.OwnerSessionID
	// Marked is when they said so, and Sent when the agent sent the intent.
	Marked, Sent time.Time
}

// HandFill is a transaction matched to an order, whole or as one of its parts, and Import all that the import said of it then:
// its fill is booked from that, whatever became of the import since.
type HandFill struct {
	execution.HandMatch

	Import execution.ImportedTrade
}

// HandNote is what was noted last of an order and a transaction, for which kind of event.
type HandNote struct {
	execution.HandMatch

	// Kind is one of the kinds of event that need the owner's attention.
	Kind fiefsapp.EventKind
	// Says is why the transaction is held, empty once it isn't any more; the day of an order
	// whose transaction is missing, with the units left; and what the import says of one that changed, empty for one
	// it lost.
	Says string
}

// HandAnswer is the owner's answer to whether a held transaction is an intent's order.
type HandAnswer struct {
	execution.HandMatch

	Account ledger.AccountID
	Is      bool
	// Lost says that the question was whether it is a fill that the import had lost, by itself or
	// with more of the order (execution.HeldLost, execution.HeldMerged). A no then says nothing
	// of whether it is another part of the order.
	Lost bool
	// InsteadOf are the lost transactions, fills of the intent, that this one is under another
	// name, by itself or with more of the order. For a no to that they are all that were lost by
	// then, and none for a no from before it named them, which is one to all. Any other answer has
	// none.
	InsteadOf []fiefs.FillID
	Session   fiefsapp.OwnerSessionID
	At        time.Time
}

// HandStore keeps the orders placed by hand and what is matched to them. Its methods join the
// transaction ctx carries.
type HandStore interface {
	// LockByHand lets one change of the account's matches go on at a time, until the
	// transaction ends. It comes before any fief is locked.
	LockByHand(ctx context.Context, account ledger.AccountID) error
	// KeepPlaced stores the owner's word, once for an intent.
	KeepPlaced(ctx context.Context, p *PlacedByHand) error
	// KeepDay stores another day of an order the owner marked, on which it stands from then on.
	KeepDay(ctx context.Context, p *PlacedByHand, at time.Time) error
	// PlacedOn returns the account's orders the owner marked, the first marked first, each on
	// the last day they said.
	PlacedOn(ctx context.Context, account ledger.AccountID) ([]PlacedByHand, error)
	// KeepHandFill stores the match, once for the transaction. Those of an intent's parts are
	// stored in one transaction.
	KeepHandFill(ctx context.Context, account ledger.AccountID, f *HandFill, at time.Time) error
	// HandFills returns the account's matches.
	HandFills(ctx context.Context, account ledger.AccountID) ([]HandFill, error)
	// KeepHandAnswer stores the owner's answer, once for the transaction and the intent, and
	// again after each that it isn't a lost one.
	KeepHandAnswer(ctx context.Context, a *HandAnswer) error
	// HandAnswers returns the owner's answers for the account.
	HandAnswers(ctx context.Context, account ledger.AccountID) ([]HandAnswer, error)
	// KeepNote notes something of an order and a transaction.
	KeepNote(ctx context.Context, account ledger.AccountID, n *HandNote, at time.Time) error
	// HandNotes returns the last note of each kind for each order and transaction.
	HandNotes(ctx context.Context, account ledger.AccountID) ([]HandNote, error)
}

// The kinds of event that need the owner's attention.
const (
	// eventHeld: a transaction may be an intent's order, or a part of it. Is it?
	eventHeld = fiefsapp.KindByHandHeld
	// eventMissing: the import has gone past the days in which a marked order's transaction
	// would be, and has none. One for each transaction that may be a part of it, which it names,
	// or one that names none.
	eventMissing = fiefsapp.KindByHandMissing
	// eventImportChanged: the import says something else of a transaction than when it was
	// matched, or has lost it.
	eventImportChanged = fiefsapp.KindByHandImportChanged
	// eventNotTheOrder: the owner answered that a held transaction isn't the intent's.
	eventNotTheOrder = fiefsapp.KindByHandNotTheOrder
	// eventTheOrder: the owner answered that one is, of an order marked before, and eventLate of
	// an intent that had ended.
	eventTheOrder = fiefsapp.KindByHandTheOrder
	eventLate     = fiefsapp.KindByHandTheOrderLate
	// eventDayCorrected: the owner said another day on which they placed the order.
	eventDayCorrected = fiefsapp.KindByHandDayCorrected
)

// HandOrders are the use cases of the orders that the owner places by hand (D-291). The owner
// marks one as placed, and the transaction of the import that fits it is its fill.
//
// Nothing here compares the account with an institution: it has no trading connection. Whether
// the owner's own trades leave a fief short isn't checked for such an account.
//
// Only the owner's pages and what runs after an import may reach these use cases, never an
// agent: Match and Fitting check no caller, and tell of the account's transactions.
type HandOrders struct {
	ledger   *BudgetLedger
	store    HandStore
	accounts FiefAccounts
	imports  Imports
}

// NewHandOrders returns the use cases over l and its store, which stores must join the
// transactions of.
func NewHandOrders(l *BudgetLedger, store HandStore, accounts FiefAccounts, imports Imports) *HandOrders {
	return &HandOrders{ledger: l, store: store, accounts: accounts, imports: imports}
}

// Matched is what a run over an account's import found.
type Matched struct {
	// Fills are the transactions matched since the run before.
	Fills []execution.HandMatch
	// Held are all those that wait for the owner's answer now.
	Held []execution.HeldTrade
	// Missing are the marked orders whose transaction should be there by now.
	Missing []MissingTrade
	// Changed are the fills of which the import says something else by now.
	Changed []execution.HandMatch
}

// MissingTrade is a marked order whose transaction should be in the import by now, and the held
// transactions that may be parts of it.
type MissingTrade struct {
	Intent execution.IntentID
	Parts  []fiefs.FillID
}

// MarkPlaced records that the owner placed the order of a waiting intent at the institution on
// the day on. The intent is routed, keeps its reservation until its transaction is imported or
// the owner cancels it, however long that takes, and no suspension or kill releases it. A
// transaction imported before fits as well as a later one (Fitting shows it first), and is
// matched at once.
//
// The same again changes nothing. It fails with ErrPlacedDay for a day the order can't have
// been placed on, with ErrPlacedAlready for another day than before, with ErrNotByHand for an
// intent of an account with a trading connection, and with fiefs.ErrOwnerNeeded without the
// owner's session. An error of the matching leaves the order marked, and the next run matches it.
// CorrectDay changes the day.
func (h *HandOrders) MarkPlaced(ctx context.Context, id execution.IntentID, on kernel.Date, session fiefsapp.OwnerSessionID) (Matched, error) {
	return h.onWord(ctx, "marking an order as placed", id, session, func(ctx context.Context, account ledger.AccountID) error {
		return h.mark(ctx, &PlacedByHand{Intent: id, Account: account, On: on, Session: session}, h.ledger.placeByHand)
	})
}

// CorrectDay records that the owner placed a marked order on the day on, and not on the one they
// said before. Its transaction is then looked for by that day. The same day again changes
// nothing. It fails with ErrMatched once a transaction is matched, with ErrNotByHand for an
// intent that isn't marked or is over, with ErrPlacedDay for a day the order can't have been
// placed on, and with fiefs.ErrOwnerNeeded without the owner's session.
func (h *HandOrders) CorrectDay(ctx context.Context, id execution.IntentID, on kernel.Date, session fiefsapp.OwnerSessionID) (Matched, error) {
	return h.onWord(ctx, "correcting the day of an order", id, session, func(ctx context.Context, account ledger.AccountID) error {
		return h.correct(ctx, &PlacedByHand{Intent: id, Account: account, On: on, Session: session})
	})
}

// Fits is what the import has for an order the owner is about to mark as placed.
type Fits struct {
	// Fills would be its fill, several for one filled in parts.
	Fills []execution.ImportedTrade
	// Held are the transactions that would be held for it, with every other intent that each is
	// held for too: the questions the owner would have to answer.
	Held []execution.HeldTrade
}

// Fitting returns what would fit the intent if the owner marked it as placed on the day on, and
// nothing when the import has nothing yet.
func (h *HandOrders) Fitting(ctx context.Context, id execution.IntentID, on kernel.Date) (Fits, error) {
	account, err := h.accountOf(ctx, id)
	if err != nil {
		return Fits{}, fmt.Errorf("looking for the order's transaction: %w", err)
	}
	var found Fits
	err = h.locked(ctx, account, func(ctx context.Context) error {
		b, failed := h.read(ctx, account)
		if failed != nil {
			return failed
		}
		at, failed := h.ledger.now(ctx)
		if failed != nil {
			return failed
		}
		b.placed(id, on, at)
		found = b.fitting(id)
		return nil
	})
	if err != nil {
		return Fits{}, fmt.Errorf("looking for the order's transaction: %w", err)
	}
	return found, nil
}

// Answer records whether the held transaction is the intent's order (Matched.Held). If it isn't,
// it is never matched to that intent, and is the owner's own trade once it is held for none.
//
// If it is, it is the intent's fill, whatever its price and units. One of fewer units than the
// order is a partial fill, and the order waits on for the rest. One of more units, or past the
// limit, suspends the fief for the breach, and one in another currency is kept, as any the
// fief's books can't take. An intent that waited is marked as placed on its day. One that ended before the owner answered, by a suspension or a kill, takes
// the fill all the same, with the breach of a fill that has no reservation. One held as a
// transaction the import had lost (execution.HeldLost) is that one from then on, and no second
// fill.
//
// One held as the lost fills and more of the order in one (execution.HeldMerged) is both: a fill
// is booked for what the transaction has besides the lost ones. A no to either says only that it
// isn't the ones lost by then, so it may be matched or held next as a part of what is left. A yes fails
// with ErrRestUntold, and books and keeps nothing, where what it has besides them can't be told.
// One with some of the lost units and new ones, but no more units than were lost, is a yes too:
// the order then has the right units, at what was booked for them.
//
// why is what the owner was asked (Matched.Held). It fails with ErrNotHeld once the transaction
// isn't held for the intent for that reason any more, but the same answer again changes nothing.
func (h *HandOrders) Answer(ctx context.Context, m execution.HandMatch, why execution.HeldWhy, is bool, session fiefsapp.OwnerSessionID) (Matched, error) {
	return h.onWord(ctx, "answering for a transaction", m.Intent, session, func(ctx context.Context, account ledger.AccountID) error {
		return h.answered(ctx, &HandAnswer{HandMatch: m, Account: account, Is: is, Lost: ofLost(why), Session: session}, why)
	})
}

// ofLost says whether a transaction held for the reason why may be fills that the import lost.
func ofLost(why execution.HeldWhy) bool {
	return why == execution.HeldLost || why == execution.HeldMerged
}

// Cancel ends an order the owner marked as placed, or what is left of one filled in parts, on their
// word that it won't be filled further, and releases what is still reserved for it. A transaction imported later is
// then their own trade, which the caller warns them of, and so is one held for the order. It fails
// with ErrMatched for one that is filled, or while a part of it isn't booked, after booking what a run before couldn't, and
// with ErrNotByHand for an intent that isn't marked: one that waits is denied
// (BudgetLedger.Deny). One whose fill is kept can be cancelled once the owner answered that the
// fill isn't the fief's, and fails with ErrFillKept before. Of an order filled in parts, those
// booked stay booked.
func (h *HandOrders) Cancel(ctx context.Context, id execution.IntentID, session fiefsapp.OwnerSessionID) error {
	if _, err := session.Actor(); err != nil {
		return fmt.Errorf("cancelling an order placed by hand: %w", err)
	}
	account, err := h.accountOf(ctx, id)
	if err != nil {
		return fmt.Errorf("cancelling an order placed by hand: %w", err)
	}
	err = h.locked(ctx, account, func(ctx context.Context) error {
		if refused := h.unfilled(ctx, account, id); refused != nil {
			return refused
		}
		return h.ledger.cancelByHand(ctx, id, session)
	})
	if errors.Is(err, ErrMatched) {
		// Its reservation goes with its fill, so the order isn't stuck for want of an import.
		_, booking := h.Match(ctx, account)
		err = errors.Join(err, booking)
	}
	if err != nil {
		return fmt.Errorf("cancelling an order placed by hand: %w", err)
	}
	return nil
}

// Match matches the account's import to its orders placed by hand, books the fills and tells
// the owner what needs them, each once. The caller runs it after every import, and after a
// failure again: a match is stored before its fill is booked, so a crash in between, an import
// undone or repeated, and two runs at once leave each transaction with one fill at the most.
//
// A match stays whatever the import says later: the owner is told that it changed, and nothing
// is matched again.
func (h *HandOrders) Match(ctx context.Context, account ledger.AccountID) (Matched, error) {
	var (
		out Matched
		b   *handBook
	)
	err := h.locked(ctx, account, func(ctx context.Context) error {
		var err error
		if b, err = h.read(ctx, account); err != nil {
			return err
		}
		out, err = h.settle(ctx, b)
		return err
	})
	if err != nil {
		return Matched{}, fmt.Errorf("matching an import to the orders placed by hand: %w", err)
	}
	var failed []error
	for i := range b.fills {
		if err := h.fill(ctx, b, &b.fills[i]); err != nil {
			failed = append(failed, fmt.Errorf("booking an imported fill: %w", err))
		}
	}
	return out, errors.Join(failed...)
}

// onWord does what the owner said of the intent, in one transaction, and matches the account
// after it. An error of the matching leaves what they said, and the next run matches it.
func (h *HandOrders) onWord(
	ctx context.Context, doing string, id execution.IntentID, session fiefsapp.OwnerSessionID, do func(context.Context, ledger.AccountID) error,
) (Matched, error) {
	if _, err := session.Actor(); err != nil {
		return Matched{}, fmt.Errorf("%s: %w", doing, err)
	}
	account, err := h.accountOf(ctx, id)
	if err != nil {
		return Matched{}, fmt.Errorf("%s: %w", doing, err)
	}
	if err = h.locked(ctx, account, func(ctx context.Context) error { return do(ctx, account) }); err != nil {
		return Matched{}, fmt.Errorf("%s: %w", doing, err)
	}
	return h.Match(ctx, account)
}

// correct is CorrectDay in the transaction ctx carries.
func (h *HandOrders) correct(ctx context.Context, p *PlacedByHand) error {
	b, err := h.read(ctx, p.Account)
	if err != nil {
		return err
	}
	if b.filled(p.Intent) {
		return ErrMatched
	}
	i := slices.IndexFunc(b.open, func(o execution.HandOrder) bool { return o.Intent == p.Intent && !o.Placed.IsZero() })
	if i < 0 {
		return ErrNotByHand
	}
	if b.open[i].Placed == p.On {
		return nil
	}
	at, err := h.ledger.now(ctx)
	if err != nil {
		return err
	}
	today, err := dayOf(at)
	if err != nil {
		return err
	}
	if !b.open[i].CanBePlacedOn(p.On, today) {
		return ErrPlacedDay
	}
	if err := h.store.KeepDay(ctx, p, at); err != nil {
		return fmt.Errorf("keeping the day: %w", err)
	}
	return h.publish(ctx, eventDayCorrected, &execution.HandMatch{Intent: p.Intent}, p.Session, at)
}

// unfilled fails with ErrMatched when the transactions matched to the intent are all of its order, or
// one of them is still to be booked, unless the fief's books didn't take one of them and the others
// are booked. The owner then says that it isn't the fief's (BudgetLedger.NotTheFiefs),
// before the order can end without it.
func (h *HandOrders) unfilled(ctx context.Context, account ledger.AccountID, id execution.IntentID) error {
	fills, err := h.store.HandFills(ctx, account)
	if err != nil {
		return fmt.Errorf("reading the matches: %w", err)
	}
	fills = slices.DeleteFunc(fills, func(f HandFill) bool { return f.Intent != id })
	if len(fills) == 0 {
		return nil
	}
	p, err := h.ledger.store.Intent(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the intent: %w", err)
	}
	anyKept := false
	for i := range fills {
		if p.booked(fills[i].Trade) {
			continue
		}
		kept, err := h.ledger.store.KeptReports(ctx, account, fills[i].Trade)
		if err != nil {
			return fmt.Errorf("reading the kept fill: %w", err)
		}
		if len(kept) == 0 {
			return ErrMatched // It is still to be booked.
		}
		anyKept = true
	}
	if !anyKept && left(fills, &p.Intent).Sign() <= 0 {
		return ErrMatched
	}
	return nil
}

// booked says whether the order has the fill.
func (p *Placed) booked(id fiefs.FillID) bool {
	return p.Order != nil && slices.ContainsFunc(p.Order.Fills, func(f execution.Fill) bool { return f.ID == id })
}

// answered is Answer in the transaction ctx carries.
func (h *HandOrders) answered(ctx context.Context, a *HandAnswer, why execution.HeldWhy) error {
	b, err := h.read(ctx, a.Account)
	if err != nil {
		return err
	}
	held := b.match().Held
	i := slices.IndexFunc(held, func(t execution.HeldTrade) bool { return t.HandMatch == a.HandMatch && t.Why == why })
	if i < 0 {
		if b.answered(&a.HandMatch, a.Is, a.Lost) {
			return nil
		}
		return ErrNotHeld
	}
	return h.take(ctx, b, a, why)
}

// take keeps the owner's answer for a transaction held for the reason why, and does what it says.
func (h *HandOrders) take(ctx context.Context, b *handBook, a *HandAnswer, why execution.HeldWhy) error {
	var err error
	if a.At, err = h.ledger.now(ctx); err != nil {
		return err
	}
	if ofLost(why) {
		a.InsteadOf = b.about(a)
	}
	if err := h.store.KeepHandAnswer(ctx, a); err != nil {
		return fmt.Errorf("keeping the answer: %w", err)
	}
	if !a.Is {
		// Noted here, so that the same question about a fill lost later is news.
		if err := h.note(ctx, b, &HandNote{HandMatch: a.HandMatch, Kind: eventHeld}, a.At); err != nil {
			return err
		}
		return h.publish(ctx, eventNotTheOrder, &a.HandMatch, a.Session, a.At)
	}
	return h.accept(ctx, b, a, why)
}

// accept makes the held transaction of a the fill of its intent, in the transaction ctx carries.
func (h *HandOrders) accept(ctx context.Context, b *handBook, a *HandAnswer, why execution.HeldWhy) error {
	if why == execution.HeldLost {
		return h.publish(ctx, eventTheOrder, &a.HandMatch, a.Session, a.At)
	}
	t, ok := b.bookable(&a.HandMatch, why)
	if !ok {
		return ErrRestUntold
	}
	event := eventTheOrder
	ended := b.ended(a.Intent)
	if ended {
		event = eventLate
	}
	// One that ended and has a part already was marked with it.
	if b.waits(a.Intent) && !b.filled(a.Intent) {
		route := h.ledger.placedAfterAll
		if !ended {
			// The event of an intent that waited is that it is routed.
			route, event = h.ledger.placeByHand, ""
		}
		if err := h.mark(ctx, &PlacedByHand{Intent: a.Intent, Account: a.Account, On: t.Date, Session: a.Session}, route); err != nil {
			return err
		}
	}
	if err := h.claim(ctx, a.Account, &a.HandMatch, t, a.At); err != nil || event == "" {
		return err
	}
	return h.publish(ctx, event, &a.HandMatch, a.Session, a.At)
}

// settle stores the new matches of b and what the owner is told, in the transaction ctx carries.
func (h *HandOrders) settle(ctx context.Context, b *handBook) (Matched, error) {
	at, err := h.ledger.now(ctx)
	if err != nil {
		return Matched{}, err
	}
	out, err := h.changed(ctx, b, at)
	if err != nil {
		return Matched{}, err
	}
	found := b.match()
	out.Fills, out.Held = found.Fills, found.Held
	for i := range found.Fills {
		m := &found.Fills[i]
		t := b.trades[m.Trade]
		if failed := h.claim(ctx, b.account, m, t, at); failed != nil {
			return Matched{}, failed
		}
		b.fills = append(b.fills, HandFill{HandMatch: *m, Import: *t})
	}
	if failed := h.holds(ctx, b, found.Held, at); failed != nil {
		return Matched{}, failed
	}
	out.Missing, err = h.missing(ctx, b, &found, at)
	return out, err
}

// holds tells the owner of the held transactions, and notes those that aren't held any more, so
// that nothing keeps their intents from ending.
func (h *HandOrders) holds(ctx context.Context, b *handBook, held []execution.HeldTrade, at time.Time) error {
	for i := range held {
		if err := h.tell(ctx, b, &HandNote{HandMatch: held[i].HandMatch, Kind: eventHeld, Says: string(held[i].Why)}, at); err != nil {
			return err
		}
	}
	for key, says := range b.notes {
		if key.kind != eventHeld || says == "" || slices.ContainsFunc(held, func(t execution.HeldTrade) bool { return t.HandMatch == key.match }) {
			continue
		}
		if err := h.note(ctx, b, &HandNote{HandMatch: key.match, Kind: eventHeld}, at); err != nil {
			return err
		}
	}
	return nil
}

// missing tells the owner of the marked orders whose transaction should be in the import by now,
// or the rest of it, with those held that may be parts of one. found is what this run matched.
func (h *HandOrders) missing(ctx context.Context, b *handBook, found *execution.HandMatches, at time.Time) ([]MissingTrade, error) {
	var out []MissingTrade
	for i := range b.open {
		o := &b.open[i]
		if !o.Missing(b.latest) || slices.ContainsFunc(found.Fills, func(m execution.HandMatch) bool { return m.Intent == o.Intent }) {
			continue
		}
		gone := MissingTrade{Intent: o.Intent, Parts: partsOf(o.Intent, found.Held)}
		out = append(out, gone)
		named := gone.Parts
		if len(named) == 0 {
			named = []fiefs.FillID{""}
		}
		for _, id := range named {
			n := &HandNote{HandMatch: execution.HandMatch{Intent: o.Intent, Trade: id}, Kind: eventMissing, Says: missingSays(o.Placed, o.Quantity)}
			if err := h.tell(ctx, b, n, at); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// missingSays is the note of an order placed on a day with units left that no transaction is
// matched to. The fief's page finds it by both (postgres.Store.MissingTransactions).
func missingSays(placed kernel.Date, units kernel.Quantity) string {
	return placed.String() + ", " + units.String() + " left"
}

// partsOf returns those of the held transactions that may be parts of the intent's order.
func partsOf(id execution.IntentID, held []execution.HeldTrade) []fiefs.FillID {
	var out []fiefs.FillID
	for i := range held {
		if held[i].Intent == id && held[i].Why == execution.HeldPart {
			out = append(out, held[i].Trade)
		}
	}
	return out
}

// changed tells the owner of the fills matched before that the import says something else of now,
// each time it does.
func (h *HandOrders) changed(ctx context.Context, b *handBook, at time.Time) (Matched, error) {
	var out Matched
	for i := range b.fills {
		f := &b.fills[i]
		n := &HandNote{HandMatch: f.HandMatch, Kind: eventImportChanged, Says: b.says(f)}
		if f.asMatched(b.fills, b.answers, b.trades) {
			// It is as it was matched. If it changes the same way again, that is news.
			if _, told := b.notes[noteKey{n.Kind, n.HandMatch}]; told {
				if err := h.note(ctx, b, n, at); err != nil {
					return Matched{}, err
				}
			}
			continue
		}
		out.Changed = append(out.Changed, f.HandMatch)
		if err := h.tell(ctx, b, n, at); err != nil {
			return Matched{}, err
		}
	}
	return out, nil
}

// tell tells the owner what n says, unless that is what they were told last.
func (h *HandOrders) tell(ctx context.Context, b *handBook, n *HandNote, at time.Time) error {
	if says, told := b.notes[noteKey{n.Kind, n.HandMatch}]; told && says == n.Says {
		return nil
	}
	if err := h.note(ctx, b, n, at); err != nil {
		return err
	}
	return h.publish(ctx, n.Kind, &n.HandMatch, "", at)
}

// note notes what n says, unless that is what was noted last.
func (h *HandOrders) note(ctx context.Context, b *handBook, n *HandNote, at time.Time) error {
	key := noteKey{n.Kind, n.HandMatch}
	if says, told := b.notes[key]; told && says == n.Says {
		return nil
	}
	if err := h.store.KeepNote(ctx, b.account, n, at); err != nil {
		return fmt.Errorf("noting what the owner is told: %w", err)
	}
	b.notes[key] = n.Says
	return nil
}

// publish puts an event of m in the outbox.
func (h *HandOrders) publish(ctx context.Context, kind fiefsapp.EventKind, m *execution.HandMatch, session fiefsapp.OwnerSessionID, at time.Time) error {
	fief, err := h.ledger.store.Fief(ctx, m.Intent)
	if err != nil {
		return fmt.Errorf("finding the intent: %w", err)
	}
	return h.ledger.publish(ctx, []fiefsapp.Event{{Kind: kind, Fief: fief, Intent: string(m.Intent), Fill: m.Trade, Session: session, At: at}})
}

// claim stores that t is the fill of m's intent.
func (h *HandOrders) claim(ctx context.Context, account ledger.AccountID, m *execution.HandMatch, t *execution.ImportedTrade, at time.Time) error {
	if err := h.store.KeepHandFill(ctx, account, &HandFill{HandMatch: *m, Import: *t}, at); err != nil {
		return fmt.Errorf("keeping the match: %w", err)
	}
	return nil
}

// fill books the matched transaction f to its intent and settles the order, unless that is done.
func (h *HandOrders) fill(ctx context.Context, b *handBook, f *HandFill) error {
	p, err := h.booked(ctx, b, f)
	// A fill that no fief takes is kept, and the order has none. One of an intent that had ended
	// leaves its order cancelled.
	if err != nil || !p.settles() {
		return err
	}
	_, err = h.ledger.Settle(ctx, f.Intent)
	if errors.Is(err, execution.ErrTransition) {
		// Another run may have settled it meanwhile.
		if now, unread := h.ledger.store.Intent(ctx, f.Intent); unread == nil && !now.settles() {
			return nil
		}
	}
	if err != nil {
		return fmt.Errorf("settling the order: %w", err)
	}
	return nil
}

// booked books the matched transaction f to its intent, unless that is done, and returns the
// intent with its order. It books what the import said when the two were matched, also when the
// import has lost the transaction since, under the intent's own instrument.
func (h *HandOrders) booked(ctx context.Context, b *handBook, f *HandFill) (Placed, error) {
	p, err := h.ledger.store.Intent(ctx, f.Intent)
	if err != nil {
		return Placed{}, fmt.Errorf("reading the intent: %w", err)
	}
	name := execution.BrokerOrderID(f.Trade)
	if p.Order != nil {
		// A done order takes no more, but for one placed late, which is over from the start.
		if p.booked(f.Trade) || (p.Order.Confirmed() && !p.placedLate()) {
			return p, nil
		}
		// It is another part of the order, which has the name of the first one booked.
		name = p.Order.BrokerID
	}
	said := f.Import.Fill()
	if _, err = h.ledger.Fill(ctx, f.Intent, &execution.Order{
		BrokerID: name, Account: b.account, Side: f.Import.Side, Instrument: p.Intent.Instrument,
	}, &said); err != nil {
		return Placed{}, err
	}
	if p, err = h.ledger.store.Intent(ctx, f.Intent); err != nil {
		return Placed{}, fmt.Errorf("reading the intent: %w", err)
	}
	return p, nil
}

// mark has route mark the intent of p as placed by hand and keeps the owner's word, in the
// transaction ctx carries.
func (h *HandOrders) mark(ctx context.Context, p *PlacedByHand, route func(context.Context, *PlacedByHand) (fiefs.ID, error)) error {
	before, err := h.store.PlacedOn(ctx, p.Account)
	if err != nil {
		return fmt.Errorf("reading the orders placed by hand: %w", err)
	}
	if i := slices.IndexFunc(before, func(o PlacedByHand) bool { return o.Intent == p.Intent }); i >= 0 {
		if before[i].On != p.On {
			return ErrPlacedAlready
		}
		return nil
	}
	if p.Marked, err = h.ledger.now(ctx); err != nil {
		return err
	}
	if p.Fief, err = route(ctx, p); err != nil {
		return err
	}
	if err := h.store.KeepPlaced(ctx, p); err != nil {
		return fmt.Errorf("keeping that the order is placed: %w", err)
	}
	return nil
}

// accountOf returns the account of the intent's fief.
func (h *HandOrders) accountOf(ctx context.Context, id execution.IntentID) (ledger.AccountID, error) {
	fief, err := h.ledger.store.Fief(ctx, id)
	if err != nil {
		return "", fmt.Errorf("finding the intent: %w", err)
	}
	account, _, err := h.accounts.Account(ctx, fief)
	if err != nil {
		return "", fmt.Errorf("finding the fief's account: %w", err)
	}
	return account, nil
}

// locked runs do in one transaction that no other change of the account's matches goes on beside.
func (h *HandOrders) locked(ctx context.Context, account ledger.AccountID, do func(context.Context) error) error {
	return h.ledger.fiefs.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the caller says what failed
		if err := h.store.LockByHand(ctx, account); err != nil {
			return fmt.Errorf("locking the account's orders placed by hand: %w", err)
		}
		return do(ctx)
	})
}
