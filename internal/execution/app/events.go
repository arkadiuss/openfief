package app

import (
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// EventKinds returns every kind of event the use cases of the budget ledger and the gateway
// publish, for whoever has to handle each.
func EventKinds() []fiefsapp.EventKind {
	var out []fiefsapp.EventKind
	for _, s := range execution.States() {
		// One that no rule has decided on yet is never stored.
		if s != execution.StateSubmitted {
			out = append(out, intentKind(s))
		}
	}
	for _, s := range execution.OrderStates() {
		out = append(out, orderKind(s))
	}
	for _, w := range Whys() {
		out = append(out, unbookedKind(w))
	}
	for _, b := range fiefs.Breaches() {
		out = append(out, breachKind(b))
	}
	for _, k := range execution.DifferenceKinds() {
		out = append(out, differenceKind(k))
	}
	return append(out,
		fiefsapp.KindOrderSending, fiefsapp.KindOrderCancelRequested, fiefsapp.KindOrderCorrected,
		fiefsapp.KindOrderSettledAtBooked, fiefsapp.KindOrderSettledByOwner, fiefsapp.KindOrderEndedByList,
		fiefsapp.KindPlacementUnknown, fiefsapp.KindFillBooked,
		fiefsapp.KindBrokerEventUnreadable, fiefsapp.KindBrokerEventRefused,
		fiefsapp.KindKeptFillNotTheFiefs, fiefsapp.KindKeptFillBookedOutside, fiefsapp.KindDirectTradeBooked,
		eventHeld, eventMissing, eventImportChanged, eventNotTheOrder, eventTheOrder, eventLate, eventDayCorrected,
		fiefsapp.KindKillRecorded, fiefsapp.KindKillStands, fiefsapp.KindKillCleared,
		fiefsapp.KindFiefHandOver,
	)
}

// intentKind returns the kind of the event that tells of an intent in the state s, empty for a
// state no intent is stored in. An event of an empty kind has no audit entry, so the change
// that published it fails.
func intentKind(s execution.State) fiefsapp.EventKind {
	return map[execution.State]fiefsapp.EventKind{
		execution.StateRejected:         fiefsapp.KindIntentRejected,
		execution.StateReserved:         fiefsapp.KindIntentReserved,
		execution.StateAwaitingApproval: fiefsapp.KindIntentAwaitingApproval,
		execution.StateReleased:         fiefsapp.KindIntentReleased,
		execution.StateRouted:           fiefsapp.KindIntentRouted,
	}[s]
}

// orderKind is intentKind for an order.
func orderKind(s execution.OrderState) fiefsapp.EventKind {
	return map[execution.OrderState]fiefsapp.EventKind{
		execution.OrderWorking:         fiefsapp.KindOrderWorking,
		execution.OrderPartiallyFilled: fiefsapp.KindOrderPartiallyFilled,
		execution.OrderFilled:          fiefsapp.KindOrderFilled,
		execution.OrderCancelled:       fiefsapp.KindOrderCancelled,
		execution.OrderCommitted:       fiefsapp.KindOrderCommitted,
		execution.OrderReconciled:      fiefsapp.KindOrderReconciled,
	}[s]
}

// unbookedKind is intentKind for a fill no fief took.
func unbookedKind(w Why) fiefsapp.EventKind {
	return map[Why]fiefsapp.EventKind{
		WhyOutsideFief:   fiefsapp.KindFillOutsideFief,
		WhyUnexplained:   fiefsapp.KindFillUnexplained,
		WhyUnreadable:    fiefsapp.KindFillUnreadable,
		WhyOtherAccount:  fiefsapp.KindFillOtherAccount,
		WhyUnknownIntent: fiefsapp.KindFillUnknownIntent,
		WhyInvalidOrder:  fiefsapp.KindFillInvalidOrder,
		WhyFee:           fiefsapp.KindFillFeeNotBookable,
		WhyNoTime:        fiefsapp.KindFillNoTime,
		WhyTaken:         fiefsapp.KindFillExecutionIDTaken,
	}[w]
}

// breachKind is intentKind for a breach.
func breachKind(b fiefs.Breach) fiefsapp.EventKind {
	return map[fiefs.Breach]fiefsapp.EventKind{
		fiefs.BreachPastLimit:          fiefsapp.KindBreachPastLimit,
		fiefs.BreachPastOrder:          fiefsapp.KindBreachPastOrder,
		fiefs.BreachPastReservation:    fiefsapp.KindBreachPastReservation,
		fiefs.BreachFeePastReservation: fiefsapp.KindBreachFeePastReservation,
		fiefs.BreachPastLease:          fiefsapp.KindBreachPastLease,
		fiefs.BreachPastHoldings:       fiefsapp.KindBreachPastHoldings,
		fiefs.BreachPastFeeSchedule:    fiefsapp.KindBreachPastFeeSchedule,
		fiefs.BreachFeeNotChecked:      fiefsapp.KindBreachFeeNotChecked,
		fiefs.BreachPastFeeRule:        fiefsapp.KindBreachPastFeeRule,
	}[b]
}

// differenceKind is intentKind for a difference from what the broker says.
func differenceKind(k execution.DifferenceKind) fiefsapp.EventKind {
	return map[execution.DifferenceKind]fiefsapp.EventKind{
		execution.DiffUnreportedFill: fiefsapp.KindReconciliationUnreportedFill,
		execution.DiffMissingFill:    fiefsapp.KindReconciliationMissingFill,
		execution.DiffUnreportedEnd:  fiefsapp.KindReconciliationUnreportedEnd,
		execution.DiffOverbooked:     fiefsapp.KindReconciliationOverbooked,
		execution.DiffUnknownOrder:   fiefsapp.KindReconciliationUnknownOrder,
		execution.DiffStillOpen:      fiefsapp.KindReconciliationStillOpen,
		execution.DiffOtherTerms:     fiefsapp.KindReconciliationOtherTerms,
		execution.DiffDuplicateOrder: fiefsapp.KindReconciliationDuplicateOrder,
		execution.DiffMissingUnits:   fiefsapp.KindReconciliationMissingUnits,
		execution.DiffMissingCash:    fiefsapp.KindReconciliationMissingCash,
		execution.DiffOtherUnits:     fiefsapp.KindReconciliationOtherUnits,
		execution.DiffOtherCash:      fiefsapp.KindReconciliationOtherCash,
		execution.DiffDirectOrder:    fiefsapp.KindReconciliationDirectOrder,
	}[k]
}

// OnlyTells says whether an event of the kind changes nothing and only tells somebody: that a
// kill stands, which "kill.recorded" stored, or what the owner has to look at of an order they
// place by hand.
func OnlyTells(kind fiefsapp.EventKind) bool {
	return kind == fiefsapp.KindKillStands || kind == eventHeld || kind == eventMissing || kind == eventImportChanged
}

// ownersAnswer says whether e, an event of the intent p as it is now, is the owner's answer to
// an intent of the agent's: the approval that its routing was decided on, whatever the rules
// then made of it, or a change in the owner's session that left it with no order. The agent is
// woken for one (D-260).
func ownersAnswer(p *Placed, e *fiefsapp.Event) bool {
	if p.Intent.Origin != execution.OriginAgent {
		return false
	}
	return (e.Approval != "" && p.Approval == e.Approval) || (e.Session != "" && p.Order == nil)
}
