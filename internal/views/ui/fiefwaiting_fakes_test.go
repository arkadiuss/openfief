package ui

import (
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// boughtOrder is a buy of quantity made-up bonds in the status.
func boughtOrder(id, quantity string, status viewsv1.FiefOrderStatus) *viewsv1.FiefOrder {
	return &viewsv1.FiefOrder{
		Id: id, Status: status, SubmittedAt: fiefTime(60), Side: viewsv1.TradeSide_TRADE_SIDE_BUY, Instrument: madeUpFund("SYNB", "Synthetic Bonds"),
		Quantity: quantity, LimitPrice: eur("10.00"), ThesisVersion: 1, Decision: &viewsv1.FiefDecision{Allowed: true}, FilledQuantity: "0",
	}
}

// suspendedOrders are one that nobody can account for and one the owner settled on their word.
func suspendedOrders() []*viewsv1.FiefOrder {
	lost := boughtOrder("intent-lost", "7", viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_ROUTED)
	lost.Unaccounted = viewsv1.FiefUnaccounted_FIEF_UNACCOUNTED_NO_ANSWER
	settled := boughtOrder("intent-settled", "8", viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_COMMITTED)
	settled.SettledByOwnerAt = fiefTime(77)
	return []*viewsv1.FiefOrder{lost, settled}
}

// quietWaits is the answer of a core that trades on the account, and has nothing that waits.
func quietWaits() *viewsv1.GetFiefWaitingResponse {
	return &viewsv1.GetFiefWaitingResponse{TradingConnection: viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_CONNECTED}
}

// suspendedWaits are the first of these, and two kept fills: one for the owner to answer, whose
// report said little, and one that waits for a repair.
func suspendedWaits() *viewsv1.GetFiefWaitingResponse {
	return &viewsv1.GetFiefWaitingResponse{
		KeptFills: []*viewsv1.FiefKeptFill{
			{
				Id: "exec\u202e-1", Reason: viewsv1.FiefKeptFillReason_FIEF_KEPT_FILL_REASON_NO_TIME, OrderId: "intent-<b>", OtherAccount: true,
				Side: viewsv1.TradeSide_TRADE_SIDE_SELL, Instrument: madeUpFund("SYNB\u200b", ""), Quantity: "3", Price: eur("11.00"), Fee: eur("0.50"),
			},
			{Id: "exec-2", Reason: viewsv1.FiefKeptFillReason_FIEF_KEPT_FILL_REASON_UNREADABLE, AwaitsRepair: true, Quantity: "4", Price: eur("12.00"), Fee: eur("0.50"), FilledAt: fiefTime(75)},
		},
		UnaccountedOrders: suspendedOrders()[:1],
		InboxItems:        []*viewsv1.FiefInboxItem{{Id: 41, Kind: "fief-suspended"}, {Id: 42, Kind: "broker-comparison-late", OfAccount: true}},
		TradingConnection: viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_CONNECTED,
	}
}

// manualFief is one whose orders the owner places by hand, with a price too old to raise its peak.
func manualFief() *viewsv1.Fief {
	return &viewsv1.Fief{
		Id: manualFiefID, State: viewsv1.FiefState_FIEF_STATE_ACTIVE, StateSince: fiefTime(5), AgentId: "agent-lake", SleeveId: "sleeve-offensive",
		SleeveName: "Offensive", AccountId: "by-hand", AccountName: "By hand", Mode: viewsv1.FiefMode_FIEF_MODE_MANUAL, Lease: eur("400.00"), Usage: noUsage("400.00"),
		LatestValue: &viewsv1.FiefLatestValue{Value: eur("390.00"), Peak: eur("400.00"), FallPercentOfPeak: "2.5", OldestPriceOn: "2026-02-02"},
		Gains:       viewsv1.FiefGains_FIEF_GAINS_SWEEP, DrawdownLimitPercentOfPeak: "20", Thesis: madeUpThesis("A made-up thesis traded by hand."),
	}
}

// manualOrders are one that has no transaction and one the owner cancelled.
func manualOrders() []*viewsv1.FiefOrder {
	placed := boughtOrder("intent-placed", "2", viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_ROUTED)
	gone := boughtOrder("intent-gone", "1", viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_COMMITTED)
	placed.ByHand, gone.ByHand = true, true
	return []*viewsv1.FiefOrder{placed, gone}
}

// manualWaits are two held transactions, one of which the import lost, an order without one, and
// booked ones that the import changed, lost and has twice.
func manualWaits() *viewsv1.GetFiefWaitingResponse {
	return &viewsv1.GetFiefWaitingResponse{
		HeldTransactions: []*viewsv1.FiefHeldTransaction{
			{
				Id: "import-1", OrderId: "intent-placed", Reason: viewsv1.FiefHeldReason_FIEF_HELD_REASON_PART, Dated: "2026-03-04", Side: viewsv1.TradeSide_TRADE_SIDE_BUY,
				Instrument: madeUpFund("SYNB", "Synthetic Bonds"), Quantity: "1", Total: eur("9.80"), Fee: eur("0.10"),
			},
			{Id: "import-2", OrderId: "intent-placed", Reason: viewsv1.FiefHeldReason_FIEF_HELD_REASON_OTHER_DAY},
		},
		TradingConnection:   viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_NONE,
		MissingTransactions: []*viewsv1.FiefMissingTransaction{{OrderId: "intent-placed", PlacedOn: "2026-03-03", QuantityLeft: "6"}},
		ChangedTransactions: []*viewsv1.FiefChangedTransaction{
			{Id: "import-3", OrderId: "intent-changed", Booked: boughtFor("50.00"), Imported: []*viewsv1.FiefImportedTrade{boughtFor("51.00")}},
			{Id: "import-4", OrderId: "intent\u202e-gone", Booked: boughtFor("60.00")},
			{Id: "import-5", OrderId: "intent-twice", Booked: boughtFor("70.00"), Imported: []*viewsv1.FiefImportedTrade{boughtFor("70.00"), boughtFor("70.00")}},
		},
		More: true,
	}
}

// boughtFor is an imported buy of five made-up bonds for the total.
func boughtFor(total string) *viewsv1.FiefImportedTrade {
	return &viewsv1.FiefImportedTrade{
		Dated: "2026-03-03", Side: viewsv1.TradeSide_TRADE_SIDE_BUY, Instrument: madeUpFund("SYNB", "Synthetic Bonds"), Quantity: "5", Total: eur(total), Fee: eur("0.20"),
	}
}
