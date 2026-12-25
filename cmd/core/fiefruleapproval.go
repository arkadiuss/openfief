package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// errOtherRules reports the text of a rule set that isn't the one the fiefs write for what
// it says.
var errOtherRules = errors.New("the text isn't the rule set's own")

// RequestRuleChange puts a looser rule set before the owner.
func (f *fiefApprovals) RequestRuleChange(ctx context.Context, owner fiefsapp.OwnerSessionID, c *fiefsapp.RuleChange) (fiefsapp.RequestID, error) {
	id, err := requestFief(ctx, f.approvals, owner, ruleChangeFormat(), c)
	return id, tooLong(err, fiefsapp.ErrTooManyRules)
}

func ruleChangeFormat() fiefFormat[fiefsapp.RuleChange, approvals.RuleChange] {
	return fiefFormat[fiefsapp.RuleChange, approvals.RuleChange]{
		kind: approvals.KindRuleChange, format: approvals.FormatRuleChange,
		subject: func(c *fiefsapp.RuleChange) string { return string(c.Fief) }, to: signedLooserRules, from: looserRulesOf,
	}
}

// signedLooserRules returns c in the format the owner signs.
func signedLooserRules(c *fiefsapp.RuleChange) approvals.RuleChange {
	return approvals.RuleChange{
		Fief: string(c.Fief), Agent: string(c.Agent), Sleeve: string(c.Sleeve), Thesis: signedThesis(&c.Leased), Account: string(c.Account),
		Mode: string(c.Mode), Rules: approvals.Rules{Now: c.Was.Canonical(), Change: signedRuleChange(&c.Change)},
	}
}

// looserRulesOf returns the change of a rule set that c says.
func looserRulesOf(c *approvals.RuleChange) (*fiefsapp.RuleChange, error) {
	p := &parts{}
	out := &fiefsapp.RuleChange{
		Leased: leasedOf(c.Fief, c.Agent, c.Sleeve, &c.Thesis, c.Account), Mode: fiefs.Mode(c.Mode), Was: partIfAny(p, c.Rules.Now, ruleSetOf),
	}
	if to := part(p, c.Rules.Change, ruleChangeOf); to != nil {
		out.Change = *to
	}
	return out, p.err
}

// signedRuleChange returns the text of c, empty for none.
func signedRuleChange(c *fiefs.RuleChange) string {
	if c == nil {
		return ""
	}
	return c.Canonical()
}

// ruleChangeOf returns the change of a rule set that text says.
func ruleChangeOf(text string) (*fiefs.RuleChange, error) {
	seen, to, err := approvals.ReadRuleChange(text)
	if err != nil {
		return nil, fmt.Errorf("reading a change of a rule set: %w", err)
	}
	rules, err := ruleSetSaying(&to)
	if err != nil {
		return nil, err
	}
	out := &fiefs.RuleChange{Seen: seen, To: rules}
	if out.Canonical() != text {
		return nil, errOtherRules
	}
	return out, nil
}

// ruleSetOf returns the rule set that text says.
func ruleSetOf(text string) (fiefs.RuleSet, error) {
	says, err := approvals.ReadRuleSet(text)
	if err != nil {
		return fiefs.RuleSet{}, fmt.Errorf("reading a rule set: %w", err)
	}
	out, err := ruleSetSaying(&says)
	if err != nil {
		return fiefs.RuleSet{}, err
	}
	if out.Canonical() != text {
		return fiefs.RuleSet{}, errOtherRules
	}
	return out, nil
}

// ruleSetSaying returns the rule set that says what r does.
func ruleSetSaying(r *approvals.RuleSet) (fiefs.RuleSet, error) {
	p := &parts{}
	spec := &fiefs.RuleSpec{
		MaxNotional: p.money(&r.MaxNotional), Expires: r.Expires, BandPercent: part(p, r.BandPercent, kernel.ParseDecimal),
		MaxIntents: r.MaxIntents, Window: r.Window, MinTurnover: p.money(&r.MinTurnover),
	}
	for _, in := range r.Instruments {
		spec.Instruments = append(spec.Instruments, ledger.Instrument{ISIN: part(p, in.ISIN, ledger.ParseISIN), Symbol: in.Symbol})
	}
	for _, side := range r.Sides {
		spec.Sides = append(spec.Sides, fiefs.Side(side))
	}
	if p.err != nil {
		return fiefs.RuleSet{}, p.err
	}
	out, err := fiefs.NewRuleSet(spec, spec.MaxNotional.Currency())
	if err != nil {
		return fiefs.RuleSet{}, fmt.Errorf("reading a rule set: %w", err)
	}
	return out, nil
}
