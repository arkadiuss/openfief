package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"time"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
)

// orderEnds is what is known of the ends of a fief's orders beside their own records: which
// nobody can account for, and when the owner settled one on their word (D-292).
type orderEnds struct {
	unaccounted map[execution.IntentID]executionapp.Unaccounted
	settled     map[execution.IntentID]time.Time
}

// ends reads the fief's. A fief there isn't has none.
func (p *fiefPages) ends(ctx context.Context, fief fiefs.ID) (*orderEnds, error) {
	account, _, err := p.fiefs.Account(ctx, fief)
	if err != nil && !errors.Is(err, fiefsapp.ErrUnknownFief) {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	settled, err := p.intents.SettledByOwner(ctx, fief)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	found, err := p.intents.UnaccountedOrders(ctx, []ledger.AccountID{account})
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	out := &orderEnds{unaccounted: map[execution.IntentID]executionapp.Unaccounted{}, settled: settled}
	for i := range found {
		if found[i].Fief == fief {
			out.unaccounted[found[i].Intent] = found[i].Why
		}
	}
	return out, nil
}

// Waiting returns what of the fief waits for the owner besides its approval and the orders that
// wait for theirs. It reads none of the fief's own record but its account.
func (p *fiefPages) Waiting(ctx context.Context, id string) (views.FiefWaiting, error) {
	fief := fiefs.ID(id)
	account, _, err := p.fiefs.Account(ctx, fief)
	if errors.Is(err, fiefsapp.ErrUnknownFief) {
		return views.FiefWaiting{}, fiefview.ErrUnknownFief
	}
	if err != nil {
		return views.FiefWaiting{}, err //nolint:wrapcheck // the store says what it did
	}
	var out views.FiefWaiting
	for _, read := range []func(context.Context, fiefs.ID, ledger.AccountID, *views.FiefWaiting) error{p.keptFills, p.held, p.missing, p.changed, p.unaccounted, p.unwatched, p.ownSales, p.inboxItems} {
		if err := read(ctx, fief, account, &out); err != nil {
			return views.FiefWaiting{}, err
		}
	}
	return out, nil
}

// cutTo returns the rows that out shows of one kind, and notes when there are more.
func cutTo[T any](out *views.FiefWaiting, rows []T) []T {
	shown, more := views.CutFiefWaiting(rows)
	out.More = out.More || more
	return shown
}

// keptFills adds the fills that are kept and may be the fief's.
func (p *fiefPages) keptFills(ctx context.Context, fief fiefs.ID, account ledger.AccountID, out *views.FiefWaiting) error {
	names, err := p.intents.Unresolved(ctx, fief)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it did
	}
	for _, name := range cutTo(out, names) {
		kept := views.FiefKeptFill{ID: string(name.Fill), Order: string(name.Intent), OtherAccount: name.Account != "" && name.Account != account}
		reports, err := p.intents.KeptReports(ctx, name.Account, name.Fill)
		switch {
		case errors.Is(err, executionapp.ErrCorrupt):
			kept.AwaitsRepair = true // nobody can answer for what nobody can read
			p.log.LogAttrs(ctx, slog.LevelError, "a kept fill's record can't be read", slog.String("error", kernel.LogSafe(err, executionapp.ErrCorrupt)))
		case err != nil:
			return err //nolint:wrapcheck // the store says what it did
		default:
			if !describe(&kept, reports, name) {
				continue // answered for or booked since
			}
		}
		out.KeptFills = append(out.KeptFills, kept)
	}
	return nil
}

// describe adds what the reports of the fill name say to kept, and says whether there is one.
// One that waits for a repair alone is told by it; any other reason is the owner's to answer.
func describe(kept *views.FiefKeptFill, reports []executionapp.UnbookedFill, name executionapp.KeptName) bool {
	var found *executionapp.UnbookedFill
	for i := range reports {
		u := &reports[i]
		if u.Intent.ID == name.Intent && u.Order.BrokerID == name.Order && (found == nil || found.Why == executionapp.WhyUnreadable) {
			found = u
		}
	}
	if found == nil {
		return false
	}
	kept.Reason, kept.AwaitsRepair = string(found.Why), found.Why == executionapp.WhyUnreadable
	kept.Said = &views.FiefSaid{
		Side: string(found.Order.Side), Instrument: found.Order.Instrument, Quantity: found.Fill.Quantity,
		Price: found.Fill.Price, Fee: found.Fill.Fee, At: found.Fill.At,
	}
	return true
}

// held adds the transactions of the account's import that may be orders of the fief.
func (p *fiefPages) held(ctx context.Context, fief fiefs.ID, account ledger.AccountID, out *views.FiefWaiting) error {
	found, err := p.intents.HeldTransactions(ctx, fief)
	if err != nil || len(found) == 0 {
		return err //nolint:wrapcheck // the store says what it did
	}
	trades, err := p.imported(ctx, account)
	if err != nil {
		return err
	}
	for _, h := range cutTo(out, found) {
		held := views.FiefHeldTransaction{ID: string(h.Trade), Reason: string(h.Why), Order: string(h.Intent)}
		if t := trades[h.Trade]; t != nil {
			trade := tradeView(t)
			held.Trade = &trade
		}
		out.Held = append(out.Held, held)
	}
	return nil
}

// imported returns the trades that the account's import has now.
func (p *fiefPages) imported(ctx context.Context, account ledger.AccountID) (map[fiefs.FillID]*execution.ImportedTrade, error) {
	current, err := p.imports.CurrentTransactions(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("reading the import: %w", err)
	}
	out := map[fiefs.FillID]*execution.ImportedTrade{}
	for i := range current {
		if t, ok := execution.ImportedTradeOf(&current[i]); ok {
			out[t.ID] = &t
		}
	}
	return out, nil
}

func tradeView(t *execution.ImportedTrade) views.FiefTrade {
	return views.FiefTrade{Sale: t.Side == execution.SideSell, Instrument: t.Instrument, Quantity: t.Quantity, Total: t.Total, Fee: t.Fee, Dated: t.Date}
}

// changed adds the transactions booked to the fief of which the import says something else now. It
// compares them itself, so it doesn't wait for a run over the import. Like the run it compares all
// the account's matches: one whose fill the books didn't take still says where a booked part went.
func (p *fiefPages) changed(ctx context.Context, fief fiefs.ID, account ledger.AccountID, out *views.FiefWaiting) error {
	booked, err := p.intents.BookedByHand(ctx, fief)
	if err != nil || len(booked) == 0 {
		return err //nolint:wrapcheck // the store says what it did
	}
	fills, err := p.intents.HandFills(ctx, account)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it did
	}
	answers, err := p.intents.HandAnswers(ctx, account)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it did
	}
	trades, err := p.imported(ctx, account)
	if err != nil {
		return err
	}
	all := executionapp.ChangedTrades(fills, answers, trades)
	changed := cutTo(out, slices.DeleteFunc(all, func(c executionapp.ChangedTrade) bool {
		return !slices.ContainsFunc(booked, func(b executionapp.HandFill) bool { return b.HandMatch == c.HandMatch })
	}))
	for i := range changed {
		c := &changed[i]
		view := views.FiefChangedTransaction{ID: string(c.Trade), Order: string(c.Intent), Booked: tradeView(&c.Import)}
		for k := range c.Now {
			view.Now = append(view.Now, tradeView(&c.Now[k]))
		}
		out.Changed = append(out.Changed, view)
	}
	return nil
}

// missing adds the orders placed by hand whose transaction the import should have by now.
func (p *fiefPages) missing(ctx context.Context, fief fiefs.ID, _ ledger.AccountID, out *views.FiefWaiting) error {
	found, err := p.intents.MissingTransactions(ctx, fief)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it did
	}
	for _, m := range cutTo(out, found) {
		out.Missing = append(out.Missing, views.FiefMissingTransaction{Order: string(m.Intent), Placed: m.Placed, Left: m.Left})
	}
	return nil
}

// unaccounted adds the orders whose end nobody can say.
func (p *fiefPages) unaccounted(ctx context.Context, fief fiefs.ID, _ ledger.AccountID, out *views.FiefWaiting) error {
	ended, err := p.ends(ctx, fief)
	if err != nil {
		return err
	}
	for _, id := range cutTo(out, slices.Sorted(maps.Keys(ended.unaccounted))) {
		o, err := p.order(ctx, id)
		if err != nil {
			return err
		}
		o.Unaccounted = string(ended.unaccounted[id])
		out.Unaccounted = append(out.Unaccounted, o)
	}
	return nil
}

// unwatched adds the orders that may be open at a broker the core has no trading connection to,
// which the attention item orders-unwatched is about. One nobody can account for is told of as
// that.
func (p *fiefPages) unwatched(ctx context.Context, fief fiefs.ID, account ledger.AccountID, out *views.FiefWaiting) error {
	connected := p.connections.accounts()
	out.Connected = slices.Contains(connected, account)
	open, err := p.intents.AtBroker(ctx, fief)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it did
	}
	open = slices.DeleteFunc(open, func(o executionapp.OpenOrder) bool {
		return slices.Contains(connected, o.Account) || slices.ContainsFunc(out.Unaccounted, func(u views.FiefOrder) bool { return u.ID == string(o.Intent) })
	})
	for _, id := range cutTo(out, open) {
		o, err := p.order(ctx, id.Intent)
		if err != nil {
			return err
		}
		out.Unwatched = append(out.Unwatched, o)
	}
	return nil
}

// ownSales adds the sales the owner ordered that may still be filled (D-271).
func (p *fiefPages) ownSales(ctx context.Context, fief fiefs.ID, _ ledger.AccountID, out *views.FiefWaiting) error {
	open, err := p.intents.OpenOrders(ctx, fief)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it did
	}
	for _, id := range cutTo(out, open.Sales) {
		o, err := p.order(ctx, id.Intent)
		if err != nil {
			return err
		}
		out.OwnSales = append(out.OwnSales, o)
	}
	return nil
}

// inboxItems adds the open attention items about the fief or an order of it, and then those of its
// whole account.
func (p *fiefPages) inboxItems(ctx context.Context, fief fiefs.ID, account ledger.AccountID, out *views.FiefWaiting) error {
	items, err := p.inbox.Items(ctx, "")
	if err != nil {
		return err //nolint:wrapcheck // the store says what it did
	}
	var its, accounts []views.FiefInboxItem
	for i := range items {
		it := &items[i]
		if it.State() != attentiondomain.StateOpen {
			continue
		}
		of, err := p.fiefOf(ctx, it)
		if err != nil {
			return err
		}
		switch {
		case of == fief:
			its = append(its, views.FiefInboxItem{ID: it.ID, Kind: string(it.Kind)})
		case of == "" && ofAccount(it, account):
			accounts = append(accounts, views.FiefInboxItem{ID: it.ID, Kind: string(it.Kind), OfAccount: true})
		}
	}
	out.Inbox = cutTo(out, append(its, accounts...))
	return nil
}

// fiefOf returns the fief that it is about, itself or by an order of it; empty for none that is
// known.
func (p *fiefPages) fiefOf(ctx context.Context, it *attentiondomain.Item) (fiefs.ID, error) {
	named := attentiondomain.NamedBy(it.Kind, it.Subject)
	if named.Intent == "" {
		return fiefs.ID(named.Fief), nil
	}
	of, err := p.intents.Fief(ctx, execution.IntentID(named.Intent))
	if errors.Is(err, executionapp.ErrUnknownIntent) {
		return "", nil
	}
	return of, err //nolint:wrapcheck // the store says what it did
}

// ofAccount reports whether it, which names no fief, is about account. An item of a kept fill
// isn't: the fill is some fief's, whose page has it (keptFills).
func ofAccount(it *attentiondomain.Item, account ledger.AccountID) bool {
	return account != "" && it.Kind != attentiondomain.KindFillKept && attentiondomain.ScopeOf(it).Account == string(account)
}
