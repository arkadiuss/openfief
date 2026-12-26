package ui

import (
	"net/http"
	"strings"
	"testing"

	"connectrpc.com/connect"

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
		"It goes on only when you approve it again.", "A kill over it isn't finished",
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
		"It has fewer units than the order", "9,80 EUR", "2026-03-04", "A transaction the import doesn't have now", "Orders without a transaction", "2026-03-03",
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
		"prices of today":   {&viewsv1.Fief{Value: strict, LatestValue: latest("2026-03-05")}, []string{"80,00 EUR", "the oldest from 2026-03-05.", checked}, []string{old, unchecked}},
		"an old price":      {&viewsv1.Fief{LatestValue: latest("2026-01-05")}, []string{"80,00 EUR", "100,00 EUR", "the oldest from 2026-01-05.", checked, old}, []string{unchecked}},
		"cash alone":        {&viewsv1.Fief{Value: strict, LatestValue: latest("")}, []string{"It holds only cash.", checked}, []string{old, "the oldest"}},
		"an older core":     {&viewsv1.Fief{Value: strict}, []string{"80,00 EUR"}, []string{checked, unchecked}},
		"no value and why":  {&viewsv1.Fief{ValueUnknown: &viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_PRICE_DISPUTED, Instrument: madeUpFund("SYN\u202e", "")}}, []string{"Not known: two sources disagree on the price of", "U&#43;202E", unchecked}, []string{checked, "\u202e"}},
		"the trading off":   {&viewsv1.Fief{ValueUnknown: &viewsv1.FiefValueUnknown{Reason: viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NOT_VALUED}}, []string{"this core values no fief while its trading is off.", unchecked}, []string{checked}},
		"no value, no word": {&viewsv1.Fief{}, []string{"Not valued yet"}, []string{checked, unchecked}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			tt.fief.Id, tt.fief.State = "fief-1", viewsv1.FiefState_FIEF_STATE_ACTIVE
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
