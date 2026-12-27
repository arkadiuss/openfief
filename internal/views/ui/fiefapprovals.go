package ui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// errOtherFief reports a content about another fief than its request is.
var errOtherFief = errors.New("the content is about another fief")

// errOtherKill reports a content about another kill than its request is.
var errOtherKill = errors.New("the content is about another kill")

// FiefApprovalViews returns the views of the approvals of a fief: a new fief, a lease
// change, a move to a more autonomous mode, a looser rule set, looser settings (D-244) and making a
// suspended fief active again (D-270), of the clearing of a kill (D-275), and of one order in
// approve-each mode. They read what the core writes with the same code.
//
// The view of a new fief says every term of it that is signed, its instruments and the
// parameters of its pre-trade rules among them (D-242), and has the page show the text of
// the thesis version it names.
func FiefApprovalViews() []ApprovalView {
	return []ApprovalView{
		fiefView(approvals.KindNewFief, approvals.FormatNewFief, "New fief", newFiefWords),
		fiefView(approvals.KindLeaseChange, approvals.FormatLeaseChange, "Lease change", leaseChangeWords),
		fiefView(approvals.KindModeChange, approvals.FormatModeChange, "Mode change", modeChangeWords),
		fiefView(approvals.KindRuleChange, approvals.FormatRuleChange, "Looser rules", ruleChangeWords),
		fiefView(approvals.KindSettingsChange, approvals.FormatSettingsChange, "Looser settings", settingsChangeWords),
		fiefView(approvals.KindReapproval, approvals.FormatReapproval, "Fief active again", reapprovalWords),
		fiefView(approvals.KindKillClear, approvals.FormatKillClear, "Kill cleared", killClearWords),
		fiefView(approvals.KindOrder, approvals.FormatOrder, "Order", orderWords),
	}
}

// fiefView returns the view of a kind, which reads and writes its content with the core's
// own code.
func fiefView[T approvals.Content](kind, format, name string, words func(subject string, content *T) (ApprovalWords, error)) ApprovalView {
	return NewApprovalView(kind, format, name, ApprovalCodec[T]{Decode: approvals.Decode[T], Encode: approvals.Encode[T]},
		func(subject string, content T) (ApprovalWords, error) { return words(subject, &content) })
}

// The labels of a fief's mode, its drawdown limit and what becomes of its gains.
const (
	modeLabel  = "Mode"
	limitLabel = "Drawdown limit"
	gainsLabel = "Gains"
)

// newFiefWords puts a new fief in words.
func newFiefWords(subject string, f *approvals.NewFief) (ApprovalWords, error) {
	if f.Fief != subject {
		return ApprovalWords{}, errOtherFief
	}
	mode, err := modeWords(f.Mode)
	if err != nil {
		return ApprovalWords{}, err
	}
	gains, err := gainsWords(f.Gains, f.Ceiling)
	if err != nil {
		return ApprovalWords{}, err
	}
	rules, listed, err := ruleFacts(&approvals.Rules{Now: f.RuleSet})
	if err != nil {
		return ApprovalWords{}, err
	}
	of, err := leasedFacts(f.Agent, &f.Plugin, f.Sleeve, "Thesis", &f.Thesis, f.Account)
	if err != nil {
		return ApprovalWords{}, err
	}
	return ApprovalWords{
		Asks: "Approve a new fief: lease part of a sleeve to an agent", About: f.Fief,
		Facts: append(append(of,
			ApprovalFact{"Lease", amountWords(f.Lease)},
			ApprovalFact{modeLabel, mode},
			ApprovalFact{gainsLabel, gains},
			ApprovalFact{limitLabel, f.DrawdownLimit + "% below its highest value: the fief is suspended there, and nothing is sold by itself"},
		), rules...),
		Thesis: &f.Thesis, Instruments: listed,
		Does: "The fief is approved on these terms and can then be activated. Until then the agent can send no orders.",
	}, nil
}

// leaseChangeWords puts a lease change in words.
func leaseChangeWords(subject string, c *approvals.LeaseChange) (ApprovalWords, error) {
	if c.Fief != subject {
		return ApprovalWords{}, errOtherFief
	}
	mode, modeErr := modeWords(c.Mode)
	gains, gainsErr := gainsWords(c.Gains, c.Ceiling)
	if err := errors.Join(modeErr, gainsErr); err != nil {
		return ApprovalWords{}, err
	}
	return ApprovalWords{
		Asks: "Change the lease of a fief", About: c.Fief,
		Facts: append(fiefFacts(c.Agent, c.Sleeve, thesisReadLabel, &c.Thesis, c.Account),
			ApprovalFact{"Lease now", amountWords(c.From)},
			ApprovalFact{"New lease", amountWords(c.To)},
			ApprovalFact{modeLabel, mode},
			ApprovalFact{gainsLabel, gains},
		),
		Does: "The new lease holds at once. If the fief's lease, its mode or what becomes of its gains is another by then, nothing changes.",
	}, nil
}

// modeChangeWords puts a mode change in words.
func modeChangeWords(subject string, c *approvals.ModeChange) (ApprovalWords, error) {
	if c.Fief != subject {
		return ApprovalWords{}, errOtherFief
	}
	from, fromErr := modeWords(c.From)
	to, toErr := modeWords(c.To)
	gains, gainsErr := gainsWords(c.Gains, c.Ceiling)
	money, moneyErr := atStakeWords(c.Lease, c.Ceiling)
	if err := errors.Join(fromErr, toErr, gainsErr, moneyErr); err != nil {
		return ApprovalWords{}, err
	}
	return ApprovalWords{
		Asks: "Let an agent act more on its own", About: c.Fief,
		Facts: append(fiefFacts(c.Agent, c.Sleeve, thesisReadLabel, &c.Thesis, c.Account),
			ApprovalFact{"Mode now", from},
			ApprovalFact{"New mode", to},
			ApprovalFact{"Money it is about", money},
			ApprovalFact{gainsLabel, gains},
		),
		Does: "The new mode holds at once for orders the agent sends from then on. Orders that already wait for you keep waiting. " +
			"If the money it is about, or what becomes of the gains, is another by then, nothing changes.",
	}, nil
}

// atStakeWords says the most money a fief's agent has: its lease, or, when gains raise it,
// the ceiling they may raise it to.
func atStakeWords(lease, ceiling *approvals.Amount) (string, error) {
	switch {
	case lease != nil && ceiling == nil:
		return "The lease of " + amountWords(*lease), nil
	case lease == nil && ceiling != nil:
		return "Up to " + amountWords(*ceiling) + ": the lease grows with its gains and may be anything up to that when you sign", nil
	}
	return "", fmt.Errorf("%w: neither a lease nor a ceiling alone", errUnreadableApproval)
}

// thesisReadLabel is the label of the thesis of a fief that is approved already. The fief
// follows the text as it is now, so this version says only what the owner read then.
const thesisReadLabel = "Thesis as you approved the fief"

// fiefFacts say whose a fief is, for what and where it trades, with its thesis named label.
func fiefFacts(agent, sleeve, label string, t *approvals.Thesis, account string) []ApprovalFact {
	return []ApprovalFact{
		{"Agent", agent},
		{"Sleeve", sleeve},
		{label, t.ID + ", version " + strconv.Itoa(t.Version)},
		{"Thesis text (SHA-256)", t.SHA256},
		{"Account", account},
	}
}

// leasedFacts is fiefFacts for an approval that leases the fief to its agent, with the
// install of the agent's plugin that it is.
func leasedFacts(agent string, p *approvals.AgentPlugin, sleeve, label string, t *approvals.Thesis, account string) ([]ApprovalFact, error) {
	at, err := time.Parse(time.RFC3339, p.Installed)
	if err != nil {
		return nil, fmt.Errorf("%w: a plugin installed at no time", errUnreadableApproval)
	}
	facts := fiefFacts(agent, sleeve, label, t, account)
	return slices.Insert(facts, 1,
		ApprovalFact{"Agent's image", p.Image},
		ApprovalFact{"Agent installed", exactly(at) + ". Once it is installed again it is another agent, and this approval isn't for that one. The image is the version that runs now. An upgrade of this one, also one that waits for its grant now, can change it later, and it keeps the fief"},
		ApprovalFact{"Agent's install ID", p.UID},
	), nil
}

// amountWords says an amount as it is signed, to its last digit.
func amountWords(a approvals.Amount) string { return a.Amount + " " + a.Currency }

// modeWords says a mode and what the agent can do in it (D-235).
func modeWords(mode string) (string, error) {
	switch mode {
	case "draft_only":
		return "Draft-only: the agent writes up what it would do, and nothing is placed", nil
	case "manual":
		return "Manual: you place every order by hand", nil
	case "approve_each":
		return "Approve-each: every order waits for your approval", nil
	case "autotrade":
		return "Autotrade: orders within the lease and the rules go straight to the broker, without asking you", nil
	}
	return "", fmt.Errorf("%w: an unknown mode", errUnreadableApproval)
}

// gainsWords says a gains setting with its ceiling (D-237).
func gainsWords(gains string, ceiling *approvals.Amount) (string, error) {
	switch {
	case gains == "sweep" && ceiling == nil:
		return "Sweep: gains go back to the sleeve, and the lease stays as it is", nil
	case gains == "compound" && ceiling != nil:
		return "Compound: gains raise the lease, up to " + amountWords(*ceiling), nil
	}
	return "", fmt.Errorf("%w: an unknown gains setting", errUnreadableApproval)
}
