package answer

// The kinds of attention items about what agent trading needs the owner for
// (attention.TradingKinds, D-281, D-292, D-294). Only the owner's own session is shown
// them.
const (
	KindDirectTrade          = "direct-trade"
	KindOutsideFiefFill      = "fill-outside-fief"
	KindFeesPastReserved     = "fees-past-reserved"
	KindFeesPastRule         = "fees-past-rule"
	KindSaleUnsold           = "sale-unsold"
	KindFiefSuspended        = "fief-suspended"
	KindOrderUnaccounted     = "order-unaccounted"
	KindFillKept             = "fill-kept"
	KindBrokerReportUnbooked = "broker-report-unbooked"
	KindComparisonLate       = "broker-comparison-late"
	KindOrdersUnwatched      = "orders-unwatched"
	KindIntentsStuck         = "intents-stuck"
	KindBrokerDifference     = "broker-difference"
	KindBrokerDifferenceLeft = "broker-difference-left"
	KindKillStands           = "kill-stands"
	KindAgentNotStopped      = "agent-not-stopped"
	KindAgentEventsSetAside  = "agent-events-set-aside"
	KindAgentFailing         = "agent-wakes-failing"
	KindAgentNotWoken        = "agent-not-woken"
	KindOrderNotAsked        = "order-not-asked"
	KindFiefAgentLost        = "fief-agent-lost"
	KindFiefNotStarted       = "fief-not-started"
	KindFiefUnvalued         = "fief-value-unknown"
	KindFiefUnwatched        = "fief-limit-unchecked"
	KindFiefUnjudged         = "fief-days-unjudged"
)

// tradingTitles are the titles of those kinds: each says what happened.
func tradingTitles() map[string]string {
	return map[string]string{
		KindDirectTrade:          "Somebody traded directly at your broker",
		KindOutsideFiefFill:      "An order filled after its fief had ended",
		KindFeesPastReserved:     "An order's fees came to more than was reserved",
		KindFeesPastRule:         "A fee to check against the account's fee rule",
		KindSaleUnsold:           "Your sale for a fief left units unsold",
		KindFiefSuspended:        "A fief is suspended",
		KindOrderUnaccounted:     "Nobody can say what became of an order",
		KindFillKept:             "A fill isn't in the books yet",
		KindBrokerReportUnbooked: "The broker reported something that can't be booked",
		KindComparisonLate:       "An account isn't being compared with the broker",
		KindIntentsStuck:         "An agent's orders are stuck",
		KindOrdersUnwatched:      "Orders are open where OpenFief can't see them",
		KindBrokerDifference:     "The broker and OpenFief's books disagree",
		KindBrokerDifferenceLeft: "A broker's difference that nobody checks any more",
		KindKillStands:           "A kill stands",
		KindAgentNotStopped:      "An agent was told to stop and still runs",
		KindAgentEventsSetAside:  "An agent isn't told of everything any more",
		KindAgentFailing:         "An agent keeps failing",
		KindAgentNotWoken:        "An agent wasn't woken",
		KindOrderNotAsked:        "Orders you weren't asked about",
		KindFiefAgentLost:        "A fief has lost its agent",
		KindFiefNotStarted:       "An approved fief didn't start",
		KindFiefUnvalued:         "A fief's value isn't known",
		KindFiefUnwatched:        "A fief trades with its drawdown limit unchecked",
		KindFiefUnjudged:         "A fall of a fief may have gone unseen",
	}
}
