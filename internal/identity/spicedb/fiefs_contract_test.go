//go:build spicedb

package spicedb_test

import (
	"context"
	"slices"
	"strconv"
	"testing"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
)

// contractFiefs is two agents' fiefs, two of them over: agent-one had f3 for the
// thesis it still has f1 for, in an older version, and f4 for one it has no fief for
// any more. Agent-two's f5 is for agent-one's thesis, in another version and on
// another account. The IDs of t1 and 1/t1 differ by what a version's object puts
// first.
func contractFiefs() []identity.FiefLinks {
	return []identity.FiefLinks{
		{ID: "f1", Agent: "agent-one", Thesis: "t1", Version: 2, Followed: []int{2}, Account: "brokerage"},
		{ID: "f2", Agent: "agent-two", Thesis: "t2", Version: 1},
		{ID: "f3", Thesis: "t1", Version: 1, Followed: []int{1}, Account: "brokerage"},
		{ID: "f4", Thesis: "t4", Followed: []int{1}},
		{ID: "f5", Agent: "agent-two", Thesis: "t1", Version: 3, Followed: []int{2, 3}, Account: "bonds"},
		{ID: "f6", Agent: "agent-three", Thesis: "1/t1", Version: 2},
	}
}

// contractRecords is every fief and thesis of contractFiefs, the first versions of
// each thesis, and one of each that the model has never seen.
func contractRecords() []identity.FiefRecord {
	fiefs, theses := []string{"f1", "f2", "f3", "f4", "f5", "f6", "none"}, []string{"t1", "t2", "t4", "1/t1", "draft"}
	out := make([]identity.FiefRecord, 0, len(fiefs)+(1+contractVersions)*len(theses))
	for _, id := range fiefs {
		out = append(out, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: id})
	}
	for _, id := range theses {
		out = append(out, identity.FiefRecord{Kind: identity.FiefRecordThesis, ID: id})
		for v := range contractVersions {
			out = append(out, versionOf(id, v+1))
		}
	}
	return out
}

// contractVersions is how many versions of each thesis are asked about.
const contractVersions = 4

func versionOf(thesis string, version int) identity.FiefRecord {
	return identity.FiefRecord{Kind: identity.FiefRecordThesisVersion, ID: thesis, Version: version}
}

// objectOf is the object of r in SpiceDB.
func objectOf(r identity.FiefRecord) string {
	if r.Kind == identity.FiefRecordThesisVersion {
		return strconv.Itoa(r.Version) + "/" + r.ID
	}
	return r.ID
}

// contractReaders is a holder of read access of every kind, each with the
// household grant, and the owner.
func contractReaders() []identity.Caller {
	return []identity.Caller{
		{Holder: identity.HolderOwner, ID: "session-1"},
		{Holder: identity.HolderViewer, ID: "00000000000000cc"},
		{Holder: identity.HolderScriptToken, ID: "0123456789abcdef"},
		{Holder: identity.HolderViewPlugin, ID: "ui"},
		{Holder: identity.HolderDemoSession, ID: "demo-1"},
		{},
	}
}

// householdGrants is the household grant of each of contractReaders that holds
// one as a grant.
func householdGrants() []identity.Grant {
	return []identity.Grant{
		viewerGrant(identity.GrantHolderPerson, "00000000000000cc", identity.Household()),
		viewerGrant(identity.GrantHolderScriptToken, "0123456789abcdef", identity.Household()),
		viewerGrant(identity.GrantHolderViewPlugin, "ui", identity.Household()),
	}
}

// reconcileFiefs has the syncer write fiefs.
func (c *contract) reconcileFiefs(fiefs []identity.FiefLinks) {
	c.t.Helper()
	if err := c.syncer.ReconcileFiefs(c.t.Context(), func(context.Context) ([]identity.FiefLinks, error) { return fiefs, nil }); err != nil {
		c.t.Fatalf("ReconcileFiefs: %v", err)
	}
}

// agentMay asks the authorizer for an agent.
func (c *contract) agentMay(agent identity.AgentID, r identity.FiefRecord) bool {
	c.t.Helper()
	ok, err := c.authz.AgentMayAct(c.t.Context(), agent, r)
	if err != nil {
		c.t.Fatalf("AgentMayAct(%q, %v): %v", agent, r, err)
	}
	return ok
}

// holds asks SpiceDB itself, past the adapter, for what the adapter has no words
// for: whether the subject typ:id has permission on resource res:on.
func (c *contract) holds(typ, id, permission, res, on string) bool {
	c.t.Helper()
	got, err := c.client.CheckPermission(c.t.Context(), &v1.CheckPermissionRequest{
		Consistency: &v1.Consistency{Requirement: &v1.Consistency_FullyConsistent{FullyConsistent: true}},
		Resource:    &v1.ObjectReference{ObjectType: res, ObjectId: on}, Permission: permission,
		Subject: &v1.SubjectReference{Object: &v1.ObjectReference{ObjectType: typ, ObjectId: id}},
	})
	if err != nil {
		c.t.Fatalf("CheckPermission(%s:%s#%s@%s:%s): %v", res, on, permission, typ, id, err)
	}
	return got.GetPermissionship() == v1.CheckPermissionResponse_PERMISSIONSHIP_HAS_PERMISSION
}

// newFiefContract is a contract with an account, a grant of the household to
// every kind of reader, and contractFiefs.
func newFiefContract(t *testing.T) *contract {
	t.Helper()
	c := newContract(t)
	c.reconcile(accountsOfFiefs())
	c.reconcileFiefs(contractFiefs())
	return c
}

// TestContractAgentActsOnItsOwnFief is D-261 against the real SpiceDB: an agent
// acts on its own fief and the version of its thesis that it follows, and on no other
// agent's, no other version, none that is over, none that isn't there; and it holds nothing of an account, a sleeve or
// the household, nor what the owner decides of its own fief.
func TestContractAgentActsOnItsOwnFief(t *testing.T) {
	t.Parallel()
	c := newFiefContract(t)
	if err := c.authz.AgentsEnforced(t.Context()); err != nil {
		t.Errorf("AgentsEnforced = %v, want nil", err)
	}
	for _, agent := range []identity.AgentID{"agent-one", "agent-two", "agent-three"} {
		for _, r := range contractRecords() {
			want := slices.ContainsFunc(contractFiefs(), func(l identity.FiefLinks) bool { return l.AgentMayAct(agent, r) })
			if got := c.agentMay(agent, r); got != want {
				t.Errorf("SpiceDB: %s may act on %v = %v, the rule says %v", agent, r, got, want)
			}
			if c.holds("agent", string(agent), "change", string(r.Kind), objectOf(r)) {
				t.Errorf("SpiceDB: %s may change %v", agent, r)
			}
		}
		for _, p := range []struct{ permission, typ, id string }{
			{"view", "account", "brokerage"},
			{"change", "account", "brokerage"},
			{"view", "sleeve", "offensive"},
			{"view_accounts", "household", "home"},
			{"change_accounts", "household", "home"},
		} {
			if c.holds("agent", string(agent), p.permission, p.typ, p.id) {
				t.Errorf("SpiceDB: %s has %s of %s %s", agent, p.permission, p.typ, p.id)
			}
		}
	}
}

// TestContractNobodyElseActsAsAnAgent checks the other callers on every fief: the
// owner changes each, and nobody else, whatever grant they hold; and none of them,
// the owner included, acts as its agent, not even one whose ID is the agent's.
func TestContractNobodyElseActsAsAnAgent(t *testing.T) {
	t.Parallel()
	c := newFiefContract(t)
	for _, r := range contractRecords() {
		for _, who := range contractReaders() {
			got, err := c.authz.MayOnFief(t.Context(), who, identity.FiefActionChange, r)
			if err != nil {
				t.Fatalf("MayOnFief: %v", err)
			}
			want := slices.ContainsFunc(contractFiefs(), func(l identity.FiefLinks) bool {
				return l.MayOnFief(who, identity.FiefSight{}, identity.FiefActionChange, r)
			})
			if got != want {
				t.Errorf("SpiceDB: %s may change %v = %v, the rule says %v", who.Holder, r, got, want)
			}
		}
		if r.Kind != identity.FiefRecordThesis { // nobody acts on one as an agent: the model has no word for it
			c.wantNoAgent(r)
		}
	}
}

// wantNoAgent checks that no caller acts on r as its agent.
func (c *contract) wantNoAgent(r identity.FiefRecord) {
	c.t.Helper()
	for typ, id := range map[string]string{"person": "owner", "script_token": "agent-one", "view_plugin": "agent-one", "demo_session": "agent-one"} {
		if c.holds(typ, id, "act", string(r.Kind), objectOf(r)) {
			c.t.Errorf("SpiceDB: %s %s acts on %v as its agent", typ, id, r)
		}
	}
}

// TestContractAFiefChangesHands checks that placing a fief replaces all that the
// model held of it and nothing of another: a fief that is over, and one leased to
// another agent, leave the first with nothing, and the reconcile removes a fief
// that is gone.
func TestContractAFiefChangesHands(t *testing.T) {
	t.Parallel()
	c := newFiefContract(t)
	fief := func(id string) identity.FiefRecord { return identity.FiefRecord{Kind: identity.FiefRecordFief, ID: id} }
	check := func(step string, agent identity.AgentID, r identity.FiefRecord, want bool) {
		t.Helper()
		if got := c.agentMay(agent, r); got != want {
			t.Errorf("%s: %s may act on %v = %v, want %v", step, agent, r, got, want)
		}
	}
	place := func(l identity.FiefLinks) {
		t.Helper()
		for range 2 { // it is idempotent
			if err := c.syncer.PlaceFief(t.Context(), l.ID, func(context.Context) (identity.FiefLinks, error) { return l, nil }); err != nil {
				t.Fatalf("PlaceFief: %v", err)
			}
		}
	}
	place(identity.FiefLinks{ID: "f1", Agent: "agent-three", Thesis: "t5", Version: 1})
	check("leased to another agent", "agent-one", fief("f1"), false)
	check("for another thesis", "agent-one", versionOf("t1", 2), false)
	check("leased to another agent", "agent-three", fief("f1"), true)
	check("for another thesis", "agent-three", versionOf("t5", 1), true)
	check("the thesis it was for", "agent-three", versionOf("t1", 2), false)
	check("another fief stays", "agent-two", fief("f2"), true)
	place(identity.FiefLinks{ID: "f1", Thesis: "t5", Version: 1})
	check("over", "agent-three", fief("f1"), false)
	check("over", "agent-three", versionOf("t5", 1), false)
	place(identity.FiefLinks{ID: "f1", Agent: "agent-three", Thesis: "t5", Version: 2, Followed: []int{1, 2}})
	check("moved to a newer version", "agent-three", versionOf("t5", 2), true)
	check("the version before", "agent-three", versionOf("t5", 1), false)
	c.reconcileFiefs(contractFiefs()[:1])
	check("reconciled", "agent-one", fief("f1"), true)
	check("a fief that is gone", "agent-two", fief("f2"), false)
	if c.holds("person", "owner", "change", "fief", "f2") {
		t.Error("a fief that is gone is still the owner's in the model")
	}
	// The accounts' reconcile leaves the fiefs alone, and the fiefs' the accounts.
	c.reconcile(accountsOfFiefs())
	check("the accounts reconciled", "agent-one", fief("f1"), true)
	if !c.may(identity.Caller{Holder: identity.HolderOwner, ID: "s"}, identity.ActionChange, "brokerage") {
		t.Error("the fiefs' reconcile took the owner's account")
	}
}

// accountsOfFiefs is an account in the offensive sleeve, a household grant for
// every kind of reader, and demo sessions.
func accountsOfFiefs() spicedb.Desired {
	return spicedb.Desired{Accounts: sightAccounts(), Sleeves: map[string]string{"brokerage": "offensive"}, DemoSessions: true, Grants: householdGrants()}
}

// sightAccounts is the accounts of the sight tests: brokerage in the sleeve
// offensive, bonds in none.
func sightAccounts() []string { return []string{"brokerage", "bonds"} }

// sightFiefs is a fief in each of sightAccounts and one in none, and two for one
// thesis: f4 is over, on brokerage, and followed its versions 1 and 2; f5 is on bonds and
// follows 3. Nothing follows 4.
func sightFiefs() []identity.FiefLinks {
	return []identity.FiefLinks{
		{ID: "f1", Agent: "agent-one", Thesis: "t1", Version: 1, Account: "brokerage"},
		{ID: "f2", Agent: "agent-two", Thesis: "t2", Version: 1, Account: "bonds"},
		{ID: "f3", Thesis: "t3", Version: 1},
		{ID: "f4", Thesis: "t4", Version: 2, Followed: []int{1, 2}, Account: "brokerage"},
		{ID: "f5", Agent: "agent-one", Thesis: "t4", Version: 3, Account: "bonds"},
	}
}

// sightTargets is every kind of target a grant names, and none, with the accounts
// each covers.
func sightTargets() map[identity.GrantTarget][]string {
	return map[identity.GrantTarget][]string{
		{}:                        nil,
		accountTarget("bonds"):    {"bonds"},
		sleeveTarget("offensive"): {"brokerage"},
		identity.Household():      sightAccounts(),
	}
}

// sightReaders is a holder of every kind that grants name.
func sightReaders() map[identity.Caller]identity.GrantHolderKind {
	return map[identity.Caller]identity.GrantHolderKind{
		{Holder: identity.HolderViewer, ID: "00000000000000cc"}:      identity.GrantHolderPerson,
		{Holder: identity.HolderScriptToken, ID: "0123456789abcdef"}: identity.GrantHolderScriptToken,
		{Holder: identity.HolderViewPlugin, ID: "ui"}:                identity.GrantHolderViewPlugin,
	}
}

// toEveryReader is a grant of target to each of sightReaders, none for no target.
func toEveryReader(target identity.GrantTarget) []identity.Grant {
	var out []identity.Grant
	if target == (identity.GrantTarget{}) {
		return out
	}
	for who, kind := range sightReaders() {
		out = append(out, viewerGrant(kind, who.ID, target))
	}
	return out
}

// setOf is ids as a set.
func setOf(ids []string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, id := range ids {
		out[id] = struct{}{}
	}
	return out
}

// TestContractWhoSeesWhatOfAFief checks the two grants of a fief against the real
// SpiceDB, for every kind of reader and every target: its numbers follow the
// account's grant, and its thesis and reviews the theses' own, which nobody but the
// owner has until it is given, and no grant to another gives a demo's sessions. Neither gives the other, and
// the theses' gives nothing of the account.
func TestContractWhoSeesWhatOfAFief(t *testing.T) {
	t.Parallel()
	c := newContract(t)
	all := setOf(sightAccounts())
	for accountGrant, numbers := range sightTargets() {
		for thesisGrant, theses := range sightTargets() {
			c.reconcile(spicedb.Desired{Accounts: sightAccounts(), Sleeves: map[string]string{"brokerage": "offensive"}, DemoSessions: true, Grants: toEveryReader(accountGrant)})
			c.reconcileFiefs(sightFiefs())
			c.reconcileTheses(toEveryReader(thesisGrant)...)
			c.checkSights(setOf(numbers), setOf(theses))
			c.checkSight(identity.Caller{Holder: identity.HolderDemoSession, ID: "d"}, identity.FiefSight{Accounts: all})
		}
	}
}

// checkSights checks what every caller sees while each of sightReaders holds
// grants that cover numbers and theses.
func (c *contract) checkSights(numbers, theses map[string]struct{}) {
	c.t.Helper()
	for who := range sightReaders() {
		c.checkSight(who, identity.FiefSight{Accounts: numbers, Theses: theses})
		_, want := numbers["bonds"]
		if got := c.may(who, identity.ActionView, "bonds"); got != want {
			c.t.Errorf("SpiceDB: %s, given the theses of %v, views the account bonds = %v, want %v", who.Holder, theses, got, want)
		}
	}
	c.checkSight(identity.Caller{Holder: identity.HolderOwner, ID: "s"}, identity.FiefSight{})
	c.checkSight(identity.Caller{}, identity.FiefSight{})
}

// TestContractADemosVisitorsSeeOneAccountsTheses checks what a grant of an account's theses to a
// demo's visitors gives every one of them: the versions that fiefs on that account follow or followed
// and their agents' reviews, none of another account's, no thesis as a whole, and nothing to change.
// It gives nobody else anything, and ends with the write that ends it.
func TestContractADemosVisitorsSeeOneAccountsTheses(t *testing.T) {
	t.Parallel()
	c := newContract(t)
	c.reconcile(spicedb.Desired{Accounts: sightAccounts(), Sleeves: map[string]string{"brokerage": "offensive"}, DemoSessions: true})
	c.reconcileFiefs(sightFiefs())
	for _, account := range sightAccounts() {
		grant := []identity.Grant{{Holder: identity.DemoSessions(), Target: accountTarget(account)}}
		c.reconcileTheses(grant...)
		seen := func(theses ...string) {
			t.Helper()
			for _, id := range []string{"d", "another"} {
				who := identity.Caller{Holder: identity.HolderDemoSession, ID: id}
				c.checkSight(who, identity.FiefSight{Accounts: setOf(sightAccounts()), Theses: setOf(theses)})
				if c.may(who, identity.ActionChange, account) {
					t.Errorf("a demo session changes the account %s", account)
				}
			}
			c.checkSights(nil, nil)
		}
		seen(account)
		if err := c.syncer.Theses().UnprojectGrants(t.Context(), grant); err != nil {
			t.Fatalf("ending the grant: %v", err)
		}
		seen()
	}
}

// TestContractAThesisGrantEnds checks that a thesis is seen from the write of its
// grant until the write that ends it, each of them idempotent.
func TestContractAThesisGrantEnds(t *testing.T) {
	t.Parallel()
	c := newContract(t)
	c.reconcile(spicedb.Desired{Accounts: sightAccounts(), DemoSessions: true})
	c.reconcileFiefs(sightFiefs())
	c.reconcileTheses()
	who := identity.Caller{Holder: identity.HolderScriptToken, ID: "0123456789abcdef"}
	grant := []identity.Grant{viewerGrant(identity.GrantHolderScriptToken, who.ID, accountTarget("bonds"))}
	thesis := versionOf("t2", 1)
	for i, write := range []func(context.Context, []identity.Grant) error{c.syncer.Theses().ProjectGrants, c.syncer.Theses().UnprojectGrants} {
		for range 2 {
			if err := write(t.Context(), grant); err != nil {
				t.Fatalf("writing the thesis grant: %v", err)
			}
		}
		if got := c.sees(who, identity.FiefActionView, thesis); got != (i == 0) {
			t.Errorf("the thesis is seen = %v, want %v", got, i == 0)
		}
	}
}

// reconcileTheses has the syncer write the thesis grants.
func (c *contract) reconcileTheses(grants ...identity.Grant) {
	c.t.Helper()
	err := c.syncer.ReconcileThesisGrants(c.t.Context(), func(context.Context) ([]identity.Grant, error) { return grants, nil })
	if err != nil {
		c.t.Fatalf("ReconcileThesisGrants: %v", err)
	}
}

// sees asks the authorizer whether who may do a on r.
func (c *contract) sees(who identity.Caller, a identity.FiefAction, r identity.FiefRecord) bool {
	c.t.Helper()
	ok, err := c.authz.MayOnFief(c.t.Context(), who, a, r)
	if err != nil {
		c.t.Fatalf("MayOnFief: %v", err)
	}
	return ok
}

// sightRecords is every fief and thesis of sightFiefs, version 1 of each thesis and
// every version of the one two fiefs are for.
func sightRecords() []identity.FiefRecord {
	fiefs := sightFiefs()
	out := make([]identity.FiefRecord, 0, 3+3*len(fiefs))
	out = append(out, versionOf("t4", 2), versionOf("t4", 3), versionOf("t4", 4))
	for _, l := range fiefs {
		out = append(out, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: l.ID}, identity.FiefRecord{Kind: identity.FiefRecordThesis, ID: l.Thesis}, versionOf(l.Thesis, 1))
	}
	return out
}

// TestContractTwoFiefsOfOneThesis checks the two ways a thesis is shared by fiefs. Two
// agents on one thesis read each the version its own fief follows. And a viewer granted
// the theses of one account, whose fief is over, keeps reading the versions that fief
// followed, and never the one written for the fief the thesis moved to on another
// account, nor one that no fief follows yet.
func TestContractTwoFiefsOfOneThesis(t *testing.T) {
	t.Parallel()
	c := newContract(t)
	c.reconcile(spicedb.Desired{Accounts: sightAccounts()})
	viewer := identity.Caller{Holder: identity.HolderViewer, ID: "00000000000000cc"}
	c.reconcileTheses(viewerGrant(identity.GrantHolderPerson, viewer.ID, accountTarget("brokerage")))
	first := identity.FiefLinks{ID: "f1", Agent: "agent-one", Thesis: "t1", Version: 1, Followed: []int{1}, Account: "brokerage"}
	second := identity.FiefLinks{ID: "f2", Agent: "agent-two", Thesis: "t1", Version: 2, Followed: []int{2}, Account: "bonds"}
	check := func(step string, one, two, sees []int) {
		t.Helper()
		for v := range contractVersions {
			r := versionOf("t1", v+1)
			got := []bool{c.agentMay("agent-one", r), c.agentMay("agent-two", r), c.sees(viewer, identity.FiefActionView, r)}
			want := []bool{slices.Contains(one, v+1), slices.Contains(two, v+1), slices.Contains(sees, v+1)}
			if !slices.Equal(got, want) {
				t.Errorf("%s, version %d: agent-one, agent-two, the viewer = %v, want %v", step, v+1, got, want)
			}
		}
		if c.sees(viewer, identity.FiefActionView, identity.FiefRecord{Kind: identity.FiefRecordThesis, ID: "t1"}) {
			t.Errorf("%s: the viewer sees the thesis as a whole", step)
		}
	}
	c.reconcileFiefs([]identity.FiefLinks{first, second})
	check("two agents on one thesis", []int{1}, []int{2}, []int{1})
	first.Agent = ""
	c.reconcileFiefs([]identity.FiefLinks{first, second})
	check("the first fief over", nil, []int{2}, []int{1})
	second.Version, second.Followed = 3, []int{2, 3}
	c.reconcileFiefs([]identity.FiefLinks{first, second})
	check("the second one moved to a newer version", nil, []int{3}, []int{1})
}

// checkSight checks what who, holding grants that cover sight, sees and changes of
// every record of sightFiefs against the rule.
func (c *contract) checkSight(who identity.Caller, sight identity.FiefSight) {
	c.t.Helper()
	for _, r := range sightRecords() {
		for _, a := range []identity.FiefAction{identity.FiefActionChange, identity.FiefActionView, identity.FiefActionViewThesis} {
			want := slices.ContainsFunc(sightFiefs(), func(l identity.FiefLinks) bool { return l.MayOnFief(who, sight, a, r) })
			if got := c.sees(who, a, r); got != want {
				c.t.Errorf("SpiceDB: %s seeing %v may %s %v = %v, the rule says %v", who.Holder, sight, a, r, got, want)
			}
		}
	}
}
