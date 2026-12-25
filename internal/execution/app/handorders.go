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
	// ErrPlacedAlready reports an order marked as placed on another day than before.
	ErrPlacedAlready = errors.New("the order is marked as placed on another day")
	// ErrNotByHand reports an intent with no order to place or to cancel by hand: its account has
	// a trading connection, it doesn't wait for the owner, or it is over.
	ErrNotByHand = errors.New("the intent has no such order placed by hand")
	// ErrMatched reports a cancel, or a day, for an order that a transaction is matched to: it
	// is filled.
	ErrMatched = errors.New("a transaction of the import is the order's fill already")
	// ErrNotHeld reports an answer for a transaction that isn't held for the intent any more:
	// it is another order's fill, the import lost it, or the intent waits no more.
	ErrNotHeld = errors.New("the transaction isn't held for the intent")
)

// Imports tells what an account's import has; the ledger implements it. It is read in the
// transaction that ctx carries, so its store must join that one: each change of an account's
// matches would need a second connection otherwise, and could see an older import.
type Imports interface {
	// CurrentTransactions returns the account's transactions as they are now.
	CurrentTransactions(ctx context.Context, account ledger.AccountID) ([]ledger.Transaction, error)
	// LatestRecord returns the day of the account's latest transaction or balance assertion,
	// zero when it has none.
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
	// Marked is when they said so.
	Marked time.Time
}

// HandFill is a transaction matched to an order, and Says what the import said of it then.
type HandFill struct {
	execution.HandMatch

	Says string
}

// HandAnswer is the owner's answer to whether a held transaction is an intent's order.
type HandAnswer struct {
	execution.HandMatch

	Account ledger.AccountID
	Is      bool
	Session fiefsapp.OwnerSessionID
	At      time.Time
}

// HandStore keeps the orders placed by hand and what is matched to them. Its methods join the
// transaction ctx carries.
type HandStore interface {
	// LockByHand lets one change of the account's matches go on at a time, until the
	// transaction ends. It comes before any fief is locked.
	LockByHand(ctx context.Context, account ledger.AccountID) error
	// KeepPlaced stores the owner's word, once for an intent.
	KeepPlaced(ctx context.Context, p *PlacedByHand) error
	// PlacedOn returns the account's orders the owner marked, the first marked first.
	PlacedOn(ctx context.Context, account ledger.AccountID) ([]PlacedByHand, error)
	// KeepHandFill stores the match, once for the transaction and for the intent.
	KeepHandFill(ctx context.Context, account ledger.AccountID, f *HandFill, at time.Time) error
	// HandFills returns the account's matches.
	HandFills(ctx context.Context, account ledger.AccountID) ([]HandFill, error)
	// KeepHandAnswer stores the owner's answer, once for the transaction and the intent.
	KeepHandAnswer(ctx context.Context, a *HandAnswer) error
	// Denied returns the pairs on the account that the owner said don't belong together.
	Denied(ctx context.Context, account ledger.AccountID) ([]execution.HandMatch, error)
	// TellOnce notes that the owner is told of the pair what kind says, with what the import
	// says by now for one that changed, and says whether they weren't before.
	TellOnce(ctx context.Context, account ledger.AccountID, kind string, m *execution.HandMatch, says string, at time.Time) (bool, error)
}

// The kinds of event that need the owner's attention.
const (
	// eventHeld: a transaction fits an intent that still waits. Is it that order?
	eventHeld = "by_hand.held"
	// eventMissing: the import has gone past the days in which a marked order's transaction
	// would be, and has none.
	eventMissing = "by_hand.missing"
	// eventImportChanged: the import says something else of a transaction than when it was
	// matched, or has lost it.
	eventImportChanged = "by_hand.import_changed"
	// eventNotTheOrder: the owner answered that a held transaction is their own trade.
	eventNotTheOrder = "by_hand.not_the_order"
)

// HandOrders are the use cases of the orders that the owner places by hand (D-291). The owner
// marks one as placed, and the transaction of the import that fits it is its fill.
//
// Nothing here compares the account with an institution: it has no trading connection. Whether
// the owner's own trades leave a fief short isn't checked for such an account.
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
	Held []execution.HandMatch
	// Missing are the marked orders whose transaction should be there by now.
	Missing []execution.IntentID
	// Changed are the fills of which the import says something else by now.
	Changed []execution.HandMatch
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
func (h *HandOrders) MarkPlaced(ctx context.Context, id execution.IntentID, on kernel.Date, session fiefsapp.OwnerSessionID) (Matched, error) {
	if _, err := session.Actor(); err != nil {
		return Matched{}, fmt.Errorf("marking an order as placed: %w", err)
	}
	account, err := h.accountOf(ctx, id)
	if err != nil {
		return Matched{}, fmt.Errorf("marking an order as placed: %w", err)
	}
	err = h.locked(ctx, account, func(ctx context.Context) error {
		return h.mark(ctx, &PlacedByHand{Intent: id, Account: account, On: on, Session: session})
	})
	if err != nil {
		return Matched{}, fmt.Errorf("marking an order as placed: %w", err)
	}
	return h.Match(ctx, account)
}

// Fitting returns the transaction that would be the fill of the intent if the owner marked it
// as placed on the day on, and false when the import has none yet.
func (h *HandOrders) Fitting(ctx context.Context, id execution.IntentID, on kernel.Date) (execution.ImportedTrade, bool, error) {
	account, err := h.accountOf(ctx, id)
	if err != nil {
		return execution.ImportedTrade{}, false, fmt.Errorf("looking for the order's transaction: %w", err)
	}
	var (
		found execution.ImportedTrade
		fits  bool
	)
	err = h.locked(ctx, account, func(ctx context.Context) error {
		b, failed := h.read(ctx, account)
		if failed != nil {
			return failed
		}
		at, failed := h.ledger.now(ctx)
		if failed != nil {
			return failed
		}
		for i := range b.open {
			if o := &b.open[i]; o.Intent == id && o.Placed.IsZero() {
				o.Placed, o.Marked = on, at
			}
		}
		m := execution.MatchByHand(b.open, b.free(), b.denied)
		if i := slices.IndexFunc(m.Fills, func(f execution.HandMatch) bool { return f.Intent == id }); i >= 0 {
			found, fits = *b.trades[m.Fills[i].Trade], true
		}
		return nil
	})
	if err != nil {
		return execution.ImportedTrade{}, false, fmt.Errorf("looking for the order's transaction: %w", err)
	}
	return found, fits, nil
}

// Answer records whether the held transaction is the intent's order (Matched.Held). If it is,
// the intent is marked as placed on the day of the transaction, which is its fill. If it isn't,
// the transaction is the owner's own trade, unless it is held for another intent too. It fails
// with ErrNotHeld once it isn't held for the intent any more, but the same answer again changes
// nothing.
func (h *HandOrders) Answer(ctx context.Context, m execution.HandMatch, is bool, session fiefsapp.OwnerSessionID) (Matched, error) {
	if _, err := session.Actor(); err != nil {
		return Matched{}, fmt.Errorf("answering for a transaction: %w", err)
	}
	account, err := h.accountOf(ctx, m.Intent)
	if err != nil {
		return Matched{}, fmt.Errorf("answering for a transaction: %w", err)
	}
	err = h.locked(ctx, account, func(ctx context.Context) error {
		return h.answered(ctx, &HandAnswer{HandMatch: m, Account: account, Is: is, Session: session})
	})
	if err != nil {
		return Matched{}, fmt.Errorf("answering for a transaction: %w", err)
	}
	return h.Match(ctx, account)
}

// Cancel ends an order the owner marked as placed that no transaction is matched to, on their
// word that it won't be filled, and releases its reservation. A transaction imported later is
// then their own trade, which the caller warns them of. It fails with ErrMatched for one that is
// filled, and with ErrNotByHand for an intent that isn't marked: one that waits is denied
// (BudgetLedger.Deny). One whose fill is kept can be cancelled once the owner answered that the
// fill isn't the fief's, and fails with ErrFillKept before.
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

// unfilled fails with ErrMatched when a transaction is matched to the intent, unless the fief's
// books didn't take it. The owner then says that it isn't the fief's (BudgetLedger.NotTheFiefs),
// before the order can end without it.
func (h *HandOrders) unfilled(ctx context.Context, account ledger.AccountID, id execution.IntentID) error {
	fills, err := h.store.HandFills(ctx, account)
	if err != nil {
		return fmt.Errorf("reading the matches: %w", err)
	}
	i := slices.IndexFunc(fills, func(f HandFill) bool { return f.Intent == id })
	if i < 0 {
		return nil
	}
	kept, err := h.ledger.store.KeptReports(ctx, account, fills[i].Trade)
	if err != nil {
		return fmt.Errorf("reading the kept fill: %w", err)
	}
	if len(kept) == 0 {
		return ErrMatched
	}
	return nil
}

// answered is Answer in the transaction ctx carries.
func (h *HandOrders) answered(ctx context.Context, a *HandAnswer) error {
	b, err := h.read(ctx, a.Account)
	if err != nil {
		return err
	}
	if !slices.Contains(b.match().Held, a.HandMatch) {
		before := slices.Contains(b.denied, a.HandMatch)
		if a.Is {
			before = slices.ContainsFunc(b.fills, func(f HandFill) bool { return f.HandMatch == a.HandMatch })
		}
		if before {
			return nil
		}
		return ErrNotHeld
	}
	if a.At, err = h.ledger.now(ctx); err != nil {
		return err
	}
	if err := h.store.KeepHandAnswer(ctx, a); err != nil {
		return fmt.Errorf("keeping the answer: %w", err)
	}
	if !a.Is {
		return h.publish(ctx, eventNotTheOrder, &a.HandMatch, a.Session, a.At)
	}
	t := b.trades[a.Trade]
	if err := h.mark(ctx, &PlacedByHand{Intent: a.Intent, Account: a.Account, On: t.Date, Session: a.Session}); err != nil {
		return err
	}
	return h.claim(ctx, a.Account, &a.HandMatch, t, a.At)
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
		b.fills = append(b.fills, HandFill{HandMatch: *m, Says: t.Says()})
	}
	for i := range found.Held {
		if failed := h.tell(ctx, b, eventHeld, &found.Held[i], "", at); failed != nil {
			return Matched{}, failed
		}
	}
	out.Missing, err = h.missing(ctx, b, at)
	return out, err
}

// missing tells the owner of the marked orders whose transaction should be in the import by now.
func (h *HandOrders) missing(ctx context.Context, b *handBook, at time.Time) ([]execution.IntentID, error) {
	var out []execution.IntentID
	for i := range b.open {
		o := &b.open[i]
		if !o.Missing(b.latest) || b.filled(o.Intent) {
			continue
		}
		out = append(out, o.Intent)
		if err := h.tell(ctx, b, eventMissing, &execution.HandMatch{Intent: o.Intent}, "", at); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// changed tells the owner of the fills matched before that the import says something else of now.
func (h *HandOrders) changed(ctx context.Context, b *handBook, at time.Time) (Matched, error) {
	var out Matched
	for i := range b.fills {
		f := &b.fills[i]
		says := ""
		if t, ok := b.trades[f.Trade]; ok {
			says = t.Says()
		}
		if says == f.Says {
			continue
		}
		out.Changed = append(out.Changed, f.HandMatch)
		if err := h.tell(ctx, b, eventImportChanged, &f.HandMatch, says, at); err != nil {
			return Matched{}, err
		}
	}
	return out, nil
}

// tell tells the owner of m what kind says, unless they were told.
func (h *HandOrders) tell(ctx context.Context, b *handBook, kind string, m *execution.HandMatch, says string, at time.Time) error {
	fresh, err := h.store.TellOnce(ctx, b.account, kind, m, says, at)
	if err != nil {
		return fmt.Errorf("noting what the owner is told: %w", err)
	}
	if !fresh {
		return nil
	}
	return h.publish(ctx, kind, m, "", at)
}

// publish puts an event of m in the outbox.
func (h *HandOrders) publish(ctx context.Context, kind string, m *execution.HandMatch, session fiefsapp.OwnerSessionID, at time.Time) error {
	fief, err := h.ledger.store.Fief(ctx, m.Intent)
	if err != nil {
		return fmt.Errorf("finding the intent: %w", err)
	}
	return h.ledger.publish(ctx, []fiefsapp.Event{{Kind: kind, Fief: fief, Intent: string(m.Intent), Fill: m.Trade, Session: session, At: at}})
}

// claim stores that t is the fill of m's intent.
func (h *HandOrders) claim(ctx context.Context, account ledger.AccountID, m *execution.HandMatch, t *execution.ImportedTrade, at time.Time) error {
	if err := h.store.KeepHandFill(ctx, account, &HandFill{HandMatch: *m, Says: t.Says()}, at); err != nil {
		return fmt.Errorf("keeping the match: %w", err)
	}
	return nil
}

// fill books the matched transaction f to its intent and settles the order, unless that is done.
func (h *HandOrders) fill(ctx context.Context, b *handBook, f *HandFill) error {
	p, err := h.booked(ctx, b, f)
	// A fill that no fief takes is kept, and the order has none.
	if err != nil || p.Order == nil || p.Order.State != execution.OrderFilled {
		return err
	}
	_, err = h.ledger.Settle(ctx, f.Intent)
	if errors.Is(err, execution.ErrTransition) {
		// Another run may have settled it meanwhile.
		if now, unread := h.ledger.store.Intent(ctx, f.Intent); unread == nil && now.Order.State != execution.OrderFilled {
			return nil
		}
	}
	if err != nil {
		return fmt.Errorf("settling the order: %w", err)
	}
	return nil
}

// booked books the matched transaction f to its intent, unless that is done, and returns the
// intent with its order. A transaction the import lost before that isn't booked: the owner was
// told that it is gone.
func (h *HandOrders) booked(ctx context.Context, b *handBook, f *HandFill) (Placed, error) {
	p, err := h.ledger.store.Intent(ctx, f.Intent)
	if err != nil {
		return Placed{}, fmt.Errorf("reading the intent: %w", err)
	}
	t, ok := b.trades[f.Trade]
	if p.Order != nil || !ok {
		return p, nil
	}
	said := t.Fill()
	if _, err = h.ledger.Fill(ctx, f.Intent, &execution.Order{
		BrokerID: execution.BrokerOrderID(f.Trade), Account: b.account, Side: t.Side, Instrument: t.Instrument,
	}, &said); err != nil {
		return Placed{}, err
	}
	if p, err = h.ledger.store.Intent(ctx, f.Intent); err != nil {
		return Placed{}, fmt.Errorf("reading the intent: %w", err)
	}
	return p, nil
}

// mark routes the intent of p by hand and keeps the owner's word, in the transaction ctx carries.
func (h *HandOrders) mark(ctx context.Context, p *PlacedByHand) error {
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
	if p.Fief, err = h.ledger.placeByHand(ctx, p); err != nil {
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
