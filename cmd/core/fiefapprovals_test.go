package main

import (
	"cmp"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/thesis"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
)

// testThesis is the ID of the thesis that the fiefs of these tests are for.
const testThesis = "00000000000000a1"

// fiefApprovalWorld is the budget ledger's fixture with approvals of fiefs served over it, an
// owner with a passkey, and a thesis of two versions.
type fiefApprovalWorld struct {
	*ledgerFixture

	auth    *identityapp.Auth
	served  *fiefApprovals
	theses  *thesispg.Store
	dev     *virtual.Authenticator
	session string
}

// draftSaying is a draft thesis with the statement.
func draftSaying(t *testing.T, statement string) *thesis.Draft {
	t.Helper()
	d, err := thesis.New(&thesis.Draft{
		Statement: statement, Instruments: []string{"AAA"}, Horizon: thesis.HorizonLongTerm, Invalidation: []string{"Orders fall."}, Sources: []string{"A report."},
	})
	noErr(t, "the draft", err)
	return &d
}

func newFiefApprovalWorld(t *testing.T) *fiefApprovalWorld {
	t.Helper()
	return newFiefApprovalWorldWith(t, nil)
}

// newFiefApprovalWorldWith is newFiefApprovalWorld with other kinds of approval served too.
func newFiefApprovalWorldWith(t *testing.T, others identityapp.ApprovalKinds) *fiefApprovalWorld {
	t.Helper()
	w := &fiefApprovalWorld{ledgerFixture: newLedgerFixture(t), served: &fiefApprovals{}}
	now := func() time.Time { return w.at }
	origins, err := identity.NewOrigins([]string{localUI})
	noErr(t, "the origins", err)
	cfg := &authConfig{Origins: origins, Sessions: identity.DefaultSessionPolicy(), ApprovalKinds: w.served.kinds()}
	maps.Copy(cfg.ApprovalKinds, others)
	w.auth, _, err = newAuthWithOutbox(w.pool, cfg, now, nil, quiet())
	noErr(t, "the owner's side", err)
	w.served.approvals, err = newApprovals(w.pool, cfg.ApprovalKinds, cfg.ApprovalCallbacks, now)
	noErr(t, "the approvals", err)
	w.theses = thesispg.New(joined(w.pool))
	w.served.fiefs, w.sources.requests = w.fiefs, w.served
	w.served.asking = fiefsapp.NewAsking(w.fiefs, thesisVersions{w.theses}, fiefLedger{w.ledger}, w.served)
	for i, says := range []string{"Demand for chips lasts.", "Demand for chips grows."} {
		noErr(t, "saving the thesis", w.theses.Save(t.Context(), testThesis, i, w.at, draftSaying(t, says), nil))
	}
	w.enroll(t, origins)
	return w
}

// enroll gives the world an owner with a passkey and a session.
func (w *fiefApprovalWorld) enroll(t *testing.T, origins identity.Origins) {
	t.Helper()
	o := enrolled(t, w.pool, w.auth, w.at, origins)
	w.dev, w.session = o.dev, o.session
}

// enrolled gives the owner served by auth a passkey and a session.
func enrolled(t *testing.T, pool *pgxpool.Pool, auth *identityapp.Auth, now time.Time, origins identity.Origins) *signingOwner {
	t.Helper()
	at, err := identity.ParseOrigin(localUI)
	noErr(t, "the origin", err)
	link, err := identityapp.IssueEnrollmentLink(t.Context(), identitypg.New(pool), nil, now, origins, at, 0, identity.Actor{Kind: identity.ActorSystem, ID: identity.SystemActorID})
	noErr(t, "the link", err)
	dev, err := virtual.New(nil)
	noErr(t, "the passkey", err)
	st, err := auth.BeginRegistration(t.Context(), localUI, identityapp.RegistrationGrant{EnrollmentCode: link.URL[len(localUI+identity.EnrollPath+"#code="):]})
	noErr(t, "beginning to enroll", err)
	cred, err := dev.Create(st.Options, localUI)
	noErr(t, "creating the passkey", err)
	r, err := auth.FinishRegistration(t.Context(), localUI, st.CeremonyID, cred, "laptop")
	noErr(t, "enrolling", err)
	return &signingOwner{auth: auth, dev: dev, session: r.Session.Token}
}

// proposeFor proposes fief-1 with 5,000 PLN for the test's thesis.
func (w *fiefApprovalWorld) proposeFor(t *testing.T) {
	t.Helper()
	l, err := fiefs.NewLease(zloty(t, "5000"))
	noErr(t, "the lease", err)
	noErr(t, "proposing", w.fiefs.Propose(t.Context(), &fiefsapp.Proposal{ID: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: testThesis, Lease: l}))
}

// approve has the owner sign the request and returns what became of it.
func (w *fiefApprovalWorld) approve(t *testing.T, id fiefsapp.RequestID) (identityapp.FinishedApproval, error) {
	t.Helper()
	return w.signs(t, id)()
}

// signs has the owner sign the request with their passkey, and returns what hands the
// signature in.
func (w *fiefApprovalWorld) signs(t *testing.T, id fiefsapp.RequestID) func() (identityapp.FinishedApproval, error) {
	t.Helper()
	stored := w.request(t, id)
	shown := stored.Request.ShownDigest()
	st, err := w.auth.BeginApproval(t.Context(), localUI, w.session, stored.Request.ID, shown[:])
	noErr(t, "beginning to approve", err)
	cred, err := w.dev.Get(st.Options, localUI)
	noErr(t, "signing", err)
	return func() (identityapp.FinishedApproval, error) {
		return w.auth.FinishApproval(t.Context(), localUI, w.session, st.CeremonyID, cred)
	}
}

// request returns the approval of the request.
func (w *fiefApprovalWorld) request(t *testing.T, id fiefsapp.RequestID) identity.Approval {
	t.Helper()
	a, err := w.auth.Approval(t.Context(), localUI, w.session, identity.ApprovalID(id))
	noErr(t, "reading the request", err)
	return a
}

// fiefTerms are the owner's terms of a new fief, on version of the test's thesis.
func fiefTerms(version int) *fiefsapp.FiefTerms {
	return &fiefsapp.FiefTerms{ThesisVersion: version, Account: "account-1", Mode: fiefs.ModeApproveEach, DrawdownLimit: kernel.NewDecimal(20, 0)}
}

// askedChange is one of the kinds: how the owner asks for a change of fief-1 of that kind, and
// for another, and what the fief is then.
type askedChange struct {
	before     func(t *testing.T, w *fiefApprovalWorld)
	ask, other func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error)
	// fits says whether the fief is as other asked.
	fits func(t *testing.T, r *fiefsapp.Record) bool
	// events are the fief's events of the change, in their order.
	events []string
}

// askLease asks for a lease of amount PLN of fief-1.
func askLease(amount string) func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error) {
	return func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
		t.Helper()
		l, err := fiefs.NewLease(zloty(t, amount))
		noErr(t, "the lease", err)
		return w.served.asking.AskLeaseChange(t.Context(), ownerSessionID, "fief-1", l)
	}
}

// askMode asks for a mode of fief-1.
func askMode(to fiefs.Mode) func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error) {
	return func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
		t.Helper()
		return w.served.asking.AskModeChange(t.Context(), ownerSessionID, "fief-1", to)
	}
}

// askNew asks for the approval of fief-1 on the terms, with the fixture's rule set unless
// they have one.
func askNew(terms *fiefsapp.FiefTerms) func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error) {
	return func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
		t.Helper()
		asked := *terms
		if asked.Rules.IsZero() {
			asked.Rules = *w.rules(t, func(*fiefs.RuleSpec) {})
		}
		return w.served.asking.AskNewFief(t.Context(), ownerSessionID, "fief-1", &asked)
	}
}

// openIn returns what opens fief-1 with 5,000 PLN in mode.
func openIn(mode fiefs.Mode) func(*testing.T, *fiefApprovalWorld) {
	return func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.open(t, "fief-1", "5000", mode) }
}

// proposed proposes fief-1.
func proposed(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.proposeFor(t) }

// asks puts the change before the owner, then the same again and for the other, checks what becomes of
// the first request and returns the last.
func (c *askedChange) asks(t *testing.T, w *fiefApprovalWorld) fiefsapp.RequestID {
	t.Helper()
	first, err := c.ask(t, w)
	noErr(t, "asking", err)
	again, err := c.ask(t, w)
	noErr(t, "asking again", err)
	second, err := c.other(t, w)
	noErr(t, "asking for another", err)
	if first != again || second == first {
		t.Errorf("the requests are %s, %s for the same and %s for another", first, again, second)
	}
	if r := w.request(t, first); r.State != identity.ApprovalSuperseded || r.Request.ExpiresAt.Sub(r.Request.RequestedAt) != 7*24*time.Hour {
		t.Errorf("the first request is %s and lived until %v, want it superseded and seven days", r.State, r.Request.ExpiresAt)
	}
	return second
}

func askedChanges() map[string]askedChange {
	return map[string]askedChange{
		"new fief": {
			before: proposed, ask: askNew(fiefTerms(1)), other: askNew(fiefTerms(2)), events: []string{"fief.approve", "fief.change_rules"},
			fits: func(t *testing.T, r *fiefsapp.Record) bool {
				t.Helper()
				want := fiefs.ThesisVersion{Number: 2, SHA256: draftSaying(t, "Demand for chips grows.").SHA256()}
				return r.Fief.State == fiefs.StateApproved && r.Fief.Mode == fiefs.ModeApproveEach && r.Fief.Account == "account-1" && r.ThesisVersion == want
			},
		},
		"lease change": {
			before: openIn(fiefs.ModeApproveEach), ask: askLease("6000"), other: askLease("7000"), events: []string{"fief.change_lease"},
			fits: func(t *testing.T, r *fiefsapp.Record) bool {
				t.Helper()
				return r.Fief.Budget.Lease().Amount().Amount().Equal(kernel.NewDecimal(7000, 0))
			},
		},
		"mode change": {
			before: openIn(fiefs.ModeDraftOnly), ask: askMode(fiefs.ModeApproveEach), other: askMode(fiefs.ModeAutotrade), events: []string{"fief.change_mode"},
			fits: func(_ *testing.T, r *fiefsapp.Record) bool { return r.Fief.Mode == fiefs.ModeAutotrade },
		},
		"rule change": {
			before: openIn(fiefs.ModeAutotrade), ask: askRules(1, notionalTo("3000")), other: askRules(1, notionalTo("4000")), events: []string{"fief.change_rules"},
			fits: func(_ *testing.T, r *fiefsapp.Record) bool { return r.Fief.State == fiefs.StateActive },
		},
		"settings change": {
			before: openIn(fiefs.ModeAutotrade), ask: askSettings(limitOf(25)), other: askSettings(compounding("9000", 30)), events: []string{"fief.change_settings"},
			fits: func(t *testing.T, r *fiefsapp.Record) bool {
				t.Helper()
				s := r.Fief.Settings()
				return s.Gains == fiefs.GainsCompound && s.Ceiling.Amount().Equal(kernel.NewDecimal(9000, 0)) && s.DrawdownLimit.Equal(kernel.NewDecimal(30, 0))
			},
		},
		"reapproval": {
			before: suspended, events: []string{"fief.reapprove"},
			ask: func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
				t.Helper()
				return askAgain(&fiefsapp.ReapprovalTerms{TopUp: zloty(t, "10")})(t, w)
			},
			other: askAgain(&fiefsapp.ReapprovalTerms{Mode: fiefs.ModeApproveEach, DrawdownLimit: kernel.NewDecimal(30, 0)}),
			fits: func(_ *testing.T, r *fiefsapp.Record) bool {
				return r.Fief.State == fiefs.StateActive && r.Fief.Mode == fiefs.ModeApproveEach && r.Fief.DrawdownLimit.Equal(kernel.NewDecimal(30, 0))
			},
		},
	}
}

// TestOwnerAsksAndApproves goes through each kind (D-244, D-276): the request waits seven
// days for the exact change and changes nothing by itself, asking for the same is the
// same request, asking for another replaces it, and the owner's approval of that one
// makes the change, once and with its events: the
// approval of a new fief is told beside its first rules.
func TestOwnerAsksAndApproves(t *testing.T) {
	t.Parallel()
	for name, tt := range askedChanges() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			tt.check(t)
		})
	}
}

// check has the owner ask for the change and approve it.
func (c *askedChange) check(t *testing.T) {
	t.Helper()
	w := newFiefApprovalWorld(t)
	c.before(t, w)
	was, before := w.get(t, "fief-1"), w.events(t, "fief-1")
	second := c.asks(t, w)
	if now := w.get(t, "fief-1"); now.Version != was.Version || !slices.Equal(w.events(t, "fief-1"), before) {
		t.Errorf("asking left the fief at version %d with events %q, want nothing changed", now.Version, w.events(t, "fief-1"))
	}
	if done, err := w.approve(t, second); err != nil || done.Approval.State != identity.ApprovalUsed {
		t.Fatalf("approving: %s, %v; want it used", done.Approval.State, err)
	}
	now := w.get(t, "fief-1")
	if !c.fits(t, &now) || now.Version != was.Version+1 {
		t.Errorf("the fief is now %+v", now)
	}
	if got := w.events(t, "fief-1"); !slices.Equal(got, slices.Concat(before, c.events)) {
		t.Errorf("the events are %q, want %q added", got, c.events)
	}
	if ref := one[string](t, w.ledgerFixture, "SELECT approval_ref FROM fiefs.decision ORDER BY decision_id DESC LIMIT 1"); ref != string(second) {
		t.Errorf("the decision is on the approval %q, want %q", ref, second)
	}
}

// TestLoweredLeaseHasToCoverTheUsage checks that a lease the owner asked to lower isn't
// lowered below what the fief uses by the time they approve (D-238).
func TestLoweredLeaseHasToCoverTheUsage(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	id, err := askLease("2000")(t, w)
	noErr(t, "asking", err)
	w.buy(t, "fief-1", "buy-1", 30)
	(&refusedChange{rule: "lease_usage"}).want(t, w, id)
	r := w.get(t, "fief-1")
	if lease := r.Fief.Budget.Lease().Amount(); !lease.Equal(zloty(t, "5000")) {
		t.Errorf("the lease is %s, want it as it was", lease.Amount())
	}
}

// refusedChange is a change that was asked for and can't be made any more when the owner
// approves it, or not now.
type refusedChange struct {
	kind   string
	breaks func(t *testing.T, w *fiefApprovalWorld)
	// rule and reason are the verdict's. With no rule the core doesn't know.
	rule, reason string
}

// want has the owner approve the request and checks what becomes of it.
func (c *refusedChange) want(t *testing.T, w *fiefApprovalWorld, id fiefsapp.RequestID) {
	t.Helper()
	state, waits := identity.ApprovalOpen, (*identity.ApprovalVerdict)(nil)
	switch {
	case c.reason != "":
		waits = &identity.ApprovalVerdict{Outcome: identity.ApprovalNotTaken, Rule: c.rule, Reason: c.reason}
	case c.rule != "":
		state = identity.ApprovalRefused
	}
	done, err := w.approve(t, id)
	if known := err == nil; known != (c.rule != "") || !reflect.DeepEqual(done.NotTaken, waits) {
		t.Errorf("approving: %+v, %v; want %+v", done.NotTaken, err, waits)
	}
	got := w.request(t, id)
	if got.State != state || (state == identity.ApprovalRefused && got.RefusedBy != c.rule) {
		t.Errorf("the request is %s by %q, want %s by %q", got.State, got.RefusedBy, state, c.rule)
	}
}

func refusedChanges() map[string]refusedChange {
	leaseNow := func(amount string) func(*testing.T, *fiefApprovalWorld) {
		return func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			noErr(t, "changing the lease", leaseTo(amount)(t.Context(), t, w.ledgerFixture, "fief-1", newApproval()))
		}
	}
	suspend := func(t *testing.T, w *fiefApprovalWorld) {
		t.Helper()
		_, err := w.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
		noErr(t, "suspending", err)
	}
	compounds := func(ceiling string) func(*testing.T, *fiefApprovalWorld) {
		return func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.compoundsTo(t, ceiling) }
	}
	accounts := func(as ...fiefs.SleeveAccount) func(*testing.T, *fiefApprovalWorld) {
		return func(_ *testing.T, w *fiefApprovalWorld) { w.sources.accounts = as }
	}
	down := func(source string) func(*testing.T, *fiefApprovalWorld) {
		return func(_ *testing.T, w *fiefApprovalWorld) { w.sources.down = source }
	}
	noCash := func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.sources.cash = zloty(t, "5500") }
	accountEmpty := func(t *testing.T, w *fiefApprovalWorld) {
		t.Helper()
		w.sources.accountCash = map[ledger.AccountID]kernel.Money{"account-1": zloty(t, "4000")}
	}
	agent := func(uid, image string) func(*testing.T, *fiefApprovalWorld) {
		return func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.installs(t, uid, image) }
	}
	return map[string]refusedChange{
		"new: the agent was installed again": {"new fief", agent("uid-two", ""), "agent_replaced", ""},
		"new: the agent runs another image":  {"new fief", agent("", "registry.example/agent-1:2"), "changed_since", ""},
		"new: the agent is gone":             {"new fief", func(_ *testing.T, w *fiefApprovalWorld) { w.sources.agent = &fiefsapp.AgentInstall{} }, "agent_installed", ""},
		"new: no version of the agent runs": {"new fief", func(_ *testing.T, w *fiefApprovalWorld) {
			w.sources.agent = &fiefsapp.AgentInstall{UID: "uid-of-agent-1"}
		}, "agent_installed", "not_running"},
		"new: its version passed no eval":      {"new fief", func(_ *testing.T, w *fiefApprovalWorld) { w.sources.drafts = true }, "agent_eval", ""},
		"new: whether it passed isn't known":   {"new fief", down("evals"), "agent_installed", "unknown"},
		"mode: its version passed no eval":     {"mode change", func(_ *testing.T, w *fiefApprovalWorld) { w.sources.drafts = true }, "agent_eval", ""},
		"new: the agents aren't known":         {"new fief", down("agents"), "agent_installed", "unknown"},
		"lease: the agent was installed again": {"lease change", agent("uid-two", ""), "agent_replaced", ""},
		"lease: the agents aren't known":       {"lease change", down("agents"), "agent_installed", "unknown"},
		"mode: the agent was installed again":  {"mode change", agent("uid-two", ""), "agent_replaced", ""},
		"mode: the agents aren't known":        {"mode change", down("agents"), "agent_installed", "unknown"},
		"new: the sleeve's cash is gone":       {"new fief", func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.sources.cash = zloty(t, "4999.99") }, "sleeve_cash", ""},
		"new: the account's cash is":           {"new fief", accountEmpty, "account_cash", ""},
		"new: the account left":                {"new fief", accounts(fiefs.SleeveAccount{ID: "account-2", Connection: fiefs.ConnectionTrading}), "account", ""},
		"new: it isn't connected":              {"new fief", accounts(fiefs.SleeveAccount{ID: "account-1", Connection: fiefs.ConnectionNone}), "account_connection", ""},
		"new: a kill stands": {"new fief", func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			w.records(t, fiefsapp.Scope{})
		}, "kill", ""},
		"new: withdrawn": {"new fief", func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			noErr(t, "withdrawing", w.fiefs.Withdraw(t.Context(), "fief-1", ""))
		}, "fief_state", ""},
		"new: another text under the version": {"new fief", func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			w.exec(t, "ALTER TABLE thesis.thesis DISABLE TRIGGER thesis_keeps_versions", "UPDATE thesis.thesis SET statement = 'Something else.' WHERE version = 1")
		}, "changed_since", ""},
		"new: the version is gone": {"new fief", func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			w.exec(t, "ALTER TABLE thesis.thesis DISABLE TRIGGER thesis_keeps_versions", "DELETE FROM thesis.thesis")
		}, "thesis_version", ""},
		"new: the connection isn't known": {"new fief", accounts(fiefs.SleeveAccount{ID: "account-1"}), "account_connection", "unknown"},
		"new: the cash can't be read":     {"new fief", down("cash"), "", ""},
		"lease: another lease by now":     {"lease change", leaseNow("5500"), "changed_since", ""},
		"lease: that lease by now":        {"lease change", leaseNow("6000"), "changed_since", ""},
		"lease: the sleeve's cash":        {"lease change", noCash, "sleeve_cash", ""},
		"lease: the account's cash":       {"lease change", accountEmpty, "account_cash", ""},
		"lease: suspended":                {"lease change", suspend, "fief_state", ""},
		"lease: no value now":             {"lease change", down("value"), "fief_value", "unvalued"},
		"lease: another mode by now": {"lease change", func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			noErr(t, "changing the mode", modeTo(fiefs.ModeAutotrade)(t.Context(), t, w.ledgerFixture, "fief-1", newApproval()))
		}, "changed_since", ""},
		"lease: its gains compound by now": {"lease change", compounds("9000"), "changed_since", ""},
		"mode: a much larger lease by now": {"mode change", leaseNow("900000"), "changed_since", ""},
		"mode: its gains compound by now":  {"mode change", compounds("9000"), "changed_since", ""},
		"mode: suspended":                  {"mode change", suspend, "fief_state", ""},
		"mode: another mode by now": {"mode change", func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			noErr(t, "changing the mode", modeTo(fiefs.ModeAutotrade)(t.Context(), t, w.ledgerFixture, "fief-1", newApproval()))
		}, "changed_since", ""},
		"mode: it isn't connected":         {"mode change", accounts(fiefs.SleeveAccount{ID: "account-1", Connection: fiefs.ConnectionNone}), "account_connection", ""},
		"mode: the connection isn't known": {"mode change", accounts(fiefs.SleeveAccount{ID: "account-1"}), "account_connection", "unknown"},
	}
}

// TestRulesAreCheckedAgainWhenTaken checks that an approval whose change a rule denies by
// then ends, naming the rule, that one whose rule can't be checked waits, and that
// neither changes the fief (D-277, D-238, D-285).
func TestRulesAreCheckedAgainWhenTaken(t *testing.T) {
	t.Parallel()
	kinds, all := askedChanges(), refusedChanges()
	maps.Copy(all, reapprovalRules())
	maps.Copy(all, ruleSetRules())
	maps.Copy(all, settingsRules())
	for name, tt := range all {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			kinds[tt.kind].before(t, w)
			id, err := kinds[tt.kind].ask(t, w)
			noErr(t, "asking", err)
			tt.breaks(t, w)
			was, events := w.get(t, "fief-1"), w.events(t, "fief-1")
			tt.want(t, w, id)
			if now := w.get(t, "fief-1"); now.Version != was.Version || !slices.Equal(w.events(t, "fief-1"), events) {
				t.Errorf("the fief went from version %d to %d", was.Version, now.Version)
			}
		})
	}
}

// TestOnlyWhatCanBeDoneIsAsked checks that the owner is asked for nothing that a rule
// denies already, that needs no approval, or that somebody else asks for.
func TestOnlyWhatCanBeDoneIsAsked(t *testing.T) {
	t.Parallel()
	draft, noVersion, noAccount := fiefTerms(1), fiefTerms(3), fiefTerms(1)
	draft.DrawdownLimit = kernel.Decimal{}
	noAccount.Account = ""
	for name, tt := range map[string]struct {
		before func(*testing.T, *fiefApprovalWorld)
		ask    func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error)
		want   error
	}{
		"no drawdown limit":        {proposed, askNew(draft), fiefs.ErrInvalidFief},
		"no such version":          {proposed, askNew(noVersion), fiefsapp.ErrNoThesisVersion},
		"one of several accounts":  {proposed, askNew(noAccount), fiefs.ErrAccountNeeded},
		"more than the cash":       {openIn(fiefs.ModeApproveEach), askLease("1000000.01"), fiefsapp.ErrSleeveCash},
		"the lease it has":         {openIn(fiefs.ModeApproveEach), askLease("5000.00"), fiefsapp.ErrNoApprovalNeeded},
		"the mode it has":          {openIn(fiefs.ModeApproveEach), askMode(fiefs.ModeApproveEach), fiefsapp.ErrNoApprovalNeeded},
		"a less autonomous mode":   {openIn(fiefs.ModeApproveEach), askMode(fiefs.ModeDraftOnly), fiefsapp.ErrNoApprovalNeeded},
		"a mode the account lacks": {openIn(fiefs.ModeDraftOnly), askMode(fiefs.ModeManual), fiefs.ErrModeConnection},
		"nobody's session": {openIn(fiefs.ModeDraftOnly), func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
			t.Helper()
			return w.served.asking.AskModeChange(t.Context(), "", "fief-1", fiefs.ModeAutotrade)
		}, fiefs.ErrOwnerNeeded},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			tt.before(t, w)
			was := w.get(t, "fief-1")
			if _, err := tt.ask(t, w); !errors.Is(err, tt.want) {
				t.Errorf("asking: %v, want %v", err, tt.want)
			}
			if n := one[int](t, w.ledgerFixture, "SELECT count(*) FROM identity.approvals"); n != 0 || w.get(t, "fief-1").Version != was.Version {
				t.Errorf("%d requests are stored, and the fief is at version %d; want none and %d", n, w.get(t, "fief-1").Version, was.Version)
			}
		})
	}
}

// installs has another install of the agent there, under uid and with image where they say one.
func (w *fiefApprovalWorld) installs(t *testing.T, uid, image string) {
	t.Helper()
	now, err := everyAgent{}.AgentInstall(t.Context(), "agent-1")
	noErr(t, "the agent", err)
	now.UID, now.Image = cmp.Or(uid, now.UID), cmp.Or(image, now.Image)
	w.sources.agent = &now
}

// TestFiefIsLeasedToTheAgentSigned checks that the approval of a new fief, and of one again
// after a stop, says which install of the agent's plugin it is for, that the fief is leased to
// that one, and that one installed again gets no larger lease and no more autonomous mode
// until the owner leased the fief to it. What takes from it needs no agent.
func TestFiefIsLeasedToTheAgentSigned(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.proposeFor(t)
	signs := func(id fiefsapp.RequestID, err error, uid string) {
		t.Helper()
		noErr(t, "asking", err)
		says := string(w.request(t, id).Request.Item.Content.Bytes)
		if !strings.Contains(says, `"agentPlugin":{"uid":"`+uid+`","imageQuoted":"\"registry.example/agent-1:1\"","installedAt":"2026-11-01T09:00:00Z"}`) {
			t.Errorf("the owner signs %s, want the install %s in it", says, uid)
		}
		w.wantTaken(t, id)
		if of, readErr := w.store.AccessOf(t.Context(), "fief-1"); readErr != nil || of.AgentUID != uid {
			t.Errorf("the fief is leased to %q, %v; want %q", of.AgentUID, readErr, uid)
		}
	}
	id, err := askNew(fiefTerms(1))(t, w)
	signs(id, err, "uid-of-agent-1")
	noErr(t, "activating", w.fiefs.Activate(t.Context(), "fief-1"))

	w.installs(t, "uid-two", "")
	for what, ask := range map[string]func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error){
		"a larger lease": askLease("6000"), "a more autonomous mode": askMode(fiefs.ModeAutotrade),
	} {
		if _, refused := ask(t, w); !errors.Is(refused, fiefsapp.ErrAgentReplaced) {
			t.Errorf("asking for %s for another agent: %v, want ErrAgentReplaced", what, refused)
		}
	}
	id, err = askLease("4500")(t, w)
	noErr(t, "asking for a smaller lease", err)
	w.wantTaken(t, id)
	noErr(t, "lowering the mode", modeTo(fiefs.ModeDraftOnly)(t.Context(), t, w.ledgerFixture, "fief-1", ""))

	suspends(fiefs.SuspensionReconciliation)(t, w)
	id, err = askAgain(&fiefsapp.ReapprovalTerms{Mode: fiefs.ModeApproveEach})(t, w)
	signs(id, err, "uid-two")
	id, err = askLease("6000")(t, w)
	noErr(t, "asking for the agent it is leased to", err)
	w.wantTaken(t, id)
}

// TestLeavingManualWaitsForItsIntents checks that a fief whose account has a trading
// connection by now isn't moved out of manual while one of its intents waits (D-269).
func TestLeavingManualWaitsForItsIntents(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.on["fief-1"] = manualAccount
	w.open(t, "fief-1", "5000", fiefs.ModeManual)
	w.sources.accounts = []fiefs.SleeveAccount{{ID: manualAccount, Connection: fiefs.ConnectionTrading}}
	id, err := askMode(fiefs.ModeApproveEach)(t, w)
	noErr(t, "asking", err)
	w.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	(&refusedChange{rule: "waiting_intents", reason: "undecided"}).want(t, w, id)
	if mode := w.get(t, "fief-1").Fief.Mode; mode != fiefs.ModeManual {
		t.Errorf("the fief is in %s, want manual", mode)
	}
	_, err = w.ledger.Deny(t.Context(), "buy-1", ownerSessionID)
	noErr(t, "denying the intent", err)
	w.wantTaken(t, id)
}

// wantTaken has the owner approve the request and checks that it is done.
func (w *fiefApprovalWorld) wantTaken(t *testing.T, id fiefsapp.RequestID) {
	t.Helper()
	if done, err := w.approve(t, id); err != nil || done.Approval.State != identity.ApprovalUsed {
		t.Errorf("approving: %s, %v; want it used", done.Approval.State, err)
	}
}

// compoundsTo has the gains of fief-1 raise its lease up to the ceiling.
func (w *fiefApprovalWorld) compoundsTo(t *testing.T, ceiling string) {
	t.Helper()
	_, _, err := w.ledger.ChangeSettings(t.Context(), "fief-1", &fiefs.Settings{Gains: fiefs.GainsCompound, Ceiling: zloty(t, ceiling), DrawdownLimit: kernel.NewDecimal(20, 0)}, newApproval())
	noErr(t, "changing the settings", err)
}

// TestModeOfACompoundingFiefIsForItsCeiling checks that a request for a more autonomous
// mode of a fief whose gains raise its lease outlives such a raise, and ends when the
// ceiling is another.
func TestModeOfACompoundingFiefIsForItsCeiling(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		breaks func(*testing.T, *fiefApprovalWorld)
		denied bool
	}{
		"a larger lease": {func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			noErr(t, "changing the lease", leaseTo("7000")(t.Context(), t, w.ledgerFixture, "fief-1", newApproval()))
		}, false},
		"a higher ceiling": {func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.compoundsTo(t, "900000") }, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
			w.compoundsTo(t, "9000")
			id, err := askMode(fiefs.ModeAutotrade)(t, w)
			noErr(t, "asking", err)
			tt.breaks(t, w)
			if tt.denied {
				(&refusedChange{rule: "changed_since"}).want(t, w, id)
				return
			}
			w.wantTaken(t, id)
		})
	}
}

// TestLeaseBelowTheValueLost checks that a lease lowered by as much as the fief is worth by
// then, or more, ends its request by the rule of the fief's value.
func TestLeaseBelowTheValueLost(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	id, err := askLease("1000")(t, w)
	noErr(t, "asking", err)
	w.sources.worth = map[fiefs.ID]kernel.Money{"fief-1": zloty(t, "4000")}
	(&refusedChange{rule: "fief_value"}).want(t, w, id)
}

// TestFiefHeldByAnotherChangeIsBusy approves a change while another transaction holds the
// fief: the request waits, said to be busy, well before the taker would be cut off, and
// is taken once the fief is free.
func TestFiefHeldByAnotherChangeIsBusy(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	id, err := askMode(fiefs.ModeAutotrade)(t, w)
	noErr(t, "asking", err)
	tx, err := w.pool.Begin(t.Context())
	noErr(t, "beginning", err)
	defer tx.Rollback(t.Context()) //nolint:errcheck // it was rolled back below, or the test failed
	_, err = tx.Exec(t.Context(), "SELECT 1 FROM fiefs.fief WHERE fief_id = 'fief-1' FOR UPDATE")
	noErr(t, "holding the fief", err)
	(&refusedChange{rule: "fief_state", reason: "busy"}).want(t, w, id)
	noErr(t, "letting go", tx.Rollback(t.Context()))
	w.wantTaken(t, id)
}

// TestAuditLogSaysWhoAsked checks that the entry of a request names the owner's session by
// its ID (D-211, D-250), and that what is no session's ID asks for nothing.
func TestAuditLogSaysWhoAsked(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	id, err := askMode(fiefs.ModeAutotrade)(t, w)
	noErr(t, "asking", err)
	const by = `SELECT count(*) FROM river.river_job WHERE args::text LIKE '%approval_requested%' AND args::text LIKE '%' || $1 || '%' AND args::text LIKE '%' || $2 || '%'`
	if n := one[int](t, w.ledgerFixture, by, string(id), string(ownerSessionID)); n != 1 {
		t.Errorf("%d entries name the request and the session, want 1", n)
	}
	if _, err := w.served.asking.AskModeChange(t.Context(), fiefsapp.OwnerSessionID(w.session), "fief-1", fiefs.ModeAutotrade); err == nil {
		t.Error("a session's token was taken for its ID")
	}
}

// TestProposalNamesPlainIDs checks that nothing is proposed under an ID, or for anybody
// named by one, that would show as something else where the owner signs.
func TestProposalNamesPlainIDs(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	l, err := fiefs.NewLease(zloty(t, "5000"))
	noErr(t, "the lease", err)
	const bad = "agent-1\nNew lease: 1 PLN"
	for name, edit := range map[string]func(*fiefsapp.Proposal){
		"fief, as a secret's": func(p *fiefsapp.Proposal) { p.ID = identity.SecretPrefix + "x1" },
		"fief":                func(p *fiefsapp.Proposal) { p.ID = bad }, "agent": func(p *fiefsapp.Proposal) { p.Agent = bad }, "sleeve": func(p *fiefsapp.Proposal) { p.Sleeve = bad },
		"thesis": func(p *fiefsapp.Proposal) { p.Thesis = bad }, "account": func(p *fiefsapp.Proposal) { p.Account = bad },
	} {
		p := &fiefsapp.Proposal{ID: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: testThesis, Lease: l}
		edit(p)
		if err := f.fiefs.Propose(t.Context(), p); !errors.Is(err, fiefsapp.ErrInvalidProposal) {
			t.Errorf("proposing with a bad ID of its %s: %v, want ErrInvalidProposal", name, err)
		}
	}
}

// TestFiefKeepsTheVersionItWasApprovedWith checks that a newer version of the thesis changes
// nothing of an approved fief, and that a voided approval takes the version with it.
func TestFiefKeepsTheVersionItWasApprovedWith(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.proposeFor(t)
	if v := w.get(t, "fief-1").ThesisVersion; v != (fiefs.ThesisVersion{}) {
		t.Errorf("a proposed fief has the version %+v", v)
	}
	id, err := askNew(fiefTerms(2))(t, w)
	noErr(t, "asking", err)
	_, err = w.approve(t, id)
	noErr(t, "approving", err)
	noErr(t, "editing the thesis", w.theses.Save(t.Context(), testThesis, 2, w.at, draftSaying(t, "Demand for chips stalls."), nil))
	if v := w.get(t, "fief-1").ThesisVersion; v.Number != 2 {
		t.Errorf("the fief follows version %d, want 2", v.Number)
	}
	_, err = w.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"fief-1"})
	noErr(t, "voiding", err)
	if v := w.get(t, "fief-1").ThesisVersion; v != (fiefs.ThesisVersion{}) {
		t.Errorf("a voided approval leaves the version %+v", v)
	}
	id, err = askNew(fiefTerms(3))(t, w)
	noErr(t, "asking again", err)
	_, err = w.approve(t, id)
	noErr(t, "approving again", err)
	noErr(t, "activating", w.fiefs.Activate(t.Context(), "fief-1"))
	if v := w.get(t, "fief-1").ThesisVersion; v.Number != 3 {
		t.Errorf("the fief has version %d once active, want 3", v.Number)
	}
}

// TestThesisVersionMigration checks what the migration does with the fiefs already stored
// (D-161): a proposed and a closed one stay without a version, and one that is open makes
// it fail and change nothing, until it is over.
func TestThesisVersionMigration(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.byHand = true
	f.propose(t, "proposed", "5000")
	f.open(t, "active", "5000", fiefs.ModeApproveEach)
	f.exec(t, "ALTER TABLE fiefs.fief DROP COLUMN thesis_version CASCADE, DROP COLUMN thesis_sha256 CASCADE",
		"DELETE FROM fiefs.schema_migrations WHERE name LIKE '%thesis_version%'")
	if err := fiefspg.Migrate(t.Context(), f.pool); codeOf(err) != "23001" {
		t.Fatalf("migrating with an active fief: %v, want it refused", err)
	}
	f.exec(t, "UPDATE fiefs.fief SET state = 'closed' WHERE fief_id = 'active'")
	noErr(t, "migrating", fiefspg.Migrate(t.Context(), f.pool))
	for _, id := range []fiefs.ID{"proposed", "active"} {
		if v := f.get(t, id).ThesisVersion; v != (fiefs.ThesisVersion{}) {
			t.Errorf("%s has the version %+v, want none", id, v)
		}
	}
	noErr(t, "approving the proposed fief", f.fiefs.Approve(t.Context(), "proposed", terms(fiefs.ModeAutotrade)))
	if v := f.get(t, "proposed").ThesisVersion; v != thesisText() {
		t.Errorf("the approved fief has the version %+v, want %+v", v, thesisText())
	}
}

// TestEventsNameTheThesisVersion checks that the event of a change names the thesis and the
// number of the version that is its latest as the change is made, also when the fief was
// approved with an earlier one, and none when there is no such thesis; and never the text's
// hash (D-250). A thesis that can't be read undoes the change.
func TestEventsNameTheThesisVersion(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.sources.latest = 0
	w.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	w.sources.latest = 3
	noErr(t, "changing the lease", leaseTo("6000")(t.Context(), t, w.ledgerFixture, "fief-1", newApproval()))
	w.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	r := w.get(t, "fief-1")
	for kind, version := range map[string]int{"fief.propose": 0, "fief.approve": 0, "fief.change_lease": 3, "intent.awaiting_approval": 3} {
		const named = `SELECT count(*) FROM river.river_job WHERE args->'event'->>'Kind' = $1 AND args->'event'->>'Thesis' = $2 AND (args->'event'->>'ThesisVersion')::int = $3`
		if n := one[int](t, w.ledgerFixture, named, kind, r.Thesis, version); n != 1 {
			t.Errorf("%d events %s name version %d of the thesis, want 1", n, kind, version)
		}
	}
	w.sources.down = "theses"
	if err := leaseTo("7000")(t.Context(), t, w.ledgerFixture, "fief-1", newApproval()); !errors.Is(err, errSourceDown) || one[int](t, w.ledgerFixture, "SELECT count(*)::int FROM fiefs.fief WHERE lease = 7000") != 0 {
		t.Errorf("a change whose thesis can't be read: %v, want it undone", err)
	}
	if n := one[int](t, w.ledgerFixture, `SELECT count(*) FROM river.river_job WHERE args::text LIKE '%' || $1 || '%'`, r.ThesisVersion.SHA256); n != 0 {
		t.Errorf("%d events hold the text's hash", n)
	}
}
