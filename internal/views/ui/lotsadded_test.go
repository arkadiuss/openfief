package ui

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const (
	lotsTab     = "/accounts/" + accountID + "?tab=lots"
	manyLots    = "/accounts/" + accountID + "/bond-lots/many"
	dots        = `<span class="dots" aria-hidden="true"><i></i><i></i><i></i></span>`
	beingValued = dots + `Being valued</span> <span class="muted">within a minute</span>`
	valuedNow   = "being valued now, which usually takes under a minute."
	markedRow   = `<tr class="row-new">`
)

// postLots posts form to path as the owner.
func (h *harness) postLots(t *testing.T, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	return h.serve(t, withSession(formPost(path, form), ownerSession))
}

// wantGoesTo checks that rec sends the browser to want.
func wantGoesTo(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	if got := rec.Header().Get("Location"); rec.Code != http.StatusSeeOther || got != want {
		t.Errorf("status %d to %q, want 303 to %q", rec.Code, got, want)
	}
}

// syntheticLot is an open lot of n bonds of series, bought on day.
func syntheticLot(series, n, day string) *viewsv1.Lot {
	return &viewsv1.Lot{Instrument: &viewsv1.Instrument{Isin: "PL" + series + "000", Symbol: series}, Opened: day, Quantity: n, Cost: pln(n + "00.00")}
}

// oneLot is the form of 40 EDO0536 bonds bought on 2026-05-04, with then.
func oneLot(series, then string) url.Values {
	return url.Values{
		"series": {series}, "quantity": {"40"}, "purchase_date": {"2026-05-04"}, "purchase": {"cash"},
		"first_rate": {""}, "margin": {""}, "fee": {""}, "then": {then},
	}
}

// TestLotsInARow checks D-315: after a lot is added the form stays open for the
// next one with the same purchase date, and says what was added from the ledger
// and that it is being valued; adding one to finish shows it over the open lots,
// with an empty form.
func TestLotsInARow(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	const at = "/accounts/" + accountID + "/bond-lots"
	wantGoesTo(t, h.postLots(t, at, oneLot("EDO0536", "another")), "/accounts/"+accountID+"?added=EDO0536_2026-05-04&next=1&tab=lots#bond-lot-title")
	wantGoesTo(t, h.postLots(t, at, oneLot("EDO0536", "finish")), "/accounts/"+accountID+"?added=EDO0536_2026-05-04&tab=lots#lots-title")
	wantGoesTo(t, h.postLots(t, at, oneLot("TOS0729", "finish")), "/accounts/"+accountID+"?had=TOS0729_2026-05-04&tab=lots#lots-title")
	wantStatus(t, h.postLots(t, at, oneLot("EDO0536", "again")), http.StatusBadRequest)

	h.read.locked(func() { h.read.lots = []*viewsv1.Lot{syntheticLot("EDO0536", "40", "2026-05-04")} })
	const added = `Added <span class="mono">EDO0536</span>: 40 bonds bought on 2026-05-04. It is ` + valuedNow
	wantBody(t, h.ownersPage(t, lotsTab+"&added=EDO0536_2026-05-04&next=1"), `<h2 id="bond-lot-title">Add the next lot</h2>`,
		`name="purchase_date" value="2026-05-04"`, `name="series" value="" autofocus`, added, markedRow, beingValued,
		`value="another">Add and enter another</button>`, `value="finish">Add and finish</button>`)
	wantBody(t, h.ownersPage(t, lotsTab+"&added=EDO0536_2026-05-04"), `<h2 id="bond-lot-title">Add bond lot</h2>`, `name="purchase_date" value=""`, added, beingValued)
	wantBody(t, h.ownersPage(t, lotsTab+"&changed=EDO0536_2026-05-04"), `Changed <span class="mono">EDO0536</span>: 40 bonds`, markedRow)
	had := h.ownersPage(t, lotsTab+"&had=EDO0536_2026-05-04")
	wantBody(t, had, `You already have <span class="mono">EDO0536</span>: 40 bonds bought on 2026-05-04.`)
	wantNoBody(t, had, markedRow)
}

// TestLotsAddedSaysOnlyWhatIsSo checks that the notice names no lot the ledger
// doesn't have, whatever the address says, nor to someone who can't add one,
// and doesn't say that a valued lot is being valued.
func TestLotsAddedSaysOnlyWhatIsSo(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	wantNoBody(t, h.ownersPage(t, lotsTab+"&added=EDO0536_2026-05-04&next=1"), "Added <span", "Add the next lot", "Being valued")
	h.read.locked(func() { h.read.lots = []*viewsv1.Lot{syntheticLot("EDO0536", "40", "2026-05-04")} })
	viewer := h.serve(t, withSession(request(http.MethodGet, lotsTab+"&added=EDO0536_2026-05-04&next=1", ""), readSession))
	wantBody(t, viewer, beingValued)
	wantNoBody(t, viewer, "Added <span", markedRow, "Add the next lot", "Many lots at once")
	h.read.locked(func() { h.read.settled = "2026-06-01" })
	valued := h.ownersPage(t, lotsTab+"&added=EDO0536_2026-05-04")
	wantBody(t, valued, "bought on 2026-05-04.</p>", markedRow)
	wantNoBody(t, valued, "Being valued", valuedNow)
}

// lacksReading is EDO0536's missing inflation reading for March 2026.
func lacksReading(loading bool) *viewsv1.MissingInput {
	return &viewsv1.MissingInput{
		Instrument: syntheticLot("EDO0536", "1", "2026-05-04").GetInstrument(), Date: "2026-05-04", Reason: "index_reading", Index: "cpi", Month: "2026-03", Loading: loading,
	}
}

// TestLotWaitsForAReading checks what the page says of a lot whose value waits
// for an index reading: that the next sync brings it and there is nothing to do
// only while the connector is loading and its next sync is known.
func TestLotWaitsForAReading(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	h.read.locked(func() {
		h.read.lots = []*viewsv1.Lot{syntheticLot("EDO0536", "40", "2026-05-04"), syntheticLot("EDO0536", "2", "2026-05-05")}
		h.read.settled, h.read.missing = "2026-05-03", []*viewsv1.MissingInput{lacksReading(true)}
	})
	const (
		pill  = dots + `Waits for a reading</span>`
		needs = "EDO0536 needs the inflation reading for March 2026 to be valued."
		later = ` <span class="muted">after the next sync</span>`
	)
	unknown := h.ownersPage(t, lotsTab+"&added=EDO0536_2026-05-04")
	wantBody(t, unknown, pill+later, needs+" The connector brings it with its next sync.</p>")
	wantNoBody(t, unknown, "Nothing to do", "Being valued", valuedNow)
	if n := strings.Count(unknown.Body.String(), needs); n != 1 {
		t.Errorf("the page says %d times what EDO0536 needs, want once", n)
	}
	next := time.Now().Add(time.Hour).UTC()
	sync := &viewsv1.SyncStatus{ConnectorInstance: "ibkr-main", NextSyncAt: next.Format(time.RFC3339)}
	h.read.locked(func() { h.read.syncs = []*viewsv1.SyncStatus{sync} })
	wantBody(t, h.ownersPage(t, lotsTab), needs+" The connector brings it with its next sync, by "+when(next)+". Nothing to do.</p>")
	h.read.locked(func() { h.read.missing = []*viewsv1.MissingInput{lacksReading(false)} })
	waiting := h.ownersPage(t, lotsTab)
	wantBody(t, waiting, pill, needs+" OpenFief values it once the reading is in.</p>")
	wantNoBody(t, waiting, later, "Nothing to do")
}

// TestNextSync checks that the page names the next sync only when nothing
// speaks against it.
func TestNextSync(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, time.December, 31, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		statuses []*viewsv1.SyncStatus
		want     string
	}{
		{"known", []*viewsv1.SyncStatus{{ConnectorInstance: "bonds", NextSyncAt: "2026-12-31T18:40:00Z"}, {ConnectorInstance: "other"}}, "2026-12-31 18:40 UTC"},
		{"the first of two", []*viewsv1.SyncStatus{{ConnectorInstance: "flex", NextSyncAt: "2026-12-31T19:40:00Z"}, {ConnectorInstance: "bonds", NextSyncAt: "2026-12-31T18:40:00Z"}}, "2026-12-31 18:40 UTC"},
		{"overdue, as when stopped", []*viewsv1.SyncStatus{{ConnectorInstance: "bonds", NextSyncAt: "2026-12-31T11:59:00Z"}}, ""},
		{"failing", []*viewsv1.SyncStatus{{ConnectorInstance: "bonds", NextSyncAt: "2026-12-31T18:40:00Z", Failures: 1}}, ""},
		{"not planned", []*viewsv1.SyncStatus{{ConnectorInstance: "bonds"}}, ""},
		{"no status", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := nextSync([]string{"bonds", "flex"}, tt.statuses, now); got != tt.want {
				t.Errorf("nextSync = %q, want %q", got, tt.want)
			}
		})
	}
}

// readBonds is a line the core read as a lot of n bonds.
func readBonds(number int32, series, n, day string) *ingestv1.BondLotLine {
	return &ingestv1.BondLotLine{Number: number, Text: series + " " + n + " " + day, CostPln: n + "00", Lot: &ingestv1.BondLot{Series: series, Quantity: n, PurchaseDate: day}}
}

// changedBonds is a line that changes a lot of 40 bonds.
func changedBonds(number int32, series, n, day string) *ingestv1.BondLotLine {
	l := readBonds(number, series, n, day)
	l.EnteredQuantity, l.Changes = "40", true
	return l
}

// answers has the core read every list as lines.
func (f *fakeBondLots) answers(lines ...*ingestv1.BondLotLine) {
	f.locked(func() { f.lines = lines })
}

// TestManyLotsAtOnce checks that a list is shown as a table and not booked until
// the owner confirms it, and then goes to the core as it was (D-315), and that
// the page says afterwards what was added and changed.
func TestManyLotsAtOnce(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	same, exchanged := readBonds(3, "COI1130", "20", "2026-11-02"), readBonds(2, "EDO0636", "25", "2026-06-02")
	same.EnteredQuantity, exchanged.Lot.Purchase, exchanged.CostPln = "20", ingestv1.BondPurchase_BOND_PURCHASE_EXCHANGE, "2497.5"
	h.bondLots.answers(readBonds(1, "EDO0536", "40", "2026-05-04"), exchanged, same, changedBonds(4, "EDO0736", "15", "2026-07-01"))
	const list = "EDO0536 40 2026-05-04\nand more"
	wantBody(t, h.ownersPage(t, lotsTab), `<h2 id="many-lots-title">Many lots at once</h2>`, "You see the lots as a table and confirm before anything is booked.", `open <span lang="pl">Moje obligacje</span>, choose <span lang="pl">Emisja</span>, select the whole table and paste it here.`, "Check these lots</button>")
	rec := h.postLots(t, manyLots, url.Values{"lots": {list}})
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `<h2 id="many-lots-title">Check these lots</h2>`,
		"2 lots are new and 1 changes a lot you have. Nothing is booked yet: compare the table with your purchase history, then add them.",
		`<td>EDO0536</td><td class="num">40</td><td><span class="mono">2026-05-04</span></td><td>for cash</td><td class="num">4 000 PLN</td>`, "Ready</span>",
		`<td>by exchange</td><td class="num">2 497,5 PLN</td>`, "Nothing changes for this lot.",
		"with 40 bonds. Adding it changes that lot to 15 bonds. Remove the line to keep 40.", "Add 2 lots and change 1</button>", list+"</textarea>", "Change the lines")
	if many := h.bondLots.booked(); len(many) != 0 {
		t.Fatalf("a list only shown was booked: %v", many)
	}
	rec = h.postLots(t, manyLots, url.Values{"lots": {list}, "confirm": {"1"}, "replaces": {enteredLot("EDO0736", "2026-07-01")}})
	wantGoesTo(t, rec, "/accounts/"+accountID+"?added=EDO0536_2026-05-04.EDO0636_2026-06-02&changed=EDO0736_2026-07-01&had=COI1130_2026-11-02&tab=lots#lots-title")
	want := []*ingestv1.AddBondLotsRequest{{Origin: "https://ui.example.com", SessionToken: ownerSession, AccountId: accountID, Text: list, Replace: true, Replaces: []string{enteredLot("EDO0736", "2026-07-01")}}}
	if diff := cmp.Diff(want, h.bondLots.booked(), protocmp.Transform()); diff != "" {
		t.Errorf("handed to the core (-want +got):\n%s", diff)
	}
	h.read.locked(func() {
		h.read.lots = []*viewsv1.Lot{syntheticLot("EDO0536", "40", "2026-05-04"), syntheticLot("EDO0636", "25", "2026-06-02"), syntheticLot("EDO0736", "15", "2026-07-01")}
	})
	for query, says := range map[string]string{
		"added=EDO0536_2026-05-04.EDO0636_2026-06-02&changed=EDO0736_2026-07-01": "Added 2 lots and changed 1. They are " + valuedNow,
		"added=EDO0536_2026-05-04.EDO0636_2026-06-02":                            "Added 2 lots. They are " + valuedNow,
		"changed=EDO0536_2026-05-04.EDO0736_2026-07-01":                          "Changed 2 lots. They are " + valuedNow,
		"added=EDO0536_2026-05-04&changed=EDO0736_2026-07-01":                    "Added 1 lot and changed 1. They are " + valuedNow,
	} {
		wantBody(t, h.ownersPage(t, lotsTab+"&"+query), says)
	}
}

// TestManyLotsCounts checks what the page says and offers for the lists that
// add or change nothing, and in the singular.
func TestManyLotsCounts(t *testing.T) {
	t.Parallel()
	same := readBonds(1, "EDO0536", "40", "2026-05-04")
	same.EnteredQuantity = "40"
	cost := changedBonds(1, "EDO0536", "40", "2026-05-04")
	tests := []struct {
		name    string
		line    *ingestv1.BondLotLine
		says    []string
		confirm bool
	}{
		{"one new", readBonds(1, "EDO0536", "40", "2026-05-04"), []string{"1 lot is new. Nothing is booked yet", "then add it.", "Add 1 lot</button>"}, true},
		{"one changed", changedBonds(1, "EDO0536", "1", "2026-05-04"), []string{"1 lot changes a lot you have. Nothing", "then change it.", "changes that lot to 1 bond.", "Change 1 lot</button>"}, true},
		{"one at another cost", cost, []string{"with as many bonds at another cost. Adding it changes that lot's cost to this one. Remove the line to keep it."}, true},
		{"nothing new", same, []string{"You already have every lot in the list, so there is nothing to add.", "Change the lines"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := bondHarness(t)
			h.bondLots.answers(tt.line)
			rec := h.postLots(t, manyLots, url.Values{"lots": {tt.line.GetText()}})
			wantBody(t, rec, tt.says...)
			if got := strings.Contains(rec.Body.String(), `name="confirm"`); got != tt.confirm {
				t.Errorf("the page offers to book: %t, want %t", got, tt.confirm)
			}
		})
	}
}

// TestPastedLots checks how the page shows a table copied from the bond service:
// what was worked out and from what, what a table doesn't say, the lines that add
// no lot and those left out, and the owner's own terms the list would replace,
// which the button confirms.
func TestPastedLots(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	held, order := readBonds(2, "EDO0333", "2", "2023-03-17"), readBonds(3, "EDO0536", "3", "2026-05-13")
	held.MaturityDate, order.Ordered = "2033-03-17", true
	skipped := &ingestv1.BondLotLine{Number: 4, Text: "DOR1028 / 41", Skipped: "Not paid yet <b>"}
	h.bondLots.answers(held, order, skipped)
	h.bondLots.locked(func() {
		h.bondLots.leftOut = []*ingestv1.LeftOutLine{{Number: 1, Text: "Konto <b>"}}
		h.bondLots.terms = []string{"You entered the terms of EDO0536 yourself."}
		h.bondLots.replaces = []string{"terms EDO0536"}
	})
	form := url.Values{"lots": {"a pasted table"}}
	rec := h.postLots(t, manyLots, form)
	wantStatus(t, rec, http.StatusOK)
	const cash, ordered = "each lot is read as bought for cash at 100 PLN a bond.", "OpenFief doesn't take off what you redeemed since."
	const days = "The table may show a series you bought on several days as one row with one date."
	wantBody(t, rec, "2 lots are new. Nothing is booked yet", `worked out from the maturity date <span class="mono">2033-03-17</span>`, "the day of the order</span>", cash, days, ordered,
		`Skipped</span><br><span class="muted">Not paid yet &lt;b&gt;</span>`, "1 other line names no bonds and was left out</summary>", "<li>Line 1: Konto &lt;b&gt;</li>",
		"You entered the terms of EDO0536 yourself.</p><p>To keep yours,", `name="replaces" value="terms EDO0536"`, "Add 2 lots, replace my terms</button>")

	held.Lot.Purchase = ingestv1.BondPurchase_BOND_PURCHASE_EXCHANGE
	h.bondLots.answers(held)
	h.bondLots.locked(func() { h.bondLots.leftOut, h.bondLots.terms, h.bondLots.replaces = nil, nil, nil })
	rec = h.postLots(t, manyLots, form)
	wantBody(t, rec, days)
	wantNoBody(t, rec, cash, ordered, `name="replaces"`, "left out", "Replaces your terms")
	h.bondLots.answers(skipped)
	rec = h.postLots(t, manyLots, form)
	wantBody(t, rec, "No line of the list adds a lot, so there is nothing to add.", "Change the lines")
	wantNoBody(t, rec, `name="confirm"`, days)
}

// TestManyLotsWithAWrongLine checks that a list with wrong lines names them and
// says why, and offers the list again and nothing to confirm.
func TestManyLotsWithAWrongLine(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	future := readBonds(4, "EDO0136", "20", "2035-01-10")
	future.Problem, future.CostPln = "The purchase date is in the future.", ""
	unread := &ingestv1.BondLotLine{Number: 3, Text: "EDO0536 <b>", Problem: "This line can't be read."}
	form := url.Values{"lots": {"EDO0536 40 2026-05-04\n\nEDO0536 <b>\nEDO0136 20 2035-01-10"}}
	h.bondLots.answers(readBonds(1, "EDO0536", "40", "2026-05-04"), unread, future)
	rec := h.postLots(t, manyLots, form)
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, "2 lines need a fix</span>", "1 line is ready and 2 need a fix. Nothing is booked yet.", "Correct lines 3 and 4 in the box and check again.",
		`<td class="mono">3</td><td colspan="5" class="mono">EDO0536 &lt;b&gt;</td>`, "This line can&#39;t be read.</span>",
		`<td>EDO0136</td><td class="num">20</td><td><span class="mono">2035-01-10</span></td><td>for cash</td><td class="num"></td>`, `class="primary">Check again</button>`)
	wantNoBody(t, rec, `name="confirm"`, "Change the lines")
	h.bondLots.answers(unread)
	wantBody(t, h.postLots(t, manyLots, form), "<p>1 line needs a fix. Nothing is booked yet.</p><p>Correct line 3 in the box and check again.</p>")
}

// TestChangedLotsAreConfirmed checks that a lot entered before is changed only
// once the owner confirms it: the list's button carries what the table showed,
// and the core refuses anything else, after which the table is there again.
func TestChangedLotsAreConfirmed(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	was, is := enteredLot("EDO0536", "2026-05-03"), enteredLot("EDO0536", "2026-05-04")
	h.bondLots.answers(changedBonds(1, "EDO0536", "9", "2026-05-04"))
	h.bondLots.locked(func() { h.bondLots.entered, h.bondLots.replaces = true, []string{is} })
	list := url.Values{"lots": {"EDO0536 9 2026-05-04"}, "confirm": {"1"}, "replaces": {was}}
	rec := h.postLots(t, manyLots, list)
	wantStatus(t, rec, http.StatusConflict)
	wantBody(t, rec, errEntered.Error(), "Changes a lot</span>", `<input type="hidden" name="replaces" value="`+is+`">`, "Change 1 lot</button>")
	wantNoBody(t, rec, was)
	list.Set("replaces", is)
	wantGoesTo(t, h.postLots(t, manyLots, list), "/accounts/"+accountID+"?changed=EDO0536_2026-05-04&tab=lots#lots-title")
}

// TestAConfirmationCoversOnlyItsLot checks the tick on the form of one lot: it
// isn't required, so that the owner may change the date instead, it counts only
// for the lot it was shown for, and only when ticked, and another lot is asked
// about anew.
func TestAConfirmationCoversOnlyItsLot(t *testing.T) {
	t.Parallel()
	const at, unticked = "/accounts/" + accountID + "/bond-lots", `name="replace" value="1">Replace what I entered before`
	h := bondHarness(t)
	h.bondLots.locked(func() { h.bondLots.entered = true })
	first, second := enteredLot("EDO0536", "2026-05-04"), enteredLot("EDO0536", "2026-05-05")
	one := oneLot("EDO0536", "finish")
	rec := h.postLots(t, at, one)
	wantStatus(t, rec, http.StatusConflict)
	wantBody(t, rec, errEntered.Error(), `name="replaces" value="`+first+`"`, unticked, `name="quantity" value="40"`)

	one["replaces"] = []string{first}
	wantStatus(t, h.postLots(t, at, one), http.StatusConflict) // not ticked
	one.Set("replace", "1")
	one.Set("purchase_date", "2026-05-05")
	rec = h.postLots(t, at, one)
	wantStatus(t, rec, http.StatusConflict)
	wantBody(t, rec, `name="replaces" value="`+second+`"`, unticked)
	wantNoBody(t, rec, first)
	one.Set("purchase_date", "2026-05-04")
	one.Set("series", "EDO0636") // refused for another reason, so the tick stays for its lot
	wantBody(t, h.postLots(t, at, one), `name="replaces" value="`+first+`"`, `name="replace" value="1" checked>`)
	one.Set("series", "EDO0536")
	wantGoesTo(t, h.postLots(t, at, one), "/accounts/"+accountID+"?changed=EDO0536_2026-05-04&tab=lots#lots-title")
}

// TestManyLotsStayOutOfTheAddress checks that the address after a longer list
// names no lot, only how many there are, and that the page says the same of
// them then, while an address with fewer is none of ours and says nothing.
func TestManyLotsStayOutOfTheAddress(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	lines := make([]*ingestv1.BondLotLine, 200)
	for i := range lines {
		lines[i] = readBonds(int32(i+1), "EDO0536", "40", "2026-05-04")
	}
	lines[0] = changedBonds(1, "EDO0736", "15", "2026-07-01")
	h.bondLots.answers(lines...)
	wantGoesTo(t, h.postLots(t, manyLots, url.Values{"lots": {"a list"}, "confirm": {"1"}}), "/accounts/"+accountID+"?added=199&changed=1&tab=lots#lots-title")
	h.bondLots.answers(lines[:6]...)
	wantGoesTo(t, h.postLots(t, manyLots, url.Values{"lots": {"a list"}, "confirm": {"1"}}), "/accounts/"+accountID+"?added=5&changed=1&tab=lots#lots-title")

	h.read.locked(func() { h.read.lots = []*viewsv1.Lot{syntheticLot("EDO0536", "40", "2026-05-04")} })
	for query, says := range map[string]string{
		"added=199&changed=1": "Added 199 lots and changed 1. They are " + valuedNow,
		"changed=200":         "Changed 200 lots. They are " + valuedNow,
		"had=6":               "You already have these 6 lots.</p>",
	} {
		wantBody(t, h.ownersPage(t, lotsTab+"&"+query), says)
	}
	wantNoBody(t, h.ownersPage(t, lotsTab+"&added=5"), "Added 5")
	h.read.locked(func() { h.read.settled = "2026-06-01" })
	wantBody(t, h.ownersPage(t, lotsTab+"&added=6"), "Added 6 lots.</p>")
}

// TestManyLotsRefusals checks that a viewer and a malformed form never reach the
// core, and that what the core refuses, or a connector that is down, shows the
// table or the list again with the reason.
func TestManyLotsRefusals(t *testing.T) {
	t.Parallel()
	h := bondHarness(t)
	list := url.Values{"lots": {"down"}, "confirm": {"1"}}
	wantStatus(t, h.serve(t, withSession(formPost(manyLots, list), readSession)), http.StatusForbidden)
	wantStatus(t, h.postLots(t, manyLots, url.Values{"confirm": {"1"}}), http.StatusBadRequest)
	h.bondLots.answers(readBonds(1, "EDO0536", "40", "2026-05-04"))
	rec := h.postLots(t, manyLots, list)
	wantStatus(t, rec, http.StatusServiceUnavailable)
	wantBody(t, rec, "No lot was added: the account&#39;s connector can&#39;t be reached now. Try again in a moment.", "Ready</span>", "Add 1 lot</button>")
	rec = h.postLots(t, manyLots, url.Values{"lots": {""}})
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, errNoLots.Error())
}
