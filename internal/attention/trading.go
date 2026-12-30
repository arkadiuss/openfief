package attention

import (
	"slices"
	"strings"
)

// The kinds of what agent trading needs the owner for. Their checks are
// app.TradingChecks. They are strings rather than Kinds, since GroupOf names only those
// that aren't decisions.
// Each is the owner's alone (OwnerOnly).
const (
	// KindDirectTrade is a trade or an open order on an account kept for agents
	// that OpenFief didn't send: the owner's or an intruder's (D-281). It stands
	// for good. Subject: the account and the broker's order, or the day for those over
	// what one day has items for.
	KindDirectTrade = "direct-trade"
	// KindOutsideFiefFill is an order that filled after its fief was closed or
	// handed over, so the fill is the account's, outside any fief (D-247). It
	// stands for good. Subject: the account and the intent.
	KindOutsideFiefFill = "fill-outside-fief"
	// KindFeesPastReserved is an order of a fief whose fees came to more than was reserved
	// for it, though the fee schedule explains each, as when a broker charges its minimum on
	// each part (D-247). The fief isn't suspended for it. It stands for good. Subject: the
	// account and the intent.
	KindFeesPastReserved = "fees-past-reserved"
	// KindFeesPastRule is an order of a fief on an account without a trading connection, whose
	// fee the owner's fee rule doesn't explain (D-291). The fief isn't suspended for it: the
	// rule is likely off. It stands for good. Subject: the account and the intent.
	KindFeesPastRule = "fees-past-rule"
	// KindSaleUnsold is a sale the owner ordered themselves, to get a fief out of its holdings,
	// that ended with its trading session and left units unsold (D-266, D-306). It stands for
	// good. Subject: the account and the intent.
	KindSaleUnsold = "sale-unsold"
	// KindFiefSuspended is a fief that is suspended (D-239), unless a kill that
	// stands is why (KindKillStands). It clears once the fief is active again or
	// revoked. Subject: the account and the fief.
	KindFiefSuspended = "fief-suspended"
	// KindOrderUnaccounted is an order nobody can say the end of, whose money stays
	// reserved (D-279, D-292). It clears once the broker says it or the owner
	// settles the order. Subject: the account and the intent.
	KindOrderUnaccounted = "order-unaccounted"
	// KindFillKept is a fill the ledger can't book as it stands and keeps (D-294).
	// It clears once the fill is booked or the owner answers for it. Subject: the
	// account and the fill's execution ID.
	KindFillKept = "fill-kept"
	// KindBrokerReportUnbooked is what the broker reported that can't be booked and
	// that no fief can answer for: an event that can't be read, or a fill of an
	// order nobody knows. Subject: the account and what the report named.
	KindBrokerReportUnbooked = "broker-report-unbooked"
	// KindComparisonLate is an account that wasn't compared with the broker for
	// longer than a comparison is good for, so its fiefs take no new order (D-248,
	// D-286). It clears with the next comparison that is completed. Subject: the
	// account.
	KindComparisonLate = "broker-comparison-late"
	// KindOrdersUnwatched is orders that may still be open at the broker of an account the
	// core has no trading connection to, because trading is switched off or the connection
	// is gone: nobody books their fills or cancels them. It clears once the core has the
	// connection again or the orders are over. Subject: the account.
	KindOrdersUnwatched = "orders-unwatched"
	// KindIntentsStuck is an agent's intents that nothing can route or end, since their fief's
	// rules can't be read. It clears once they are read again or no intent waits. Subject:
	// the account and the fief.
	KindIntentsStuck = "intents-stuck"
	// KindBrokerDifference is a difference between the broker's figures and the
	// ledger that lasted long enough to count (D-247, D-281), in an account that is
	// compared. It clears once a comparison doesn't find it. Subject: the account and what differs.
	KindBrokerDifference = "broker-difference"
	// KindBrokerDifferenceLeft is such a difference in an account that nobody compares any
	// more, as its last fief is over and its connection gone, so no comparison can clear it.
	// The owner resolves it. Subject: the account and what differs.
	KindBrokerDifferenceLeft = "broker-difference-left"
	// KindKillStands is a kill the owner hasn't cleared (D-275). Subject: its scope.
	KindKillStands = "kill-stands"
	// KindAgentNotStopped is an agent that still runs some minutes after it was told
	// to stop. It clears once its wake has ended. Subject: the fief.
	KindAgentNotStopped = "agent-not-stopped"
	// KindAgentEventsSetAside is what an agent isn't told of any more, since its
	// wakes kept failing with it (D-260). It stands for good. Subject: the fief.
	KindAgentEventsSetAside = "agent-events-set-aside"
	// KindAgentFailing is an agent that failed in its last wakes, three in a row unless
	// the install says otherwise. It clears once a wake is done. Subject: the fief.
	KindAgentFailing = "agent-wakes-failing"
	// KindAgentNotWoken is an active fief whose planned wake is long overdue: no agent of
	// it was reached, whatever kept it, its own records included when they can't be read. It clears once one is, or agents are switched
	// off. Subject: the fief.
	KindAgentNotWoken = "agent-not-woken"
	// KindFiefAgentLost is an approved or active fief whose agent's plugin was uninstalled or
	// installed again, so that no agent holds it any more. It clears once the owner approved
	// the fief for the agent there is, or the fief is neither. Subject: the account and the
	// fief.
	KindFiefAgentLost = "fief-agent-lost"
	// KindFiefNotStarted is a fief that the owner approved and that isn't active some minutes
	// later, or was closed because it never was (D-239). It clears once the fief is active or
	// proposed again; that it was closed stays so, and the owner resolves it. Subject: the
	// account and the fief.
	KindFiefNotStarted = "fief-not-started"
	// KindFiefUnvalued is a fief whose value around a flow of cash isn't known, so its
	// peak isn't and its drawdown limit can't be measured (D-272). It clears once the
	// flow has its value. Subject: the account and the fief.
	KindFiefUnvalued = "fief-value-unknown"
	// KindFiefUnwatched is a fief that trades while its drawdown limit can't be checked, as
	// its value now isn't known or its check fails (D-246). It clears once the limit is
	// checked again. Subject: the account and the fief.
	KindFiefUnwatched = "fief-limit-unchecked"
	// KindFiefUnjudged is a past day, with those that follow it, on which a fief had no value,
	// so that a fall then was never judged. It clears once the days have their values.
	// Subject: the account, the fief and the first of the days.
	KindFiefUnjudged = "fief-days-unjudged"
)

// TradingKinds returns every kind of what agent trading needs the owner for.
func TradingKinds() []Kind {
	return []Kind{
		KindDirectTrade, KindOutsideFiefFill, KindFeesPastReserved, KindFeesPastRule, KindSaleUnsold, KindFiefSuspended, KindOrderUnaccounted, KindFillKept,
		KindBrokerReportUnbooked, KindComparisonLate, KindOrdersUnwatched, KindIntentsStuck, KindBrokerDifference, KindBrokerDifferenceLeft, KindKillStands,
		KindAgentNotStopped, KindAgentEventsSetAside, KindAgentFailing,
		KindAgentNotWoken, KindFiefAgentLost, KindFiefNotStarted, KindFiefUnvalued, KindFiefUnwatched, KindFiefUnjudged, KindOrderNotAsked,
	}
}

// tradingEvent says whether k is a kind of something that happened and stays so: no
// check clears its item, so the owner resolves it.
func tradingEvent(k Kind) bool {
	return k == KindDirectTrade || k == KindOutsideFiefFill || k == KindFeesPastReserved || k == KindFeesPastRule || k == KindSaleUnsold || k == KindBrokerReportUnbooked || k == KindAgentEventsSetAside || k == KindBrokerDifferenceLeft ||
		k == KindFiefNotStarted
}

// Named is the fief that an item of agent trading is about, or the intent of one that names an
// order of a fief.
type Named struct{ Fief, Intent string }

// NamedBy returns which fief or order the subject of an item of kind k names. It is neither for an
// item of a whole account or the broker's side of it, of a kill, whose scope may be over many
// fiefs, or of a fill, which the subject doesn't name the fief of.
func NamedBy(k Kind, subject string) Named {
	_, name, _ := strings.Cut(subject, "/")
	switch string(k) {
	case KindAgentNotStopped, KindAgentEventsSetAside, KindAgentFailing, KindAgentNotWoken, KindOrderNotAsked:
		return Named{Fief: subject}
	case KindFiefSuspended, KindIntentsStuck, KindFiefAgentLost, KindFiefNotStarted, KindFiefUnvalued, KindFiefUnwatched:
		return Named{Fief: name}
	case KindFiefUnjudged:
		fief, _, _ := strings.Cut(name, "/")
		return Named{Fief: fief}
	case KindOutsideFiefFill, KindFeesPastReserved, KindFeesPastRule, KindSaleUnsold, KindOrderUnaccounted:
		return Named{Intent: name}
	}
	return Named{}
}

// tradingAccount returns the account an item of a trading kind is tied to, empty for
// a kill, for what an agent's wakes need and orders the owner wasn't asked about, whose
// subject is the fief, and for any other kind.
func tradingAccount(k Kind, subject string) string {
	noAccount := []Kind{KindKillStands, KindAgentNotStopped, KindAgentEventsSetAside, KindAgentFailing, KindAgentNotWoken, KindOrderNotAsked}
	if slices.Contains(noAccount, k) || !slices.Contains(TradingKinds(), k) {
		return ""
	}
	account, _, _ := strings.Cut(subject, "/")
	return account
}
