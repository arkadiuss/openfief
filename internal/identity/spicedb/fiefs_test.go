package spicedb_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// loadFiefs returns a load that answers with fiefs and err.
func loadFiefs(err error, fiefs ...identity.FiefLinks) func(context.Context) ([]identity.FiefLinks, error) {
	return func(context.Context) ([]identity.FiefLinks, error) { return fiefs, err }
}

// TestFiefRightsFailClosed checks that every way SpiceDB can fail to answer, and
// everything it can't be asked, is a refusal with its reason: an agent acts only
// on a yes.
func TestFiefRightsFailClosed(t *testing.T) {
	t.Parallel()
	own := identity.FiefRecord{Kind: identity.FiefRecordFief, ID: "f1"}
	owner := identity.Caller{Holder: identity.HolderOwner, ID: "s"}
	yes := v1.CheckPermissionResponse_PERMISSIONSHIP_HAS_PERMISSION
	for name, tt := range map[string]struct {
		spice  *fake
		agent  identity.AgentID
		record identity.FiefRecord
		want   bool
		err    error
	}{
		"a yes":                  {&fake{check: yes}, "agent-one", own, true, nil},
		"a no":                   {&fake{check: v1.CheckPermissionResponse_PERMISSIONSHIP_NO_PERMISSION}, "agent-one", own, false, nil},
		"it depends":             {&fake{check: v1.CheckPermissionResponse_PERMISSIONSHIP_CONDITIONAL_PERMISSION}, "agent-one", own, false, nil},
		"no answer":              {&fake{}, "agent-one", own, false, nil},
		"an error":               {&fake{check: yes, err: errSpiceDB}, "agent-one", own, false, kernel.ErrAuthzUnavailable},
		"a timeout":              {&fake{check: yes, block: true}, "agent-one", own, false, kernel.ErrAuthzUnavailable},
		"no agent":               {&fake{check: yes}, "", own, false, identity.ErrInvalidFief},
		"every agent":            {&fake{check: yes}, "*", own, false, identity.ErrInvalidFief},
		"a fief without an ID":   {&fake{check: yes}, "agent-one", identity.FiefRecord{Kind: identity.FiefRecordFief}, false, identity.ErrInvalidFief},
		"a version of no number": {&fake{check: yes}, "agent-one", identity.FiefRecord{Kind: identity.FiefRecordThesisVersion, ID: "t1"}, false, identity.ErrInvalidFief},
		"an account for a fief":  {&fake{check: yes}, "agent-one", identity.FiefRecord{Kind: "account", ID: "a"}, false, identity.ErrInvalidFief},
	} {
		z := spicedb.NewAuthorizer(tt.spice, spicedb.WithTimeout(20*time.Millisecond))
		if ok, err := z.AgentMayAct(t.Context(), tt.agent, tt.record); ok != tt.want || !errors.Is(err, tt.err) {
			t.Errorf("%s: AgentMayAct = %v, %v; want %v, %v", name, ok, err, tt.want, tt.err)
		}
		if tt.agent != "agent-one" {
			continue
		}
		if ok, err := z.MayOnFief(t.Context(), owner, identity.FiefActionChange, tt.record); ok != tt.want || !errors.Is(err, tt.err) {
			t.Errorf("%s: MayOnFief = %v, %v; want %v, %v", name, ok, err, tt.want, tt.err)
		}
	}
}

// TestNobodyAndNothingAreRefusedUnasked checks that a caller that is none and an
// action that is none are refused without asking SpiceDB.
func TestNobodyAndNothingAreRefusedUnasked(t *testing.T) {
	t.Parallel()
	own := identity.FiefRecord{Kind: identity.FiefRecordFief, ID: "f1"}
	owner := identity.Caller{Holder: identity.HolderOwner, ID: "s"}
	spice := &fake{check: v1.CheckPermissionResponse_PERMISSIONSHIP_HAS_PERMISSION}
	z := spicedb.NewAuthorizer(spice)
	if ok, err := z.MayOnFief(t.Context(), identity.Caller{}, identity.FiefActionChange, own); ok || err != nil {
		t.Errorf("nobody may change = %v, %v; want a refusal", ok, err)
	}
	if ok, err := z.MayOnFief(t.Context(), owner, 0, own); ok || err != nil {
		t.Errorf("an action that is none = %v, %v; want a refusal", ok, err)
	}
	if ok, err := z.MayOnFief(t.Context(), identity.Caller{Holder: identity.HolderScriptToken}, identity.FiefActionChange, own); ok || err == nil {
		t.Errorf("a token without an ID = %v, %v; want a refusal", ok, err)
	}
	if ok, err := z.AgentMayAct(t.Context(), "agent-one", identity.FiefRecord{Kind: identity.FiefRecordThesis, ID: "t1"}); ok || err != nil {
		t.Errorf("an agent on a thesis as a whole = %v, %v; want a refusal", ok, err)
	}
	if len(spice.checks) != 0 {
		t.Errorf("SpiceDB was asked %d times about nobody and nothing", len(spice.checks))
	}
}

// TestAgentsEnforced checks that agents' rights hold only while SpiceDB answers a
// check of them, whatever the answer.
func TestAgentsEnforced(t *testing.T) {
	t.Parallel()
	if err := spicedb.NewAuthorizer(&fake{check: v1.CheckPermissionResponse_PERMISSIONSHIP_NO_PERMISSION}).AgentsEnforced(t.Context()); err != nil {
		t.Errorf("AgentsEnforced = %v, want nil", err)
	}
	if err := spicedb.NewAuthorizer(&fake{err: errSpiceDB}).AgentsEnforced(t.Context()); !errors.Is(err, kernel.ErrAuthzUnavailable) {
		t.Errorf("AgentsEnforced = %v, want ErrAuthzUnavailable", err)
	}
}

// TestFiefsAreProjected checks the relationships of a fief: the household, whose
// owner changes it, its thesis and, until it is over, its agent; that the
// reconcile leaves the accounts' alone; and that nothing is written when the
// fiefs can't be loaded or one is none.
func TestFiefsAreProjected(t *testing.T) {
	t.Parallel()
	account := spicedb.Tuple{Resource: "account:a", Relation: "household", Subject: "household:home"}
	spice := &fake{tuples: []spicedb.Tuple{account, {Resource: "fief:gone", Relation: "agent", Subject: "agent:agent-one"}}}
	s := spicedb.NewSyncer(spice)
	held := func(step string, want ...string) {
		t.Helper()
		if diff := cmp.Diff(want, spice.held()); diff != "" {
			t.Errorf("%s (-want +got):\n%s", step, diff)
		}
	}
	if err := s.ReconcileFiefs(t.Context(), loadFiefs(errSpiceDB)); !errors.Is(err, errSpiceDB) {
		t.Errorf("ReconcileFiefs = %v, want the load's error", err)
	}
	if err := s.ReconcileFiefs(t.Context(), loadFiefs(nil, identity.FiefLinks{ID: "f1", Thesis: "t1"}, identity.FiefLinks{ID: "f2"})); !errors.Is(err, identity.ErrInvalidFief) {
		t.Errorf("ReconcileFiefs = %v, want ErrInvalidFief", err)
	}
	held("nothing changed", "account:a#household@household:home", "fief:gone#agent@agent:agent-one")
	fiefs := loadFiefs(nil, identity.FiefLinks{ID: "f1", Agent: "agent-one", Thesis: "t1", Version: 2, Followed: []int{1, 2}, Account: "a"},
		identity.FiefLinks{ID: "f 2", Thesis: "2/t1", Followed: []int{3}})
	for range 2 {
		if err := s.ReconcileFiefs(t.Context(), fiefs); err != nil {
			t.Fatal(err)
		}
	}
	held("reconciled", "account:a#household@household:home", "fief:f1#account@account:a", "fief:f1#agent@agent:agent-one", "fief:f1#household@household:home",
		"fief:f=202#household@household:home", "thesis:2/t1#household@household:home", "thesis:t1#household@household:home",
		"thesis_version:1/t1#fief@fief:f1", "thesis_version:2/t1#fief@fief:f1", "thesis_version:2/t1#follower@fief:f1", "thesis_version:3/2/t1#fief@fief:f=202")
	if len(spice.writes) != 1 {
		t.Errorf("%d writes, want one: the second time nothing is left to do", len(spice.writes))
	}
	if err := s.PlaceFief(t.Context(), "f1", stored(&identity.FiefLinks{ID: "f1"})); !errors.Is(err, identity.ErrInvalidFief) {
		t.Errorf("PlaceFief = %v, want ErrInvalidFief", err)
	}
	spice.err = errSpiceDB
	if err := s.PlaceFief(t.Context(), "f1", stored(&identity.FiefLinks{ID: "f1", Thesis: "t1"})); err == nil {
		t.Error("PlaceFief = nil with SpiceDB down")
	}
}

// TestThesisGrantsAreProjected checks the relationships of the thesis grants: of
// their own relations, a demo's sessions' as all of them, and that
// neither they nor their reconcile touch an account's grant.
func TestThesisGrantsAreProjected(t *testing.T) {
	t.Parallel()
	viewer := spicedb.Tuple{Resource: "account:a", Relation: "viewer", Subject: "view_plugin:ui"}
	spice := &fake{tuples: []spicedb.Tuple{viewer, {Resource: "sleeve:s", Relation: "thesis_viewer", Subject: "view_plugin:gone"}}}
	s := spicedb.NewSyncer(spice)
	ui := identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ui"}
	grants := []identity.Grant{
		{Holder: ui, Target: identity.GrantTarget{Kind: identity.GrantTargetAccount, ID: "a"}},
		{Holder: ui, Target: identity.GrantTarget{Kind: identity.GrantTargetSleeve, ID: "s"}},
		{Holder: ui, Target: identity.Household()},
		{Holder: identity.DemoSessions(), Target: identity.GrantTarget{Kind: identity.GrantTargetAccount, ID: "a"}},
	}
	load := func(err error) func(context.Context) ([]identity.Grant, error) {
		return func(context.Context) ([]identity.Grant, error) { return grants, err }
	}
	held := func(step string, want ...string) {
		t.Helper()
		if diff := cmp.Diff(want, spice.held()); diff != "" {
			t.Errorf("%s (-want +got):\n%s", step, diff)
		}
	}
	if err := s.ReconcileThesisGrants(t.Context(), load(errSpiceDB)); !errors.Is(err, errSpiceDB) {
		t.Errorf("ReconcileThesisGrants = %v, want the load's error", err)
	}
	if err := s.ReconcileThesisGrants(t.Context(), load(nil)); err != nil {
		t.Fatal(err)
	}
	held("reconciled", "account:a#thesis_viewer@demo_session:*", "account:a#thesis_viewer@view_plugin:ui", "account:a#viewer@view_plugin:ui",
		"household:home#thesis_reader@view_plugin:ui", "sleeve:s#thesis_viewer@view_plugin:ui")
	if err := s.Theses().UnprojectGrants(t.Context(), grants); err != nil {
		t.Fatal(err)
	}
	held("ended", "account:a#viewer@view_plugin:ui")
	if err := s.Theses().ProjectGrants(t.Context(), grants[:1]); err != nil {
		t.Fatal(err)
	}
	grants = nil
	if err := s.ReconcileThesisGrants(t.Context(), load(nil)); err != nil {
		t.Fatal(err)
	}
	held("nothing given", "account:a#viewer@view_plugin:ui")
	if err := s.Theses().ProjectGrants(t.Context(), []identity.Grant{{}}); err == nil {
		t.Error("ProjectGrants wrote a grant of nothing")
	}
}

// stored loads what l is by the time it is called.
func stored(l *identity.FiefLinks) func(context.Context) (identity.FiefLinks, error) {
	return func(context.Context) (identity.FiefLinks, error) { return *l, nil }
}

// TestALatePlacementEndsNoAgentAnew checks that placing a fief for a change that a later
// one has overtaken writes the later one: the agent that one ended doesn't come back,
// neither when the placement starts late nor when the fief changes while it runs.
func TestALatePlacementEndsNoAgentAnew(t *testing.T) {
	t.Parallel()
	spice := &fake{}
	s := spicedb.NewSyncer(spice)
	fief := identity.FiefLinks{ID: "f1", Agent: "agent-one", Thesis: "t1", Version: 1}
	place := func(load func(context.Context) (identity.FiefLinks, error)) {
		t.Helper()
		if err := s.PlaceFief(t.Context(), "f1", load); err != nil {
			t.Fatalf("PlaceFief: %v", err)
		}
	}
	place(stored(&fief))
	wantTuples(t, spice, "leased", "fief:f1#agent@agent:agent-one", "fief:f1#household@household:home", "thesis:t1#household@household:home",
		"thesis_version:1/t1#fief@fief:f1", "thesis_version:1/t1#follower@fief:f1")
	spice = &fake{}
	s = spicedb.NewSyncer(&crossing{fake: spice, before: func() { // another process ends it, and places it, once this one has read it
		fief.Agent = ""
		if err := spicedb.NewSyncer(spice).PlaceFief(t.Context(), "f1", stored(&fief)); err != nil {
			t.Errorf("the other process's PlaceFief: %v", err)
		}
	}})
	place(func(context.Context) (identity.FiefLinks, error) { return fief, nil })
	wantTuples(t, spice, "ended meanwhile", "fief:f1#household@household:home", "thesis:t1#household@household:home",
		"thesis_version:1/t1#fief@fief:f1", "thesis_version:1/t1#follower@fief:f1")
	if err := s.PlaceFief(t.Context(), "f2", stored(&fief)); !errors.Is(err, identity.ErrInvalidFief) {
		t.Errorf("placing one fief with another's links = %v, want ErrInvalidFief", err)
	}
}

// TestAnAgentThatWasNotReadStaysAsItIs checks that a fief whose agent's plugin can't be
// read keeps the agent SpiceDB has, and gets none it hasn't, when it is placed and when
// all are reconciled, while everything else is written: a fief that is over loses its
// agent, and one leased to another loses the old one.
func TestAnAgentThatWasNotReadStaysAsItIs(t *testing.T) {
	t.Parallel()
	spice := &fake{}
	s := spicedb.NewSyncer(spice)
	fief := func(id string, agent identity.AgentID, unread bool) identity.FiefLinks {
		return identity.FiefLinks{ID: id, Agent: agent, AgentUnread: unread, Thesis: "t1"}
	}
	reconcile := func(of ...identity.FiefLinks) {
		t.Helper()
		if err := s.ReconcileFiefs(t.Context(), func(context.Context) ([]identity.FiefLinks, error) { return slices.Clone(of), nil }); err != nil {
			t.Fatalf("ReconcileFiefs: %v", err)
		}
	}
	household := []string{"fief:f1#household@household:home", "fief:f2#household@household:home", "fief:f3#household@household:home", "thesis:t1#household@household:home"}
	reconcile(fief("f1", "agent-one", false), fief("f2", "agent-two", false), fief("f3", "agent-three", false))
	reconcile(fief("f1", "agent-one", true), fief("f2", "", false), fief("f3", "agent-one", true))
	wantTuples(t, spice, "reconciled", slices.Insert(slices.Clone(household), 0, "fief:f1#agent@agent:agent-one")...)
	for _, l := range []identity.FiefLinks{fief("f1", "agent-one", true), fief("f2", "agent-two", true)} {
		if err := s.PlaceFief(t.Context(), l.ID, stored(&l)); err != nil {
			t.Fatalf("PlaceFief: %v", err)
		}
	}
	wantTuples(t, spice, "placed", slices.Insert(slices.Clone(household), 0, "fief:f1#agent@agent:agent-one")...)
}

// wantTuples checks that spice holds exactly want, which is sorted.
func wantTuples(t *testing.T, spice *fake, step string, want ...string) {
	t.Helper()
	if diff := cmp.Diff(want, spice.held()); diff != "" {
		t.Errorf("%s (-want +got):\n%s", step, diff)
	}
}
