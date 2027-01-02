package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/orchestration/app/agenttools"
	orchestrationconnect "github.com/arkadiuss/openfief/internal/orchestration/connectapi"
)

// withAgentTools returns h with the agents' half of the core mounted next to it (D-253), for the
// plugins that agents verifies. Nothing may store its responses. Without trading it does nothing
// but tell them so: every call of an agent's is unimplemented.
func withAgentTools(h http.Handler, t *trading, agents orchestrationconnect.Agents, log *slog.Logger) http.Handler {
	path, handler := orchestrationconnect.NewUnserved(agents, log)
	if t != nil {
		path, handler = orchestrationconnect.New(t.tools, agents, log)
	}
	mux := http.NewServeMux()
	mux.Handle(path, noStore(handler))
	mux.Handle("/", h)
	return mux
}

// agentFiefs reads the fiefs for their agents.
type agentFiefs struct {
	fiefs  fiefScope
	theses thesisReader
	// leases says which install a fief is leased to: *fiefsapp.Fiefs.
	leases interface {
		SentBy(ctx context.Context, r *fiefsapp.Record, install string) error
	}
}

var _ agenttools.Fiefs = (*agentFiefs)(nil)

// Leased says whether the fief is leased to the install, and that one is installed now.
func (a *agentFiefs) Leased(ctx context.Context, fief fiefs.ID, install string) (bool, error) {
	r, err := a.fiefs.Read(ctx, fief)
	if err != nil {
		return false, fmt.Errorf("the agent's fief: %w", err)
	}
	err = a.leases.SentBy(ctx, &r, install)
	if errors.Is(err, fiefsapp.ErrAgentReplaced) || errors.Is(err, fiefsapp.ErrAgentNotInstalled) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("whose the fief is: %w", err)
	}
	return true, nil
}

// Fief returns the fief with every limit the owner set, by the rules in force.
func (a *agentFiefs) Fief(ctx context.Context, fief fiefs.ID) (agenttools.Fief, error) {
	r, err := a.fiefs.Read(ctx, fief)
	if err != nil {
		return agenttools.Fief{}, fmt.Errorf("the agent's fief: %w", err)
	}
	set, err := a.fiefs.RuleSet(ctx, fief)
	if err == nil {
		err = set.InForce()
	}
	if err != nil {
		return agenttools.Fief{}, fmt.Errorf("the rules of the agent's fief: %w", err)
	}
	return agentFiefView(&r, &set.Rules), nil
}

// agentFiefView returns what the fief's agent is told of it.
func agentFiefView(r *fiefsapp.Record, rules *fiefs.RuleSet) agenttools.Fief {
	spec, budget := rules.Spec(), r.Fief.Budget.Record()
	out := agenttools.Fief{
		Mode: r.Fief.Mode, Lease: budget.Lease, Available: r.Fief.Budget.Available(),
		Limits: agenttools.Limits{
			Sides: spec.Sides, MaxBuy: spec.MaxNotional, Expires: spec.Expires, BandPercent: spec.BandPercent,
			MaxIntents: spec.MaxIntents, Window: spec.Window, MinTurnover: spec.MinTurnover, DrawdownPercent: r.Fief.DrawdownLimit,
		},
	}
	if ceiling, ok := r.Fief.Budget.Ceiling(); ok {
		out.Limits.Ceiling = &ceiling
	}
	for _, in := range spec.Instruments {
		out.Instruments = append(out.Instruments, agentInstrument(in))
	}
	for i := range budget.Holdings {
		h := &budget.Holdings[i]
		out.Holdings = append(out.Holdings, agenttools.Holding{
			Instrument: agentInstrument(h.Instrument), Quantity: h.Units, Free: r.Fief.Budget.FreeUnits(h.Instrument),
			Cost: costOf(r.Lots, h.Instrument, budget.Lease.Currency()),
		})
	}
	return out
}

func agentInstrument(in ledger.Instrument) agenttools.Instrument {
	return agenttools.Instrument{ISIN: in.ISIN.String(), Symbol: in.Symbol}
}

// Thesis returns the latest version of the fief's thesis.
func (a *agentFiefs) Thesis(ctx context.Context, fief fiefs.ID) (agenttools.Thesis, error) {
	r, err := a.fiefs.Read(ctx, fief)
	if err != nil {
		return agenttools.Thesis{}, fmt.Errorf("the agent's fief: %w", err)
	}
	t, err := a.theses.Get(ctx, r.Thesis)
	if err != nil {
		return agenttools.Thesis{}, fmt.Errorf("the thesis of the agent's fief: %w", err)
	}
	latest := t.Latest()
	return agenttools.Thesis{Version: latest.Number, Draft: latest.Draft}, nil
}

// agentPrices reads the closes that are stored of an instrument.
type agentPrices struct {
	prices pricesBetween
	// closes knows which of them another source disputes (D-112).
	closes *storedCloses
}

var _ agenttools.Prices = (*agentPrices)(nil)

// Closes returns the closes of the days, without those that are disputed.
func (a *agentPrices) Closes(ctx context.Context, in agenttools.Instrument, from, to kernel.Date) ([]agenttools.Price, error) {
	name := in.ISIN + "/" + in.Symbol
	stored, err := a.prices.PricesBetween(ctx, name, from, to)
	if err != nil {
		return nil, fmt.Errorf("the stored closes: %w", err)
	}
	disputed, err := a.closes.DisputedDays(ctx, []string{name}, from)
	if err != nil {
		return nil, err
	}
	out := make([]agenttools.Price, 0, len(stored))
	for i := range stored {
		if p := &stored[i]; !disputed[name][p.Date] {
			out = append(out, agenttools.Price{Day: p.Date, Close: p.Close})
		}
	}
	return out, nil
}

// agentIntents is the order gateway as an agent reaches it. An intent is known to its agent by the
// ID that this one gave it, and to the core by the one that execution.NewIntentID makes of it, the
// fief and the install: so no agent can name another's.
type agentIntents struct {
	taker intentTaker
	// ends has an intent ended: *executionapp.Gateway.
	ends interface {
		Cancel(ctx context.Context, fief fiefs.ID, id execution.IntentID, event execution.Event) error
	}
	sent interface {
		Sent(ctx context.Context, q *executionapp.SentQuery) ([]executionapp.ListedIntent, error)
		Intent(ctx context.Context, id execution.IntentID) (executionapp.Placed, error)
	}
	log *slog.Logger
}

var _ agenttools.Intents = (*agentIntents)(nil)

// Submit sends the intent to the order gateway. Why it wasn't taken is told as a code alone
// (executionapp.ForAgent), and the rest is logged without what the agent wrote. With an error that no
// code is for, such as a commit whose answer got lost, the intent may have been taken: Submit fails
// then, so that the agent sends it again under the same ID, which says whether it was.
func (a *agentIntents) Submit(ctx context.Context, by agenttools.Sender, i *agenttools.NewIntent) (agenttools.Answer, error) {
	isin, err := ledger.ParseISIN(i.Instrument.ISIN)
	if err != nil {
		return agenttools.Answer{Refusal: agenttools.RefusalInvalid}, nil //nolint:nilerr // an answer to the agent
	}
	s, err := executionapp.FromAgent(by.Install, &execution.Request{
		ID: execution.IntentID(i.ID), Fief: by.Fief, Instrument: ledger.Instrument{ISIN: isin, Symbol: i.Instrument.Symbol},
		Side: execution.Side(i.Side), Quantity: i.Quantity, Limit: i.Limit, ThesisVersion: i.ThesisVersion,
	}, kernel.NewMoney(kernel.Decimal{}, i.Limit.Currency()), i.Expires)
	if err == nil {
		s.Wake = int64(by.Wake)
		_, err = a.taker.Submit(ctx, s)
	}
	if err != nil {
		return a.notTaken(ctx, by.Fief, err)
	}
	taken, err := a.Intent(ctx, by, i.ID)
	if err != nil {
		return agenttools.Answer{}, fmt.Errorf("reading the intent that was taken: %w", err)
	}
	return agenttools.Answer{Intent: &taken}, nil
}

// Intent returns the intent the sender calls id.
func (a *agentIntents) Intent(ctx context.Context, by agenttools.Sender, id string) (agenttools.Intent, error) {
	own, err := execution.NewIntentID(by.Fief, by.Install, id)
	if err != nil {
		return agenttools.Intent{}, agenttools.ErrUnknownIntent
	}
	listed, err := a.sent.Sent(ctx, &executionapp.SentQuery{Fief: by.Fief, Install: by.Install, Only: own, Limit: 1})
	if err != nil {
		return agenttools.Intent{}, fmt.Errorf("finding the agent's intent: %w", err)
	}
	if len(listed) == 0 {
		return agenttools.Intent{}, agenttools.ErrUnknownIntent
	}
	return a.read(ctx, &listed[0])
}

// List returns a page of the sender's intents.
func (a *agentIntents) List(ctx context.Context, by agenttools.Sender, p agenttools.Page) ([]agenttools.Intent, error) {
	q := &executionapp.SentQuery{Fief: by.Fief, Install: by.Install, Open: p.Open, Limit: p.Limit}
	if p.After != "" {
		var err error
		if q.After, err = execution.NewIntentID(by.Fief, by.Install, p.After); err != nil {
			return nil, agenttools.ErrUnknownIntent
		}
	}
	listed, err := a.sent.Sent(ctx, q)
	if errors.Is(err, executionapp.ErrUnknownIntent) {
		return nil, agenttools.ErrUnknownIntent
	}
	if err != nil {
		return nil, fmt.Errorf("listing the agent's intents: %w", err)
	}
	out := make([]agenttools.Intent, 0, len(listed))
	for i := range listed {
		one, err := a.read(ctx, &listed[i])
		if err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return out, nil
}

// Withdraw ends the intent the sender calls id, as far as an agent can: an order that the owner
// placed by hand, or that a transaction waiting for their answer may be, stays (D-291).
func (a *agentIntents) Withdraw(ctx context.Context, by agenttools.Sender, id string) error {
	if _, err := a.Intent(ctx, by, id); err != nil {
		return err
	}
	own, err := execution.NewIntentID(by.Fief, by.Install, id)
	if err != nil {
		return agenttools.ErrUnknownIntent
	}
	err = a.ends.Cancel(ctx, by.Fief, own, execution.EventCancel)
	switch {
	case err == nil, errors.Is(err, executionapp.ErrHeldForOwner), errors.Is(err, execution.ErrTransition):
		return nil
	case errors.Is(err, executionapp.ErrNoConnection):
		if p, bad := a.sent.Intent(ctx, own); bad == nil && p.Intent.Route == execution.RouteByHand {
			return nil
		}
	}
	return fmt.Errorf("withdrawing the agent's intent: %w", err)
}

// SentAs returns the sender's own ID of the intent, whose mark says who sent it: an earlier install
// may have called one of its own the same, and the owner's sale is nobody's.
func (*agentIntents) SentAs(by agenttools.Sender, event string) string {
	name := execution.IntentID(event).SentAs()
	if own, err := execution.NewIntentID(by.Fief, by.Install, name); err != nil || string(own) != event {
		return ""
	}
	return name
}

func (a *agentIntents) read(ctx context.Context, l *executionapp.ListedIntent) (agenttools.Intent, error) {
	p, err := a.sent.Intent(ctx, l.ID)
	if err != nil {
		return agenttools.Intent{}, fmt.Errorf("reading the agent's intent: %w", err)
	}
	out := agentIntentView(&p)
	out.Submitted = l.SubmittedAt
	return out, nil
}

// agentIntentView returns what the agent that sent p is told of it, but for when.
func agentIntentView(p *executionapp.Placed) agenttools.Intent {
	i := &p.Intent
	out := agenttools.Intent{
		NewIntent: agenttools.NewIntent{
			ID: i.ID.SentAs(), Instrument: agentInstrument(i.Instrument), Side: fiefs.Side(i.Side), Quantity: i.Quantity, Limit: i.Limit,
			ThesisVersion: i.ThesisVersion, Expires: p.ExpiresAt,
		},
		Status: agentIntentStatus(p),
	}
	switch {
	case i.State == execution.StateRejected:
		out.DeniedBy = ruleNames(i.Decision.Rules)
	case out.Status == agenttools.StatusEnded && i.RoutingDecision.Outcome == execution.OutcomeDeny:
		out.DeniedBy = ruleNames(i.RoutingDecision.Rules)
	}
	if p.Order == nil {
		return out
	}
	out.Filled = p.Order.Filled()
	for k := range p.Order.Fills {
		f := &p.Order.Fills[k]
		out.Fills = append(out.Fills, agenttools.Fill{Quantity: f.Quantity, Price: f.Price, Fee: f.Fee, At: f.At})
	}
	slices.SortStableFunc(out.Fills, func(a, b agenttools.Fill) int { return a.At.Compare(b.At) })
	return out
}

func ruleNames(rules []execution.RuleID) []string {
	out := make([]string, 0, len(rules))
	for _, r := range rules {
		out = append(out, string(r))
	}
	return out
}

// agentIntentStatus returns where the intent and its order stand, as the contract says it.
func agentIntentStatus(p *executionapp.Placed) agenttools.Status {
	if p.Order != nil {
		return agentOrderStatus(p.Order)
	}
	switch p.Intent.State {
	case execution.StateRejected:
		return agenttools.StatusRejected
	case execution.StateSubmitted, execution.StateReserved:
		return agenttools.StatusReserved
	case execution.StateAwaitingApproval:
		return agenttools.StatusAwaitingOwner
	case execution.StateRouted:
		return agenttools.StatusRouted
	case execution.StateReleased:
	}
	return agenttools.StatusEnded
}

// agentOrderStatus returns where an intent with the order o stands.
func agentOrderStatus(o *execution.Order) agenttools.Status {
	switch o.State {
	case execution.OrderWorking:
		return agenttools.StatusWorking
	case execution.OrderPartiallyFilled:
		return agenttools.StatusPartlyFilled
	case execution.OrderFilled, execution.OrderCancelled, execution.OrderCommitted, execution.OrderReconciled:
	}
	// What the cancel confirmed as filled counts, though the broker hasn't reported each fill yet.
	filled := o.Filled().Add(o.Pending())
	switch {
	case filled.IsZero():
		return agenttools.StatusEnded
	case filled.Cmp(o.Quantity) < 0:
		return agenttools.StatusCancelled
	}
	return agenttools.StatusFilled
}

// notTaken returns the refusal that err is, or fails when none is.
func (a *agentIntents) notTaken(ctx context.Context, fief fiefs.ID, err error) (agenttools.Answer, error) {
	code := executionapp.ForAgent("", nil, err).Code
	if code == executionapp.AgentUnavailable || code == executionapp.AgentFailed {
		a.log.LogAttrs(ctx, slog.LevelWarn, "an agent's intent wasn't taken, or nobody knows", slog.String("fief", string(fief)), slog.String("code", string(code)),
			slog.String("why", kernel.LogSafe(err, executionapp.ErrUnavailable, fiefsapp.ErrAgentsOff, fiefsapp.ErrBusy, context.Canceled, context.DeadlineExceeded)))
	}
	if code == executionapp.AgentFailed {
		return agenttools.Answer{}, fmt.Errorf("whether the agent's intent was taken: %w", err)
	}
	return agenttools.Answer{Refusal: agenttools.Refusal(code)}, nil
}
