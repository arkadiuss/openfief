package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// RequestReapproval puts before the owner that a suspended fief becomes active again.
func (f *fiefApprovals) RequestReapproval(ctx context.Context, owner fiefsapp.OwnerSessionID, r *fiefsapp.Reapproval) (fiefsapp.RequestID, error) {
	id, err := requestFief(ctx, f.approvals, owner, reapprovalFormat(), r)
	why := fiefsapp.ErrTooMuchByHand
	if bare := *r; r.RuleChange != nil && err != nil {
		// What was settled may fit with the rule set the fief has.
		bare.RuleChange = nil
		if _, bad := approvals.Encode(signedReapproval(&bare)); bad == nil {
			why = fiefsapp.ErrTooManyRules
		}
	}
	return id, tooLong(err, why)
}

// tooLong returns err, as why when it is of a content that says more than an approval holds.
func tooLong(err, why error) error {
	if errors.Is(err, approvals.ErrTooLong) {
		return fmt.Errorf("%w: %w", why, err)
	}
	return err
}

func reapprovalFormat() fiefFormat[fiefsapp.Reapproval, approvals.Reapproval] {
	return fiefFormat[fiefsapp.Reapproval, approvals.Reapproval]{
		kind: approvals.KindReapproval, format: approvals.FormatReapproval,
		subject: func(r *fiefsapp.Reapproval) string { return string(r.Fief) }, to: signedReapproval, from: reapprovalOf,
	}
}

// Judged returns what the owner settled by hand of the fief, and how many differences with
// its broker were confirmed, with those that stand.
func (l fiefLedger) Judged(ctx context.Context, id fiefs.ID) (fiefsapp.Judged, error) {
	j, err := l.ledger.Judged(ctx, id)
	if err != nil {
		return fiefsapp.Judged{}, err //nolint:wrapcheck // the budget ledger says what failed
	}
	out := fiefsapp.Judged{Differences: j.Differences, Compared: j.Compared}
	for i := range j.Orders {
		p := &j.Orders[i]
		o := fiefsapp.SettledOrder{
			Intent: string(p.Intent.ID), Instrument: p.Intent.Instrument, Sale: p.Intent.Side == execution.SideSell, Units: p.Intent.Quantity, Limit: p.Intent.Limit,
		}
		if p.Order != nil {
			o.Filled = p.Order.Filled()
		}
		out.Orders = append(out.Orders, o)
	}
	for i := range j.Fills {
		u := &j.Fills[i]
		out.Fills = append(out.Fills, fiefsapp.AnsweredFill{
			ID: u.Fill.ID, Order: string(u.Order.BrokerID), Account: u.Order.Account, Side: string(u.Order.Side), Instrument: u.Order.Instrument,
			Units: u.Fill.Quantity, Price: u.Fill.Price,
		})
	}
	for i := range j.Standing {
		d := &j.Standing[i]
		s := fiefsapp.StandingDifference{
			Kind: string(d.Kind), Intent: string(d.Intent), Order: string(d.Order), Instrument: d.Instrument, Currency: d.Currency, Units: d.Units, Limit: d.Limit,
		}
		if !d.Kind.OfOrder() {
			s.Short = d.Ledger.Sub(d.Broker)
		}
		out.Standing = append(out.Standing, s)
	}
	return out, nil
}

// Reactivate makes the fief active again. What of a top-up is more than the lease lacks
// stays in the sleeve.
func (l fiefLedger) Reactivate(ctx context.Context, id fiefs.ID, r *fiefs.Reactivation) error {
	_, err := l.ledger.Reapprove(ctx, id, r)
	if errors.Is(err, executionapp.ErrByHandNotNamed) {
		return fmt.Errorf("%w: %w", fiefsapp.ErrAskedOtherwise, err)
	}
	return err //nolint:wrapcheck // the budget ledger says what failed
}

// signedReapproval returns r in the format the owner signs.
func signedReapproval(r *fiefsapp.Reapproval) approvals.Reapproval {
	out := approvals.Reapproval{
		Fief: string(r.Fief), Agent: string(r.Agent), Plugin: signedPlugin(&r.Install), Sleeve: string(r.Sleeve), Thesis: signedThesis(&r.Leased), Account: string(r.Account),
		Suspension: signedSuspension(&r.Suspension),
		Lease:      signedAmount(r.Lease), Was: signedAutonomy(&r.Was), To: signedAutonomy(&r.To),
		Worth: approvals.Worth{
			Oldest: signedDay(r.Worth.Oldest), Peak: signedAmount(r.Worth.Peak), Value: signedAmount(r.Worth.Value), Fall: r.Worth.Fall.String(),
		},
		TopUp: signedIfAny(r.TopUp), RestoreExitReserve: r.Restore, Rules: approvals.Rules{Now: r.Rules.Canonical(), Change: signedRuleChange(r.RuleChange)},
		SettledOrders: make([]approvals.SettledOrder, 0, len(r.Orders)), AnsweredFills: make([]approvals.AnsweredFill, 0, len(r.Fills)),
	}
	for i := range r.Orders {
		o := &r.Orders[i]
		side := execution.SideBuy
		if o.Sale {
			side = execution.SideSell
		}
		out.SettledOrders = append(out.SettledOrders, approvals.SettledOrder{
			Intent: approvals.Quote(o.Intent), Side: string(side), ISIN: o.Instrument.ISIN.String(), Symbol: approvals.Quote(o.Instrument.Symbol),
			Units: o.Units.String(), Filled: o.Filled.String(), Limit: signedAmount(o.Limit),
		})
	}
	for i := range r.Fills {
		f := &r.Fills[i]
		out.AnsweredFills = append(out.AnsweredFills, approvals.AnsweredFill{
			Fill: approvals.Quote(string(f.ID)), Order: approvals.Quote(f.Order), Account: approvals.Quote(string(f.Account)), Side: f.Side,
			ISIN: f.Instrument.ISIN.String(), Symbol: approvals.Quote(f.Instrument.Symbol), Units: f.Units.String(), Price: signedAmount(f.Price),
		})
	}
	return out
}

func signedSuspension(s *fiefsapp.SuspensionSeen) approvals.Suspension {
	out := approvals.Suspension{
		Cause: string(s.Cause), Change: s.Change, Breaches: s.Breaches, Differences: s.Differences, Kills: s.Kills,
		Compared: signedTime(s.Compared), Standing: make([]approvals.Difference, 0, len(s.Standing)),
	}
	for i := range s.Standing {
		d := &s.Standing[i]
		currency := ""
		if !d.Currency.IsZero() {
			currency = d.Currency.String()
		}
		out.Standing = append(out.Standing, approvals.Difference{
			Kind: d.Kind, Intent: approvals.Quote(d.Intent), Order: approvals.Quote(d.Order), ISIN: d.Instrument.ISIN.String(),
			Symbol: approvals.Quote(d.Instrument.Symbol), Currency: currency,
			Short: signedNumber(d.Short), Units: signedNumber(d.Units.Decimal()), Limit: signedIfAny(d.Limit),
		})
	}
	return out
}

// signedNumber returns n as the owner signs it, empty for zero.
func signedNumber(n kernel.Decimal) string {
	if n.IsZero() {
		return ""
	}
	return n.String()
}

// signedTime returns at as the owner signs it, to the second, empty for no time.
func signedTime(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.UTC().Format(time.RFC3339)
}

// timeOf reads what signedTime wrote.
func timeOf(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s) //nolint:wrapcheck // the caller says what can't be read
}

// signedDay returns d as the owner signs it, empty for no day.
func signedDay(d kernel.Date) string {
	if d.IsZero() {
		return ""
	}
	return d.String()
}

func signedAutonomy(a *fiefsapp.Autonomy) approvals.Autonomy {
	return approvals.Autonomy{Mode: string(a.Mode), Gains: string(a.Gains), Ceiling: signedIfAny(a.Ceiling), DrawdownLimit: a.DrawdownLimit.String()}
}

// reapprovalOf returns the reapproval that c says.
func reapprovalOf(c *approvals.Reapproval) (*fiefsapp.Reapproval, error) {
	p := &parts{}
	out := &fiefsapp.Reapproval{
		Leased: leasedOf(c.Fief, c.Agent, c.Sleeve, &c.Thesis, c.Account), Install: p.install(&c.Plugin), Lease: p.money(&c.Lease),
		Suspension: p.suspension(&c.Suspension),
		Was:        p.autonomy(&c.Was), To: p.autonomy(&c.To), TopUp: p.money(c.TopUp), Restore: c.RestoreExitReserve,
		Rules: partIfAny(p, c.Rules.Now, ruleSetOf), RuleChange: partIfAny(p, c.Rules.Change, ruleChangeOf),
		Worth: fiefsapp.WorthSeen{
			Valued: fiefsapp.Valued{
				Valuation: fiefs.Valuation{Peak: p.money(&c.Worth.Peak), Value: p.money(&c.Worth.Value)}, Oldest: partIfAny(p, c.Worth.Oldest, kernel.ParseDate),
			},
			Fall: part(p, c.Worth.Fall, kernel.ParseDecimal),
		},
	}
	for i := range c.SettledOrders {
		o := &c.SettledOrders[i]
		out.Orders = append(out.Orders, fiefsapp.SettledOrder{
			Intent: part(p, o.Intent, approvals.Unquote), Instrument: p.instrument(o.ISIN, o.Symbol), Sale: o.Side == string(execution.SideSell),
			Units: part(p, o.Units, kernel.ParseQuantity), Filled: part(p, o.Filled, kernel.ParseQuantity), Limit: p.money(&o.Limit),
		})
	}
	for i := range c.AnsweredFills {
		f := &c.AnsweredFills[i]
		out.Fills = append(out.Fills, fiefsapp.AnsweredFill{
			ID: fiefs.FillID(part(p, f.Fill, approvals.Unquote)), Order: part(p, f.Order, approvals.Unquote), Account: ledger.AccountID(part(p, f.Account, approvals.Unquote)),
			Side: f.Side, Instrument: p.instrument(f.ISIN, f.Symbol), Units: part(p, f.Units, kernel.ParseQuantity), Price: p.money(&f.Price),
		})
	}
	return out, p.err
}

// parts reads the parts of a content, and keeps the first that can't be read.
type parts struct{ err error }

// part reads one part of a content with parse.
func part[T any](p *parts, s string, parse func(string) (T, error)) T { //nolint:ireturn // T is a plain value
	v, err := parse(s)
	if err != nil && p.err == nil {
		p.err = fmt.Errorf("a part of it: %w", err)
	}
	return v
}

// partIfAny is part, and nothing for an empty part.
func partIfAny[T any](p *parts, s string, parse func(string) (T, error)) T { //nolint:ireturn // T is a plain value
	if s == "" {
		return *new(T)
	}
	return part(p, s, parse)
}

func (p *parts) suspension(s *approvals.Suspension) fiefsapp.SuspensionSeen {
	out := fiefsapp.SuspensionSeen{
		Cause: fiefs.Suspension(s.Cause), Change: s.Change, Breaches: s.Breaches, Differences: s.Differences, Kills: s.Kills,
		Compared: partIfAny(p, s.Compared, timeOf),
	}
	for i := range s.Standing {
		d := &s.Standing[i]
		out.Standing = append(out.Standing, fiefsapp.StandingDifference{
			Kind: d.Kind, Intent: part(p, d.Intent, approvals.Unquote), Order: part(p, d.Order, approvals.Unquote),
			Instrument: p.instrument(d.ISIN, d.Symbol), Currency: partIfAny(p, d.Currency, kernel.ParseCurrency), Short: partIfAny(p, d.Short, kernel.ParseDecimal),
			Units: partIfAny(p, d.Units, kernel.ParseQuantity), Limit: p.money(d.Limit),
		})
	}
	return out
}

// install reads the install of an agent's plugin.
func (p *parts) install(c *approvals.AgentPlugin) fiefsapp.AgentInstall {
	return fiefsapp.AgentInstall{UID: c.UID, Image: part(p, c.Image, approvals.Unquote), At: part(p, c.Installed, timeOf)}
}

// money reads an amount, none for nil.
func (p *parts) money(a *approvals.Amount) kernel.Money {
	m, err := moneyIfAny(a)
	if err != nil && p.err == nil {
		p.err = err
	}
	return m
}

func (p *parts) autonomy(a *approvals.Autonomy) fiefsapp.Autonomy {
	return fiefsapp.Autonomy{
		Mode: fiefs.Mode(a.Mode), Gains: fiefs.Gains(a.Gains), Ceiling: p.money(a.Ceiling), DrawdownLimit: part(p, a.DrawdownLimit, kernel.ParseDecimal),
	}
}

// instrument reads an instrument, none without an ISIN.
func (p *parts) instrument(isin, symbol string) ledger.Instrument {
	in := ledger.Instrument{Symbol: part(p, symbol, approvals.Unquote)}
	if isin != "" {
		in.ISIN = part(p, isin, ledger.ParseISIN)
	}
	return in
}
