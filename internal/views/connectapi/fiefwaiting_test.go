package connectapi_test

import (
	"bytes"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// TestWhatWaitsIsSentWhole sends one of each kind, with a fill whose record can't be read and a
// transaction that the import lost: neither has a trade.
func TestWhatWaitsIsSentWhole(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, time.March, 3, 9, 0, 0, 0, time.UTC)
	day, err := kernel.NewDate(2026, time.March, 3)
	if err != nil {
		t.Fatal(err)
	}
	in, one := ledger.Instrument{Symbol: "SYNF"}, kernel.NewQuantity(kernel.NewDecimal(1, 0))
	eur := func(a string) kernel.Money { return money(t, a, "EUR") }
	p := &fiefPorts{waiting: views.FiefWaiting{
		KeptFills: []views.FiefKeptFill{
			{ID: "exec-1", Reason: "no_time", Order: "o-1", OtherAccount: true, Said: &views.FiefSaid{Side: "sell", Instrument: in, Quantity: one, Price: eur("5"), Fee: eur("1")}},
			{ID: "exec-2", AwaitsRepair: true},
		},
		Held: []views.FiefHeldTransaction{
			{ID: "import-1", Reason: "past_limit", Order: "o-2", Trade: &views.FiefTrade{Sale: true, Instrument: in, Quantity: one, Total: eur("7"), Fee: eur("1"), Dated: day}},
			{ID: "import-2", Reason: "lost", Order: "o-2"},
		},
		Changed: []views.FiefChangedTransaction{{
			ID: "import-3", Order: "o-5", Booked: views.FiefTrade{Instrument: in, Quantity: one, Total: eur("7"), Fee: eur("1"), Dated: day},
			Now: []views.FiefTrade{{Sale: true, Instrument: in, Quantity: one, Total: eur("8"), Fee: eur("0"), Dated: day}},
		}},
		Missing:     []views.FiefMissingTransaction{{Order: "o-3", Placed: day, Left: kernel.NewQuantity(kernel.NewDecimal(25, -1))}},
		Unaccounted: []views.FiefOrder{{ID: "o-4", Status: "routed", Unreadable: true, Unaccounted: "forgotten", SettledAt: at}},
		Unwatched:   []views.FiefOrder{{ID: "o-6", Status: "routed", Unreadable: true}},
		Inbox:       []views.FiefInboxItem{{ID: 7, Kind: "fief-limit-unchecked"}, {ID: 8, Kind: "broker-comparison-late", OfAccount: true}},
		More:        true,
		Connected:   true,
	}}
	got, err := fiefClient(t, p, &bytes.Buffer{}).GetFiefWaiting(t.Context(), connect.NewRequest(&viewsv1.GetFiefWaitingRequest{SessionToken: "owner", FiefId: "x"}))
	if err != nil {
		t.Fatal(err)
	}
	pb := func(a string) *viewsv1.Money { return &viewsv1.Money{Amount: a, Currency: "EUR"} }
	pbIn := &viewsv1.Instrument{Symbol: "SYNF"}
	want := &viewsv1.GetFiefWaitingResponse{
		KeptFills: []*viewsv1.FiefKeptFill{
			{
				Id: "exec-1", Reason: viewsv1.FiefKeptFillReason_FIEF_KEPT_FILL_REASON_NO_TIME, OrderId: "o-1", OtherAccount: true,
				Side: viewsv1.TradeSide_TRADE_SIDE_SELL, Instrument: pbIn, Quantity: "1", Price: pb("5"), Fee: pb("1"),
			},
			{Id: "exec-2", AwaitsRepair: true},
		},
		HeldTransactions: []*viewsv1.FiefHeldTransaction{
			{
				Id: "import-1", OrderId: "o-2", Reason: viewsv1.FiefHeldReason_FIEF_HELD_REASON_PAST_LIMIT, Dated: "2026-03-03",
				Side: viewsv1.TradeSide_TRADE_SIDE_SELL, Instrument: pbIn, Quantity: "1", Total: pb("7"), Fee: pb("1"),
			},
			{Id: "import-2", OrderId: "o-2", Reason: viewsv1.FiefHeldReason_FIEF_HELD_REASON_LOST},
		},
		MissingTransactions: []*viewsv1.FiefMissingTransaction{{OrderId: "o-3", PlacedOn: "2026-03-03", QuantityLeft: "2.5"}},
		ChangedTransactions: []*viewsv1.FiefChangedTransaction{{
			Id: "import-3", OrderId: "o-5",
			Booked:   &viewsv1.FiefImportedTrade{Dated: "2026-03-03", Side: viewsv1.TradeSide_TRADE_SIDE_BUY, Instrument: pbIn, Quantity: "1", Total: pb("7"), Fee: pb("1")},
			Imported: []*viewsv1.FiefImportedTrade{{Dated: "2026-03-03", Side: viewsv1.TradeSide_TRADE_SIDE_SELL, Instrument: pbIn, Quantity: "1", Total: pb("8"), Fee: pb("0")}},
		}},
		UnaccountedOrders: []*viewsv1.FiefOrder{{
			Id: "o-4", Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_ROUTED, Unreadable: true,
			Unaccounted: viewsv1.FiefUnaccounted_FIEF_UNACCOUNTED_FORGOTTEN, SettledByOwnerAt: timestamppb.New(at),
		}},
		UnwatchedOrders:   []*viewsv1.FiefOrder{{Id: "o-6", Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_ROUTED, Unreadable: true}},
		TradingConnection: viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_CONNECTED,
		InboxItems:        []*viewsv1.FiefInboxItem{{Id: 7, Kind: "fief-limit-unchecked"}, {Id: 8, Kind: "broker-comparison-late", OfAccount: true}},
		More:              true,
	}
	if diff := cmp.Diff(want, got.Msg, protocmp.Transform()); diff != "" {
		t.Errorf("what waits (-want +got):\n%s", diff)
	}
	p.waiting = views.FiefWaiting{}
	got, err = fiefClient(t, p, &bytes.Buffer{}).GetFiefWaiting(t.Context(), connect.NewRequest(&viewsv1.GetFiefWaitingRequest{SessionToken: "owner", FiefId: "x"}))
	if err != nil {
		t.Fatal(err)
	}
	if none := viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_NONE; got.Msg.GetTradingConnection() != none {
		t.Errorf("without a connection the answer says %v, want %v", got.Msg.GetTradingConnection(), none)
	}
}

// TestAnUnreadableFiefIsSentWithItsKills sends one whose record can't be read, with the kill that may
// be over it, and the disputed price of one that can.
func TestAnUnreadableFiefIsSentWithItsKills(t *testing.T) {
	t.Parallel()
	day, err := kernel.NewDate(2026, time.March, 3)
	if err != nil {
		t.Fatal(err)
	}
	eur := func(a string) kernel.Money { return money(t, a, "EUR") }
	usage := views.FiefUsage{Reserved: eur("0"), Cost: eur("0"), ExitReserve: eur("0"), Shortfall: eur("0"), Total: eur("0"), Left: eur("100")}
	p := &fiefPorts{fiefs: []views.Fief{
		{ID: "damaged", State: "suspended", Unreadable: true, Kills: []views.FiefKill{{Sleeve: "sleeve-1", Unfinished: true, Uncertain: true}}},
		{ID: "disputed", State: "active", Lease: eur("100"), Usage: usage, Disputed: []views.FiefDisputedPrice{{Instrument: ledger.Instrument{Symbol: "SYNF"}, Day: day}}},
	}}
	got, err := fiefClient(t, p, &bytes.Buffer{}).ListFiefs(t.Context(), connect.NewRequest(&viewsv1.ListFiefsRequest{SessionToken: "owner"}))
	if err != nil {
		t.Fatal(err)
	}
	want := &viewsv1.Fief{
		Id: "damaged", State: viewsv1.FiefState_FIEF_STATE_SUSPENDED, Unreadable: true,
		Kills: []*viewsv1.FiefKill{{Scope: viewsv1.FiefKillScope_FIEF_KILL_SCOPE_SLEEVE, Unfinished: true, Uncertain: true}},
	}
	if diff := cmp.Diff(want, got.Msg.GetFiefs()[0], protocmp.Transform()); diff != "" {
		t.Errorf("the damaged fief (-want +got):\n%s", diff)
	}
	prices := []*viewsv1.FiefDisputedPrice{{Instrument: &viewsv1.Instrument{Symbol: "SYNF"}, Date: "2026-03-03"}}
	if diff := cmp.Diff(prices, got.Msg.GetFiefs()[1].GetDisputedPrices(), protocmp.Transform()); diff != "" {
		t.Errorf("the disputed prices (-want +got):\n%s", diff)
	}
}

// TestAFiefsWorthIsSent sends the latest value with the day of its oldest price, and why there is
// none with the instrument it is for.
func TestAFiefsWorthIsSent(t *testing.T) {
	t.Parallel()
	day, err := kernel.NewDate(2026, time.March, 3)
	if err != nil {
		t.Fatal(err)
	}
	eur := func(a string) kernel.Money { return money(t, a, "EUR") }
	usage := views.FiefUsage{Reserved: eur("0"), Cost: eur("0"), ExitReserve: eur("0"), Shortfall: eur("0"), Total: eur("0"), Left: eur("100")}
	latest := &views.FiefLatestValue{FiefValue: views.FiefValue{Value: eur("80"), Peak: eur("100"), Fall: kernel.NewDecimal(20, 0)}, Oldest: day}
	p := &fiefPorts{fiefs: []views.Fief{
		{ID: "old", State: "active", Lease: eur("100"), Usage: usage, Latest: latest},
		{ID: "none", State: "active", Lease: eur("100"), Usage: usage, Unvalued: &views.FiefValueUnknown{Why: "no_price", Instrument: ledger.Instrument{Symbol: "SYNF"}}},
	}}
	got, err := fiefClient(t, p, &bytes.Buffer{}).ListFiefs(t.Context(), connect.NewRequest(&viewsv1.ListFiefsRequest{SessionToken: "owner"}))
	if err != nil {
		t.Fatal(err)
	}
	old, none := got.Msg.GetFiefs()[0], got.Msg.GetFiefs()[1]
	want := &viewsv1.FiefLatestValue{
		Value: &viewsv1.Money{Amount: "80", Currency: "EUR"}, Peak: &viewsv1.Money{Amount: "100", Currency: "EUR"}, FallPercentOfPeak: "20", OldestPriceOn: "2026-03-03",
	}
	if diff := cmp.Diff(want, old.GetLatestValue(), protocmp.Transform()); diff != "" || old.GetValue() != nil || old.GetValueUnknown() != nil {
		t.Errorf("the value by an old price (-want +got):\n%s", diff)
	}
	why := &viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NO_PRICE, Instrument: &viewsv1.Instrument{Symbol: "SYNF"}}
	if diff := cmp.Diff(why, none.GetValueUnknown(), protocmp.Transform()); diff != "" || none.GetLatestValue() != nil {
		t.Errorf("why there is none (-want +got):\n%s", diff)
	}
}
