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
			agent    app.AgentID
		}{
			"never approved": {},
			"approved once":  {approved: approved, account: "a1", agent: leased},
		} {
			a := app.Access{ID: "f1", Agent: "agent-one", Thesis: "t1", Account: "a1", State: state, ApprovedAt: tt.approved}
			if got := a.SharedAccount(); got != tt.account {
				t.Errorf("%q, %s: shared with %q's grant, want %q", state, name, got, tt.account)
			}
			if got := a.ActingAgent(approved.Add(-time.Hour)); got != tt.agent {
				t.Errorf("%q, %s: %q acts, want %q", state, name, got, tt.agent)
			}
		}
	}
}

// TestTheAgentOfAReinstalledPlugin checks that only the plugin instance the owner leased
// the fief to acts on it: not one installed since under the same name, one that may have
// been in the same second, or none.
func TestTheAgentOfAReinstalledPlugin(t *testing.T) {
	t.Parallel()
	approved := time.Date(2026, 11, 13, 8, 0, 0, 700, time.UTC)
	a := app.Access{Agent: "agent-one", State: fiefs.StateActive, ApprovedAt: approved}
	for name, tt := range map[string]struct {
		installed time.Time
		want      app.AgentID
	}{
		"before":             {approved.Truncate(time.Second).Add(-time.Second), "agent-one"},
		"in the same second": {approved.Truncate(time.Second), ""},
		"since":              {approved.Add(time.Minute), ""},
		"not installed":      {time.Time{}, ""},
	} {
		if got := a.ActingAgent(tt.installed); got != tt.want {
			t.Errorf("%s: %q acts, want %q", name, got, tt.want)
		}
	}
}
