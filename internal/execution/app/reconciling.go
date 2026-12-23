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
// failed, or left a difference to confirm or a fief to suspend.
func (g *Gateway) reconcileDue(ctx context.Context) error {
	var failed []error
	for _, account := range g.accounts.Trading() {
		due, err := g.due(ctx, account)
		if err == nil && due {
			_, err = g.ReconcileAccount(ctx, account)
		}
		if err != nil {
			failed = append(failed, fmt.Errorf("reconciling an account: %w", err))
		}
	}
	return errors.Join(failed...)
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
		if left, bad := g.unfinished(ctx, &last.Findings[i]); bad != nil || left {
			return left, bad
		}
	}
	// A fill is dated before it is committed, so one a little older may have been
	// missed.
	filled, err := g.store.FilledSince(ctx, account, last.Started.Add(-g.params.CallTimeout))
	if err != nil {
		return false, fmt.Errorf("looking for a fill: %w", err)
	}
	return filled, nil
}

// unfinished says whether the finding is still to be confirmed, or its fief still
// active: the suspension failed, or the owner ended it and the difference is to
// be judged again.
func (g *Gateway) unfinished(ctx context.Context, f *execution.Finding) (bool, error) {
	if !f.Confirmed || f.Fief == "" {
		return !f.Confirmed, nil
	}
	r, err := g.fiefs.Read(ctx, f.Fief)
	if err != nil {
		return false, fmt.Errorf("reading fief %s: %w", f.Fief, err)
	}
	return r.Fief.State == fiefs.StateActive, nil
}

// ReconcileAccount compares the ledger with the broker's figures of the account
// (D-247, execution.Compare), and keeps what it found. A difference confirmed
// (execution.Judge) is announced once, by the ID of its record, and suspends its
// fief for a reconciliation mismatch, whose orders are then cancelled. An order
// both sides are done with and agree on is reconciled.
//
// A comparison that can't read one of the two sides fails and is kept as failed,
// and new intents are refused until one succeeds (D-248). One that another
// replica's overtook isn't kept, and has no ID.
func (g *Gateway) ReconcileAccount(ctx context.Context, account ledger.AccountID) (Comparison, error) {
	c := Comparison{Account: account, Started: g.now().UTC()}
	latest, err := g.store.Latest(ctx, account)
	if err != nil {
		return Comparison{}, fmt.Errorf("reading the latest comparison: %w", err)
	}
	books, cause := g.books(ctx, account, c.Started)
	if cause != nil {
		c.Failed = FailedLedger
	}
	var figures *execution.Figures
	if cause == nil {
		if figures, cause = g.figures(ctx, account, books); cause != nil {
			c.Failed = FailedBroker
		}
	}
	if cause == nil {
		c.Findings = execution.Judge(execution.Compare(books, figures), latest.Complete.Findings, c.Started, g.params.Patience)
	}
	if err := g.keep(ctx, &c, latest.Last.ID, latest.Complete.Findings); err != nil || cause != nil || c.ID == 0 {
		return c, errors.Join(cause, err)
	}
	return c, errors.Join(g.suspend(ctx, c.Findings), g.match(ctx, books, figures, c.Started))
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
	var failed []error
	done := map[fiefs.ID]bool{}
	for i := range findings {
		f := &findings[i]
		if !f.Confirmed || f.Fief == "" || done[f.Fief] {
			continue
		}
		done[f.Fief] = true
		if _, err := g.ledger.Suspend(ctx, f.Fief, fiefs.SuspensionReconciliation); err != nil {
			failed = append(failed, fmt.Errorf("suspending fief %s: %w", f.Fief, err))
			continue
		}
		failed = append(failed, g.stopFief(ctx, f.Fief, false))
	}
	return errors.Join(failed...)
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
			failed = append(failed, fmt.Errorf("reconciling the order of intent %s: %w", s.Intent, err))
		}
	}
	return errors.Join(failed...)
}

// matchOne reconciles the intent's order, if it was committed, and compares it no
// more.
func (g *Gateway) matchOne(ctx context.Context, id execution.IntentID, since time.Time) error {
	if err := g.settle(ctx, id); err != nil {
		return err
	}
	p, err := g.intents.Intent(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the intent: %w", err)
	}
	if p.Order != nil && p.Order.State == execution.OrderCommitted {
		if _, err := g.ledger.Reconcile(ctx, id); err != nil {
			return err
		}
	}
	if err := g.store.Match(ctx, id, since, g.now().UTC()); err != nil {
		return fmt.Errorf("recording the match: %w", err)
	}
	return nil
}

// books returns what the ledger has of the account: the share of every fief that
// trades on it, and the orders sent there and not matched yet. An order being
// sent right now is in neither.
func (g *Gateway) books(ctx context.Context, account ledger.AccountID, at time.Time) (*execution.Books, error) {
	ids, err := g.fiefs.InScope(ctx, fiefsapp.Scope{})
	if err != nil {
		return nil, fmt.Errorf("listing the fiefs: %w", err)
	}
	b := &execution.Books{}
	for _, id := range ids {
		if bad := g.addShare(ctx, b, account, id); bad != nil {
			return nil, fmt.Errorf("reading fief %s: %w", id, bad)
		}
	}
	late, err := g.store.LateFills(ctx, account, at.Add(-g.params.Lag))
	if err != nil {
		return nil, fmt.Errorf("reading the late fills: %w", err)
	}
	placed, err := g.store.Unmatched(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("listing the orders: %w", err)
	}
	for i := range placed {
		if placed[i].State == PlacementSending {
			continue
		}
		s, bad := g.sent(ctx, &placed[i])
		if bad != nil {
			return nil, bad
		}
		l := late[s.Intent]
		s.Late, s.Brought = l.Units, kernel.NewMoney(l.Value, s.Limit.Currency())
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
	if _, bad := g.ledger.BookKept(ctx, id); bad != nil && !misreported(bad) {
		return bad
	}
	r, err := g.fiefs.Read(ctx, id)
	if err != nil {
		return err //nolint:wrapcheck // the caller says what failed
	}
	b.Shares = append(b.Shares, execution.Share{Fief: id, Units: r.Fief.Budget.Holdings(), Unspent: execution.UnspentOf(&r.Fief.Budget)})
	return nil
}

// sent returns the order of the placement as the ledger has it.
func (g *Gateway) sent(ctx context.Context, pl *Placement) (execution.Sent, error) {
	p, err := g.intents.Intent(ctx, pl.Intent)
	if err != nil {
		return execution.Sent{}, fmt.Errorf("reading intent %s: %w", pl.Intent, err)
	}
	s := execution.Sent{
		Ref: pl.Ref, Intent: pl.Intent, Fief: pl.Fief, Instrument: p.Intent.Instrument, Side: p.Intent.Side,
		Quantity: p.Intent.Quantity, Limit: p.Intent.Limit, Open: p.Order == nil && p.Intent.State == execution.StateRouted,
	}
	if o := p.Order; o != nil {
		s.Open, s.Filled, s.Pending, s.Settled = !o.Confirmed(), o.Filled(), o.Pending(), o.Settled
	}
	return s, nil
}

// figures returns what the broker has of the account and of the orders sent. An
// open order with our reference that books lacks, matched before or never
// recorded, is added to books as one that isn't open.
func (g *Gateway) figures(ctx context.Context, account ledger.AccountID, books *execution.Books) (*execution.Figures, error) {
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
		if !o.Ref.Ours() || known[o.Ref] {
			continue
		}
		if bad := g.addStray(ctx, books, out, o); bad != nil {
			return nil, bad
		}
	}
	orders, err := g.broker.Orders(call, account, refs)
	if err != nil {
		return nil, fmt.Errorf("asking for the orders: %w", err)
	}
	out.Orders = append(out.Orders, orders...)
	if out.Units, err = g.broker.Holdings(call, account); err != nil {
		return nil, fmt.Errorf("asking for the holdings: %w", err)
	}
	if out.Cash, err = g.broker.Cash(call, account); err != nil {
		return nil, fmt.Errorf("asking for the cash: %w", err)
	}
	return out, nil
}

// addStray adds an open order of ours that isn't among those to compare, unless
// it is being sent right now.
func (g *Gateway) addStray(ctx context.Context, books *execution.Books, f *execution.Figures, o *execution.ReportedOrder) error {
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
	case pl.State == PlacementSending:
		return nil
	default:
		if s, err = g.sent(ctx, &pl); err != nil {
			return err
		}
	}
	books.Sent = append(books.Sent, s)
	f.Orders = append(f.Orders, *o)
	return nil
}
