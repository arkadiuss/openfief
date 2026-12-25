package app

import (
	"context"
	"fmt"
	"slices"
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
	// open are the marked and the waiting orders with no match, and fills the matches.
	open   []execution.HandOrder
	fills  []HandFill
	denied []execution.HandMatch
	trades map[fiefs.FillID]*execution.ImportedTrade
	latest kernel.Date
}

// match matches what isn't matched yet.
func (b *handBook) match() execution.HandMatches {
	return execution.MatchByHand(b.open, b.free(), b.denied)
}

// free returns the trades matched to no order.
func (b *handBook) free() []execution.ImportedTrade {
	var out []execution.ImportedTrade
	for id, t := range b.trades {
		if !slices.ContainsFunc(b.fills, func(f HandFill) bool { return f.Trade == id }) {
			out = append(out, *t)
		}
	}
	return out
}

// filled says whether a transaction is matched to the intent.
func (b *handBook) filled(id execution.IntentID) bool {
	return slices.ContainsFunc(b.fills, func(f HandFill) bool { return f.Intent == id })
}

// read reads the account's book. The caller holds its lock.
func (h *HandOrders) read(ctx context.Context, account ledger.AccountID) (*handBook, error) {
	b := &handBook{account: account, trades: map[fiefs.FillID]*execution.ImportedTrade{}}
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
	if b.denied, err = h.store.Denied(ctx, account); err != nil {
		return nil, fmt.Errorf("reading the owner's answers: %w", err)
	}
	if err := h.readMarked(ctx, b); err != nil {
		return nil, err
	}
	return b, h.readWaiting(ctx, b)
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

// handOrderOf returns what i orders.
func handOrderOf(i *execution.Intent) execution.HandOrder {
	return execution.HandOrder{Intent: i.ID, Instrument: i.Instrument, Side: i.Side, Quantity: i.Quantity}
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
