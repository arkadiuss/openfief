package identity_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/identity"
)

// refsOf returns the references of a text of "kind=id" words.
func refsOf(text string) []identity.Ref {
	var out []identity.Ref
	for w := range strings.FieldsSeq(text) {
		kind, id, _ := strings.Cut(w, "=")
		out = append(out, identity.Ref{Kind: identity.RefKind(kind), ID: id})
	}
	return out
}

// TestTradingEntriesNameTheirRecords checks which records each entry of the agents'
// trading has to name and may, that only an intent the rules denied is refused, and that an
// entry has no place for a text or an amount (D-250).
func TestTradingEntriesNameTheirRecords(t *testing.T) {
	t.Parallel()
	const leased = "fief=fief-1 agent=agent-1 thesis=00000000000000a1 thesis_version=2 "
	const sent = leased + "intent=buy-1 policy_version=rules-1 change="
	for _, tt := range []struct {
		action  identity.AuditAction
		outcome identity.AuditOutcome
		refs    string
		wantErr bool
	}{
		{identity.ActionIntentSubmitted, identity.OutcomeOK, sent + "reserved", false},
		{identity.ActionIntentSubmitted, identity.OutcomeRefused, sent + "rejected rule=price-band rule=order.limit-only", false},
		{identity.ActionIntentSubmitted, identity.OutcomeRefused, sent + "rejected", true},
		{identity.ActionIntentSubmitted, identity.OutcomeOK, sent + "reserved rule=price-band", true},
		{identity.ActionIntentSubmitted, identity.OutcomeFailed, sent + "reserved", true},
		{identity.ActionIntentSubmitted, identity.OutcomeOK, leased + "intent=buy-1 change=reserved", true},
		{identity.ActionIntentSubmitted, identity.OutcomeOK, sent + "bought_a_lot", true},
		{identity.ActionIntentSubmitted, identity.OutcomeOK, sent + "reserved change=routed", true},
		{identity.ActionIntentSubmitted, identity.OutcomeRefused, sent + "rejected rule=Over_5,000", true},
		{identity.ActionIntentChanged, identity.OutcomeOK, sent + "routed approval=00000000000000a2", false},
		{identity.ActionIntentChanged, identity.OutcomeOK, sent + "routed fill=import-1", false},
		{identity.ActionIntentSubmitted, identity.OutcomeOK, sent + "reserved fill=import-1", true},
		{identity.ActionIntentChanged, identity.OutcomeOK, leased + "intent=buy-1", true},
		{identity.ActionIntentChanged, identity.OutcomeRefused, sent + "released", true},
		{identity.ActionOrderChanged, identity.OutcomeOK, leased + "intent=buy-1 change=cancel_requested cause=kill", false},
		{identity.ActionOrderChanged, identity.OutcomeOK, "account=account-1 order=of1sabc change=cancel_requested cause=cancel", false},
		{identity.ActionOrderChanged, identity.OutcomeOK, "change=cancel_requested cause=cancel", true},
		{identity.ActionOrderChanged, identity.OutcomeOK, "order=of1sabc change=cancel_requested cause=cancel", true},
		{identity.ActionOrderChanged, identity.OutcomeOK, leased + "intent=buy-1", true},
		{identity.ActionFillBooked, identity.OutcomeOK, leased + "intent=buy-1 fill=exec-1", false},
		{identity.ActionFillBooked, identity.OutcomeOK, leased + "intent=buy-1", true},
		{identity.ActionFillBooked, identity.OutcomeOK, leased + "intent=buy-1 fill=12,000", true},
		{identity.ActionFillKept, identity.OutcomeOK, "fill=exec-1 intent=buy-1 cause=unknown_intent", false},
		{identity.ActionFillKept, identity.OutcomeOK, "fill=exec-1 cause=because", true},
		{identity.ActionDirectTradeBooked, identity.OutcomeOK, "account=ibkr-main fill=exec-1", false},
		{identity.ActionDirectTradeBooked, identity.OutcomeOK, "account=ibkr-main fill=exec-1 fief=fief-1", true},
		{identity.ActionFiefChanged, identity.OutcomeOK, leased + "change=suspend cause=drawdown_limit", false},
		{identity.ActionFiefChanged, identity.OutcomeOK, "change=suspend cause=drawdown_limit", true},
		{identity.ActionKillRecorded, identity.OutcomeOK, "kill=7 agent=agent-1", false},
		{identity.ActionKillRecorded, identity.OutcomeOK, "agent=agent-1", true},
		{identity.ActionKillRecorded, identity.OutcomeOK, "kill=0", true},
		{identity.ActionKillCleared, identity.OutcomeOK, "kill=7 sleeve=offensive approval=00000000000000a2", false},
		{identity.ActionKillCleared, identity.OutcomeOK, "kill=7 sleeve=offensive", true},
		{identity.ActionBrokerDifference, identity.OutcomeOK, leased + "reconciliation=12/3 cause=missing_cash", false},
		{identity.ActionBrokerDifference, identity.OutcomeOK, leased + "reconciliation=12 cause=missing_cash", true},
		{identity.ActionBrokerReportKept, identity.OutcomeOK, "account=ibkr-main cause=unreadable", false},
		{identity.ActionBrokerReportKept, identity.OutcomeOK, "account=ibkr-main", true},
		{identity.ActionWakeChanged, identity.OutcomeOK, leased + "wake=12 change=failed cause=not_started", false},
		{identity.ActionWakeChanged, identity.OutcomeOK, leased + "wake=12 change=done", false},
		{identity.ActionWakeChanged, identity.OutcomeOK, leased + "wake=0 change=done", true},
		{identity.ActionWakeChanged, identity.OutcomeOK, leased + "change=done", true},
		{identity.ActionWakeChanged, identity.OutcomeOK, "wake=12 change=done", true},
	} {
		broker := identity.Actor{Kind: identity.ActorBroker, ID: identity.BrokerActorID}
		_, err := identity.NewAuditEntry(auditAt(), broker, tt.action, tt.outcome, refsOf(tt.refs)...)
		if (err != nil) != tt.wantErr || (err != nil && !errors.Is(err, identity.ErrInvalidAuditEntry)) {
			t.Errorf("%s, %s of %q: %v, want an error: %t", tt.action, tt.outcome, tt.refs, err, tt.wantErr)
		}
	}
}

// TestTradingActorsHaveTheirIDs checks the agent, by its instance's ID, whatever it is
// called, and the broker.
func TestTradingActorsHaveTheirIDs(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		actor identity.Actor
		ok    bool
	}{
		{identity.Actor{Kind: identity.ActorAgent, ID: "agent-1"}, true},
		{identity.Actor{Kind: identity.ActorAgent, ID: "core"}, true},
		{identity.Actor{Kind: identity.ActorAgent, ID: ""}, false},
		{identity.Actor{Kind: identity.ActorAgent, ID: "an agent"}, false},
		{identity.Actor{Kind: identity.ActorBroker, ID: "broker"}, true},
		{identity.Actor{Kind: identity.ActorBroker, ID: "ibkr"}, false},
	} {
		_, err := identity.NewAuditEntry(auditAt(), tt.actor, identity.ActionKillRecorded, identity.OutcomeOK, refsOf("kill=1")...)
		if (err == nil) != tt.ok {
			t.Errorf("the actor %+v: %v, want ok %t", tt.actor, err, tt.ok)
		}
	}
}

// TestRecordIDTakesAnyID checks that an ID somebody else chose is always one an entry can
// name, the same each time and another for another, and is readable when it is a plain one.
func TestRecordIDTakesAnyID(t *testing.T) {
	t.Parallel()
	ids := []string{"buy-1", "buy 1", "", "a\nb", strings.Repeat("x", 5000), "zażółć", "sale/PLTEST000010", "ofsess_0123456789abcdef_secret"}
	seen := make([]string, 0, len(ids))
	for _, id := range ids {
		got := identity.RecordID(id)
		if (got == id) != (id == "buy-1") || got != identity.RecordID(id) || slices.Contains(seen, got) {
			t.Errorf("RecordID(%.20q) = %q", id, got)
		}
		seen = append(seen, got)
		actor := identity.Actor{Kind: identity.ActorAgent, ID: got}
		if _, err := identity.NewAuditEntry(auditAt(), actor, identity.ActionFillKept, identity.OutcomeOK,
			identity.Ref{Kind: identity.RefFill, ID: got}, identity.Ref{Kind: identity.RefCause, ID: "refused"}); err != nil {
			t.Errorf("an entry naming RecordID(%.20q): %v", id, err)
		}
	}
}
