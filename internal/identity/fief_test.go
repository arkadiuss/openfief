package identity_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/identity"
)

// ownFief is a fief of agent-one for thesis one, which followed its version 1 and
// follows 3 now.
func ownFief() identity.FiefLinks {
	return identity.FiefLinks{ID: "f1", Agent: "agent-one", Thesis: "t1", Version: 3, Followed: []int{1, 3}}
}

func fiefRecord(id string) identity.FiefRecord {
	return identity.FiefRecord{Kind: identity.FiefRecordFief, ID: id}
}

func thesisRecord(id string) identity.FiefRecord {
	return identity.FiefRecord{Kind: identity.FiefRecordThesis, ID: id}
}

func versionRecord(id string, version int) identity.FiefRecord {
	return identity.FiefRecord{Kind: identity.FiefRecordThesisVersion, ID: id, Version: version}
}

// TestAgentMayAct checks D-261: an agent acts on its own fief and on the version of
// its thesis that the fief follows now and on nothing else, and on none once the
// fief is over.
func TestAgentMayAct(t *testing.T) {
	t.Parallel()
	over := ownFief()
	over.Agent = ""
	none := ownFief()
	none.Version, none.Followed = 0, nil
	for name, tt := range map[string]struct {
		links  identity.FiefLinks
		agent  identity.AgentID
		record identity.FiefRecord
		want   bool
	}{
		"its fief":                         {ownFief(), "agent-one", fiefRecord("f1"), true},
		"the version it follows":           {ownFief(), "agent-one", versionRecord("t1", 3), true},
		"a version it followed":            {ownFief(), "agent-one", versionRecord("t1", 1), false},
		"a version it never followed":      {ownFief(), "agent-one", versionRecord("t1", 4), false},
		"that version of another thesis":   {ownFief(), "agent-one", versionRecord("t2", 3), false},
		"its thesis as a whole":            {ownFief(), "agent-one", thesisRecord("t1"), false},
		"a version that is none":           {none, "agent-one", versionRecord("t1", 0), false},
		"its fief, following no version":   {none, "agent-one", fiefRecord("f1"), true},
		"its version, once over":           {over, "agent-one", versionRecord("t1", 3), false},
		"another fief":                     {ownFief(), "agent-one", fiefRecord("f2"), false},
		"another thesis":                   {ownFief(), "agent-one", thesisRecord("t2"), false},
		"a thesis named as its fief":       {ownFief(), "agent-one", thesisRecord("f1"), false},
		"another agent":                    {ownFief(), "agent-two", fiefRecord("f1"), false},
		"no agent":                         {ownFief(), "", fiefRecord("f1"), false},
		"a fief that is over":              {over, "agent-one", fiefRecord("f1"), false},
		"no agent on a fief that is over":  {over, "", fiefRecord("f1"), false},
		"a record of no kind":              {ownFief(), "agent-one", identity.FiefRecord{ID: "f1"}, false},
		"nothing of a fief without its ID": {identity.FiefLinks{Agent: "agent-one"}, "agent-one", fiefRecord(""), false},
	} {
		if got := tt.links.AgentMayAct(tt.agent, tt.record); got != tt.want {
			t.Errorf("%s: AgentMayAct = %v, want %v", name, got, tt.want)
		}
	}
}

// TestMayOnFiefChange checks that the owner alone changes a fief and its thesis.
func TestMayOnFiefChange(t *testing.T) {
	t.Parallel()
	own := ownFief()
	for _, h := range []identity.Holder{0, identity.HolderOwner, identity.HolderScriptToken, identity.HolderViewPlugin, identity.HolderDemoSession, identity.HolderViewer} {
		for _, r := range []identity.FiefRecord{fiefRecord("f1"), thesisRecord("t1"), versionRecord("t1", 1), fiefRecord("f2"), thesisRecord("t2"), versionRecord("t1", 2)} {
			want := h == identity.HolderOwner && own.Holds(r)
			if got := own.MayOnFief(identity.Caller{Holder: h, ID: "x"}, everything(), identity.FiefActionChange, r); got != want {
				t.Errorf("%s may change %v = %v, want %v", h, r, got, want)
			}
			if own.MayOnFief(identity.Caller{Holder: h, ID: "x"}, everything(), 0, r) {
				t.Errorf("%s may do no action on %v", h, r)
			}
		}
	}
}

// TestFiefValidate checks that what the model can't hold is refused, without
// quoting it.
func TestFiefValidate(t *testing.T) {
	t.Parallel()
	over := ownFief()
	over.Agent = ""
	for _, ok := range []identity.FiefLinks{ownFief(), over} {
		if err := ok.Validate(); err != nil {
			t.Errorf("Validate(%+v) = %v, want nil", ok, err)
		}
	}
	for name, bad := range map[string]identity.FiefLinks{
		"no ID":                        {Agent: "agent-one", Thesis: "t1"},
		"no thesis":                    {ID: "f1", Agent: "agent-one"},
		"an agent that is no instance": {ID: "f1", Agent: "Not An Instance", Thesis: "t1"},
		"a version below 1":            {ID: "f1", Thesis: "t1", Version: -1},
		"having followed none":         {ID: "f1", Thesis: "t1", Followed: []int{0}},
	} {
		err := bad.Validate()
		if !errors.Is(err, identity.ErrInvalidFief) || strings.Contains(err.Error(), "Not An Instance") {
			t.Errorf("%s: Validate = %v, want ErrInvalidFief that quotes nothing", name, err)
		}
	}
	for _, bad := range []identity.FiefRecord{{}, {Kind: identity.FiefRecordFief}, {Kind: "account", ID: "a"}, {Kind: identity.FiefRecordFief, ID: "f1", Version: 1}, versionRecord("t1", 0), versionRecord("", 1)} {
		if err := bad.Validate(); !errors.Is(err, identity.ErrInvalidFief) {
			t.Errorf("Validate(%+v) = %v, want ErrInvalidFief", bad, err)
		}
	}
	if got := identity.FiefActionChange.String() + " " + identity.FiefActionView.String() + " " + identity.FiefActionViewThesis.String() + " " + identity.FiefAction(9).String(); got != "change view view_thesis FiefAction(9)" {
		t.Errorf("String = %q", got)
	}
}

// everything is what a holder of both grants of ownFief's account sees.
func everything() identity.FiefSight {
	in := map[string]struct{}{"brokerage": {}}
	return identity.FiefSight{Accounts: in, Theses: in}
}

// TestWhoSeesWhatOfAFief checks the two grants of a fief's account: its numbers
// follow the account's, its thesis in the versions it follows or followed, its reviews
// and the conversations the theses' own, neither gives the other, and a fief in no account,
// a version it never followed and the thesis as a whole are the owner's alone whatever
// is held. An ended fief gives what it gave.
func TestWhoSeesWhatOfAFief(t *testing.T) {
	t.Parallel()
	in := map[string]struct{}{"brokerage": {}}
	other := map[string]struct{}{"bonds": {}}
	numbers := []bool{true, false, false, false, false}
	theses := []bool{false, true, true, true, false}
	both := []bool{true, true, true, true, false}
	all := []bool{true, true, true, true, true}
	none := []bool{false, false, false, false, false}
	reader := identity.Caller{Holder: identity.HolderViewer, ID: "x"}
	fief, noAccount := ownFief(), ownFief()
	fief.Account = "brokerage"
	over := fief
	over.Agent = ""
	for name, tt := range map[string]struct {
		links identity.FiefLinks
		who   identity.Caller
		sight identity.FiefSight
		// want is the fief's numbers, its thesis, the version it follows, one it followed and the thesis as a whole.
		want []bool
	}{
		"the owner":                     {fief, identity.Caller{Holder: identity.HolderOwner}, identity.FiefSight{}, all},
		"the owner, no account":         {noAccount, identity.Caller{Holder: identity.HolderOwner}, identity.FiefSight{}, all},
		"no grant":                      {fief, reader, identity.FiefSight{}, none},
		"the account's grant":           {fief, reader, identity.FiefSight{Accounts: in}, numbers},
		"the theses' grant":             {fief, reader, identity.FiefSight{Theses: in}, theses},
		"both":                          {fief, reader, everything(), both},
		"both, the fief over":           {over, reader, everything(), both},
		"both, of another account":      {fief, reader, identity.FiefSight{Accounts: other, Theses: other}, none},
		"both, and the fief has none":   {noAccount, reader, identity.FiefSight{Accounts: map[string]struct{}{"": {}}, Theses: map[string]struct{}{"": {}}}, none},
		"nobody, whatever is said held": {fief, identity.Caller{}, everything(), none},
	} {
		got := []bool{
			tt.links.MayOnFief(tt.who, tt.sight, identity.FiefActionView, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: fief.ID}),
			tt.links.MayOnFief(tt.who, tt.sight, identity.FiefActionViewThesis, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: fief.ID}),
			tt.links.MayOnFief(tt.who, tt.sight, identity.FiefActionView, versionRecord(fief.Thesis, 3)),
			tt.links.MayOnFief(tt.who, tt.sight, identity.FiefActionViewThesis, versionRecord(fief.Thesis, 1)),
			tt.links.MayOnFief(tt.who, tt.sight, identity.FiefActionView, thesisRecord(fief.Thesis)),
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: sees the numbers, the thesis by the fief, its version now and before, the whole = %v, want %v", name, got, tt.want)
		}
		if tt.links.MayOnFief(tt.who, tt.sight, identity.FiefActionView, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: "another"}) {
			t.Errorf("%s: sees another fief", name)
		}
		if tt.links.MayOnFief(tt.who, tt.sight, identity.FiefActionView, versionRecord(fief.Thesis, 2)) {
			t.Errorf("%s: sees a version the fief never followed", name)
		}
	}
}
