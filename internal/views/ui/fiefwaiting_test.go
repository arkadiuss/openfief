package ui

import (
	"cmp"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/reflect/protoreflect"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const nothingWaits = "Nothing waits for you."

// part returns the section id of the page, with its apostrophes as they are read.
func part(t *testing.T, body, id string) string {
	t.Helper()
	_, from, ok := strings.Cut(body, `<section class="card" id="`+id+`"`)
	if !ok {
		t.Fatalf("the page has no section %s", id)
	}
	out, _, _ := strings.Cut(from, "</section>")
	return strings.ReplaceAll(out, "&#39;", "'")
}

func wantIn(t *testing.T, where string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(where, want) {
			t.Errorf("no %q in:\n%s", want, where)
		}
	}
}

// TestAFiefsPageSaysWhatWaitsForTheOwner opens a fief with kept fills, an order nobody can account
// for and a kill that isn't finished, and one in manual mode with held transactions. Each is said
// where the owner looks for it, nothing says that nothing waits, and no text of a broker or an
// agent is unescaped.
func TestAFiefsPageSaysWhatWaitsForTheOwner(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fiefs.useFiefs()
	rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/"+suspendedFiefID, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	waiting := part(t, rec.Body.String(), "waiting")
	wantIn(t, waiting,
		"It goes on only when you approve it again.", "A kill over it isn't finished: OpenFief still goes on with it",
		"Prices that two sources disagree on", "until you acknowledge the difference", "2026-03-04",
		"Unaccounted for", "The broker never answered when it was sent", "until you settle it", "intent-lost",
		"Not booked", "The broker gave no time for it. Its report names another account than this fief's. It waits for you to say", "no time given", "11,00 EUR", "intent-&lt;b&gt;",
		"Side not given, 4 of an instrument not given at", "It waits for OpenFief's records to be repaired", "approved again, handed over or closed",
		`title="character U&#43;202E"`, `title="character U&#43;200B"`,
	)
	wantNoBody(t, rec, nothingWaits, "\u202e", "\u200b", "intent-<b>", "<form method=\"post\" action=\"/fiefs")
	orders := part(t, rec.Body.String(), "orders")
	wantIn(t, orders, "Unaccounted for", "Settled by you", "on your word that it filled no further than was booked by then")
	for _, lie := range []string{"On its way", "Booked", "Its fills are in the ledger."} {
		if strings.Contains(orders, lie) {
			t.Errorf("an order nobody can account for, or one settled by hand, is said to be %q", lie)
		}
	}

	rec = h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/"+manualFiefID, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantIn(t, part(t, rec.Body.String(), "waiting"),
		"It has fewer units than the order", "9,80 EUR", "2026-03-04", "A transaction the import doesn't have now", "Orders without a transaction", "2026-03-03", "No transaction for 6 of its units.",
		"Changed since", "50,00 EUR", "The import says now:", "51,00 EUR", "Gone from the import", "60,00 EUR", "The import has it more than once now:", "There are more than this page shows.",
	)
	wantIn(t, part(t, rec.Body.String(), "terms"), "OpenFief doesn't compare this account with a broker.")
	wantIn(t, part(t, rec.Body.String(), "orders"), "Placed by hand", "Cancelled by you")
	wantNoBody(t, rec, nothingWaits)
}

// TestNothingWaitsOnlyWhenTheCoreSaidSo takes away each thing that may wait in turn: the page says
// that nothing does only with all of them gone and every part read.
func TestNothingWaitsOnlyWhenTheCoreSaidSo(t *testing.T) {
	t.Parallel()
	fails := codeErr(connect.CodeInternal, nil)
	for name, tt := range map[string]struct {
		change func(*fakeFiefs, *viewsv1.Fief)
		says   string
	}{
		"nothing": {func(*fakeFiefs, *viewsv1.Fief) {}, nothingWaits},
		"a kept fill": {func(f *fakeFiefs, _ *viewsv1.Fief) {
			f.waits[manualFiefID] = &viewsv1.GetFiefWaitingResponse{KeptFills: []*viewsv1.FiefKeptFill{{Id: "exec-9"}}}
		}, "A fill whose record can't be read"},
		"a held transaction": {func(f *fakeFiefs, _ *viewsv1.Fief) {
			f.waits[manualFiefID] = &viewsv1.GetFiefWaitingResponse{HeldTransactions: []*viewsv1.FiefHeldTransaction{{Id: "import-9"}}}
		}, "Is it the order?"},
		"a missing transaction": {func(f *fakeFiefs, _ *viewsv1.Fief) {
			f.waits[manualFiefID] = &viewsv1.GetFiefWaitingResponse{MissingTransactions: []*viewsv1.FiefMissingTransaction{{OrderId: "intent-9"}}}
		}, "Orders without a transaction"},
		"a booked transaction that changed": {func(f *fakeFiefs, _ *viewsv1.Fief) {
			f.waits[manualFiefID] = &viewsv1.GetFiefWaitingResponse{ChangedTransactions: []*viewsv1.FiefChangedTransaction{{OrderId: "intent-9", Booked: boughtFor("50.00")}}}
		}, "The import doesn't have this transaction any more."},
		"an order nobody can account for": {func(f *fakeFiefs, _ *viewsv1.Fief) {
			f.waits[manualFiefID] = &viewsv1.GetFiefWaitingResponse{UnaccountedOrders: []*viewsv1.FiefOrder{{Id: "intent-9", Unreadable: true, Unaccounted: viewsv1.FiefUnaccounted_FIEF_UNACCOUNTED_FORGOTTEN}}}
		}, "An order whose record can't be read"},
		"a kill": {func(_ *fakeFiefs, f *viewsv1.Fief) {
			f.Kills = []*viewsv1.FiefKill{{Scope: viewsv1.FiefKillScope_FIEF_KILL_SCOPE_EVERYTHING}}
		}, "A kill over it stands until you clear it."},
		"an order that waits": {func(f *fakeFiefs, _ *viewsv1.Fief) {
			f.orders[manualFiefID] = activeOrders()[:1]
		}, "Waits for you"},
		"an order nobody watches": {func(f *fakeFiefs, _ *viewsv1.Fief) {
			f.waits[manualFiefID] = &viewsv1.GetFiefWaitingResponse{UnwatchedOrders: []*viewsv1.FiefOrder{{Id: "intent-9", Unreadable: true}}}
		}, "Cancel it at the broker, or start OpenFief with trading switched on again."},
		"a disputed price": {func(_ *fakeFiefs, f *viewsv1.Fief) {
			f.DisputedPrices = []*viewsv1.FiefDisputedPrice{{Instrument: madeUpFund("SYNF", ""), Date: "2026-03-04"}}
		}, "Prices that two sources disagree on"},
		"prices nobody looked at": {func(_ *fakeFiefs, f *viewsv1.Fief) {
			f.Holdings = []*viewsv1.FiefHolding{{Instrument: madeUpFund("SYNF", ""), Quantity: "1"}}
			f.LatestValue, f.ValueUnknown = nil, &viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NOT_VALUED}
		}, "can't say whether the price of a holding waits for you"},
		"an open item of the Inbox about its account": {func(f *fakeFiefs, _ *viewsv1.Fief) {
			f.waits[manualFiefID] = &viewsv1.GetFiefWaitingResponse{InboxItems: []*viewsv1.FiefInboxItem{{Id: 8, Kind: "broker-difference", OfAccount: true}}}
		}, `<h3>Something about this fief's account waits in the Inbox</h3>
<ul class="bullets"><li><a href="/inbox#item-8">`},
		"an open item of the Inbox": {func(f *fakeFiefs, _ *viewsv1.Fief) {
			f.waits[manualFiefID] = &viewsv1.GetFiefWaitingResponse{InboxItems: []*viewsv1.FiefInboxItem{{Id: 7, Kind: "fief-limit-unchecked"}}}
		}, `<a href="/inbox#item-7">A fief trades with its drawdown limit unchecked</a>`},
		"a revoked fief's holdings": {func(_ *fakeFiefs, f *viewsv1.Fief) {
			f.State = viewsv1.FiefState_FIEF_STATE_REVOKED
			f.Holdings = []*viewsv1.FiefHolding{{Instrument: madeUpFund("SYNF", ""), Quantity: "1"}}
		}, "What it holds is yours once each of its orders is done and booked. Revoking sells nothing."},
		"a record nobody can read": {func(_ *fakeFiefs, f *viewsv1.Fief) { f.Unreadable = true }, "can't say all that waits for you"},
		"a core that doesn't say it trades": {func(f *fakeFiefs, _ *viewsv1.Fief) {
			f.waits[manualFiefID] = &viewsv1.GetFiefWaitingResponse{}
			f.older = true
		}, "This core is too old to say"},
		"its approval":              {func(_ *fakeFiefs, f *viewsv1.Fief) { f.State = viewsv1.FiefState_FIEF_STATE_SUSPENDED }, "It goes on only when you approve it again."},
		"a part that fails":         {func(f *fakeFiefs, _ *viewsv1.Fief) { f.waitsErr = fails }, "The core didn't say just now"},
		"orders that fail":          {func(f *fakeFiefs, _ *viewsv1.Fief) { f.ordersErr = fails }, "The core didn't give the orders that wait for you just now."},
		"a core that can't say yet": {func(f *fakeFiefs, _ *viewsv1.Fief) { f.waitsErr = codeErr(connect.CodeUnimplemented, nil) }, "This core is too old to say"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			h.fiefs.useFiefs()
			delete(h.fiefs.waits, manualFiefID)
			tt.change(h.fiefs, h.fiefs.fiefs[len(h.fiefs.fiefs)-1])
			if w := h.fiefs.waits[manualFiefID]; w != nil && !h.fiefs.older {
				w.TradingConnection = viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_CONNECTED
			}
			rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/"+manualFiefID, ""), ownerSession))
			wantStatus(t, rec, http.StatusOK)
			waiting := part(t, rec.Body.String(), "waiting")
			wantIn(t, waiting, tt.says)
			if strings.Contains(waiting, nothingWaits) != (name == "nothing") {
				t.Errorf("the page says that nothing waits:\n%s", waiting)
			}
		})
	}
}

// saysNothing reports whether the page of f would say that nothing waits.
func saysNothing(f *viewsv1.Fief, got *viewsv1.GetFiefWaitingResponse, orders *fiefList[fiefOrderRow]) bool {
	waits := waitsOf(got)
	return asksOf(f, &waits, orders).Nothing
}

// TestNoAnswerButAnEmptyOneIsNothing sets each field of the core's answer in turn, whatever a later
// core adds to it included: the page may say that nothing waits only for a connection and the owner's
// own open sales.
func TestNoAnswerButAnEmptyOneIsNothing(t *testing.T) {
	t.Parallel()
	active, none := &viewsv1.Fief{State: viewsv1.FiefState_FIEF_STATE_ACTIVE, LatestValue: &viewsv1.FiefLatestValue{}}, &fiefList[fiefOrderRow]{}
	if !saysNothing(active, quietWaits(), none) {
		t.Fatal("something waits of an active fief with an empty answer")
	}
	answers := map[string]*viewsv1.GetFiefWaitingResponse{"no connection said": {}, "a connection of a later core": {TradingConnection: 99}, "a field of a later core": quietWaits()}
	answers["a field of a later core"].ProtoReflect().SetUnknown(protoreflect.RawFields{0xf8, 0x06, 1}) // field 111, true
	fields := quietWaits().ProtoReflect().Descriptor().Fields()
	for i := range fields.Len() {
		field, got := fields.Get(i), quietWaits()
		switch m := got.ProtoReflect(); {
		case field.Name() == "trading_connection", field.Name() == "own_sales": // a sale the owner ordered waits for nobody
			continue
		case field.IsList():
			m.Mutable(field).List().AppendMutable()
		default: // it panics for a field that isn't a bool, which this test has to learn then
			m.Set(field, protoreflect.ValueOfBool(true))
		}
		answers[string(field.Name())] = got
	}
	for name, got := range answers {
		if saysNothing(active, got, none) {
			t.Errorf("nothing waits with %s", name)
		}
	}
	for name, orders := range map[string]*fiefList[fiefOrderRow]{"unread": {Unread: true}, "later": {Later: true}, "next": {Next: "x"}, "one": {Rows: make([]fiefOrderRow, 1)}} {
		if saysNothing(active, quietWaits(), orders) {
			t.Errorf("nothing waits with the orders %s", name)
		}
	}
}

// TestAFiefWithAFieldOfALaterCoreMayHaveSomethingThatWaits gives a fief that nothing waits of a field
// that this UI doesn't know.
func TestAFiefWithAFieldOfALaterCoreMayHaveSomethingThatWaits(t *testing.T) {
	t.Parallel()
	f := &viewsv1.Fief{State: viewsv1.FiefState_FIEF_STATE_ACTIVE, LatestValue: &viewsv1.FiefLatestValue{}}
	if !saysNothing(f, quietWaits(), &fiefList[fiefOrderRow]{}) {
		t.Fatal("something waits of the fief without the field")
	}
	f.ProtoReflect().SetUnknown(protowire.AppendVarint(protowire.AppendTag(nil, 9999, protowire.VarintType), 1))
	if saysNothing(f, quietWaits(), &fiefList[fiefOrderRow]{}) {
		t.Error("nothing waits of a fief with a field that this UI doesn't know")
	}
}

// TestWhichFiefsMayHaveNothingThatWaits gives each state, with one of a later core, of a fief that
// can be read and of one that can't.
func TestWhichFiefsMayHaveNothingThatWaits(t *testing.T) {
	t.Parallel()
	quiet := map[viewsv1.FiefState]bool{
		viewsv1.FiefState_FIEF_STATE_APPROVED: true, viewsv1.FiefState_FIEF_STATE_ACTIVE: true, viewsv1.FiefState_FIEF_STATE_REVOKED: true, viewsv1.FiefState_FIEF_STATE_CLOSED: true,
	}
	said := map[string]bool{}
	states := append(slices.Collect(maps.Keys(viewsv1.FiefState_name)), 99)
	for _, n := range states {
		state := viewsv1.FiefState(n)
		if got := saysNothing(&viewsv1.Fief{State: state, LatestValue: &viewsv1.FiefLatestValue{}}, quietWaits(), &fiefList[fiefOrderRow]{}); got != quiet[state] {
			t.Errorf("%v: nothing waits is %t", state, got)
		}
		damaged := &viewsv1.Fief{State: state, Unreadable: true}
		if saysNothing(damaged, quietWaits(), &fiefList[fiefOrderRow]{}) {
			t.Errorf("%v and unreadable: nothing waits", state)
		}
		said[fiefNeeds(damaged)] = true
	}
	if want := len(states) - 1; len(said) != want { // the unspecified one and the later one are said alike
		t.Errorf("the states of an unreadable fief are said in %d ways, want %d", len(said), want)
	}
}

// TestAFiefWithoutAValueWaits gives an open fief no value for each reason there is, one of a later
// core and none: its limit goes unchecked, so the page never says that nothing waits.
func TestAFiefWithoutAValueWaits(t *testing.T) {
	t.Parallel()
	unknown := map[string]*viewsv1.FiefValueUnknown{"none said": nil, "a later core's": {Reason: 99}}
	for n, name := range viewsv1.FiefValueUnknownReason_name {
		unknown[name] = &viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason(n)}
	}
	for name, why := range unknown {
		for _, state := range []viewsv1.FiefState{viewsv1.FiefState_FIEF_STATE_ACTIVE, viewsv1.FiefState_FIEF_STATE_SUSPENDED} {
			f := &viewsv1.Fief{State: state, ValueUnknown: why}
			if saysNothing(f, quietWaits(), &fiefList[fiefOrderRow]{}) || !strings.Contains(valueNeeds(f), "value isn't known") {
				t.Errorf("%s, %v: the page says %q and may say that nothing waits", name, state, valueNeeds(f))
			}
		}
	}
	for name, f := range map[string]*viewsv1.Fief{
		"by the latest prices": {State: viewsv1.FiefState_FIEF_STATE_ACTIVE, LatestValue: &viewsv1.FiefLatestValue{}},
		"of an older core":     {State: viewsv1.FiefState_FIEF_STATE_ACTIVE, Value: &viewsv1.FiefValue{}},
		"of one that is over":  {State: viewsv1.FiefState_FIEF_STATE_CLOSED},
	} {
		if got := valueNeeds(f); got != "" {
			t.Errorf("a value %s: %q", name, got)
		}
	}
}

// TestAKillIsSaidByWhatTheCoreCanDo checks the words of a kill: the core goes on with one that isn't
// finished only where it has a connection, and one it can't match to the fief is said to be that.
func TestAKillIsSaidByWhatTheCoreCanDo(t *testing.T) {
	t.Parallel()
	const goesOn, uncertain = "OpenFief still goes on with it", "may be over it"
	connected, none := viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_CONNECTED, viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_NONE
	for name, tt := range map[string]struct {
		kills      []*viewsv1.FiefKill
		connection viewsv1.FiefTradingConnection
		want, lack string
	}{
		"goes on":              {[]*viewsv1.FiefKill{{Unfinished: true}}, connected, goesOn, uncertain},
		"without a connection": {[]*viewsv1.FiefKill{{Unfinished: true}}, none, "stays open until you cancel it there", goesOn},
		"not said":             {[]*viewsv1.FiefKill{{Unfinished: true}}, 0, "orders may be open at the broker", goesOn},
		"finished":             {[]*viewsv1.FiefKill{{}}, none, "A kill over it stands until you clear it.", "finished"},
		"uncertain":            {[]*viewsv1.FiefKill{{Unfinished: true, Uncertain: true}}, connected, uncertain, goesOn},
		"one of each":          {[]*viewsv1.FiefKill{{}, {Uncertain: true}}, connected, "A kill over it stands until you clear it. A kill of an agent or a sleeve may be over it.", goesOn},
	} {
		if got := killNeeds(&viewsv1.Fief{Kills: tt.kills}, tt.connection); !strings.Contains(got, tt.want) || strings.Contains(got, tt.lack) {
			t.Errorf("%s: %q, want %q and not %q", name, got, tt.want, tt.lack)
		}
	}
}

// TestEveryReasonHasItsOwnWords checks that each reason of the contract has words that no other
// has, the one for a reason this UI doesn't know included.
func TestEveryReasonHasItsOwnWords(t *testing.T) {
	t.Parallel()
	for of, tt := range map[string]struct {
		names map[int32]string
		words func(int32) string
	}{
		"kept fills":         {viewsv1.FiefKeptFillReason_name, func(n int32) string { return keptWords(viewsv1.FiefKeptFillReason(n)) }},
		"held transactions":  {viewsv1.FiefHeldReason_name, func(n int32) string { return heldWords(viewsv1.FiefHeldReason(n)) }},
		"unaccounted orders": {viewsv1.FiefUnaccounted_name, func(n int32) string { return unaccountedWords(viewsv1.FiefUnaccounted(n)) }},
		"unknown values": {viewsv1.FiefValueUnknownReason_name, func(n int32) string {
			w := whyUnknown(&viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason(n)})
			return w.Before + w.After
		}},
	} {
		seen := map[string]string{}
		for n, name := range tt.names {
			got := tt.words(n)
			if other := seen[got]; got == "" || other != "" {
				t.Errorf("%s: %s and %s are both %q", of, name, other, got)
			}
			seen[got] = name
		}
	}
}

// TestWhatTheOwnersWordEnded checks which orders read as ended by the owner's word.
func TestWhatTheOwnersWordEnded(t *testing.T) {
	t.Parallel()
	committed := viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_COMMITTED
	fills := []*viewsv1.FiefFill{{Id: "fill-1", Quantity: "1"}}
	for name, tt := range map[string]struct {
		order *viewsv1.FiefOrder
		want  string
	}{
		"booked":                          {&viewsv1.FiefOrder{Status: committed, Fills: fills}, "Booked"},
		"settled":                         {&viewsv1.FiefOrder{Status: committed, Fills: fills, SettledByOwnerAt: fiefTime(1)}, "Settled by you"},
		"settled, and lost again":         {&viewsv1.FiefOrder{Status: committed, SettledByOwnerAt: fiefTime(1), Unaccounted: 1}, "Unaccounted for"},
		"by hand, filled":                 {&viewsv1.FiefOrder{Status: committed, ByHand: true, Fills: fills}, "Booked"},
		"by hand, without a fill":         {&viewsv1.FiefOrder{Status: committed, ByHand: true}, "Cancelled by you"},
		"cancelled at a broker":           {&viewsv1.FiefOrder{Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_CANCELLED}, "Cancelled"},
		"by hand, partly filled":          {&viewsv1.FiefOrder{Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_PARTIALLY_FILLED, ByHand: true, Fills: fills}, "Partly filled"},
		"by hand, placed":                 {&viewsv1.FiefOrder{Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_ROUTED, ByHand: true}, "Placed by hand"},
		"lost, as this UI doesn't know":   {&viewsv1.FiefOrder{Status: committed, Unaccounted: 99}, "Unaccounted for"},
		"at a broker and never confirmed": {&viewsv1.FiefOrder{Status: viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_ROUTED}, "On its way"},
	} {
		if got := orderWord(tt.order).Label; got != tt.want {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
	}
}

// TestWhatAFiefIsWorthInWords checks the value on the page and on the list: by the latest prices
// with the day of the oldest, apart from the strict one, or why there is none.
func TestWhatAFiefIsWorthInWords(t *testing.T) {
	t.Parallel()
	latest := func(day string) *viewsv1.FiefLatestValue {
		return &viewsv1.FiefLatestValue{Value: eur("80.00"), Peak: eur("100.00"), FallPercentOfPeak: "20", OldestPriceOn: day}
	}
	strict := &viewsv1.FiefValue{Value: eur("80.00"), Peak: eur("100.00"), FallPercentOfPeak: "20"}
	const checked, old, unchecked = "The drawdown limit is checked by this value.", "so this value doesn't raise the peak", "its drawdown limit isn't checked"
	for name, tt := range map[string]struct {
		fief       *viewsv1.Fief
		want, lack []string
	}{
		"prices of today":     {&viewsv1.Fief{Value: strict, LatestValue: latest("2026-03-05")}, []string{"80,00 EUR", "the oldest from 2026-03-05.", checked}, []string{old, unchecked}},
		"an old price":        {&viewsv1.Fief{LatestValue: latest("2026-01-05")}, []string{"80,00 EUR", "100,00 EUR", "the oldest from 2026-01-05.", checked, old}, []string{unchecked}},
		"cash alone":          {&viewsv1.Fief{Value: strict, LatestValue: latest("")}, []string{"It holds only cash.", checked}, []string{old, "the oldest"}},
		"an older core":       {&viewsv1.Fief{Value: strict}, []string{"80,00 EUR"}, []string{checked, unchecked}},
		"no value and why":    {&viewsv1.Fief{ValueUnknown: &viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_PRICE_DISPUTED, Instrument: madeUpFund("SYN\u202e", "")}}, []string{"Not known: two sources disagree on the price of", "U&#43;202E", unchecked}, []string{checked, "\u202e"}},
		"no price":            {&viewsv1.Fief{ValueUnknown: &viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NO_PRICE, Instrument: madeUpFund("SYN", "")}}, []string{"Not known: no price of", "is stored"}, []string{"recent"}},
		"the trading off":     {&viewsv1.Fief{ValueUnknown: &viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NOT_VALUED}}, []string{"this core values no fief while its trading is off.", unchecked}, []string{checked}},
		"suspended":           {&viewsv1.Fief{State: viewsv1.FiefState_FIEF_STATE_SUSPENDED, Value: strict, LatestValue: latest("2026-03-05")}, []string{"The drawdown limit is checked again once the fief is active."}, []string{checked, unchecked}},
		"suspended, no value": {&viewsv1.Fief{State: viewsv1.FiefState_FIEF_STATE_SUSPENDED, ValueUnknown: &viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NOT_VALUED}}, []string{"Not known"}, []string{checked, unchecked}},
		"no value, no word":   {&viewsv1.Fief{}, []string{"Not valued yet"}, []string{checked, unchecked}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			tt.fief.Id, tt.fief.State = "fief-1", cmp.Or(tt.fief.GetState(), viewsv1.FiefState_FIEF_STATE_ACTIVE)
			h.fiefs.fiefs = []*viewsv1.Fief{tt.fief}
			rec := h.serve(t, withSession(request(http.MethodGet, fiefsPath+"/fief-1", ""), ownerSession))
			wantStatus(t, rec, http.StatusOK)
			budget := part(t, rec.Body.String(), "budget")
			wantIn(t, budget, tt.want...)
			for _, lack := range tt.lack {
				if strings.Contains(budget, lack) {
					t.Errorf("the page says %q:\n%s", lack, budget)
				}
			}
		})
	}
}
