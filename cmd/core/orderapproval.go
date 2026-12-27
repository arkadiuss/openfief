package main

import (
	"context"
	"fmt"
	"time"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// orderApprovals joins the orders of fiefs in approve-each mode to the approvals, as
// fiefApprovals joins the fiefs' changes, and its parts are set the same way.
//
// serve makes one with the trading alone (tradingApprovals).
type orderApprovals struct {
	approvals *identityapp.Approvals
	asking    *executionapp.OrderAsking
	gateway   *executionapp.Gateway
}

var (
	_ executionapp.OrderRequests = (*orderApprovals)(nil)
	_ attentionapp.UnaskedOrders = (*orderApprovals)(nil)
)

// RequestOrder puts an order before the owner until the time until.
func (o *orderApprovals) RequestOrder(ctx context.Context, a *executionapp.AskedOrder, until time.Time) error {
	f := orderFormat()
	item, err := f.item(a)
	if err != nil {
		return err
	}
	if _, err := o.approvals.Request(ctx, item, until); err != nil {
		return fmt.Errorf("putting it before the owner: %w", err)
	}
	return nil
}

// OrdersAsked tells of an intent whether a request about its order waits for the owner.
func (o *orderApprovals) OrdersAsked(ctx context.Context) (func(execution.IntentID) bool, error) {
	subjects, err := o.approvals.PendingSubjects(ctx, approvals.KindOrder)
	if err != nil {
		return nil, err //nolint:wrapcheck // the approvals say what failed
	}
	return amongOrders(subjects), nil
}

// OrdersEnding tells of an intent whether a request about its order ended after since and the
// intent isn't released for it yet.
func (o *orderApprovals) OrdersEnding(ctx context.Context, since time.Time) (func(execution.IntentID) bool, error) {
	subjects, err := o.approvals.EndingSubjects(ctx, approvals.KindOrder, since)
	if err != nil {
		return nil, err //nolint:wrapcheck // the approvals say what failed
	}
	return amongOrders(subjects), nil
}

// amongOrders tells of an intent whether its order is among subjects.
func amongOrders(subjects map[string]bool) func(execution.IntentID) bool {
	return func(id execution.IntentID) bool { return subjects[approvals.OrderSubject(string(id))] }
}

// FiefsNotAsked returns the fiefs with an order that waits and that the owner isn't asked
// about, for the attention item that says so.
func (o *orderApprovals) FiefsNotAsked(ctx context.Context) ([]string, error) {
	found, err := o.asking.NotAsked(ctx)
	if err != nil {
		return nil, fmt.Errorf("looking for orders the owner isn't asked about: %w", err)
	}
	out := make([]string, 0, len(found))
	for _, id := range found {
		out = append(out, string(id))
	}
	return out, nil
}

// kinds returns the kind of approval of an order. How long a request lives the core says for
// each (D-276). One that the owner denies, or lets expire, releases its intent. An order that
// is approved and was never tried is withdrawn when the passkey that signed it is removed or the
// owner takes every approval back.
func (o *orderApprovals) kinds() identityapp.ApprovalKinds {
	return identityapp.ApprovalKinds{approvals.KindOrder: {
		MaxContent: approvals.MaxContent, RecheckAtApproval: true, Taker: orderTaker{o}, Ender: orderEnder{o},
		Voider: voiderFunc(func(ctx context.Context, used *identity.Approval) error {
			id, err := intentOf(&used.Request)
			if err != nil {
				return err
			}
			why, err := voidingOf(ctx, o.approvals, used.Request.ID)
			if err != nil {
				return err
			}
			return o.gateway.VoidApproval(ctx, id, fiefs.Approval(used.Request.ID), why)
		}),
		Unacted: o.unsent,
	}}
}

// unsent returns the approvals of orders not sent yet. An owner approves orders without end, so
// the removal of a passkey must not go through all it ever signed.
func (o *orderApprovals) unsent(ctx context.Context) ([]identity.ApprovalID, error) {
	found, err := o.asking.Unsent(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the use case says what failed
	}
	out := make([]identity.ApprovalID, 0, len(found))
	for _, id := range found {
		out = append(out, identity.ApprovalID(id))
	}
	return out, nil
}

// orderTaker routes an order as the owner approves it.
type orderTaker struct{ of *orderApprovals }

// TakeApproval has the budget ledger check the order once more and route it, and says which
// rule kept it from that. An order that a rule denies ends with its approval.
func (t orderTaker) TakeApproval(ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve) (identity.ApprovalVerdict, error) {
	id, err := intentOf(r)
	if err != nil {
		return identity.ApprovalVerdict{}, err
	}
	f := orderFormat()
	got, err := t.of.asking.TakeOrder(ctx, fiefs.Approval(r.ID), id, func(ctx context.Context, made *executionapp.AskedOrder) error {
		item, bad := f.item(made)
		if bad != nil {
			return bad
		}
		return approve(ctx, item)
	})
	if err != nil {
		return refusedAs(err, executionapp.OrderRefusalOf)
	}
	return orderVerdict(&got), nil
}

// orderVerdict returns what came of the second check of an order, as the approvals say it:
// with the first rule that denies it, or that lacks its data. One that names no rule is none
// that the approvals accept.
func orderVerdict(r *execution.ApprovalResult) identity.ApprovalVerdict {
	switch r.Outcome {
	case execution.ApprovalRouted:
		return identity.ApprovalVerdict{Outcome: identity.ApprovalTaken}
	case execution.ApprovalDenied:
		out := identity.ApprovalVerdict{Outcome: identity.ApprovalRuledOut}
		if rules := r.Intent.RoutingDecision.Rules; len(rules) > 0 {
			out.Rule = string(rules[0])
		}
		return out
	case execution.ApprovalNotTaken:
		out := identity.ApprovalVerdict{Outcome: identity.ApprovalNotTaken}
		if len(r.Missing) > 0 {
			out.Rule, out.Reason = string(r.Missing[0].Rule), string(r.Missing[0].Data)
		}
		return out
	}
	return identity.ApprovalVerdict{}
}

// orderEnder releases the intent whose request the owner denied, or let expire.
type orderEnder struct{ of *orderApprovals }

// ApprovalEnded releases the intent of the request that ended. One that ended otherwise, as
// when a newer request took its place or the owner took every approval back, leaves the intent
// waiting, and it is asked for anew.
func (e orderEnder) ApprovalEnded(ctx context.Context, ended *identity.Approval) error {
	var on execution.Event
	switch ended.State { //nolint:exhaustive // the two that decide on the intent
	case identity.ApprovalDenied:
		on = execution.EventDeny
	case identity.ApprovalExpired:
		on = execution.EventExpire
	default:
		return nil
	}
	id, err := intentOf(&ended.Request)
	if err != nil {
		return err
	}
	return e.of.asking.EndOrder(ctx, id, on) //nolint:wrapcheck // the use case says what failed
}

func orderFormat() fiefFormat[executionapp.AskedOrder, approvals.Order] {
	return fiefFormat[executionapp.AskedOrder, approvals.Order]{
		kind: approvals.KindOrder, format: approvals.FormatOrder,
		subject: func(o *executionapp.AskedOrder) string { return approvals.OrderSubject(string(o.Request.ID)) },
		to:      signedOrder,
	}
}

// signedOrder returns o in the format the owner signs.
func signedOrder(o *executionapp.AskedOrder) approvals.Order {
	r := &o.Request
	out := approvals.Order{
		Fief: string(r.Fief), Agent: string(o.Agent), Sleeve: string(o.Sleeve), Thesis: o.Thesis, Account: string(o.Account),
		Intent: approvals.Quote(string(r.ID)), ThesisVersion: r.ThesisVersion, Side: string(r.Side),
		ISIN: r.Instrument.ISIN.String(), Symbol: approvals.Quote(r.Instrument.Symbol), Units: r.Quantity.String(), Limit: signedAmount(r.Limit), Fee: signedAmount(o.Fee),
	}
	if !o.ExpiresAt.IsZero() {
		out.ExpiresAt = approvals.WriteMoment(o.ExpiresAt)
	}
	return out
}

// intentOf returns the intent whose order the request is about.
func intentOf(r *identity.ApprovalRequest) (execution.IntentID, error) {
	content, err := approvals.Decode[approvals.Order](r.Item.Content.Bytes)
	if err != nil {
		return "", fmt.Errorf("reading what was signed: %w", err)
	}
	id, err := approvals.Unquote(content.Intent)
	if err != nil {
		return "", fmt.Errorf("reading what was signed: %w", err)
	}
	return execution.IntentID(id), nil
}
