package identity

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
)

// The audit actions of the agents' trading (D-211, D-250): every intent with the decision
// of the rules on it, order, fill, change of a fief, and kill. An entry names its
// records by ID, with the version of the thesis the fief was approved with; what the
// amounts are is in those records alone.
const (
	// ActionIntentSubmitted is an agent sending an intent and the rules deciding on it:
	// ok when it was allowed and its lease reserved it, refused when a rule or the lease
	// denied it, which the entry then names.
	ActionIntentSubmitted AuditAction = "intent_submitted"
	// ActionIntentChanged is an intent coming to another state, before it is an order or
	// after its order came to nothing.
	ActionIntentChanged AuditAction = "intent_changed"
	// ActionOrderChanged is the order of an intent being sent, or coming to another state.
	ActionOrderChanged AuditAction = "order_changed"
	// ActionFillBooked is a fill booked to the fief of its order.
	ActionFillBooked AuditAction = "fill_booked"
	// ActionFillKept is a fill the broker reported that its fief can't take, kept aside with
	// the reason, and what the owner later says of it.
	ActionFillKept AuditAction = "fill_kept"
	// ActionDirectTradeBooked is a fill of an order that OpenFief didn't send, booked on the
	// account outside any fief.
	ActionDirectTradeBooked AuditAction = "direct_trade_booked"
	// ActionFiefChanged is a change of a fief: its lifecycle, its lease, its mode, its
	// settings, an upgrade of its agent, or a breach recorded on it.
	ActionFiefChanged AuditAction = "fief_changed"
	// ActionKillRecorded is a kill beginning to stand (D-275).
	ActionKillRecorded AuditAction = "kill_recorded"
	// ActionKillCleared is the owner clearing a kill, with their approval.
	ActionKillCleared AuditAction = "kill_cleared"
	// ActionBrokerDifference is a difference between the ledger and the broker that was
	// confirmed.
	ActionBrokerDifference AuditAction = "broker_difference"
	// ActionBrokerReportKept is a report of the broker's that couldn't be booked.
	ActionBrokerReportKept AuditAction = "broker_report_kept"
	// ActionWakeChanged is a wake of a fief's agent being recorded, or coming to another state
	// (D-260), with why it was recorded or what it failed for.
	ActionWakeChanged AuditAction = "wake_changed"
	// ActionReviewWritten is a fief's agent writing its review in a wake (D-298). The entry
	// names the wake, and never a word of the review.
	ActionReviewWritten AuditAction = "review_written"
)

// The actors of the trading entries besides the owner and the core.
const (
	// ActorAgent is an agent that was leased a fief; the actor's ID is the agent
	// instance's.
	ActorAgent ActorKind = "agent"
	// ActorBroker is the broker, by what it reported; the actor's ID is "broker".
	ActorBroker ActorKind = "broker"
)

// BrokerActorID is the ID of the broker actor.
const BrokerActorID = "broker"

// The kinds of record the trading entries name, beyond those of the other entries. An ID
// that a broker or an agent gave a record is written as RecordID does.
const (
	// RefFief is a fief, by its ID.
	RefFief RefKind = "fief"
	// RefAgent is an agent's instance, by its ID.
	RefAgent RefKind = "agent"
	// RefIntent is an intent, by its ID, and the order it became.
	RefIntent RefKind = "intent"
	// RefOrder is an order whose intent isn't known, by OpenFief's own reference of it at the
	// broker, which is made of hashes.
	RefOrder RefKind = "order"
	// RefFill is a fill, by its execution ID at the broker.
	RefFill RefKind = "fill"
	// RefKill is a kill, by its number.
	RefKill RefKind = "kill"
	// RefWake is a wake of a fief's agent, by its number.
	RefWake RefKind = "wake"
	// RefPolicyVersion is the version of the rules a decision was made with.
	RefPolicyVersion RefKind = "policy_version"
	// RefRule is a rule that denied an intent, by its name.
	RefRule RefKind = "rule"
	// RefReconciliation is a finding of a comparison with the broker, as
	// "<comparison>/<finding>", both decimal numbers.
	RefReconciliation RefKind = "reconciliation"
	// RefChange is what became of the record the entry is about, one of ChangeWords.
	RefChange RefKind = "change"
	// RefCause is why, one of CauseWords.
	RefCause RefKind = "cause"
)

// maxReconciliationDigits is the most digits of each number of a reconciliation reference.
const maxReconciliationDigits = 19

// maxRuleName is the longest name of a rule.
const maxRuleName = 64

// tradingActionKinds returns the kinds of record each trading action may name, for
// actionKinds.
func tradingActionKinds() map[AuditAction][]RefKind {
	// Whose fief it is, and on what thesis.
	leased := []RefKind{RefFief, RefAgent, RefThesis, RefThesisVersion}
	of := func(more ...RefKind) []RefKind { return slices.Concat(leased, more) }
	decided := of(RefIntent, RefPolicyVersion, RefRule, RefChange, RefCause, RefApproval)
	return map[AuditAction][]RefKind{
		ActionIntentSubmitted:   decided,
		ActionIntentChanged:     append(slices.Clone(decided), RefFill),
		ActionOrderChanged:      of(RefIntent, RefAccount, RefOrder, RefChange, RefCause, RefApproval),
		ActionFillBooked:        of(RefIntent, RefFill),
		ActionFillKept:          of(RefIntent, RefFill, RefCause),
		ActionDirectTradeBooked: {RefAccount, RefFill, RefCause},
		ActionFiefChanged:       of(RefChange, RefCause, RefApproval, RefFill),
		ActionKillRecorded:      {RefKill, RefAgent, RefSleeve},
		ActionKillCleared:       {RefKill, RefAgent, RefSleeve, RefApproval},
		ActionBrokerDifference:  of(RefIntent, RefReconciliation, RefCause),
		ActionBrokerReportKept:  of(RefIntent, RefAccount, RefCause),
		ActionWakeChanged:       of(RefWake, RefChange, RefCause),
		ActionReviewWritten:     of(RefWake),
	}
}

// tradingNeeds returns the kinds of record the entries of each trading action always name.
func tradingNeeds() map[AuditAction][]RefKind {
	return map[AuditAction][]RefKind{
		ActionIntentSubmitted:   {RefFief, RefIntent, RefPolicyVersion, RefChange},
		ActionIntentChanged:     {RefFief, RefIntent, RefChange},
		ActionOrderChanged:      {RefChange},
		ActionFillBooked:        {RefFief, RefIntent, RefFill},
		ActionFillKept:          {RefFill, RefCause},
		ActionDirectTradeBooked: {RefAccount, RefFill},
		ActionFiefChanged:       {RefFief, RefChange},
		ActionKillRecorded:      {RefKill},
		ActionKillCleared:       {RefKill, RefApproval},
		ActionBrokerDifference:  {RefReconciliation, RefCause},
		ActionBrokerReportKept:  {RefCause},
		ActionWakeChanged:       {RefFief, RefWake, RefChange},
		ActionReviewWritten:     {RefFief, RefWake},
	}
}

// ChangeWords are what a trading entry may say became of its record, a closed set: the
// states of an intent, of an order and of a wake, the steps an order takes between them, and the
// steps of a fief.
func ChangeWords() []string {
	return []string{
		// Of an intent.
		"rejected", "reserved", "awaiting_approval", "released", "routed",
		// Of an order.
		"sending", "working", "partially_filled", "filled", "cancelled", "committed", "reconciled",
		"cancel_requested", "corrected", "answer_unknown", "settled_at_booked", "settled_by_owner", "ended_by_list",
		// Of a fief.
		"propose", "approve", "reject", "withdraw", "activate", "expire", "void_approval", "change_lease", "change_mode", "change_settings", "change_rules",
		"suspend", "reapprove", "revoke", "hand_over", "close", "breach", "flow_valued", "agent_upgraded",
		"change_schedule", "change_event_wakes", "change_price_move",
		// Of a wake.
		"recorded", "running", "done", "failed", "timed_out",
	}
}

// CauseWords are why, a closed set: what suspended a fief or voided its approval, the
// breach recorded, why a fill or a report of the broker was kept and what the owner said of
// a kept one, what an order's cancel was asked for, the kind of a difference with the
// broker, and why an agent was woken or its wake failed.
func CauseWords() []string {
	return []string{
		// Of a suspension, a voided approval or a cancel.
		"kill", "lease_breach", "drawdown_limit", "reconciliation_mismatch", "passkey_removed", "taken_back", "halt", "cancel", "expire",
		// Of a breach.
		"past_limit", "past_order", "past_reservation", "fee_past_reservation", "past_lease", "past_holdings", "past_fee_schedule", "fee_not_checked", "past_fee_rule",
		// Of a kept fill, and of a report of the broker's.
		"outside_fief", "unexplained", "unreadable", "other_account", "unknown_intent", "invalid_order", "fee_not_bookable", "no_time",
		"execution_id_taken", "other_figures", "not_the_fiefs", "refused",
		// Of a difference.
		"unreported_fill", "missing_fill", "unreported_end", "overbooked", "unknown_order", "still_open", "other_terms", "duplicate_order",
		"missing_units", "missing_cash", "other_units", "other_cash", "direct_order",
		// Of a wake that was recorded, and of one that failed.
		"schedule", "event", "activation",
		"agent", "not_started", "core_lost", "core_stopped",
		"unknown", "agents_off", "no_permissions", "fief_not_active", "fief_over", "agent_lost", "not_granted",
	}
}

// RecordID returns id as an entry names a record whose ID a broker or an agent chose: as it
// is when it is a plain one (kernel.IsRecordID) that doesn't look like a secret, and else
// "sha256-" and the first half of its SHA-256 in hex. So such an ID can neither put text or
// a secret in the log nor keep an entry, and with it the change, from being made.
func RecordID(id string) string {
	if isPlainRecordID(id) {
		return id
	}
	sum := sha256.Sum256([]byte(id))
	return "sha256-" + hex.EncodeToString(sum[:sha256.Size/2])
}

// isTradingAction reports whether a is an action of the agents' trading.
func isTradingAction(a AuditAction) bool {
	_, ok := tradingNeeds()[a]
	return ok
}

// validateTradingEntry checks that a trading entry names each record its action needs, and
// each but a rule once, and that only an intent the rules denied is refused, with the rule.
func validateTradingEntry(e *AuditEntry) error {
	count := map[RefKind]int{}
	for _, r := range e.Refs {
		count[r.Kind]++
		if count[r.Kind] > 1 && r.Kind != RefRule {
			return fmt.Errorf("%w: a %s entry names one %s", ErrInvalidAuditEntry, e.Action, r.Kind)
		}
	}
	for _, need := range tradingNeeds()[e.Action] {
		if count[need] == 0 {
			return fmt.Errorf("%w: a %s entry names its %s", ErrInvalidAuditEntry, e.Action, need)
		}
	}
	if e.Action == ActionOrderChanged && count[RefIntent] == 0 && (count[RefAccount] == 0 || count[RefOrder] == 0) {
		return fmt.Errorf("%w: a %s entry names its intent, or the order and its account", ErrInvalidAuditEntry, e.Action)
	}
	return validateTradingOutcome(e, count[RefRule] > 0)
}

// validateTradingOutcome checks that the entry is of a change that was made, or of an intent
// that a rule it names refused.
func validateTradingOutcome(e *AuditEntry, ruled bool) error {
	switch refused := e.Outcome == OutcomeRefused; {
	case e.Outcome != OutcomeOK && !refused, refused && e.Action != ActionIntentSubmitted:
		return fmt.Errorf("%w: a %s entry is of a change that was made", ErrInvalidAuditEntry, e.Action)
	case e.Action == ActionIntentSubmitted && refused != ruled:
		return fmt.Errorf("%w: an intent is refused by the rule the entry names", ErrInvalidAuditEntry)
	}
	return nil
}

// validateTradingRef checks r's ID when r is of a kind of the trading entries.
func (r Ref) validateTradingRef() error {
	if !validTradingRef(r) {
		return fmt.Errorf("%w: a %s reference is the ID of its shape", ErrInvalidAuditEntry, r.Kind)
	}
	return nil
}

// validTradingRef reports whether r, of a kind of the trading entries, has the ID of its
// shape.
func validTradingRef(r Ref) bool {
	switch r.Kind { //nolint:exhaustive // the kinds of the trading entries; any other has no such ID
	case RefFief, RefAgent, RefIntent, RefOrder, RefFill:
		return isPlainRecordID(r.ID)
	case RefPolicyVersion:
		return isPolicyVersion(r.ID)
	case RefKill, RefWake:
		return isPositiveDecimal(r.ID, maxReconciliationDigits)
	case RefRule:
		return isRuleName(r.ID)
	case RefReconciliation:
		comparison, finding, found := strings.Cut(r.ID, "/")
		return found && isPositiveDecimal(comparison, maxReconciliationDigits) && isPositiveDecimal(finding, maxReconciliationDigits)
	case RefChange:
		return slices.Contains(ChangeWords(), r.ID)
	case RefCause:
		return slices.Contains(CauseWords(), r.ID)
	}
	return false
}

// isPolicyVersion reports whether s is the version of a policy (execution.PolicyVersion): a plain
// ID, or two with a '/' between them, such as "rule-set-3/rules-1.1".
func isPolicyVersion(s string) bool {
	set, rules, found := strings.Cut(s, "/")
	return isPlainRecordID(set) && (!found || isPlainRecordID(rules))
}

// PolicyVersionID returns version as an entry names it: as it is when it has the shape of one,
// so the owner can read which rule set decided, and else as RecordID does.
func PolicyVersionID(version string) string {
	if isPolicyVersion(version) {
		return version
	}
	return RecordID(version)
}

// isRuleName reports whether s is the name of a rule: lower-case letters, '.' and '-'.
func isRuleName(s string) bool {
	return s != "" && len(s) <= maxRuleName && !strings.ContainsFunc(s, func(c rune) bool { return (c < 'a' || c > 'z') && c != '.' && c != '-' })
}
