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
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/thesis"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// fiefApprovalLifetime is how long a request about a fief waits for the owner (D-276).
const fiefApprovalLifetime = 7 * 24 * time.Hour

// fiefApprovals is what joins the fiefs' use cases to the approvals: it puts what they
// ask before the owner, in the format the built-in UI reads, and has them take what the
// owner approves. The two need each other, so its parts are set once both
// are there, before anything is served.
//
// serve makes one with the trading alone (tradingApprovals), and no page asks for a
// fief or a change of one yet (docs/concepts/fiefs.md, "Not built yet").
type fiefApprovals struct {
	approvals *identityapp.Approvals
	asking    *fiefsapp.Asking
	fiefs     *fiefsapp.Fiefs
}

var (
	_ fiefsapp.Requests = (*fiefApprovals)(nil)
	_ fiefsapp.Signers  = (*fiefApprovals)(nil)

	_ executionapp.Requests = (*fiefApprovals)(nil)
)

// RequestNewFief puts a new fief before the owner.
func (f *fiefApprovals) RequestNewFief(ctx context.Context, owner fiefsapp.OwnerSessionID, c *fiefsapp.NewFief) (fiefsapp.RequestID, error) {
	id, err := requestFief(ctx, f.approvals, owner, newFiefFormat(), c)
	return id, tooLong(err, fiefsapp.ErrTooManyRules)
}

// RequestLeaseChange puts a lease change before the owner.
func (f *fiefApprovals) RequestLeaseChange(ctx context.Context, owner fiefsapp.OwnerSessionID, c *fiefsapp.LeaseChange) (fiefsapp.RequestID, error) {
	return requestFief(ctx, f.approvals, owner, leaseChangeFormat(), c)
}

// RequestModeChange puts a mode change before the owner.
func (f *fiefApprovals) RequestModeChange(ctx context.Context, owner fiefsapp.OwnerSessionID, c *fiefsapp.ModeChange) (fiefsapp.RequestID, error) {
	return requestFief(ctx, f.approvals, owner, modeChangeFormat(), c)
}

// HoldSigner has a removal of the passkey that signed the approval by, and the owner taking
// every approval back, wait until the transaction ctx carries ends, or fails when either came.
func (f *fiefApprovals) HoldSigner(ctx context.Context, by fiefs.Approval) error {
	err := f.approvals.HoldSigner(ctx, identity.ApprovalID(by))
	switch {
	case errors.Is(err, identityapp.ErrTakenBack):
		return fmt.Errorf("%w: %w", fiefsapp.ErrTakenBack, err)
	case errors.Is(err, identityapp.ErrUnknownPasskey):
		return fmt.Errorf("%w: %w", fiefsapp.ErrSignerGone, err)
	}
	return err //nolint:wrapcheck // the approvals say what failed
}

// voidingOf returns why the used approval id is void: the owner took it back, or else the
// passkey that signed it was removed.
func voidingOf(ctx context.Context, from *identityapp.Approvals, id identity.ApprovalID) (fiefs.Voiding, error) {
	back, err := from.TakenBack(ctx, id)
	if err != nil {
		return "", err //nolint:wrapcheck // the approvals say what failed
	}
	if back {
		return fiefs.VoidingTakenBack, nil
	}
	return fiefs.VoidingPasskeyRemoved, nil
}

// VoidOrders ends every request to approve an order of the intents that waits for the owner.
func (f *fiefApprovals) VoidOrders(ctx context.Context, intents []execution.IntentID) error {
	about := make([]identity.ApprovalSubject, 0, len(intents))
	for _, id := range intents {
		about = append(about, identity.ApprovalSubject{Kind: approvals.KindOrder, ID: approvals.OrderSubject(string(id))})
	}
	_, err := f.approvals.Void(ctx, about...)
	return err //nolint:wrapcheck // the approvals say what failed
}

// VoidRequests ends every request about the fief itself that waits for the owner (D-275).
// One to clear a kill is about no fief, and stays.
func (f *fiefApprovals) VoidRequests(ctx context.Context, fief fiefs.ID) error {
	var about []identity.ApprovalSubject
	for kind := range f.kinds() {
		if kind != approvals.KindKillClear {
			about = append(about, identity.ApprovalSubject{Kind: kind, ID: string(fief)})
		}
	}
	_, err := f.approvals.Void(ctx, about...)
	return err //nolint:wrapcheck // the approvals say what failed
}

// kinds returns the kinds of approval of a fief, and the one that clears a kill. identity.approvals calls their takers
// in the approval's transaction, which the caller joins to the core's pool
// (identitypg.JoinedKinds).
//
// Only an approved new fief waits to be acted on, until it is activated, so only its
// approval is voided with the passkey that signed it (D-276). The other changes are made as
// they are approved, and stand.
//
// The contents that hold a rule set list its instruments, so they may be longer than the
// others.
func (f *fiefApprovals) kinds() identityapp.ApprovalKinds {
	rules := func(most int, take takerFunc) identityapp.ApprovalRules {
		return identityapp.ApprovalRules{Lifetime: fiefApprovalLifetime, MaxContent: most, RecheckAtApproval: true, Taker: take}
	}
	newFief := rules(approvals.MaxListing, func(ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve) error {
		return takeFief(ctx, r, approve, newFiefFormat(), f.asking.TakeNewFief)
	})
	newFief.Voider = voiderFunc(func(ctx context.Context, used *identity.Approval) error {
		why, err := voidingOf(ctx, f.approvals, used.Request.ID)
		if err != nil {
			return err
		}
		return f.fiefs.VoidApprovalSignedAs(ctx, fiefs.ID(used.Request.Item.Subject), fiefs.Approval(used.Request.ID), why)
	})
	return identityapp.ApprovalKinds{
		approvals.KindNewFief: newFief,
		approvals.KindLeaseChange: rules(approvals.MaxContent, func(ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve) error {
			return takeFief(ctx, r, approve, leaseChangeFormat(), f.asking.TakeLeaseChange)
		}),
		approvals.KindModeChange: rules(approvals.MaxContent, func(ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve) error {
			return takeFief(ctx, r, approve, modeChangeFormat(), f.asking.TakeModeChange)
		}),
		approvals.KindRuleChange: rules(approvals.MaxListing, func(ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve) error {
			return takeFief(ctx, r, approve, ruleChangeFormat(), f.asking.TakeRuleChange)
		}),
		approvals.KindSettingsChange: rules(approvals.MaxContent, func(ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve) error {
			return takeFief(ctx, r, approve, settingsChangeFormat(), f.asking.TakeSettingsChange)
		}),
		approvals.KindReapproval: rules(approvals.MaxListing, func(ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve) error {
			return takeFief(ctx, r, approve, reapprovalFormat(), f.asking.TakeReapproval)
		}),
		approvals.KindKillClear: rules(approvals.MaxContent, func(ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve) error {
			return takeFief(ctx, r, approve, killClearFormat(), f.asking.TakeKillClear)
		}),
	}
}

// voiderFunc takes back what a used approval did and nothing acted on.
type voiderFunc func(ctx context.Context, used *identity.Approval) error

// ApprovalEnded has the fiefs take back what the approval used did.
func (v voiderFunc) ApprovalEnded(ctx context.Context, used *identity.Approval) error {
	return v(ctx, used)
}

// takerFunc takes an approval of one kind: it returns nil once it is taken.
type takerFunc func(ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve) error

// TakeApproval has the fiefs take the approval, and says which rule kept them from it.
// What they wrote is rolled back by then (fiefsapp.Asking), so an approval that a rule
// denies ends and changes nothing.
func (t takerFunc) TakeApproval(ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve) (identity.ApprovalVerdict, error) {
	if err := t(ctx, r, approve); err != nil {
		return refusedAs(err, fiefsapp.RefusalOf)
	}
	return identity.ApprovalVerdict{Outcome: identity.ApprovalTaken}, nil
}

// refusedAs returns the verdict that err, a failure to take an approval, comes to by the rule
// that of says is behind it, or err when none is.
func refusedAs(err error, of func(error) (fiefsapp.Refusal, bool)) (identity.ApprovalVerdict, error) {
	rule, ok := of(err)
	switch {
	case !ok:
		return identity.ApprovalVerdict{}, err
	case rule.Reason == "":
		return identity.ApprovalVerdict{Outcome: identity.ApprovalRuledOut, Rule: rule.Rule}, nil
	}
	return identity.ApprovalVerdict{Outcome: identity.ApprovalNotTaken, Rule: rule.Rule, Reason: rule.Reason}, nil
}

// fiefFormat is a kind of approval of a fief, of one of its orders or of the clearing of a
// kill, whose content the core holds as an F and the owner signs as a C.
type fiefFormat[F any, C approvals.Content] struct {
	kind, format string
	// subject is the ID of what the approval is about.
	subject func(*F) string
	to      func(*F) C
	from    func(*C) (*F, error)
}

func newFiefFormat() fiefFormat[fiefsapp.NewFief, approvals.NewFief] {
	return fiefFormat[fiefsapp.NewFief, approvals.NewFief]{
		kind: approvals.KindNewFief, format: approvals.FormatNewFief,
		subject: func(f *fiefsapp.NewFief) string { return string(f.Fief) }, to: signedNewFief, from: newFiefOf,
	}
}

func leaseChangeFormat() fiefFormat[fiefsapp.LeaseChange, approvals.LeaseChange] {
	return fiefFormat[fiefsapp.LeaseChange, approvals.LeaseChange]{
		kind: approvals.KindLeaseChange, format: approvals.FormatLeaseChange,
		subject: func(c *fiefsapp.LeaseChange) string { return string(c.Fief) }, to: signedLeaseChange, from: leaseChangeOf,
	}
}

func modeChangeFormat() fiefFormat[fiefsapp.ModeChange, approvals.ModeChange] {
	return fiefFormat[fiefsapp.ModeChange, approvals.ModeChange]{
		kind: approvals.KindModeChange, format: approvals.FormatModeChange,
		subject: func(c *fiefsapp.ModeChange) string { return string(c.Fief) }, to: signedModeChange, from: modeChangeOf,
	}
}

// item is c as the owner signs it.
func (f *fiefFormat[F, C]) item(c *F) (*identity.ApprovalItem, error) {
	content, err := approvals.Encode(f.to(c))
	if err != nil {
		return nil, fmt.Errorf("writing the content of an approval: %w", err)
	}
	return &identity.ApprovalItem{
		Kind: identity.ApprovalKind(f.kind), Subject: f.subject(c),
		Content: identity.ApprovalContent{Format: f.format, Bytes: content},
	}, nil
}

// requestFief puts c, which the owner asked for in the session owner, before them.
func requestFief[F any, C approvals.Content](
	ctx context.Context, to *identityapp.Approvals, owner fiefsapp.OwnerSessionID, f fiefFormat[F, C], c *F,
) (fiefsapp.RequestID, error) {
	item, err := f.item(c)
	if err != nil {
		return "", err
	}
	r, err := to.RequestFor(ctx, identity.SessionID(owner), item, time.Time{})
	if err != nil {
		return "", fmt.Errorf("putting it before the owner: %w", err)
	}
	return fiefsapp.RequestID(r.ID), nil
}

// takeFief has take make the change the request r holds, and uses the approval up for
// what take says it made, encoded anew.
func takeFief[F any, C approvals.Content](
	ctx context.Context, r *identity.ApprovalRequest, approve identityapp.Approve, f fiefFormat[F, C],
	take func(context.Context, fiefs.Approval, *F, func(context.Context, *F) error) error,
) error {
	content, err := approvals.Decode[C](r.Item.Content.Bytes)
	if err != nil {
		return fmt.Errorf("reading what was signed: %w", err)
	}
	signed, err := f.from(&content)
	if err != nil {
		return fmt.Errorf("reading what was signed: %w", err)
	}
	return take(ctx, fiefs.Approval(r.ID), signed, func(ctx context.Context, made *F) error {
		item, err := f.item(made)
		if err != nil {
			return err
		}
		return approve(ctx, item)
	})
}

// signedNewFief returns f in the format the owner signs.
func signedNewFief(f *fiefsapp.NewFief) approvals.NewFief {
	out := approvals.NewFief{
		Fief: string(f.Fief), Agent: string(f.Agent), Plugin: signedPlugin(&f.Install), Sleeve: string(f.Sleeve), Thesis: signedThesis(&f.Leased), Account: string(f.Account),
		Lease: signedAmount(f.Lease), Mode: string(f.Mode), Gains: string(f.Gains), DrawdownLimit: f.DrawdownLimit.String(),
		Ceiling: signedIfAny(f.Ceiling), RuleSet: f.Rules.Canonical(),
	}
	return out
}

// newFiefOf returns the new fief that c says.
func newFiefOf(c *approvals.NewFief) (*fiefsapp.NewFief, error) {
	out := &fiefsapp.NewFief{Leased: leasedOf(c.Fief, c.Agent, c.Sleeve, &c.Thesis, c.Account), Mode: fiefs.Mode(c.Mode), Gains: fiefs.Gains(c.Gains)}
	var errs [5]error
	out.Lease, errs[0] = moneyOf(c.Lease)
	out.Ceiling, errs[1] = moneyIfAny(c.Ceiling)
	out.DrawdownLimit, errs[2] = kernel.ParseDecimal(c.DrawdownLimit)
	out.Rules, errs[3] = ruleSetOf(c.RuleSet)
	out.Install, errs[4] = installOf(&c.Plugin)
	return out, errors.Join(errs[:]...)
}

// signedPlugin returns the install of an agent's plugin in the format the owner signs.
func signedPlugin(i *fiefsapp.AgentInstall) approvals.AgentPlugin {
	return approvals.AgentPlugin{UID: i.UID, Image: approvals.Quote(i.Image), Installed: signedTime(i.At)}
}

// installOf returns the install that c says.
func installOf(c *approvals.AgentPlugin) (fiefsapp.AgentInstall, error) {
	p := &parts{}
	return p.install(c), p.err
}

// signedLeaseChange returns c in the format the owner signs.
func signedLeaseChange(c *fiefsapp.LeaseChange) approvals.LeaseChange {
	return approvals.LeaseChange{
		Fief: string(c.Fief), Agent: string(c.Agent), Sleeve: string(c.Sleeve), Thesis: signedThesis(&c.Leased), Account: string(c.Account),
		From: signedAmount(c.From), To: signedAmount(c.To), Mode: string(c.Mode), Gains: string(c.Gains), Ceiling: signedIfAny(c.Ceiling),
	}
}

// leaseChangeOf returns the lease change that c says.
func leaseChangeOf(c *approvals.LeaseChange) (*fiefsapp.LeaseChange, error) {
	out := &fiefsapp.LeaseChange{Leased: leasedOf(c.Fief, c.Agent, c.Sleeve, &c.Thesis, c.Account), Mode: fiefs.Mode(c.Mode), Gains: fiefs.Gains(c.Gains)}
	var errs [3]error
	out.From, errs[0] = moneyOf(c.From)
	out.To, errs[1] = moneyOf(c.To)
	out.Ceiling, errs[2] = moneyIfAny(c.Ceiling)
	return out, errors.Join(errs[:]...)
}

// signedModeChange returns c in the format the owner signs.
func signedModeChange(c *fiefsapp.ModeChange) approvals.ModeChange {
	return approvals.ModeChange{
		Fief: string(c.Fief), Agent: string(c.Agent), Sleeve: string(c.Sleeve), Thesis: signedThesis(&c.Leased), Account: string(c.Account),
		From: string(c.From), To: string(c.To), Gains: string(c.Gains), Lease: signedIfAny(c.Lease), Ceiling: signedIfAny(c.Ceiling),
	}
}

// modeChangeOf returns the mode change that c says.
func modeChangeOf(c *approvals.ModeChange) (*fiefsapp.ModeChange, error) {
	out := &fiefsapp.ModeChange{
		Leased: leasedOf(c.Fief, c.Agent, c.Sleeve, &c.Thesis, c.Account), From: fiefs.Mode(c.From), To: fiefs.Mode(c.To), Gains: fiefs.Gains(c.Gains),
	}
	var errs [2]error
	out.Lease, errs[0] = moneyIfAny(c.Lease)
	out.Ceiling, errs[1] = moneyIfAny(c.Ceiling)
	return out, errors.Join(errs[:]...)
}

// signedThesis returns the version of its thesis that l names.
func signedThesis(l *fiefsapp.Leased) approvals.Thesis {
	return approvals.Thesis{ID: l.Thesis, Version: l.Version.Number, SHA256: l.Version.SHA256}
}

// leasedOf returns whose a fief is, from the parts a content says.
func leasedOf(fief, agent, sleeve string, t *approvals.Thesis, account string) fiefsapp.Leased {
	return fiefsapp.Leased{
		Fief: fiefs.ID(fief), Agent: fiefsapp.AgentID(agent), Sleeve: fiefsapp.SleeveID(sleeve), Account: ledger.AccountID(account),
		Thesis: t.ID, Version: fiefs.ThesisVersion{Number: t.Version, SHA256: t.SHA256},
	}
}

// signedIfAny returns m as the owner signs it, nil for none.
func signedIfAny(m kernel.Money) *approvals.Amount {
	if m.Currency().IsZero() {
		return nil
	}
	out := signedAmount(m)
	return &out
}

// moneyIfAny returns the amount that a says, none for nil.
func moneyIfAny(a *approvals.Amount) (kernel.Money, error) {
	if a == nil {
		return kernel.Money{}, nil
	}
	return moneyOf(*a)
}

// signedAmount returns m as the owner signs it. The format refuses the one of no money.
func signedAmount(m kernel.Money) approvals.Amount {
	return approvals.Amount{Amount: m.Amount().String(), Currency: m.Currency().String()}
}

// moneyOf returns the amount that a says.
func moneyOf(a approvals.Amount) (kernel.Money, error) {
	c, err := kernel.ParseCurrency(a.Currency)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("the currency of an amount: %w", err)
	}
	m, err := kernel.ParseMoney(a.Amount, c)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("an amount: %w", err)
	}
	return m, nil
}

// thesisReader reads a draft thesis with its versions: the thesis context's store.
type thesisReader interface {
	Get(ctx context.Context, id string) (thesis.Thesis, error)
}

// thesisVersions tells the fiefs what a version of a thesis says, by its hash.
type thesisVersions struct{ theses thesisReader }

var _ fiefsapp.ThesisVersions = thesisVersions{}

// ThesisVersion returns the version number of the thesis id, with the hash of its text
// as it is stored now.
func (v thesisVersions) ThesisVersion(ctx context.Context, id string, number int) (fiefs.ThesisVersion, error) {
	t, err := v.theses.Get(ctx, id)
	if err != nil && !errors.Is(err, thesis.ErrNotFound) {
		return fiefs.ThesisVersion{}, fmt.Errorf("reading the thesis: %w", err)
	}
	for i := range t.Versions {
		if t.Versions[i].Number == number {
			return fiefs.ThesisVersion{Number: number, SHA256: t.Versions[i].Draft.SHA256()}, nil
		}
	}
	return fiefs.ThesisVersion{}, fiefsapp.ErrNoThesisVersion
}

// fiefLedger makes the changes that touch a fief's intents through the budget ledger.
type fiefLedger struct{ ledger *executionapp.BudgetLedger }

var _ fiefsapp.Ledger = fiefLedger{}

// ChangeMode changes the fief's mode, and what waits of its intents with it.
func (l fiefLedger) ChangeMode(ctx context.Context, id fiefs.ID, to fiefs.Mode, by fiefs.Approval) error {
	_, err := l.ledger.ChangeMode(ctx, id, to, by)
	if errors.Is(err, execution.ErrIntentWaits) {
		return fmt.Errorf("%w: %w", fiefsapp.ErrIntentsWait, err)
	}
	return err //nolint:wrapcheck // the budget ledger says what failed
}
