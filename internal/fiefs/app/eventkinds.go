package app

import (
	"slices"
	"strings"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// EventKind is what an Event says happened: every kind the fiefs, the budget ledger and the
// order gateway publish is declared here. Its text is a subject and a word, which the audit
// log's entries are made of and which is stored with what was noted of an order placed by
// hand, so a declared one never changes.
type EventKind string

// The kinds of the fief itself.
const (
	KindFiefPropose        EventKind = "fief.propose"
	KindFiefApprove        EventKind = "fief.approve"
	KindFiefReject         EventKind = "fief.reject"
	KindFiefWithdraw       EventKind = "fief.withdraw"
	KindFiefActivate       EventKind = "fief.activate"
	KindFiefExpire         EventKind = "fief.expire"
	KindFiefVoidApproval   EventKind = "fief.void_approval"
	KindFiefChangeLease    EventKind = "fief.change_lease"
	KindFiefChangeMode     EventKind = "fief.change_mode"
	KindFiefChangeSettings EventKind = "fief.change_settings"
	KindFiefChangeRules    EventKind = "fief.change_rules"
	KindFiefSuspend        EventKind = "fief.suspend"
	KindFiefReapprove      EventKind = "fief.reapprove"
	KindFiefRevoke         EventKind = "fief.revoke"
	KindFiefClose          EventKind = "fief.close"
	KindFiefHandOver       EventKind = "fief.hand_over"
	KindFiefAgentUpgraded  EventKind = "fief.agent_upgraded"
)

// The kinds of its cash flows.
const (
	KindFlowValued EventKind = "flow.valued"
)

// The kinds of an intent, by the state it is in now.
const (
	KindIntentRejected         EventKind = "intent.rejected"
	KindIntentReserved         EventKind = "intent.reserved"
	KindIntentAwaitingApproval EventKind = "intent.awaiting_approval"
	KindIntentReleased         EventKind = "intent.released"
	KindIntentRouted           EventKind = "intent.routed"
)

// The kinds of an order: by the state it is in now, and what else happens to one.
const (
	KindOrderWorking         EventKind = "order.working"
	KindOrderPartiallyFilled EventKind = "order.partially_filled"
	KindOrderFilled          EventKind = "order.filled"
	KindOrderCancelled       EventKind = "order.cancelled"
	KindOrderCommitted       EventKind = "order.committed"
	KindOrderReconciled      EventKind = "order.reconciled"
	KindOrderSending         EventKind = "order.sending"
	KindOrderCancelRequested EventKind = "order.cancel_requested"
	KindOrderCorrected       EventKind = "order.corrected"
	KindOrderSettledAtBooked EventKind = "order.settled_at_booked"
	KindOrderSettledByOwner  EventKind = "order.settled_by_owner"
	KindOrderEndedByList     EventKind = "order.ended_by_list"
)

// The kinds of a call to the broker.
const (
	KindPlacementUnknown EventKind = "placement.unknown"
)

// The kinds of a fill: booked, or why no fief took it.
const (
	KindFillBooked           EventKind = "fill.booked"
	KindFillOutsideFief      EventKind = "fill.outside_fief"
	KindFillUnexplained      EventKind = "fill.unexplained"
	KindFillUnreadable       EventKind = "fill.unreadable"
	KindFillOtherAccount     EventKind = "fill.other_account"
	KindFillUnknownIntent    EventKind = "fill.unknown_intent"
	KindFillInvalidOrder     EventKind = "fill.invalid_order"
	KindFillFeeNotBookable   EventKind = "fill.fee_not_bookable"
	KindFillNoTime           EventKind = "fill.no_time"
	KindFillExecutionIDTaken EventKind = "fill.execution_id_taken"
	KindFillOtherFigures     EventKind = "fill.other_figures"
)

// The kinds of a breach.
const (
	KindBreachPastLimit          EventKind = "breach.past_limit"
	KindBreachPastOrder          EventKind = "breach.past_order"
	KindBreachPastReservation    EventKind = "breach.past_reservation"
	KindBreachFeePastReservation EventKind = "breach.fee_past_reservation"
	KindBreachPastLease          EventKind = "breach.past_lease"
	KindBreachPastHoldings       EventKind = "breach.past_holdings"
	KindBreachPastFeeSchedule    EventKind = "breach.past_fee_schedule"
	KindBreachFeeNotChecked      EventKind = "breach.fee_not_checked"
	KindBreachPastFeeRule        EventKind = "breach.past_fee_rule"
)

// The kinds of a difference from what the broker says.
const (
	KindReconciliationUnreportedFill EventKind = "reconciliation.unreported_fill"
	KindReconciliationMissingFill    EventKind = "reconciliation.missing_fill"
	KindReconciliationUnreportedEnd  EventKind = "reconciliation.unreported_end"
	KindReconciliationOverbooked     EventKind = "reconciliation.overbooked"
	KindReconciliationUnknownOrder   EventKind = "reconciliation.unknown_order"
	KindReconciliationStillOpen      EventKind = "reconciliation.still_open"
	KindReconciliationOtherTerms     EventKind = "reconciliation.other_terms"
	KindReconciliationDuplicateOrder EventKind = "reconciliation.duplicate_order"
	KindReconciliationMissingUnits   EventKind = "reconciliation.missing_units"
	KindReconciliationMissingCash    EventKind = "reconciliation.missing_cash"
	KindReconciliationOtherUnits     EventKind = "reconciliation.other_units"
	KindReconciliationOtherCash      EventKind = "reconciliation.other_cash"
	KindReconciliationDirectOrder    EventKind = "reconciliation.direct_order"
)

// The kinds of what the broker reported that the core can't book.
const (
	KindBrokerEventUnreadable EventKind = "broker_event.unreadable"
	KindBrokerEventRefused    EventKind = "broker_event.refused"
)

// The kinds of the owner's answer to a kept fill.
const (
	KindKeptFillNotTheFiefs   EventKind = "kept_fill.not_the_fiefs"
	KindKeptFillBookedOutside EventKind = "kept_fill.booked_outside"
)

// The kinds of a trade of the owner's at the broker.
const (
	KindDirectTradeBooked EventKind = "direct_trade.booked"
)

// The kinds of an order the owner places by hand (D-291).
const (
	KindByHandHeld          EventKind = "by_hand.held"
	KindByHandMissing       EventKind = "by_hand.missing"
	KindByHandImportChanged EventKind = "by_hand.import_changed"
	KindByHandNotTheOrder   EventKind = "by_hand.not_the_order"
	KindByHandTheOrder      EventKind = "by_hand.the_order"
	KindByHandTheOrderLate  EventKind = "by_hand.the_order_late"
	KindByHandDayCorrected  EventKind = "by_hand.day_corrected"
)

// The kinds of a kill: of a scope, and of no one fief.
const (
	KindKillRecorded EventKind = "kill.recorded"
	KindKillStands   EventKind = "kill.stands"
	KindKillCleared  EventKind = "kill.cleared"
)

// EventSubject is what an event is of, the first part of its kind.
type EventSubject string

// The subjects.
const (
	SubjectFief           EventSubject = "fief"
	SubjectFlow           EventSubject = "flow"
	SubjectIntent         EventSubject = "intent"
	SubjectOrder          EventSubject = "order"
	SubjectPlacement      EventSubject = "placement"
	SubjectFill           EventSubject = "fill"
	SubjectBreach         EventSubject = "breach"
	SubjectReconciliation EventSubject = "reconciliation"
	SubjectBrokerEvent    EventSubject = "broker_event"
	SubjectKeptFill       EventSubject = "kept_fill"
	SubjectDirectTrade    EventSubject = "direct_trade"
	SubjectByHand         EventSubject = "by_hand"
	SubjectKill           EventSubject = "kill"
)

// eventSubjects are the kinds of each subject.
func eventSubjects() map[EventSubject][]EventKind {
	return map[EventSubject][]EventKind{
		SubjectFief:           {KindFiefPropose, KindFiefApprove, KindFiefReject, KindFiefWithdraw, KindFiefActivate, KindFiefExpire, KindFiefVoidApproval, KindFiefChangeLease, KindFiefChangeMode, KindFiefChangeSettings, KindFiefChangeRules, KindFiefSuspend, KindFiefReapprove, KindFiefRevoke, KindFiefClose, KindFiefHandOver, KindFiefAgentUpgraded},
		SubjectFlow:           {KindFlowValued},
		SubjectIntent:         {KindIntentRejected, KindIntentReserved, KindIntentAwaitingApproval, KindIntentReleased, KindIntentRouted},
		SubjectOrder:          {KindOrderWorking, KindOrderPartiallyFilled, KindOrderFilled, KindOrderCancelled, KindOrderCommitted, KindOrderReconciled, KindOrderSending, KindOrderCancelRequested, KindOrderCorrected, KindOrderSettledAtBooked, KindOrderSettledByOwner, KindOrderEndedByList},
		SubjectPlacement:      {KindPlacementUnknown},
		SubjectFill:           {KindFillBooked, KindFillOutsideFief, KindFillUnexplained, KindFillUnreadable, KindFillOtherAccount, KindFillUnknownIntent, KindFillInvalidOrder, KindFillFeeNotBookable, KindFillNoTime, KindFillExecutionIDTaken, KindFillOtherFigures},
		SubjectBreach:         {KindBreachPastLimit, KindBreachPastOrder, KindBreachPastReservation, KindBreachFeePastReservation, KindBreachPastLease, KindBreachPastHoldings, KindBreachPastFeeSchedule, KindBreachFeeNotChecked, KindBreachPastFeeRule},
		SubjectReconciliation: {KindReconciliationUnreportedFill, KindReconciliationMissingFill, KindReconciliationUnreportedEnd, KindReconciliationOverbooked, KindReconciliationUnknownOrder, KindReconciliationStillOpen, KindReconciliationOtherTerms, KindReconciliationDuplicateOrder, KindReconciliationMissingUnits, KindReconciliationMissingCash, KindReconciliationOtherUnits, KindReconciliationOtherCash, KindReconciliationDirectOrder},
		SubjectBrokerEvent:    {KindBrokerEventUnreadable, KindBrokerEventRefused},
		SubjectKeptFill:       {KindKeptFillNotTheFiefs, KindKeptFillBookedOutside},
		SubjectDirectTrade:    {KindDirectTradeBooked},
		SubjectByHand:         {KindByHandHeld, KindByHandMissing, KindByHandImportChanged, KindByHandNotTheOrder, KindByHandTheOrder, KindByHandTheOrderLate, KindByHandDayCorrected},
		SubjectKill:           {KindKillRecorded, KindKillStands, KindKillCleared},
	}
}

// Kinds returns every declared kind, in the order of their texts.
func Kinds() []EventKind {
	var out []EventKind
	for _, kinds := range eventSubjects() {
		out = append(out, kinds...)
	}
	slices.Sort(out)
	return out
}

// Subject returns what an event of the kind is of, empty for a kind that isn't declared.
func (k EventKind) Subject() EventSubject {
	for subject, kinds := range eventSubjects() {
		if slices.Contains(kinds, k) {
			return subject
		}
	}
	return ""
}

// Word returns what the kind says of its subject, empty for a kind that isn't declared.
func (k EventKind) Word() string {
	subject := k.Subject()
	if subject == "" {
		return ""
	}
	return strings.TrimPrefix(string(k), string(subject)+".")
}

// OfFief says whether the event is of the fief itself.
func (k EventKind) OfFief() bool { return k.Subject() == SubjectFief }

// OfIntentOrOrder says whether the event is of an intent or of its order, by their states or
// what else happens to one.
func (k EventKind) OfIntentOrOrder() bool {
	s := k.Subject()
	return s == SubjectIntent || s == SubjectOrder
}

// KindOfFiefEvent returns the kind of the event that tells of e, empty for one that isn't known.
func KindOfFiefEvent(e fiefs.Event) EventKind {
	return map[fiefs.Event]EventKind{
		fiefs.EventApprove:        KindFiefApprove,
		fiefs.EventReject:         KindFiefReject,
		fiefs.EventWithdraw:       KindFiefWithdraw,
		fiefs.EventActivate:       KindFiefActivate,
		fiefs.EventExpire:         KindFiefExpire,
		fiefs.EventVoidApproval:   KindFiefVoidApproval,
		fiefs.EventChangeLease:    KindFiefChangeLease,
		fiefs.EventChangeMode:     KindFiefChangeMode,
		fiefs.EventChangeSettings: KindFiefChangeSettings,
		fiefs.EventSuspend:        KindFiefSuspend,
		fiefs.EventReapprove:      KindFiefReapprove,
		fiefs.EventRevoke:         KindFiefRevoke,
		fiefs.EventClose:          KindFiefClose,
		EventChangeRules:          KindFiefChangeRules,
	}[e]
}

// EventKinds returns every kind of event the use cases of the fiefs publish, for whoever
// has to handle each.
func EventKinds() []EventKind {
	others := []EventKind{KindFiefPropose, KindFlowValued, KindFiefAgentUpgraded, KindFiefChangeRules}
	events := fiefs.Events()
	out := make([]EventKind, 0, len(others)+len(events))
	out = append(out, others...)
	for _, e := range events {
		out = append(out, KindOfFiefEvent(e))
	}
	return out
}
