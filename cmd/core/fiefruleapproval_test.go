package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// notionalTo returns what sets the largest order of a rule set.
func notionalTo(amount string) func(*testing.T, *fiefs.RuleSpec) {
	return func(t *testing.T, s *fiefs.RuleSpec) { t.Helper(); s.MaxNotional = zloty(t, amount) }
}

// changed is the fixture's rule set with change made to it, for an owner who saw version.
func (w *fiefApprovalWorld) changed(t *testing.T, version int, change func(*testing.T, *fiefs.RuleSpec)) *fiefs.RuleChange {
	t.Helper()
	return seen(version, w.rules(t, func(s *fiefs.RuleSpec) { change(t, s) }))
}

// askRules asks for the fixture's rule set with change made to it, having seen version.
func askRules(version int, change func(*testing.T, *fiefs.RuleSpec)) func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error) {
	return func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
		t.Helper()
		return w.served.asking.AskRuleChange(t.Context(), ownerSessionID, "fief-1", w.changed(t, version, change))
	}
}

// askAgainWith asks to make fief-1 active again with the fixture's rule set as change makes
// it, having seen version.
func askAgainWith(version int, change func(*testing.T, *fiefs.RuleSpec)) func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error) {
	return func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
		t.Helper()
		return askAgain(&fiefsapp.ReapprovalTerms{Rules: w.changed(t, version, change)})(t, w)
	}
}

// tightens has the owner tighten the rules of fief-1, which are at version 1.
func tightens(t *testing.T, w *fiefApprovalWorld) {
	t.Helper()
	noErr(t, "tightening", w.fiefs.TightenRules(t.Context(), "fief-1", w.changed(t, 1, notionalTo("10")), ownerSessionID))
}

// wantRules checks the rule set in force of fief-1.
func (w *fiefApprovalWorld) wantRules(t *testing.T, version int, by fiefsapp.RequestID, rules *fiefs.RuleSet) {
	t.Helper()
	got, err := w.fiefs.RuleSet(t.Context(), "fief-1")
	noErr(t, "reading the rules", err)
	if got.Version != version || got.Approval != fiefs.Approval(by) || !got.Rules.Equal(rules) {
		t.Errorf("version %d on %q holds:\n%s\nwant version %d on %q:\n%s", got.Version, got.Approval, got.Rules.Canonical(), version, by, rules.Canonical())
	}
}

// wantSigned checks that what the owner signs has the text, which the fiefs write, in it.
func (w *fiefApprovalWorld) wantSigned(t *testing.T, id fiefsapp.RequestID, text string) {
	t.Helper()
	if signed := string(w.request(t, id).Request.Item.Content.Bytes); !strings.Contains(signed, `"`+strings.ReplaceAll(text, "\n", `\n`)+`"`) {
		t.Errorf("the owner signs %s\nwant in it:\n%s", signed, text)
	}
}

// TestApprovedRulesHold has the owner approve a rule set in each of the three ways there
// are: with a new fief, which can be activated then, on its own, and with a reactivation.
// Each signs the text of it that the fiefs write, and it holds on that approval (D-242,
// D-244).
func TestApprovedRulesHold(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.proposeFor(t)
	terms := fiefTerms(1)
	terms.Mode, terms.Rules = fiefs.ModeAutotrade, *w.rules(t, func(s *fiefs.RuleSpec) { s.MaxIntents = 5 })
	id, err := askNew(terms)(t, w)
	noErr(t, "asking for the fief", err)
	w.wantSigned(t, id, terms.Rules.Canonical())
	w.wantTaken(t, id)
	noErr(t, "activating", w.fiefs.Activate(t.Context(), "fief-1"))
	w.wantRules(t, 1, id, &terms.Rules)

	for i, ask := range []func(int, func(*testing.T, *fiefs.RuleSpec)) func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error){askRules, askAgainWith} {
		change, version := notionalTo([]string{"3000", "4000"}[i]), i+1
		if i == 1 {
			suspends(fiefs.SuspensionReconciliation)(t, w)
		}
		id, err = ask(version, change)(t, w)
		noErr(t, "asking for looser rules", err)
		to := w.changed(t, version, change)
		w.wantSigned(t, id, to.Canonical())
		w.wantTaken(t, id)
		w.wantRules(t, version+1, id, &to.To)
	}
	if state := w.get(t, "fief-1").Fief.State; state != fiefs.StateActive {
		t.Errorf("the fief is %s, want it active", state)
	}
}

// TestReapprovalSaysTheRulesItKeeps checks that a reactivation that brings no rules signs
// the ones in force, and changes none of them.
func TestReapprovalSaysTheRulesItKeeps(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	suspended(t, w)
	tightens(t, w)
	id, err := askAgain(&fiefsapp.ReapprovalTerms{})(t, w)
	noErr(t, "asking", err)
	small := w.changed(t, 1, notionalTo("10")).To
	w.wantSigned(t, id, small.Canonical())
	w.wantTaken(t, id)
	w.wantRules(t, 2, "", &small)
}

// ruleSetRules are what keeps an approval from being taken because of the fief's rules.
func ruleSetRules() map[string]refusedChange {
	const kind = "rule change"
	return map[string]refusedChange{
		"rules: tightened by now": {kind, tightens, "changed_since", ""},
		"rules: suspended": {kind, func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			suspends(fiefs.SuspensionReconciliation)(t, w)
		}, "fief_state", ""},
		"rules: another mode by now": {kind, func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			noErr(t, "lowering the mode", modeTo(fiefs.ModeDraftOnly)(t.Context(), t, w.ledgerFixture, "fief-1", ""))
		}, "changed_since", ""},
		"rules: the ones there were are damaged": {kind, damaged, "changed_since", ""},
		"again: its rules are tightened by now":  {"reapproval", tightens, "changed_since", ""},
		"again: its rules are damaged":           {"reapproval", damaged, "changed_since", ""},
	}
}

// damaged has the rule set of fief-1 say nothing that can be read.
func damaged(t *testing.T, w *fiefApprovalWorld) {
	t.Helper()
	w.changeRuleSets(t, "UPDATE fiefs.rule_set SET isins = '{nonsense}'")
}

// TestNewFiefWhoseRulesEnd has the end of a new fief's rules come between the request and
// the approval: it is refused, since the fief could do nothing from the start.
func TestNewFiefWhoseRulesEnd(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.proposeFor(t)
	terms := fiefTerms(1)
	terms.Rules = *w.rules(t, func(s *fiefs.RuleSpec) { s.Expires = w.at.Add(time.Minute) })
	id, err := askNew(terms)(t, w)
	noErr(t, "asking", err)
	w.at = w.at.Add(time.Minute)
	(&refusedChange{rule: "rule_set_expired"}).want(t, w, id)
	if state := w.get(t, "fief-1").Fief.State; state != fiefs.StateProposed {
		t.Errorf("the fief is %s, want it proposed", state)
	}
}

// many is as many listings of the fixture's instrument as no approval has room for.
func (w *fiefApprovalWorld) many(_ *testing.T, s *fiefs.RuleSpec) {
	s.Instruments = nil
	for i := range approvals.MaxListing / 64 {
		s.Instruments = append(s.Instruments, ledger.Instrument{ISIN: w.in.ISIN, Symbol: fmt.Sprintf("%064d", i)})
	}
}

// TestRulesNobodyCanApprove checks that the owner is asked for no rules that couldn't be
// given on their approval, or that need none, and that nothing is put before them then.
func TestRulesNobodyCanApprove(t *testing.T) {
	t.Parallel()
	expired := func(version int) func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error) {
		return func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
			t.Helper()
			return askAgainWith(version, func(_ *testing.T, s *fiefs.RuleSpec) { s.Expires = w.at })(t, w)
		}
	}
	many := func(ask func(int, func(*testing.T, *fiefs.RuleSpec)) func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error)) func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error) {
		return func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
			t.Helper()
			return ask(1, w.many)(t, w)
		}
	}
	broken := func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); suspended(t, w); damaged(t, w) }
	active := openIn(fiefs.ModeAutotrade)
	for name, tt := range map[string]struct {
		before func(*testing.T, *fiefApprovalWorld)
		ask    func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error)
		want   error
	}{
		"a new fief without any": {proposed, func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
			t.Helper()
			return w.served.asking.AskNewFief(t.Context(), ownerSessionID, "fief-1", fiefTerms(1))
		}, fiefs.ErrInvalidRuleSet},
		"a new fief with too many": {proposed, func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
			t.Helper()
			terms := fiefTerms(1)
			terms.Rules = w.changed(t, 0, w.many).To
			return askNew(terms)(t, w)
		}, fiefsapp.ErrTooManyRules},
		"too many":                      {active, many(askRules), fiefsapp.ErrTooManyRules},
		"too many, again":               {suspended, many(askAgainWith), fiefsapp.ErrTooManyRules},
		"tighter ones":                  {active, askRules(1, notionalTo("10")), fiefsapp.ErrNoApprovalNeeded},
		"the ones it has":               {active, askRules(1, notionalTo("2000")), fiefsapp.ErrNoApprovalNeeded},
		"having seen others":            {active, askRules(2, notionalTo("3000")), fiefsapp.ErrRulesChanged},
		"having seen others, again":     {suspended, askAgainWith(2, notionalTo("3000")), fiefsapp.ErrRulesChanged},
		"looser ones while suspended":   {suspended, askRules(1, notionalTo("3000")), fiefs.ErrNotActive},
		"ones that have ended":          {suspended, expired(1), fiefsapp.ErrRuleSetExpired},
		"none in place of damaged ones": {broken, askAgain(&fiefsapp.ReapprovalTerms{}), fiefsapp.ErrNoRuleSet},
		"none at all": {active, func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
			t.Helper()
			return w.served.asking.AskRuleChange(t.Context(), ownerSessionID, "fief-1", &fiefs.RuleChange{Seen: 1})
		}, fiefs.ErrInvalidRuleSet},
		"nobody's session": {active, func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
			t.Helper()
			return w.served.asking.AskRuleChange(t.Context(), "", "fief-1", w.changed(t, 1, notionalTo("3000")))
		}, fiefs.ErrOwnerNeeded},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			tt.before(t, w)
			if _, err := tt.ask(t, w); !errors.Is(err, tt.want) {
				t.Errorf("asking: %.300v, want %v", err, tt.want)
			}
			if n := one[int](t, w.ledgerFixture, "SELECT count(*) FROM identity.approvals"); n != 0 {
				t.Errorf("%d requests are stored, want none", n)
			}
		})
	}
}

// TestDamagedRulesAreReplaced has the owner give a fief whose rule set can't be read
// another one, active or suspended: what they sign says that none holds.
func TestDamagedRulesAreReplaced(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		before func(*testing.T, *fiefApprovalWorld)
		ask    func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error)
	}{
		"active":    {openIn(fiefs.ModeAutotrade), askRules(1, notionalTo("10"))},
		"suspended": {suspended, askAgainWith(1, notionalTo("10"))},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			tt.before(t, w)
			damaged(t, w)
			id, err := tt.ask(t, w)
			noErr(t, "asking", err)
			w.wantSigned(t, id, "")
			w.wantTaken(t, id)
			w.wantRules(t, 2, id, &w.changed(t, 1, notionalTo("10")).To)
		})
	}
}

// TestSignedRulesAreTheFiefsOwn checks that the core takes no text of a rule set but the one
// the fiefs write for what it says, and one that no fief could have.
func TestSignedRulesAreTheFiefsOwn(t *testing.T) {
	t.Parallel()
	whole := rulesOf(t, 3)
	change := fiefs.RuleChange{Seen: 2, To: whole}
	if approvals.RuleSetText != fiefs.RuleSetFormat || approvals.RuleChangeText != fiefs.RuleChangeFormat {
		t.Error("the two sides name the formats otherwise")
	}
	for name, tt := range map[string]struct{ old, with string }{
		"a band of 100 percent":        {"band_percent=2.5", "band_percent=100"},
		"an ISIN with a wrong digit":   {whole.Spec().Instruments[0].ISIN.String(), whole.Spec().Instruments[0].ISIN.String()[:11] + "x"},
		"amounts in two currencies":    {"min_turnover=0 PLN", "min_turnover=0 EUR"},
		"no orders":                    {"max_intents=3", "max_intents=0"},
		"another format":               {"rule-set.v1", "rule-set.v2"},
		"a largest order of less than": {"max_notional=1500.25", "max_notional=-1"},
	} {
		bad := strings.Replace(whole.Canonical(), tt.old, tt.with, 1)
		if bad == whole.Canonical() {
			t.Fatalf("%s changes nothing", name)
		}
		if got, err := ruleSetOf(bad); err == nil {
			t.Errorf("with %s it is read as %+v", name, got)
		}
		if got, err := ruleChangeOf(strings.Replace(change.Canonical(), whole.Canonical(), bad, 1)); err == nil {
			t.Errorf("a change with %s is read as %+v", name, got)
		}
	}
	if d := whole.Spec().BandPercent; !d.Equal(kernel.NewDecimal(25, -1)) {
		t.Errorf("the band is %s", d)
	}
}
