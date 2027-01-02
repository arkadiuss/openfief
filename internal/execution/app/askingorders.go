package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// ErrNotAsked reports an intent that no approval is asked for: it doesn't wait for the
// owner any more, or the owner places its order by hand.
var ErrNotAsked = errors.New("the intent waits for no approval")

// AskedOrder is the order of an agent's intent as the owner approves it (D-244): whose it
// is, what it trades, and when it is too late for it.
type AskedOrder struct {
	Request execution.Request
	Agent   fiefsapp.AgentID
	Sleeve  fiefsapp.SleeveID
	Thesis  string
	Account ledger.AccountID
	// Fee is what is reserved for the broker's fee (fiefs.Reservation.OrderFee). The agent
	// has a say in it, and the broker may charge another.
	Fee kernel.Money
	// ExpiresAt is the intent's own expiry, zero for none.
	ExpiresAt time.Time
}

// OrderRequests puts the orders that wait for the owner before them.
type OrderRequests interface {
	// RequestOrder asks for the approval of o, which can be given before until. Asking
	// again for what is open already changes nothing. It is part of the transaction ctx
	// carries, and what the core still owes for an earlier request of the same intent is
	// done in it first (OrderAsking.EndOrder).
	RequestOrder(ctx context.Context, o *AskedOrder, until time.Time) error
	// OrdersAsked tells of an intent whether the owner is asked to approve its order now.
	// It sees what the transaction ctx carries did.
	OrdersAsked(ctx context.Context) (func(execution.IntentID) bool, error)
	// OrdersEnding tells of an intent whether a request about its order ended after since,
	// denied or out of time, and OrderAsking.EndOrder wasn't done for it yet.
	OrdersEnding(ctx context.Context, since time.Time) (func(execution.IntentID) bool, error)
}

// OrderAsking is how the orders of a fief in approve-each mode get the owner's approval
// (D-244), and how that routes them (D-277). The core asks by itself, once an intent waits:
// no agent and nobody else has a way to.
type OrderAsking struct {
	ledger    *BudgetLedger
	calendars Calendars
	requests  OrderRequests
}

// NewOrderAsking returns the use cases over l, with the ends of the trading sessions told
// by calendars and each request put before the owner by requests.
func NewOrderAsking(l *BudgetLedger, calendars Calendars, requests OrderRequests) *OrderAsking {
	return &OrderAsking{ledger: l, calendars: calendars, requests: requests}
}

// AskWaiting asks for the approval of every intent that waits for the owner's. One that
// can't be asked for now doesn't keep the others from it, and is asked for the next time:
// NotAsked says of which fiefs there are any. One that only has to wait its turn
// (ErrTooManyAsked) is no failure.
// Asking again changes nothing for what was asked before, and one past its expiry is left to
// whoever ends those (BudgetLedger.Waiting).
func (a *OrderAsking) AskWaiting(ctx context.Context) error {
	all, err := a.ledger.Waiting(ctx)
	if err != nil {
		return err
	}
	var failed []error
	for i := range all {
		if all[i].State != execution.StateAwaitingApproval {
			continue
		}
		switch err := a.AskOrder(ctx, all[i].Intent); {
		case err == nil, errors.Is(err, ErrNotAsked), errors.Is(err, ErrExpired), errors.Is(err, ErrTooManyAsked):
		default:
			failed = append(failed, err)
		}
	}
	return errors.Join(failed...)
}

// AskOrder asks for the approval of the order of the intent id. The request lives until the
// session the order would trade in closes, or until the intent's own expiry if that comes
// first (D-276). Without knowing when that is, nothing is asked. It fails with ErrNotAsked
// for an intent that no approval is asked for, with ErrExpired for one past its expiry, and
// with ErrTooManyAsked while the owner is asked about MaxAsked others of its fief.
func (a *OrderAsking) AskOrder(ctx context.Context, id execution.IntentID) error {
	if err := a.askOrder(ctx, id); err != nil {
		return fmt.Errorf("asking for the approval of an order: %w", err)
	}
	return nil
}

// askedOrder is the order of p's intent, of the fief of rec.
// It fails with ErrCorrupt when nothing is reserved for it.
func askedOrder(rec *fiefsapp.Record, p *Placed) (*AskedOrder, error) {
	held, ok := rec.Fief.Budget.Reservation(p.Intent.Decision.Reservation)
	if !ok {
		return nil, fmt.Errorf("%w: an intent that waits has no reservation", ErrCorrupt)
	}
	return &AskedOrder{
		Request: p.Intent.Request, Agent: rec.Agent, Sleeve: rec.Sleeve, Thesis: rec.Thesis, Account: rec.Fief.Account,
		Fee: held.OrderFee(), ExpiresAt: p.ExpiresAt,
	}, nil
}

// takeMarketWait is how long taking an approval waits for the rules and the market data
// before it holds anything, and takeLockWait how long for a lock after that. Both together
// stay below what the approvals give a taker, so that a market that doesn't answer is known
// to be missing, and the request waits.
const (
	takeMarketWait = 4 * time.Second
	takeLockWait   = 3 * time.Second
)

// TakeOrder has the owner's approval by route the intent id, as BudgetLedger.Approve does:
// the rules check it once more (D-277). The rules and the market data are read first, while
// nothing is held. approve uses the approval up for the order it is given, made anew from
// what is stored, and is called last, in the transaction that routes the intent, the
// caller's when ctx carries one: when it fails, nothing changes. For an outcome other than
// execution.ApprovalRouted it isn't called: an intent that a rule denies is released all
// the same, and one that can't be checked keeps waiting. OrderRefusalOf says of a failure
// whether a rule is behind it.
func (a *OrderAsking) TakeOrder(ctx context.Context, by fiefs.Approval, id execution.IntentID, approve func(context.Context, *AskedOrder) error) (execution.ApprovalResult, error) {
	l := a.ledger
	was, err := l.store.Intent(ctx, id)
	if err != nil {
		return execution.ApprovalResult{}, fmt.Errorf("reading the intent: %w", err)
	}
	book, err := a.readMarket(ctx, &was.Intent)
	if err != nil {
		return execution.ApprovalResult{}, fmt.Errorf("taking the approval of an order: %w", err)
	}
	var out Approved
	err = l.fiefs.InTxWaiting(ctx, takeLockWait, func(ctx context.Context) error {
		var (
			made *AskedOrder
			bad  error
		)
		out, bad = l.approveWith(ctx, id, by, book, func(s *step, p *Placed) error {
			if !waitsForApproval(&s.was.Fief, &p.Intent) {
				return ErrNotAsked
			}
			s.taking = id
			var unreserved error
			made, unreserved = askedOrder(s.was, p)
			return unreserved
		})
		switch {
		case bad != nil:
			return bad
		case out.Repeated:
			return fiefsapp.ErrApprovalUsed
		case out.Result.Outcome != execution.ApprovalRouted:
			return nil
		}
		return approve(ctx, made)
	})
	if err != nil {
		return execution.ApprovalResult{}, fmt.Errorf("taking the approval of an order: %w", err)
	}
	return out.Result, nil
}

// Unsent returns the approvals of orders that may not have been sent yet: the only ones there
// is anything of to take back (Gateway.VoidApproval).
func (a *OrderAsking) Unsent(ctx context.Context) ([]fiefs.Approval, error) {
	out, err := a.ledger.store.Unsent(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the approved orders not sent yet: %w", err)
	}
	return out, nil
}

// EndOrder releases the intent id, whose request ended without an approval: on EventDeny as
// the owner denied it, and on EventExpire as it expired (D-249). One that waits no more
// stays as it is, and so does one of a fief in manual mode: its request was from before that,
// and the owner may have placed the order by hand since (D-269).
func (a *OrderAsking) EndOrder(ctx context.Context, id execution.IntentID, on execution.Event) error {
	to := (*execution.Intent).Expire
	if on == execution.EventDeny {
		to = (*execution.Intent).Deny
	}
	_, err := a.ledger.onIntent(ctx, id, a.ledger.change, func(_ context.Context, s *step, p *Placed) error {
		if p.Intent.State != execution.StateAwaitingApproval || s.was.Fief.Mode == fiefs.ModeManual {
			s.same = true
			return nil
		}
		s.answers = on == execution.EventDeny
		return s.release(p, to)
	})
	if err != nil {
		return fmt.Errorf("ending an order that wasn't approved: %w", err)
	}
	return nil
}

func (a *OrderAsking) askOrder(ctx context.Context, id execution.IntentID) error {
	l := a.ledger
	was, err := l.store.Intent(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the intent: %w", err)
	}
	at, err := l.now(ctx)
	if err != nil {
		return err
	}
	until, err := a.calendars.NextClose(ctx, was.Intent.Instrument, at)
	if err != nil {
		return fmt.Errorf("finding the end of the session: %w", err)
	}
	return l.fiefs.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the caller says what failed
		rec, err := l.fiefs.Lock(ctx, was.Intent.Fief)
		if err != nil {
			return fmt.Errorf("locking the fief: %w", err)
		}
		p, err := a.waiting(ctx, &rec, id)
		if err != nil {
			return err
		}
		if !p.ExpiresAt.IsZero() && p.ExpiresAt.Before(until) {
			until = p.ExpiresAt
		}
		if !at.Before(until) {
			return ErrExpired
		}
		err = a.putBeforeOwner(ctx, &rec, &p, until)
		if err != nil {
			return err
		}
		// An earlier request that ended may have released the intent only now.
		_, err = a.waiting(ctx, &rec, id)
		return err
	})
}

// putBeforeOwner asks the owner about p, of the fief of rec, until until, if there is room for
// another of its orders (checkRoom).
func (a *OrderAsking) putBeforeOwner(ctx context.Context, rec *fiefsapp.Record, p *Placed, until time.Time) error {
	open, err := a.ledger.store.Open(ctx, rec.Fief.ID)
	if err != nil {
		return fmt.Errorf("reading the fief's open intents: %w", err)
	}
	isAsked, err := a.requests.OrdersAsked(ctx)
	if err != nil {
		return fmt.Errorf("listing the orders the owner is asked about: %w", err)
	}
	err = checkRoom(open, p.Intent.ID, isAsked)
	if err != nil {
		return err
	}
	order, err := askedOrder(rec, p)
	if err != nil {
		return err
	}
	if err = a.requests.RequestOrder(ctx, order, until); err != nil {
		return fmt.Errorf("putting it before the owner: %w", err)
	}
	return nil
}

// waiting returns the intent id of the fief of rec, or fails with ErrNotAsked unless it
// waits for an approval now.
func (a *OrderAsking) waiting(ctx context.Context, rec *fiefsapp.Record, id execution.IntentID) (Placed, error) {
	p, err := a.ledger.store.Intent(ctx, id)
	if err != nil {
		return Placed{}, fmt.Errorf("reading the intent: %w", err)
	}
	if rec.Fief.State != fiefs.StateActive || !waitsForApproval(&rec.Fief, &p.Intent) {
		return Placed{}, ErrNotAsked
	}
	return p, nil
}

// waitsForApproval says whether the agent's intent i of the fief f waits for the owner to
// approve it, and not to place it by hand.
func waitsForApproval(f *fiefs.Fief, i *execution.Intent) bool {
	return i.State == execution.StateAwaitingApproval && i.Origin == execution.OriginAgent && f.Mode != fiefs.ModeManual
}

// readMarket reads what the intent is checked with, and gives up in time.
func (a *OrderAsking) readMarket(ctx context.Context, i *execution.Intent) (*rulebook, error) {
	short, cancel := context.WithTimeout(ctx, takeMarketWait)
	defer cancel()
	book, err := a.ledger.rulebookToRoute(short, i)
	if err != nil && short.Err() != nil && ctx.Err() == nil {
		return nil, fmt.Errorf("%w: it took too long: %w", ErrUnavailable, err)
	}
	return book, err
}

// ruleOrderState names the rule that an order has to wait for the approval.
const ruleOrderState = "order_state"

// orderRefusal is a failure of TakeOrder with the rule it comes from.
type orderRefusal struct {
	err error
	by  fiefsapp.Refusal
}

// orderRefusals say which rule each failure that only an order has comes from.
func orderRefusals() []orderRefusal {
	return []orderRefusal{
		{ErrNotAsked, fiefsapp.Refusal{Rule: ruleOrderState}},
		// Before ErrUnavailable, which it is too: it says what is missing.
		{fiefsapp.ErrAgentUnknown, fiefsapp.Refusal{Rule: "agent_installed", Reason: "unknown"}},
		{ErrUnavailable, fiefsapp.Refusal{Rule: "pre_trade_rules", Reason: "unavailable"}},
		{fiefs.ErrNotActive, fiefsapp.Refusal{Rule: "fief_state", Reason: "not_active"}},
		{ErrExpired, fiefsapp.Refusal{Rule: "order_expired"}},
	}
}

// OrderDenialRules returns the rules that end a request about an order and none about a fief,
// but for the pre-trade rules it is checked against (fiefsapp.DenialRules).
func OrderDenialRules() []string {
	var out []string
	for _, r := range orderRefusals() {
		if r.by.Reason == "" {
			out = append(out, r.by.Rule)
		}
	}
	return out
}

// OrderRefusalOf returns the rule that err, a failure of TakeOrder, comes from, as
// fiefsapp.RefusalOf does. While the fief isn't active the request waits: the owner may make
// it active again before the intent expires.
func OrderRefusalOf(err error) (fiefsapp.Refusal, bool) {
	if _, wrong := errors.AsType[*execution.TransitionError](err); wrong {
		return fiefsapp.Refusal{Rule: ruleOrderState}, true
	}
	for _, r := range orderRefusals() {
		if errors.Is(err, r.err) {
			return r.by, true
		}
	}
	return fiefsapp.RefusalOf(err)
}
