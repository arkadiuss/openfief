package main

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	portfoliopg "github.com/arkadiuss/openfief/internal/portfolio/postgres"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefchange"
)

// newFiefID is the ID of a fief the owner proposes from a page.
const newFiefID = "00000000000000000000000000000f1e"

// TestAFiefIsNeverProposedWithoutAKill puts a core together that lets the owner propose a fief and has
// nothing that kills: it doesn't start.
func TestAFiefIsNeverProposedWithoutAKill(t *testing.T) {
	t.Parallel()
	c := &core{trading: &trading{asking: &fiefsapp.Asking{}}}
	if _, err := withFiefChanges(c, &serveConfig{}, nil, nil, quiet()); !errors.Is(err, errNoKills) {
		t.Errorf("withFiefChanges: %v, want %v", err, errNoKills)
	}
}

// changes returns what the owner changes the world's fiefs through.
func (w *fiefApprovalWorld) changes() *fiefChanges {
	return &fiefChanges{signer: w.auth, asking: w.served.asking, trading: &trading{fiefs: w.fiefs, ledger: w.ledger}, theses: w.theses, log: quiet()}
}

// asked are rules as the owner's page sends them, with what the test changes.
func (w *fiefApprovalWorld) asked(t *testing.T, change func(*views.FiefRules)) *views.FiefRules {
	t.Helper()
	out := rulesView(w.rules(t, func(*fiefs.RuleSpec) {}))
	change(out)
	return out
}

// proposal is a new fief of 5,000 PLN as the owner's page sends it, with what the test changes.
func (w *fiefApprovalWorld) proposal(t *testing.T, change func(*views.FiefProposal)) *views.FiefProposal {
	t.Helper()
	out := &views.FiefProposal{
		ID: newFiefID, Agent: "agent-1", Sleeve: "sleeve-1", Thesis: testThesis, Lease: zloty(t, "5000"),
		Conditions: views.FiefConditions{
			Account: "account-1", Mode: string(fiefs.ModeApproveEach), Rules: *w.asked(t, func(*views.FiefRules) {}),
			Settings: views.FiefSettings{Gains: string(fiefs.GainsSweep), DrawdownLimit: kernel.NewDecimal(20, 0)},
		},
	}
	change(out)
	return out
}

// sweeps are settings with this drawdown limit, whose gains are swept.
func sweeps(limit int64) *views.FiefSettings {
	return &views.FiefSettings{Gains: string(fiefs.GainsSweep), DrawdownLimit: kernel.NewDecimal(limit, 0)}
}

func wantRefusedBy(t *testing.T, what string, err error, rule string) {
	t.Helper()
	var by *fiefchange.RefusedError
	if !errors.As(err, &by) || by.Rule != rule {
		t.Errorf("%s: %v, want it refused by %s", what, err, rule)
	}
}

// wantRequests checks how many requests wait for the owner.
func (w *fiefApprovalWorld) wantRequests(t *testing.T, want int) {
	t.Helper()
	if n := one[int](t, w.ledgerFixture, "SELECT count(*) FROM identity.approvals WHERE state = 'open'"); n != want {
		t.Errorf("%d requests wait for the owner, want %d", n, want)
	}
}

// wantHolds checks that the change made holds, without a request.
func (w *fiefApprovalWorld) wantHolds(t *testing.T, what string, got views.FiefChanged, err error) {
	t.Helper()
	noErr(t, what, err)
	if got != (views.FiefChanged{}) {
		t.Errorf("%s: %+v, want that it holds and ended nothing", what, got)
	}
}

// wantAsked checks that the change is only asked for.
func (w *fiefApprovalWorld) wantAsked(t *testing.T, what string, got views.FiefChanged, err error) {
	t.Helper()
	noErr(t, what, err)
	if got.Approval == "" || w.request(t, fiefsapp.RequestID(got.Approval)).State != identity.ApprovalOpen {
		t.Errorf("%s: %+v, want a request that waits for the owner", what, got)
	}
}

// TestProposingFromAPage has the owner propose a fief, twice the same, and approve it: there is one, on
// the thesis as it reads then. What it can't be is refused and leaves nothing.
func TestProposingFromAPage(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	c, by := w.changes(), string(ownerSessionID)
	_, err := c.Propose(t.Context(), by, w.proposal(t, func(p *views.FiefProposal) { p.Lease = zloty(t, "1000000.01") }))
	wantRefusedBy(t, "a lease above the cash", err, "sleeve_cash")
	for name, change := range map[string]func(*views.FiefProposal){
		"no thesis":          func(p *views.FiefProposal) { p.Thesis = "00000000000000ff" },
		"no lease":           func(p *views.FiefProposal) { p.Lease = zloty(t, "0") },
		"no instruments":     func(p *views.FiefProposal) { p.Conditions.Rules.Instruments = nil },
		"no drawdown limit":  func(p *views.FiefProposal) { p.Conditions.Settings.DrawdownLimit = kernel.Decimal{} },
		"an ID that is none": func(p *views.FiefProposal) { p.ID = "a b" },
		"an amount in dollars": func(p *views.FiefProposal) {
			p.Conditions.Rules.LargestBuy = kernel.NewMoney(kernel.NewDecimal(1, 0), usd(t))
		},
	} {
		if _, err = c.Propose(t.Context(), by, w.proposal(t, change)); !errors.Is(err, fiefchange.ErrInvalid) {
			t.Errorf("proposing with %s: %v, want %v", name, err, fiefchange.ErrInvalid)
		}
	}
	if _, err = w.fiefs.Get(t.Context(), newFiefID); !errors.Is(err, fiefsapp.ErrUnknownFief) {
		t.Errorf("a fief that was refused is there (%v)", err)
	}
	w.wantRequests(t, 0)

	id, err := c.Propose(t.Context(), by, w.proposal(t, func(*views.FiefProposal) {}))
	noErr(t, "proposing", err)
	if _, err := c.Propose(t.Context(), by, w.proposal(t, func(*views.FiefProposal) {})); !errors.Is(err, fiefchange.ErrExists) {
		t.Errorf("the same again: %v, want %v", err, fiefchange.ErrExists)
	}
	w.wantRequests(t, 1)
	w.wantTaken(t, fiefsapp.RequestID(id))
	if r := w.get(t, newFiefID); r.Fief.State != fiefs.StateApproved || r.ThesisVersion.Number != 2 || r.Fief.Mode != fiefs.ModeApproveEach {
		t.Errorf("the fief is %s in %s on version %d, want approved, approve-each and 2", r.Fief.State, r.Fief.Mode, r.ThesisVersion.Number)
	}
}

func usd(t *testing.T) kernel.Currency {
	t.Helper()
	c, err := kernel.ParseCurrency("USD")
	noErr(t, "the currency", err)
	return c
}

// TestAProposedFiefFromAPage sets the terms of a fief that is only proposed, twice, and rejects it: the
// later request replaces the first, and none waits once the fief is over.
func TestAProposedFiefFromAPage(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.proposeFor(t)
	c, by := w.changes(), string(ownerSessionID)
	terms := w.proposal(t, func(*views.FiefProposal) {}).Conditions
	_, err := c.AskApproval(t.Context(), by, "fief-1", &terms)
	noErr(t, "setting the terms", err)
	terms.Mode = string(fiefs.ModeDraftOnly)
	_, err = c.AskApproval(t.Context(), by, "fief-1", &terms)
	noErr(t, "setting others", err)
	w.wantRequests(t, 1)
	noErr(t, "rejecting", c.Reject(t.Context(), by, "fief-1"))
	w.wantRequests(t, 0)
	if state := w.get(t, "fief-1").Fief.State; state != fiefs.StateClosed {
		t.Errorf("the rejected fief is %s, want closed", state)
	}
	_, err = c.AskApproval(t.Context(), by, "fief-1", &terms)
	wantRefusedBy(t, "terms for a fief that is over", err, "fief_state")
	for _, err := range []error{c.Reject(t.Context(), by, "fief-9"), c.TakeBack(t.Context(), by, "fief-9"), c.Close(t.Context(), by, "fief-9")} {
		if !errors.Is(err, fiefchange.ErrUnknownFief) {
			t.Errorf("a fief that isn't there: %v, want %v", err, fiefchange.ErrUnknownFief)
		}
	}
}

// TestLessHoldsAtOnceAndMoreIsAskedFor sends an active fief's mode, rules and settings, less than it has
// and then more: less holds, more only waits for the owner's passkey.
func TestLessHoldsAtOnceAndMoreIsAskedFor(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	c, by, ctx := w.changes(), string(ownerSessionID), t.Context()

	got, err := c.ChangeMode(ctx, by, "fief-1", string(fiefs.ModeApproveEach))
	w.wantHolds(t, "the mode it has", got, err)
	got, err = c.ChangeMode(ctx, by, "fief-1", string(fiefs.ModeDraftOnly))
	w.wantHolds(t, "a less autonomous mode", got, err)
	got, err = c.ChangeMode(ctx, by, "fief-1", string(fiefs.ModeAutotrade))
	w.wantAsked(t, "a more autonomous mode", got, err)

	got, err = c.ChangeSettings(ctx, by, "fief-1", sweeps(20), sweeps(15))
	w.wantHolds(t, "a narrower limit", got, err)
	got, err = c.ChangeSettings(ctx, by, "fief-1", sweeps(20), sweeps(15))
	w.wantHolds(t, "the settings it has", got, err)
	_, err = c.ChangeSettings(ctx, by, "fief-1", sweeps(20), sweeps(12))
	wantRefusedBy(t, "settings that the owner didn't see", err, "changed_since")
	got, err = c.ChangeSettings(ctx, by, "fief-1", sweeps(15), sweeps(30))
	w.wantAsked(t, "a wider limit", got, err)

	got, err = c.ChangeRules(ctx, by, "fief-1", 1, w.asked(t, func(r *views.FiefRules) { r.LargestBuy, r.MayBuy = zloty(t, "500"), false }))
	w.wantHolds(t, "tighter rules", got, err)
	got, err = c.ChangeRules(ctx, by, "fief-1", 2, w.asked(t, func(r *views.FiefRules) { r.MaxOrders = 500 }))
	w.wantAsked(t, "looser rules", got, err)
	_, err = c.ChangeRules(ctx, by, "fief-1", 1, w.asked(t, func(r *views.FiefRules) { r.LargestBuy = zloty(t, "400") }))
	wantRefusedBy(t, "rules that the owner didn't see", err, "changed_since")
	if _, err = c.ChangeRules(ctx, by, "fief-1", 2, w.asked(t, func(r *views.FiefRules) { r.BandPercent = kernel.NewDecimal(100, 0) })); !errors.Is(err, fiefchange.ErrInvalid) {
		t.Errorf("rules that are none: %v, want %v", err, fiefchange.ErrInvalid)
	}

	r := w.get(t, "fief-1")
	set, err := w.fiefs.RuleSet(ctx, "fief-1")
	noErr(t, "its rules", err)
	if most := set.Rules.Spec().MaxNotional; r.Fief.Mode != fiefs.ModeDraftOnly || !r.Fief.DrawdownLimit.Equal(kernel.NewDecimal(15, 0)) || set.Version != 2 || !most.Equal(zloty(t, "500")) {
		t.Errorf("the fief is in %s with the limit %s and the rules %d, want only what gives less", r.Fief.Mode, r.Fief.DrawdownLimit, set.Version)
	}
	w.wantRequests(t, 3)
}

// TestASuspendedFiefGetsNoMoreFromAPage sends a suspended fief less, which holds, and more, which is
// refused and asks for nothing: only approving it again gives more (D-270).
func TestASuspendedFiefGetsNoMoreFromAPage(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	suspends(fiefs.SuspensionReconciliation)(t, w)
	c, by, ctx := w.changes(), string(ownerSessionID), t.Context()
	for name, more := range map[string]func() error{
		"mode":     func() error { return errOf(c.ChangeMode(ctx, by, "fief-1", string(fiefs.ModeAutotrade))) },
		"settings": func() error { return errOf(c.ChangeSettings(ctx, by, "fief-1", sweeps(20), sweeps(30))) },
		"rules": func() error {
			return errOf(c.ChangeRules(ctx, by, "fief-1", 1, w.asked(t, func(r *views.FiefRules) { r.MaxOrders = 500 })))
		},
	} {
		if err := more(); !errors.Is(err, fiefchange.ErrLooserWhileSuspended) {
			t.Errorf("more by its %s: %v, want %v", name, err, fiefchange.ErrLooserWhileSuspended)
		}
	}
	_, err := c.ChangeLease(ctx, by, "fief-1", zloty(t, "6000"))
	wantRefusedBy(t, "another lease", err, "fief_state")
	w.wantRequests(t, 0)

	got, err := c.ChangeMode(ctx, by, "fief-1", string(fiefs.ModeDraftOnly))
	w.wantHolds(t, "a less autonomous mode", got, err)
	got, err = c.ChangeSettings(ctx, by, "fief-1", sweeps(20), sweeps(15))
	w.wantHolds(t, "a narrower limit", got, err)
	got, err = c.ChangeRules(ctx, by, "fief-1", 1, w.asked(t, func(r *views.FiefRules) { r.MaxOrders = 5 }))
	w.wantHolds(t, "tighter rules", got, err)
}

// TestALimitTheFiefIsPastSuspendsIt narrows the limit of a fief that is down 11.1% to 10%.
func TestALimitTheFiefIsPastSuspendsIt(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	got, err := w.changes().ChangeSettings(t.Context(), string(ownerSessionID), "fief-1", sweeps(20), sweeps(10))
	noErr(t, "narrowing the limit", err)
	if want := (views.FiefChanged{Suspended: true}); got != want || w.get(t, "fief-1").Fief.State != fiefs.StateSuspended {
		t.Errorf("the change says %+v and the fief is %s, want %+v and suspended", got, w.get(t, "fief-1").Fief.State, want)
	}
}

// TestLoweringTheModeSaysWhatItEnded lowers a fief with an order that waits for the owner to draft-only
// (D-268).
func TestLoweringTheModeSaysWhatItEnded(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	if i := w.submit(t, "fief-1", "buy-1", execution.SideBuy, 2); i.State != execution.StateAwaitingApproval {
		t.Fatalf("the order is %s, want that it waits for the owner", i.State)
	}
	got, err := w.changes().ChangeMode(t.Context(), string(ownerSessionID), "fief-1", string(fiefs.ModeDraftOnly))
	noErr(t, "lowering the mode", err)
	if want := (views.FiefChanged{EndedOrders: 1}); got != want {
		t.Errorf("the change says %+v, want %+v", got, want)
	}
}

// TestLeaseAndReapprovalAreAskedFor asks for another lease of an active fief and for the re-approval of
// one suspended after a fee: restoring its lease adds what the fee took, to the grosz.
func TestLeaseAndReapprovalAreAskedFor(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	c, by, ctx := w.changes(), string(ownerSessionID), t.Context()
	id, err := c.ChangeLease(ctx, by, "fief-1", zloty(t, "4000"))
	w.wantAsked(t, "a lower lease", views.FiefChanged{Approval: id}, err)
	if _, err = c.ChangeLease(ctx, by, "fief-1", zloty(t, "-1")); !errors.Is(err, fiefchange.ErrInvalid) {
		t.Errorf("a lease that is none: %v, want %v", err, fiefchange.ErrInvalid)
	}

	w.buy(t, "fief-1", "buy-1", 2)
	suspends(fiefs.SuspensionReconciliation)(t, w)
	r := w.get(t, "fief-1")
	lost := r.Fief.Budget.Usage().Shortfall
	if lost.Sign() <= 0 {
		t.Fatalf("the fief lost %s, want something", lost.Amount())
	}
	id, err = c.AskReapproval(ctx, by, "fief-1", &views.FiefReapproval{Mode: string(fiefs.ModeApproveEach), DrawdownLimit: kernel.NewDecimal(30, 0), Restore: true})
	noErr(t, "asking for the re-approval", err)
	signed := w.signedAgain(t, fiefsapp.RequestID(id))
	if signed.To.Mode != "approve_each" || signed.To.DrawdownLimit != "30" || signed.TopUp == nil || signed.TopUp.Amount != lost.Amount().String() || !signed.RestoreExitReserve {
		t.Errorf("the owner signs %+v with the top-up %+v, want %s", signed.To, signed.TopUp, lost.Amount())
	}
	id, err = c.AskReapproval(ctx, by, "fief-1", &views.FiefReapproval{Mode: string(fiefs.ModeApproveEach), DrawdownLimit: kernel.NewDecimal(30, 0)})
	noErr(t, "asking without restoring", err)
	if signed = w.signedAgain(t, fiefsapp.RequestID(id)); signed.TopUp != nil || signed.RestoreExitReserve {
		t.Errorf("the owner signs the top-up %+v, want none", signed.TopUp)
	}
	_, err = c.AskReapproval(ctx, by, "fief-1", &views.FiefReapproval{Mode: string(fiefs.ModeApproveEach), DrawdownLimit: kernel.NewDecimal(11, 0)})
	wantRefusedBy(t, "a limit the fief is past", err, "drawdown_limit")
}

// TestClosingAFief closes a fief that holds something, which is refused, and an empty one, which also
// ends what was asked about it.
func TestClosingAFief(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	w.buy(t, "fief-1", "buy-1", 2)
	c, by := w.changes(), string(ownerSessionID)
	if err := c.Close(t.Context(), by, "fief-1"); !errors.Is(err, fiefchange.ErrNotEmpty) {
		t.Errorf("closing a fief that holds something: %v, want %v", err, fiefchange.ErrNotEmpty)
	}
	w.open(t, "fief-2", "1000", fiefs.ModeAutotrade)
	_, err := c.ChangeLease(t.Context(), by, "fief-2", zloty(t, "2000"))
	noErr(t, "asking for another lease", err)
	noErr(t, "closing", c.Close(t.Context(), by, "fief-2"))
	w.wantRequests(t, 0)
	if state := w.get(t, "fief-2").Fief.State; state != fiefs.StateClosed {
		t.Errorf("the fief is %s, want closed", state)
	}
	wantRefusedBy(t, "closing it again", c.Close(t.Context(), by, "fief-2"), "fief_state")
}

// TestRevokingFromAPage has the owner revoke a fief with an order open at the broker, with their passkey:
// nothing happens before the signature, which revokes once, and the order is cancelled.
func TestRevokingFromAPage(t *testing.T) {
	t.Parallel()
	b, ctx := buildTradingOn(t), t.Context()
	b.ordered(t)
	c := &fiefChanges{signer: b.owner.auth, asking: b.asking, trading: b.trading, theses: thesispg.New(joined(b.pool)), log: quiet()}
	by := fiefchange.Caller{Origin: localUI, SessionToken: b.owner.session}
	_, err := c.ChangeLease(ctx, string(ownerSessionID), "fief-1", zloty(t, "2000"))
	noErr(t, "asking for another lease", err)
	if _, err = c.BeginRevocation(ctx, by, "fief-9"); !errors.Is(err, fiefchange.ErrUnknownFief) {
		t.Errorf("a fief that isn't there: %v, want %v", err, fiefchange.ErrUnknownFief)
	}
	if _, err = c.BeginRevocation(ctx, fiefchange.Caller{Origin: localUI, SessionToken: "none"}, "fief-1"); !errors.Is(err, fiefchange.ErrNoSession) {
		t.Errorf("without a session: %v, want %v", err, fiefchange.ErrNoSession)
	}

	begun, err := c.BeginRevocation(ctx, by, "fief-1")
	noErr(t, "beginning to revoke", err)
	b.wantState(t, fiefs.StateActive)
	credential, err := b.owner.dev.Get(begun.Options, localUI)
	noErr(t, "signing", err)
	fief, err := c.Revoke(ctx, by, begun.ID, credential)
	noErr(t, "revoking", err)
	if fief != "fief-1" {
		t.Errorf("the revoked fief is %q", fief)
	}
	b.wantState(t, fiefs.StateRevoked)
	noErr(t, "a pass of the gateway", b.gateway.Run(ctx))
	b.wantOpenOrders(t, 0)
	var waits int
	noErr(t, "counting the requests", b.pool.QueryRow(ctx, "SELECT count(*) FROM identity.approvals WHERE state = 'open'").Scan(&waits))
	if waits != 0 {
		t.Errorf("%d requests about the revoked fief wait, want none", waits)
	}

	if _, err = c.Revoke(ctx, by, begun.ID, credential); !errors.Is(err, fiefchange.ErrCeremonyOver) {
		t.Errorf("the same signature again: %v, want %v", err, fiefchange.ErrCeremonyOver)
	}
	_, err = c.BeginRevocation(ctx, by, "fief-1")
	wantRefusedBy(t, "revoking it again", err, "fief_state")
}

// choices returns what a new fief can be made of on the fixture's accounts.
func (f *cashFixture) choices(agents installedPlugins) *fiefChoices {
	db := joined(f.pool)
	return &fiefChoices{
		fiefs: fiefspg.New(db), theses: thesispg.New(db), agents: agents, accounts: f.books, sleeves: portfoliopg.New(db), cash: f.cash.parts,
		connections: tradingConnections{{account: gatewayAccount}}, log: quiet(),
	}
}

// TestFreeForANewFief reads what each account has free of the other fiefs' leases: never more than the
// approval takes, and nothing of a sleeve that isn't offensive or of an account the owner deleted.
func TestFreeForANewFief(t *testing.T) {
	t.Parallel()
	f := newCashFixture(t)
	f.opens(t, gatewayAccount, "6000", 0)
	f.opens(t, manualAccount, "300.50", 0)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	c := f.choices(nil)
	got, err := c.read(t.Context())
	noErr(t, "reading the choices", err)
	if !got.SuggestedDrawdownLimit.Equal(fiefs.SuggestedDrawdownLimit()) {
		t.Errorf("the suggested drawdown limit is %s, want %s", got.SuggestedDrawdownLimit, fiefs.SuggestedDrawdownLimit())
	}
	if ids := sleeveIDs(got.Sleeves); !slices.Equal(ids, []string{"satellite", "sleeve-1"}) {
		t.Fatalf("the sleeves are %q, want only the offensive ones", ids)
	}
	of := accountsOf(got.Sleeves, "sleeve-1")
	if len(of) != 2 {
		t.Fatalf("the accounts are %+v, want two", of)
	}
	wantFree(t, &of[0], gatewayAccount, true, zloty(t, "1000"))
	wantFree(t, &of[1], manualAccount, false, zloty(t, "300.50"))

	f.propose(t, "fief-2", "1000.01")
	if err = f.fiefs.ApproveWithRules(t.Context(), "fief-2", terms(fiefs.ModeAutotrade), f.rules(t, func(*fiefs.RuleSpec) {})); err == nil {
		t.Error("a lease above what is free was approved")
	}
	f.propose(t, "fief-3", "1000")
	noErr(t, "a lease of all that is free", f.fiefs.ApproveWithRules(t.Context(), "fief-3", terms(fiefs.ModeAutotrade), f.rules(t, func(*fiefs.RuleSpec) {})))
	got, err = c.read(t.Context())
	noErr(t, "reading them again", err)
	if of = accountsOf(got.Sleeves, "sleeve-1"); of[0].ID != string(gatewayAccount) || len(of[0].Free) != 0 {
		t.Errorf("an account with nothing left has %v free", of[0].Free)
	}
}

func wantFree(t *testing.T, a *views.FiefChoiceAccount, id ledger.AccountID, connected bool, want kernel.Money) {
	t.Helper()
	if a.ID != string(id) || a.Name != a.ID || a.Connected != connected || a.FreeUnknown || len(a.Free) != 1 || !a.Free[0].Equal(want) {
		t.Errorf("the account: %+v, want %s with %s free, and a trading connection: %t", a, id, want.Amount(), connected)
	}
}

func sleeveIDs(all []views.FiefChoiceSleeve) []string {
	out := make([]string, 0, len(all))
	for i := range all {
		out = append(out, all[i].ID)
	}
	return out
}

func accountsOf(all []views.FiefChoiceSleeve, sleeve string) []views.FiefChoiceAccount {
	for i := range all {
		if all[i].ID == sleeve {
			return all[i].Accounts
		}
	}
	return nil
}

// withoutAccount are the owner's accounts but one they deleted.
type withoutAccount struct {
	all interface {
		Accounts(ctx context.Context) ([]ledger.Account, error)
	}
	gone ledger.AccountID
}

func (w *withoutAccount) Accounts(ctx context.Context) ([]ledger.Account, error) {
	all, err := w.all.Accounts(ctx)
	return slices.DeleteFunc(all, func(a ledger.Account) bool { return a.ID == w.gone }), err
}

// TestADeletedAccountIsOfferedForNothing deletes an account as its sleeve is read: it isn't offered
// (D-120).
func TestADeletedAccountIsOfferedForNothing(t *testing.T) {
	t.Parallel()
	f := newCashFixture(t)
	c := f.choices(nil)
	c.accounts = &withoutAccount{all: f.books, gone: manualAccount}
	got, err := c.read(t.Context())
	noErr(t, "reading the choices", err)
	if of := accountsOf(got.Sleeves, "sleeve-1"); len(of) != 1 || of[0].ID != string(gatewayAccount) {
		t.Errorf("the accounts are %+v, want %s alone", of, gatewayAccount)
	}
}

// TestOnlyAnInstalledAgentIsOffered reads the agents while several plugins are installed, and while
// nobody can say which are.
func TestOnlyAnInstalledAgentIsOffered(t *testing.T) {
	t.Parallel()
	f := newCashFixture(t)
	for i, says := range []string{"Demand for chips lasts.", "Rates fall."} {
		id := []string{testThesis, "00000000000000a2"}[i]
		noErr(t, "saving a thesis", thesispg.New(joined(f.pool)).Save(t.Context(), id, 0, f.at.AddDate(0, 0, i), draftSaying(t, says), nil))
	}
	got, err := f.choices(&fakePlugins{records: []views.PluginRecord{
		{Instance: "ui", Effective: []string{"view"}},
		{Instance: "zeta", Effective: []string{"agent"}},
		{Instance: "alpha", Effective: []string{"agent"}},
		{Instance: "asks", Requested: []string{"agent"}},
		{Instance: "removing", Effective: []string{"agent"}, Deleting: true},
	}}).read(t.Context())
	noErr(t, "reading the choices", err)
	if want := []string{"alpha", "zeta"}; !slices.Equal(got.Agents, want) || got.AgentsUnknown {
		t.Errorf("the agents are %q, unknown %t, want %q", got.Agents, got.AgentsUnknown, want)
	}
	if want := []views.FiefChoiceThesis{{ID: "00000000000000a2", Statement: "Rates fall."}, {ID: testThesis, Statement: "Demand for chips lasts."}}; !slices.Equal(got.Theses, want) {
		t.Errorf("the theses are %+v, want %+v", got.Theses, want)
	}
	got, err = f.choices(&fakePlugins{unsynced: true}).read(t.Context())
	if err != nil || !got.AgentsUnknown || len(got.Agents) != 0 {
		t.Errorf("without an answer the agents are %q, unknown %t, %v", got.Agents, got.AgentsUnknown, err)
	}
}
