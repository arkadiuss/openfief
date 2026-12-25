package app

import (
	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// EventKinds returns every kind of event the use cases of the budget ledger and the gateway
// publish, for whoever has to handle each.
func EventKinds() []string {
	var out []string
	add := func(prefix string, words ...string) {
		for _, w := range words {
			out = append(out, prefix+"."+w)
		}
	}
	for _, s := range execution.States() {
		// One that no rule has decided on yet is never stored.
		if s != execution.StateSubmitted {
			add("intent", string(s))
		}
	}
	for _, s := range execution.OrderStates() {
		add("order", string(s))
	}
	add("order", "sending", "cancel_requested", "corrected", "settled_at_booked", "settled_by_owner", "ended_by_list")
	add("placement", "unknown")
	for _, w := range Whys() {
		add("fill", string(w))
	}
	add("fill", "booked")
	for _, b := range fiefs.Breaches() {
		add("breach", string(b))
	}
	for _, k := range execution.DifferenceKinds() {
		add("reconciliation", string(k))
	}
	add("broker_event", "unreadable", "refused")
	add("kept_fill", "not_the_fiefs", "booked_outside")
	add("direct_trade", "booked")
	add("kill", "recorded", "stands", "cleared")
	add("fief", "hand_over")
	return out
}
