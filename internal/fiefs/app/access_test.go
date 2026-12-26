package app_test

import (
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestAccess checks whose a fief's records are in every state, before its first
// approval and after one: before, the owner's alone, and after, its account's grant's
// too, also when it is proposed again. Its agent has them only while it is leased.
func TestAccess(t *testing.T) {
	t.Parallel()
	approved := time.Date(2026, 11, 13, 8, 0, 0, 0, time.UTC)
	for state, leased := range map[fiefs.State]app.AgentID{
		fiefs.StateProposed: "", fiefs.StateApproved: "agent-one", fiefs.StateActive: "agent-one", fiefs.StateSuspended: "agent-one",
		fiefs.StateRevoked: "", fiefs.StateClosed: "", "": "", "unheard_of": "",
	} {
		for name, tt := range map[string]struct {
			approved time.Time
			account  ledger.AccountID
			uid      string
			agent    app.AgentID
		}{
			"never approved": {},
			"approved once":  {approved: approved, account: "a1", uid: "uid-one", agent: leased},
		} {
			a := app.Access{ID: "f1", Agent: "agent-one", Thesis: "t1", Account: "a1", State: state, ApprovedAt: tt.approved, AgentUID: tt.uid}
			if got := a.SharedAccount(); got != tt.account {
				t.Errorf("%q, %s: shared with %q's grant, want %q", state, name, got, tt.account)
			}
			if got := a.ActingAgent("uid-one"); got != tt.agent {
				t.Errorf("%q, %s: %q acts, want %q", state, name, got, tt.agent)
			}
		}
	}
}

// TestTheAgentOfAReinstalledPlugin checks that only the plugin instance the owner leased
// the fief to acts on it: not another under the same name, nor any when the approval names
// none.
func TestTheAgentOfAReinstalledPlugin(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		approved, installed string
		want                app.AgentID
	}{
		"the same":             {"uid-one", "uid-one", "agent-one"},
		"another":              {"uid-one", "uid-two", ""},
		"not installed":        {"uid-one", "", ""},
		"approved without one": {"", "uid-one", ""},
		"neither has a UID":    {"", "", ""},
	} {
		a := app.Access{Agent: "agent-one", State: fiefs.StateActive, AgentUID: tt.approved}
		if got := a.ActingAgent(tt.installed); got != tt.want {
			t.Errorf("%s: %q acts, want %q", name, got, tt.want)
		}
	}
}

// TestFollow checks which versions of its thesis a fief follows and followed, by when it was
// leased and when each version was saved.
func TestFollow(t *testing.T) {
	t.Parallel()
	at := func(day int) time.Time { return time.Date(2026, 11, day, 8, 0, 0, 0, time.UTC) }
	span := func(from, until int) app.Span {
		s := app.Span{From: at(from)}
		if until > 0 {
			s.Until = at(until)
		}
		return s
	}
	saved := []time.Time{at(1), at(5), at(10), at(15)}
	for name, tt := range map[string]struct {
		state    fiefs.State
		version  int
		approved []int
		leases   []app.Span
		saved    []time.Time
		now      int
		followed []int
	}{
		"leased since the first":            {fiefs.StateActive, 1, []int{1}, []app.Span{span(2, 0)}, saved, 4, []int{1, 2, 3, 4}},
		"leased since a later one":          {fiefs.StateSuspended, 3, []int{3}, []app.Span{span(11, 12), span(12, 0)}, saved, 4, []int{3, 4}},
		"approved on the latest":            {fiefs.StateApproved, 4, []int{4}, []app.Span{span(16, 0)}, saved, 4, []int{4}},
		"over before an edit":               {fiefs.StateRevoked, 1, []int{1}, []app.Span{span(2, 6)}, saved, 0, []int{1, 2}},
		"over at the moment of an edit":     {fiefs.StateClosed, 1, []int{1}, []app.Span{span(2, 5)}, saved, 0, []int{1}},
		"not leased between":                {fiefs.StateActive, 4, []int{1, 4}, []app.Span{span(2, 3), span(16, 0)}, saved, 4, []int{1, 4}},
		"voided":                            {fiefs.StateProposed, 0, []int{1}, []app.Span{span(2, 3)}, saved, 0, []int{1}},
		"never approved":                    {fiefs.StateProposed, 0, nil, nil, saved, 0, nil},
		"an edit just before its approval":  {fiefs.StateActive, 2, []int{2}, []app.Span{span(4, 0)}, saved, 4, []int{2, 3, 4}},
		"a thesis of which nothing is kept": {fiefs.StateActive, 2, []int{1, 2}, []app.Span{span(2, 0)}, nil, 2, []int{1, 2}},
	} {
		a := app.Access{State: tt.state, Version: tt.version, Followed: slices.Clone(tt.approved), Leases: tt.leases}
		a.Follow(tt.saved)
		if a.Version != tt.now || !slices.Equal(a.Followed, tt.followed) {
			t.Errorf("%s: follows %d and followed %v, want %d and %v", name, a.Version, a.Followed, tt.now, tt.followed)
		}
	}
}
