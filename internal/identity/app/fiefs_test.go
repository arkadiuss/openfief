package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// fiefHolders is a caller of every kind, and nobody.
func fiefHolders() []identity.Caller {
	return []identity.Caller{
		{},
		{Holder: identity.HolderOwner, ID: "session"},
		{Holder: identity.HolderScriptToken, ID: "0123456789abcdef"},
		{Holder: identity.HolderViewPlugin, ID: "ui"},
		{Holder: identity.HolderDemoSession, ID: "demo"},
		{Holder: identity.HolderViewer, ID: "00000000000000aa"},
	}
}

// TestPolicyKnowsNoAgent checks D-261 on a core over the grants table: it says
// why no agent may be started, and refuses every agent everything, while the
// owner, and nobody else, changes a fief as under SpiceDB, whatever grant the
// others hold.
func TestPolicyKnowsNoAgent(t *testing.T) {
	t.Parallel()
	held := []identity.Grant{
		{Holder: identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: "0123456789abcdef"}, Target: identity.Household(), CreatedAt: time.Now()},
		{Holder: identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ui"}, Target: identity.Household(), CreatedAt: time.Now()},
		{Holder: identity.GrantHolder{Kind: identity.GrantHolderPerson, ID: "00000000000000aa"}, Target: identity.Household(), CreatedAt: time.Now()},
	}
	rights := app.FiefRights(app.NewGrantPolicy(fakeGrantReader{grants: held}, fakeCover{}).WithFiefs(fakeFiefs{}, fakeGrantReader{grants: held}))
	if err := rights.AgentsEnforced(t.Context()); !errors.Is(err, app.ErrAgentsNeedSpiceDB) {
		t.Errorf("AgentsEnforced = %v, want ErrAgentsNeedSpiceDB", err)
	}
	for _, r := range []identity.FiefRecord{{Kind: identity.FiefRecordFief, ID: "f1"}, {Kind: identity.FiefRecordThesis, ID: "t1"}} {
		if ok, err := rights.AgentMayAct(t.Context(), "agent-one", r); ok || !errors.Is(err, app.ErrAgentsNeedSpiceDB) {
			t.Errorf("AgentMayAct(%v) = %v, %v; want a refusal that says why", r, ok, err)
		}
		for _, c := range fiefHolders() {
			ok, err := rights.MayOnFief(t.Context(), c, identity.FiefActionChange, r)
			if err != nil || ok != (c.Holder == identity.HolderOwner) {
				t.Errorf("%s may change %v = %v, %v", c.Holder, r, ok, err)
			}
		}
	}
}

// TestPolicyRefusesWhatIsNone checks that the owner too does nothing with a record
// or an action that is none.
func TestPolicyRefusesWhatIsNone(t *testing.T) {
	t.Parallel()
	rights := app.FiefRights(app.NewGrantPolicy(fakeGrantReader{}, fakeCover{}).WithFiefs(fakeFiefs{}, fakeGrantReader{}))
	owner := identity.Caller{Holder: identity.HolderOwner}
	if ok, err := rights.MayOnFief(t.Context(), owner, identity.FiefActionChange, identity.FiefRecord{}); ok || !errors.Is(err, identity.ErrInvalidFief) {
		t.Errorf("a record that is none = %v, %v; want a refusal", ok, err)
	}
	if ok, err := rights.MayOnFief(t.Context(), owner, 0, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: "f1"}); ok || err != nil {
		t.Errorf("an action that is none = %v, %v; want a refusal", ok, err)
	}
}

// TestAnAuthorizerWithoutFiefsRefuses checks that an authorizer that knows no
// fiefs lets nobody act on one, the owner included, and starts no agent.
func TestAnAuthorizerWithoutFiefsRefuses(t *testing.T) {
	t.Parallel()
	rights := app.FiefRights(app.Policy{})
	r := identity.FiefRecord{Kind: identity.FiefRecordFief, ID: "f1"}
	if err := rights.AgentsEnforced(t.Context()); !errors.Is(err, app.ErrNoFiefRights) {
		t.Errorf("AgentsEnforced = %v, want ErrNoFiefRights", err)
	}
	if ok, err := rights.AgentMayAct(t.Context(), "agent-one", r); ok || err == nil {
		t.Errorf("AgentMayAct = %v, %v; want a refusal", ok, err)
	}
	if ok, err := rights.MayOnFief(t.Context(), identity.Caller{Holder: identity.HolderOwner}, identity.FiefActionChange, r); ok || err == nil {
		t.Errorf("MayOnFief = %v, %v; want a refusal", ok, err)
	}
}

// errFiefsDown is a store of fiefs that doesn't answer.
var errFiefsDown = errors.New("the fiefs can't be read")

// fakeFiefs is an app.FiefReader over one fief, of the account a1, or an error.
type fakeFiefs struct{ err error }

func (f fakeFiefs) FiefsHolding(_ context.Context, r identity.FiefRecord) ([]identity.FiefLinks, error) {
	l := identity.FiefLinks{ID: "f1", Agent: "agent-one", Thesis: "t1", Version: 2, Followed: []int{1, 2}, Account: "a1"}
	if f.err != nil || !l.Holds(r) {
		return nil, f.err
	}
	return []identity.FiefLinks{l}, nil
}

// TestPolicyShowsFiefsByTheirTwoGrants checks what others than the owner see of a
// fief over the grants table: its numbers by the account's grant, its thesis by the
// theses' grant and by nothing else, a demo's sessions a thesis only by the grant to them,
// and nothing at all while the fiefs or the grants can't be read.
func TestPolicyShowsFiefsByTheirTwoGrants(t *testing.T) {
	t.Parallel()
	grantOf := func(holder identity.GrantHolder, target identity.GrantTarget) fakeGrantReader {
		return fakeGrantReader{grants: []identity.Grant{{Holder: holder, Target: target, CreatedAt: time.Now()}}}
	}
	token := identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: "0123456789abcdef"}
	reader := identity.Caller{Holder: identity.HolderScriptToken, ID: "0123456789abcdef"}
	demo := identity.Caller{Holder: identity.HolderDemoSession, ID: "demo"}
	none := fakeGrantReader{}
	held := grantOf(token, identity.Household())
	visitors := grantOf(identity.DemoSessions(), identity.GrantTarget{Kind: identity.GrantTargetAccount, ID: "a1"})
	another := grantOf(identity.DemoSessions(), identity.GrantTarget{Kind: identity.GrantTargetAccount, ID: "a2"})
	down := fakeGrantReader{err: errFiefsDown}
	for name, tt := range map[string]struct {
		accounts, theses fakeGrantReader
		fiefs            app.FiefReader
		who              identity.Caller
		numbers, thesis  bool
		err              error
	}{
		"no grant":              {none, none, fakeFiefs{}, reader, false, false, nil},
		"the account's":         {held, none, fakeFiefs{}, reader, true, false, nil},
		"the theses'":           {none, held, fakeFiefs{}, reader, false, true, nil},
		"both":                  {held, held, fakeFiefs{}, reader, true, true, nil},
		"a demo session":        {none, held, fakeFiefs{}, demo, true, false, nil},
		"a demo's, given it":    {none, visitors, fakeFiefs{}, demo, true, true, nil},
		"a demo's, another's":   {none, another, fakeFiefs{}, demo, true, false, nil},
		"given to a demo's":     {none, visitors, fakeFiefs{}, reader, false, false, nil},
		"nobody":                {held, held, fakeFiefs{}, identity.Caller{}, false, false, nil},
		"the fiefs are down":    {held, held, fakeFiefs{errFiefsDown}, reader, false, false, errFiefsDown},
		"the grants are down":   {down, down, fakeFiefs{}, reader, false, false, errFiefsDown},
		"nothing says of fiefs": {held, held, nil, reader, false, false, app.ErrNoFiefRights},
	} {
		p := app.NewGrantPolicy(tt.accounts, fakeCover{}).WithFiefs(tt.fiefs, tt.theses)
		for _, q := range []struct {
			action identity.FiefAction
			record identity.FiefRecord
			want   bool
		}{
			{identity.FiefActionView, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: "f1"}, tt.numbers},
			{identity.FiefActionViewThesis, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: "f1"}, tt.thesis},
			{identity.FiefActionView, identity.FiefRecord{Kind: identity.FiefRecordThesisVersion, ID: "t1", Version: 2}, tt.thesis},
			{identity.FiefActionView, identity.FiefRecord{Kind: identity.FiefRecordThesisVersion, ID: "t1", Version: 1}, tt.thesis},
			{identity.FiefActionView, identity.FiefRecord{Kind: identity.FiefRecordThesisVersion, ID: "t1", Version: 3}, false},
			{identity.FiefActionView, identity.FiefRecord{Kind: identity.FiefRecordThesis, ID: "t1"}, false},
			{identity.FiefActionView, identity.FiefRecord{Kind: identity.FiefRecordThesis, ID: "draft"}, false},
			{identity.FiefActionChange, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: "f1"}, false},
		} {
			ok, err := p.MayOnFief(t.Context(), tt.who, q.action, q.record)
			if ok != q.want || err != nil && !errors.Is(err, tt.err) {
				t.Errorf("%s: %s of %v = %v, %v; want %v, %v", name, q.action, q.record, ok, err, q.want, tt.err)
			}
			if tt.err != nil && q.action != identity.FiefActionChange && err == nil {
				t.Errorf("%s: %s of %v has no error, want %v", name, q.action, q.record, tt.err)
			}
		}
	}
}
