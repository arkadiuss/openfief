package app

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// handBook is an account's orders placed by hand and what its import says, as of one moment.
type handBook struct {
	account ledger.AccountID
	// open are the orders with no match: the marked ones, those that wait, and those that ended
	// before the owner answered for a transaction. fills are the matches.
	open    []execution.HandOrder
	fills   []HandFill
	answers []HandAnswer
	// notes are what was noted last (HandNote.Says).
	notes  map[noteKey]string
	trades map[fiefs.FillID]*execution.ImportedTrade
	latest kernel.Date
}

// noteKey is what a note is of.
type noteKey struct {
	kind  string
	match execution.HandMatch
}

// match matches what isn't matched yet.
func (b *handBook) match() execution.HandMatches {
	book := execution.HandBook{Orders: b.open}
	taken := map[fiefs.FillID]bool{}
	for i := range b.fills {
		f := &b.fills[i]
		names := b.names(f)
		for _, id := range names {
			taken[id] = true
		}
		if !slices.ContainsFunc(names, b.has) {
			book.Lost = append(book.Lost, execution.LostTrade{Intent: f.Intent, Trade: f.Import})
		}
	}
	for id, t := range b.trades {
		if !taken[id] {
			book.Trades = append(book.Trades, *t)
		}
	}
	for i := range b.answers {
		if !b.answers[i].Is {
			book.Denied = append(book.Denied, b.answers[i].HandMatch)
		}
	}
	return book.Match()
}

// has says whether the import has the transaction.
func (b *handBook) has(id fiefs.FillID) bool { return b.trades[id] != nil }

// names returns the names of the transaction that is the fill f: the one it was matched under,
// and those the owner said are the same after the import had lost it.
func (b *handBook) names(f *HandFill) []fiefs.FillID { return f.names(b.answers) }

func (f *HandFill) names(answers []HandAnswer) []fiefs.FillID {
	out := []fiefs.FillID{f.Trade}
	for i := range answers {
		if a := &answers[i]; a.Is && a.Intent == f.Intent && a.Trade != f.Trade {
			out = append(out, a.Trade)
		}
	}
	return out
}

// says returns what the import says of the fill f now, empty when it has lost it. One that it
// has under several names is more than the order's fill.
func (b *handBook) says(f *HandFill) string { return saysAll(f.now(b.answers, b.trades)) }

// now returns the transactions of the import trades that are the fill f, none when it lost it.
func (f *HandFill) now(answers []HandAnswer, trades map[fiefs.FillID]*execution.ImportedTrade) []execution.ImportedTrade {
	var out []execution.ImportedTrade
	for _, id := range f.names(answers) {
		if t := trades[id]; t != nil {
			out = append(out, *t)
		}
	}
	return out
}

func saysAll(trades []execution.ImportedTrade) string {
	out := make([]string, 0, len(trades))
	for i := range trades {
		out = append(out, trades[i].Says())
	}
	return strings.Join(out, "; ")
}

// ChangedTrade is a matched transaction that the import says something else of now than when it
// was matched. Now is all that it has of it, more than one under several names, and empty for one
// it lost.
type ChangedTrade struct {
	HandFill

	Now []execution.ImportedTrade
}

// ChangedTrades returns those of the fills that the import trades says something else of, given
// the owner's answers for the account. It is the rule by which HandOrders.Match tells the owner.
func ChangedTrades(fills []HandFill, answers []HandAnswer, trades map[fiefs.FillID]*execution.ImportedTrade) []ChangedTrade {
	var out []ChangedTrade
	for i := range fills {
		if now := fills[i].now(answers, trades); saysAll(now) != fills[i].Import.Says() {
			out = append(out, ChangedTrade{HandFill: fills[i], Now: now})
		}
	}
	return out
}

// answered says whether the owner gave the answer before, or a match says the same.
func (b *handBook) answered(m *execution.HandMatch, is bool) bool {
	return slices.ContainsFunc(b.answers, func(a HandAnswer) bool { return a.HandMatch == *m && a.Is == is }) ||
		(is && slices.ContainsFunc(b.fills, func(f HandFill) bool { return f.HandMatch == *m }))
}

// ended says whether the intent ended before the owner said anything of its order.
func (b *handBook) ended(id execution.IntentID) bool {
	return slices.ContainsFunc(b.open, func(o execution.HandOrder) bool { return o.Intent == id && o.Ended })
}

// filled says whether a transaction is matched to the intent.
func (b *handBook) filled(id execution.IntentID) bool {
	return slices.ContainsFunc(b.fills, func(f HandFill) bool { return f.Intent == id })
}

// read reads the account's book. The caller holds its lock.
func (h *HandOrders) read(ctx context.Context, account ledger.AccountID) (*handBook, error) {
	b := &handBook{account: account, trades: map[fiefs.FillID]*execution.ImportedTrade{}, notes: map[noteKey]string{}}
	txs, err := h.imports.CurrentTransactions(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("reading the import: %w", err)
	}
	for i := range txs {
		if t, ok := execution.ImportedTradeOf(&txs[i]); ok {
			b.trades[t.ID] = &t
		}
	}
	if b.latest, err = h.imports.LatestRecord(ctx, account); err != nil {
		return nil, fmt.Errorf("reading how far the import goes: %w", err)
	}
	if b.fills, err = h.store.HandFills(ctx, account); err != nil {
		return nil, fmt.Errorf("reading the matches: %w", err)
	}
	if b.answers, err = h.store.HandAnswers(ctx, account); err != nil {
		return nil, fmt.Errorf("reading the owner's answers: %w", err)
	}
	notes, err := h.store.HandNotes(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("reading what the owner was told: %w", err)
	}
	for i := range notes {
		b.notes[noteKey{notes[i].Kind, notes[i].HandMatch}] = notes[i].Says
	}
	return b, h.readOrders(ctx, b)
}

// readOrders adds the orders that nothing is matched to.
func (h *HandOrders) readOrders(ctx context.Context, b *handBook) error {
	for _, read := range []func(context.Context, *handBook) error{h.readMarked, h.readWaiting, h.readEnded} {
		if err := read(ctx, b); err != nil {
			return err
		}
	}
	return nil
}

// readMarked adds the marked orders that nothing is matched to and that weren't cancelled.
func (h *HandOrders) readMarked(ctx context.Context, b *handBook) error {
	placed, err := h.store.PlacedOn(ctx, b.account)
	if err != nil {
		return fmt.Errorf("reading the orders placed by hand: %w", err)
	}
	for i := range placed {
		if b.filled(placed[i].Intent) {
			continue
		}
		p, err := h.ledger.store.Intent(ctx, placed[i].Intent)
		if err != nil {
			return fmt.Errorf("reading an intent: %w", err)
		}
		if p.Intent.State != execution.StateRouted || p.Order != nil {
			continue
		}
		o := handOrderOf(&p.Intent)
		o.Placed, o.Marked = placed[i].On, placed[i].Marked
		if o.Sent, err = dayOf(placed[i].Sent); err != nil {
			return err
		}
		b.open = append(b.open, o)
	}
	return nil
}

// readWaiting adds the intents of the account's manual fiefs that wait for the owner.
func (h *HandOrders) readWaiting(ctx context.Context, b *handBook) error {
	waiting, err := h.ledger.Waiting(ctx)
	if err != nil {
		return err
	}
	for i := range waiting {
		if waiting[i].State != execution.StateAwaitingApproval {
			continue
		}
		account, mode, err := h.accounts.Account(ctx, waiting[i].Fief)
		if err != nil {
			return fmt.Errorf("finding the fief's account: %w", err)
		}
		if account != b.account || mode != fiefs.ModeManual {
			continue
		}
		p, err := h.ledger.store.Intent(ctx, waiting[i].Intent)
		if err != nil {
			return fmt.Errorf("reading an intent: %w", err)
		}
		o := handOrderOf(&p.Intent)
		if o.Sent, err = dayOf(waiting[i].SubmittedAt); err != nil {
			return err
		}
		b.open = append(b.open, o)
	}
	return nil
}

// readEnded adds the intents that ended while they waited, with the transactions held for them by
// then: a suspension or a kill takes the owner's answer from no question.
func (h *HandOrders) readEnded(ctx context.Context, b *handBook) error {
	for id, trades := range b.asked() {
		p, err := h.ledger.store.Intent(ctx, id)
		if err != nil {
			return fmt.Errorf("reading an intent: %w", err)
		}
		if p.Intent.State != execution.StateReleased || p.Intent.Route != "" {
			continue
		}
		o := handOrderOf(&p.Intent)
		o.Ended, o.Asked = true, trades
		b.open = append(b.open, o)
	}
	return nil
}

// asked returns the transactions the owner was asked about and didn't say no to, for each intent
// that isn't open or filled.
func (b *handBook) asked() map[execution.IntentID][]fiefs.FillID {
	out := map[execution.IntentID][]fiefs.FillID{}
	for key := range b.notes {
		m := &key.match
		if key.kind != eventHeld || !b.has(m.Trade) || b.filled(m.Intent) || b.answered(m, false) {
			continue
		}
		if !slices.ContainsFunc(b.open, func(o execution.HandOrder) bool { return o.Intent == m.Intent }) {
			out[m.Intent] = append(out[m.Intent], m.Trade)
		}
	}
	return out
}

// handOrderOf returns what i orders.
func handOrderOf(i *execution.Intent) execution.HandOrder {
	return execution.HandOrder{Intent: i.ID, Fief: i.Fief, Instrument: i.Instrument, Side: i.Side, Quantity: i.Quantity, Limit: i.Limit}
}

// placeByHand routes the waiting intent of p as placed by hand, and returns its fief.
func (l *BudgetLedger) placeByHand(ctx context.Context, p *PlacedByHand) (fiefs.ID, error) {
	waiting, err := l.Waiting(ctx)
	if err != nil {
		return "", err
	}
	today, err := dayOf(p.Marked)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(waiting, func(w Waiting) bool { return w.Intent == p.Intent })
	if i < 0 {
		return "", ErrNotByHand
	}
	sent, err := dayOf(waiting[i].SubmittedAt)
	if err != nil {
		return "", err
	}
	if !(&execution.HandOrder{Sent: sent}).CanBePlacedOn(p.On, today) {
		return "", ErrPlacedDay
	}
	_, err = l.onIntent(ctx, p.Intent, l.authorize, func(_ context.Context, s *step, placed *Placed) error {
		if s.was.Fief.Mode != fiefs.ModeManual {
			return ErrNotByHand
		}
		s.session = p.Session
		return s.move(placed, func(i *execution.Intent) (execution.Intent, error) { return i.PlaceByHand(&s.was.Fief) })
	})
	return waiting[i].Fief, err
}

// placedAfterAll marks the intent of p, which ended while it waited, as placed by hand, and
// returns its fief. It asks for no kill: what happened at the institution is booked.
func (l *BudgetLedger) placedAfterAll(ctx context.Context, p *PlacedByHand) (fiefs.ID, error) {
	var fief fiefs.ID
	_, err := l.onIntent(ctx, p.Intent, l.change, func(_ context.Context, s *step, placed *Placed) error {
		// The owner's answer has an event of its own.
		fief, s.unmoved = s.next.ID, true
		return s.move(placed, (*execution.Intent).PlacedAfterAll)
	})
	return fief, err
}

// cancelByHand ends the marked intent id with nothing filled, in the transaction ctx carries.
func (l *BudgetLedger) cancelByHand(ctx context.Context, id execution.IntentID, session fiefsapp.OwnerSessionID) error {
	at, err := l.now(ctx)
	if err != nil {
		return err
	}
	_, err = l.onIntent(ctx, id, l.change, func(ctx context.Context, s *step, p *Placed) error {
		if p.Intent.Route != execution.RouteByHand || p.Order != nil {
			return ErrNotByHand
		}
		if kept := l.noneKept(ctx, s.was.Fief.ID, p.names); kept != nil {
			return kept
		}
		s.session = session
		return s.cancel(p, execution.EventCancel, &execution.Confirmation{At: at.Truncate(time.Microsecond), Reference: "owner", Received: 1})
	})
	if err != nil {
		return err
	}
	_, err = l.Settle(ctx, id)
	return err
}
