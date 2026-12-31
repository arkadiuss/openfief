package app

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// reconcileDue compares the accounts that are due: never compared, or not since
// GatewayParams.Every, or not since a fill was booked, or whose last comparison
// failed, or left a fief to suspend, or a difference that may be gone or count by now.
func (g *Gateway) reconcileDue(ctx context.Context) error {
	return all(g.accounts.Trading(), func(account ledger.AccountID) error {
		due, err := g.due(ctx, account)
		if err == nil && due {
			_, err = g.ReconcileAccount(ctx, account)
		}
		if err != nil {
			return fmt.Errorf("reconciling an account: %w", err)
		}
		return nil
	})
}

// due says whether the account is to be compared now.
func (g *Gateway) due(ctx context.Context, account ledger.AccountID) (bool, error) {
	latest, err := g.store.Latest(ctx, account)
	if err != nil {
		return false, fmt.Errorf("reading the latest comparison: %w", err)
	}
	last := &latest.Last
	if last.ID == 0 || last.Failed != "" || !g.now().Before(last.Started.Add(g.params.Every)) {
		return true, nil
	}
	for i := range last.Findings {
		if left, bad := g.unfinished(ctx, &last.Findings[i], last.Started); bad != nil || left {
			return left, bad
		}
	}
	// A fill is dated before it is committed, and by the database's clock, so one a
	// little older may have been missed.
	filled, err := g.store.FilledSince(ctx, account, last.Started.Add(-g.params.CallTimeout-g.params.Settle))
	if err != nil {
		return false, fmt.Errorf("looking for a fill: %w", err)
	}
	return filled, nil
}

// unfinished says whether the finding, of a comparison begun at last, is to be judged
// again now. One not confirmed is once it has stayed for long enough, and until then as
// often as it takes for what only looks like a difference to be over: its fief takes no
// new intent meanwhile. One confirmed is while its fief is active: the suspension
// failed, or the owner ended it.
func (g *Gateway) unfinished(ctx context.Context, f *execution.Finding, last time.Time) (bool, error) {
	if !f.Confirmed {
		now := g.now()
		return g.params.Patience.Counts(f, now) || !now.Before(last.Add(g.params.late())), nil
	}
	if f.Fief == "" {
		return false, nil
	}
	r, err := g.fiefs.Read(ctx, f.Fief)
	if err != nil {
		return false, fmt.Errorf("reading fief %q: %w", f.Fief, err)
	}
	return r.Fief.State == fiefs.StateActive, nil
}

// ReconcileAccount compares the ledger with the broker's figures of the account
// (D-247, execution.Compare), and keeps what it found. A difference confirmed
// (execution.Judge) is announced once, by the ID of its record, and suspends its
// fief for a reconciliation mismatch, whose orders are then cancelled. One that is no
// fief's, since every fief has what is its own, suspends none (D-281). An order
// both sides are done with and agree on is reconciled, and one that is open here
// though the broker has long been done with it is ended by what the broker's list
// says of it (endOrders).
//
// What the comparison before found of an order that something happened to since, such as
// another attempt, counts for nothing: the difference starts anew.
//
// A comparison that can't read one of the two sides fails, and new intents are
// refused once the last that didn't is too old (Freshness). It is kept as failed, unless the one before
// failed the same way. One that another replica's overtook isn't kept either, and
// neither has an ID.
func (g *Gateway) ReconcileAccount(ctx context.Context, account ledger.AccountID) (Comparison, error) {
	c := Comparison{Account: account, Started: g.now().UTC()}
	latest, err := g.store.Latest(ctx, account)
	if err != nil {
		return Comparison{}, fmt.Errorf("reading the latest comparison: %w", err)
	}
	// Only once it is kept: until then the one before still looks like the latest (Tried).
	defer g.triedTo(account)
	books, figures, cause := g.bothSides(ctx, &c)
	if cause == nil {
		before := books.StillAbout(latest.Complete.Findings, latest.Complete.Started, g.params.Settle)
		c.Findings = execution.Judge(execution.Compare(books, figures), before, g.unseen(&latest, c.Started), c.Started, g.params.Patience)
	}
	if c.Failed != "" && c.Failed == latest.Last.Failed {
		return c, cause
	}
	if err = g.keep(ctx, &c, latest.Last.ID, latest.Complete.Findings); err != nil || cause != nil || c.ID == 0 {
		return c, errors.Join(cause, err)
	}
	err = errors.Join(g.suspend(ctx, c.Findings), g.endOrders(ctx, books, figures, &c), g.match(ctx, books, figures, c.Started))
	return c, err
}

// bothSides returns what the ledger and the broker have of the comparison's
// account, or says in c which of the two couldn't be read.
func (g *Gateway) bothSides(ctx context.Context, c *Comparison) (*execution.Books, *execution.Figures, error) {
	books, err := g.books(ctx, c.Account, c.Started)
	if err != nil {
		c.Failed = FailedLedger
		return nil, nil, err
	}
	figures, err := g.figures(ctx, c.Account, books, c.Started)
	if err != nil {
		c.Failed = FailedBroker
		return nil, nil, err
	}
	return books, figures, nil
}

// unseen returns how much of the time from the latest complete comparison until now
// counts for no difference, since nobody could compare the account: what goes beyond the
// time that comparison was good for (GatewayParams.Stale, D-286), whether some failed since
// or none was made. Those that fail take nothing away while one that doesn't comes in time.
// A schedule as slow as Stale allows leaves a gap longer than that by a call at least.
func (g *Gateway) unseen(latest *Latest, now time.Time) time.Duration {
	since := now.Sub(latest.Complete.Started)
	return max(0, since-max(g.params.Stale, g.params.Every+g.params.CallTimeout))
}

// endOrders ends the orders that are open here though the broker's list has shown for
// longer than an event takes that it is done with them: the one that says so is lost
// (execution.Patience.Ends). The list is taken as the broker's confirmation of a cancel, so
// what it says is filled and wasn't reported stays reserved, for its fills or for the owner
// to settle (BudgetLedger.SettleAtBooked), and suspends the fief when it stays away. With
// nothing missing the rest of the money is free, and the fief goes on.
func (g *Gateway) endOrders(ctx context.Context, books *execution.Books, figures *execution.Figures, c *Comparison) error {
	lost := map[execution.ClientRef]bool{}
	for i := range c.Findings {
		if f := &c.Findings[i]; g.params.Patience.Ends(f, c.Started) {
			lost[f.Ref] = true
		}
	}
	var over []BrokerEvent
	for i := range books.Sent {
		s := &books.Sent[i]
		if o := doneIn(figures, s.Ref); o != nil && s.Open && s.Intent != "" && lost[s.Ref] {
			over = append(over, *doneWith(s, o))
		}
	}
	if len(over) == 0 {
		return nil
	}
	if err := g.store.Receive(ctx, c.Account, &Reading{Events: over}, g.now().UTC()); err != nil {
		return fmt.Errorf("storing the end of an order: %w", err)
	}
	return g.book(ctx)
}

// doneIn returns the order of the reference that the broker's list shows done, nil
// for none.
func doneIn(f *execution.Figures, ref execution.ClientRef) *execution.ReportedOrder {
	for i := range f.Orders {
		if o := &f.Orders[i]; o.Ref == ref && o.State != execution.ReportedOpen {
			return o
		}
	}
	return nil
}

// doneWith is the event that the broker's list shows it done with the order.
func doneWith(s *execution.Sent, o *execution.ReportedOrder) *BrokerEvent {
	filled := o.Filled
	if s.Filled.Cmp(filled) > 0 {
		filled = s.Filled
	}
	return &BrokerEvent{
		Kind: eventDone, Ref: s.Ref, BrokerID: o.BrokerID, Quantity: s.Quantity, Limit: s.Limit, Filled: filled, Reference: "openfief:orders",
	}
}

// keep stores the comparison with an event for each difference that wasn't
// confirmed before, unless last isn't the latest comparison any more.
func (g *Gateway) keep(ctx context.Context, c *Comparison, last int64, before []execution.Finding) error {
	at := g.now().UTC()
	err := g.inTx(ctx, func(ctx context.Context) error {
		var err error
		if c.ID, err = g.store.Compared(ctx, c, last, at); err != nil || c.ID == 0 {
			return err //nolint:wrapcheck // wrapped below
		}
		for i := range c.Findings {
			f := &c.Findings[i]
			if !f.Confirmed || f.ConfirmedIn(before) {
				continue
			}
			e := &fiefsapp.Event{
				Kind: "reconciliation." + string(f.Kind), Fief: f.Fief, Intent: string(f.Intent), At: at,
				Reconciliation: strconv.FormatInt(c.ID, 10) + "/" + strconv.Itoa(i+1),
			}
			if err := g.publish(ctx, e); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("storing the comparison: %w", err)
	}
	return nil
}

// suspend suspends every fief of a confirmed difference, and has its orders
// cancelled. One that is suspended or revoked already stays so.
func (g *Gateway) suspend(ctx context.Context, findings []execution.Finding) error {
	var (
		failed []error
		halted []fiefs.ID
	)
	done := map[fiefs.ID]bool{}
	for i := range findings {
		f := &findings[i]
		if !f.Confirmed || f.Fief == "" || done[f.Fief] {
			continue
		}
		done[f.Fief] = true
		if _, err := g.ledger.Suspend(ctx, f.Fief, fiefs.SuspensionReconciliation); err != nil {
			failed = append(failed, fmt.Errorf("suspending fief %q: %w", f.Fief, err))
			continue
		}
		halted = append(halted, f.Fief)
	}
	return errors.Join(append(failed, g.stopFiefs(ctx, halted))...)
}

// match records the orders both sides are done with and agree on. They are
// compared no more, unless the broker reports something of them again.
func (g *Gateway) match(ctx context.Context, books *execution.Books, figures *execution.Figures, since time.Time) error {
	reported := map[execution.ClientRef][]execution.ReportedOrder{}
	for i := range figures.Orders {
		o := &figures.Orders[i]
		reported[o.Ref] = append(reported[o.Ref], *o)
	}
	var failed []error
	for i := range books.Sent {
		s := &books.Sent[i]
		if s.Intent == "" || !s.Matches(reported[s.Ref]) {
			continue
		}
		if err := g.matchOne(ctx, s.Intent, since); err != nil {
			failed = append(failed, fmt.Errorf("reconciling the order of intent %q: %w", s.Intent, err))
		}
	}
	return errors.Join(failed...)
}

// matchOne reconciles the intent's order, if it was committed, and compares it no
// more. One with a fill that is kept is compared on, though both sides agree: which
// of its fills is wrong isn't known.
func (g *Gateway) matchOne(ctx context.Context, id execution.IntentID, since time.Time) error {
	if err := g.settle(ctx, id); err != nil {
		return err
	}
	p, err := g.intents.Intent(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the intent: %w", err)
	}
	if p.Order != nil && p.Order.State == execution.OrderCommitted {
		_, err := g.ledger.Reconcile(ctx, id)
		if errors.Is(err, ErrFillKept) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	if err := g.store.Match(ctx, id, since, g.now().UTC()); err != nil {
		return fmt.Errorf("recording the match: %w", err)
	}
	return nil
}

// booksTries is how often the books of an account are read when a fill is booked
// meanwhile.
const booksTries = 5

// errBooksMove reports books that couldn't be read between two fills.
var errBooksMove = errors.New("fills keep being booked on the account")

// books returns what the ledger has of the account: all that is in it, the share of every
// fief that trades on it, and the orders sent there and not matched yet, those without an
// answer too. A fill booked while they are read would be in one of these and not in
// another, so they are read again then.
func (g *Gateway) books(ctx context.Context, account ledger.AccountID, at time.Time) (*execution.Books, error) {
	before, err := g.store.Traded(ctx, account)
	for range booksTries {
		if err != nil {
			return nil, fmt.Errorf("adding up the fills: %w", err)
		}
		b, bad := g.readBooks(ctx, account, at)
		if bad != nil {
			return nil, bad
		}
		after, bad := g.store.Traded(ctx, account)
		if bad == nil && after.Fills == before.Fills {
			b.Holds.Add(&after.Amounts)
			return b, nil
		}
		before, err = after, bad
	}
	return nil, errBooksMove
}

// readBooks reads them once.
func (g *Gateway) readBooks(ctx context.Context, account ledger.AccountID, at time.Time) (*execution.Books, error) {
	ids, err := g.fiefs.InScope(ctx, fiefsapp.Scope{})
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs: %w", err)
	}
	besides, err := g.besides.BesidesFills(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("reading the account's ledger: %w", err)
	}
	b := &execution.Books{}
	b.Holds.Add(&besides)
	for _, id := range ids {
		if bad := g.addShare(ctx, b, account, id); bad != nil {
			return nil, fmt.Errorf("reading fief %q: %w", id, bad)
		}
	}
	since := at.Add(-g.params.Lag - g.params.Settle)
	late, err := g.store.LateFills(ctx, account, since)
	if err != nil {
		return nil, fmt.Errorf("reading the late fills: %w", err)
	}
	if b.Late, err = g.store.LateOutside(ctx, account, since); err != nil {
		return nil, fmt.Errorf("reading the late direct trades: %w", err)
	}
	placed, err := g.store.Unmatched(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("listing the orders: %w", err)
	}
	for i := range placed {
		s, bad := g.sent(ctx, &placed[i], at)
		if bad != nil {
			return nil, bad
		}
		l := late[s.Intent]
		s.Late, s.Paid = l.Units, kernel.NewMoney(l.Value, s.Limit.Currency())
		b.Sent = append(b.Sent, s)
	}
	return b, nil
}

// addShare adds the fief's share, if it trades on the account, once the fills
// kept while its rows couldn't be read are booked.
func (g *Gateway) addShare(ctx context.Context, b *execution.Books, account ledger.AccountID, id fiefs.ID) error {
	of, err := g.accounts.Account(ctx, id)
	if errors.Is(err, ErrNoConnection) || (err == nil && of != account) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("finding its account: %w", err)
	}
	if _, bad := g.ledger.BookKept(ctx, id); bad != nil {
		return bad
	}
	r, err := g.fiefs.Read(ctx, id)
	if err != nil {
		return err //nolint:wrapcheck // the caller says what failed
	}
	b.Shares = append(b.Shares, execution.ShareOf(id, &r.Fief.Budget))
	return nil
}

// sent returns the order of the placement as the ledger has it at at.
func (g *Gateway) sent(ctx context.Context, pl *Placement, at time.Time) (execution.Sent, error) {
	p, err := g.intents.Intent(ctx, pl.Intent)
	if err != nil {
		return execution.Sent{}, fmt.Errorf("reading intent %q: %w", pl.Intent, err)
	}
	s := execution.Sent{
		Ref: pl.Ref, Intent: pl.Intent, Fief: pl.Fief, Instrument: p.Intent.Instrument, Side: p.Intent.Side,
		Quantity: p.Intent.Quantity, Limit: p.Intent.Limit, Open: p.Order == nil && p.Intent.State == execution.StateRouted,
		Sending: pl.idle() || (pl.State == PlacementSending && at.Before(g.givesUp(pl))), Changed: pl.Changed, Recent: at.Before(pl.Changed.Add(g.params.Lag)),
	}
	if o := p.Order; o != nil {
		s.Open, s.Filled, s.Pending, s.Settled = !o.Confirmed(), o.Filled(), o.Pending(), o.Settled
		s.Value = o.Value(p.Intent.Limit.Currency())
	}
	return s, nil
}

// figures returns what the broker has of the account and of the orders sent, with every
// open order that isn't ours, which has no reference. An
// open order with our reference that books lacks, matched before or never
// recorded, is added to books as one that isn't open.
func (g *Gateway) figures(ctx context.Context, account ledger.AccountID, books *execution.Books, at time.Time) (*execution.Figures, error) {
	call, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	out := &execution.Figures{}
	open, err := g.broker.OpenOrders(call, account)
	if err != nil {
		return nil, fmt.Errorf("asking for the open orders: %w", err)
	}
	refs := make([]execution.ClientRef, 0, len(books.Sent))
	known := map[execution.ClientRef]bool{}
	for i := range books.Sent {
		refs = append(refs, books.Sent[i].Ref)
		known[books.Sent[i].Ref] = true
	}
	for i := range open {
		o := &open[i]
		if !o.Ref.Ours() {
			direct := *o
			direct.Ref = ""
			out.Orders = append(out.Orders, direct)
			continue
		}
		if known[o.Ref] {
			continue
		}
		if bad := g.addStray(ctx, books, out, o, at); bad != nil {
			return nil, bad
		}
	}
	orders, err := g.broker.Orders(call, account, refs)
	if err != nil {
		return nil, fmt.Errorf("asking for the orders: %w", err)
	}
	out.Orders = append(out.Orders, orders...)
	return out, g.addAmounts(call, account, out)
}

// addAmounts adds the account's units and cash to out, and checks every number in it.
func (g *Gateway) addAmounts(ctx context.Context, account ledger.AccountID, out *execution.Figures) error {
	var err error
	if out.Units, err = g.broker.Holdings(ctx, account); err != nil {
		return fmt.Errorf("asking for the holdings: %w", err)
	}
	if out.Cash, err = g.broker.Cash(ctx, account); err != nil {
		return fmt.Errorf("asking for the cash: %w", err)
	}
	return checkFigures(out)
}

// checkOrders fails with ErrOddFigures when a number of the orders can't be stored.
func checkOrders(orders []execution.ReportedOrder) error {
	for i := range orders {
		if o := &orders[i]; !numbersFit(o.Quantity.Decimal(), o.Limit.Amount(), o.Filled.Decimal()) {
			return ErrOddFigures
		}
	}
	return nil
}

// checkFigures fails with ErrOddFigures when a number among them can't be stored.
func checkFigures(f *execution.Figures) error {
	for _, units := range f.Units {
		if !numbersFit(units.Decimal()) {
			return ErrOddFigures
		}
	}
	for _, cash := range f.Cash {
		if !numbersFit(cash.Amount()) {
			return ErrOddFigures
		}
	}
	return checkOrders(f.Orders)
}

// addStray adds an open order of ours that isn't among those to compare.
func (g *Gateway) addStray(ctx context.Context, books *execution.Books, f *execution.Figures, o *execution.ReportedOrder, at time.Time) error {
	s := execution.Sent{Ref: o.Ref, Instrument: o.Instrument, Side: o.Side, Quantity: o.Quantity, Limit: o.Limit, Filled: o.Filled}
	pl, err := g.store.PlacementOf(ctx, o.Ref)
	switch {
	case errors.Is(err, ErrNoPlacement):
		for i := range books.Shares {
			if o.Ref.OfFief(books.Shares[i].Fief) {
				s.Fief = books.Shares[i].Fief
			}
		}
	case err != nil:
		return fmt.Errorf("reading the placement: %w", err)
	default:
		if s, err = g.sent(ctx, &pl, at); err != nil {
			return err
		}
	}
	books.Sent = append(books.Sent, s)
	f.Orders = append(f.Orders, *o)
	return nil
}
