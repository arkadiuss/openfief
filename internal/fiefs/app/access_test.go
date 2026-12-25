package app_test

import (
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
