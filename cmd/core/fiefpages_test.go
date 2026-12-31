package main

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/portfolio"
	"github.com/arkadiuss/openfief/internal/thesis"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// fiefNames are the accounts, sleeves and theses that the fixture's fiefs name.
type fiefNames struct{ noThesis bool }

func (fiefNames) Accounts(context.Context) ([]ledger.Account, error) {
	return []ledger.Account{{ID: "account-1", Name: "Agents"}}, nil
}

func (fiefNames) Sleeves(context.Context) ([]portfolio.Sleeve, error) {
	return []portfolio.Sleeve{{ID: "sleeve-1", Name: "Satellite"}}, nil
}

func (n fiefNames) Get(context.Context, string) (thesis.Thesis, error) {
	if n.noThesis {
		return thesis.Thesis{}, thesis.ErrNotFound
	}
	return thesis.Thesis{ID: fiefThesis, Versions: []thesis.Version{
		{Number: 1, Draft: thesis.Draft{Statement: "It grows."}},
		{Number: 2, Draft: thesis.Draft{Statement: "It still grows.", Horizon: thesis.HorizonLongTerm}},
	}}, nil
}

// Items has the Inbox empty.
func (fiefNames) Items(context.Context, attentiondomain.Kind) ([]attentiondomain.Item, error) {
	return nil, nil
}

// pages returns the owner's pages over the fixture's database.
func (f *ledgerFixture) pages() *fiefPages {
	db := joined(f.pool)
	return &fiefPages{
		fiefs: fiefspg.New(db), intents: executionpg.New(db), theses: fiefNames{}, accounts: fiefNames{}, sleeves: fiefNames{}, inbox: fiefNames{},
		closes: pricedCloses{prices: pricesOf{}}, today: valuationpg.TodayIn(time.UTC, time.Now), log: slog.New(slog.DiscardHandler),
		connections: tradingConnections{{account: "account-1"}, {account: "account-2"}},
	}
}

// later moves the fixture's clock on by a minute.
func (f *ledgerFixture) later() { f.at = f.at.Add(time.Minute) }

// everyone lets each caller be the owner.
type everyone struct{}

func (everyone) CheckOwner(context.Context, string, string) error { return nil }

// asViews compares views, whose amounts are equal by value.
func asViews() cmp.Options {
	return cmp.Options{
		cmp.Comparer(func(a, b kernel.Decimal) bool { return a.Equal(b) }),
		cmp.Comparer(func(a, b kernel.Quantity) bool { return a.Equal(b) }),
		cmp.Comparer(func(a, b kernel.Money) bool { return a.String() == b.String() }),
		cmp.Comparer(func(a, b ledger.ISIN) bool { return a == b }),
	}
}

// errStorageDown is a store that fails.
var errStorageDown = errors.New("the storage is down")

// worthNow values every fief at v, or fails with err.
type worthNow struct {
	v   fiefs.Valuation
	err error
}

func (w *worthNow) Current(context.Context, *fiefsapp.Record) (fiefsapp.WorthNow, error) {
	return fiefsapp.WorthNow{Strict: &w.v, Latest: &w.v}, w.err
}

// wantOpenOrders fails the test unless the page counts n open orders of the fief's agent.
func wantOpenOrders(t *testing.T, page *views.Fief, n int) {
	t.Helper()
	if diff := cmp.Diff(&n, page.OpenOrders); diff != "" {
		t.Errorf("the open orders of the agent (-want +got):\n%s", diff)
	}
}

// TestAFiefsPageHasItsWholeBudget reads an active fief that holds units, has a buy
// open and a kill of another agent standing: its terms, the parts of its usage and
// what is left, and the names of what it is on.
func TestAFiefsPageHasItsWholeBudget(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 10)
	f.place(t, "fief-1", "buy-2", execution.SideBuy, 5)
	_, err := ownerKills(t.Context(), f.ledger, fiefsapp.Scope{Agent: "agent-2"})
	noErr(t, "killing another agent", err)

	names, err := fiefNames{}.Get(t.Context(), fiefThesis)
	noErr(t, "reading the thesis", err)
	f.exec(t, "UPDATE fiefs.fief SET thesis_sha256 = '"+names.Versions[0].Draft.SHA256()+"' WHERE fief_id = 'fief-1'")

	pages := f.pages()
	pages.values = &worthNow{v: fiefs.Valuation{Peak: zloty(t, "5000"), Value: zloty(t, "4999")}}
	got, err := pages.Fief(t.Context(), "fief-1")
	noErr(t, "reading the page", err)
	limit, fall, open := kernel.NewDecimal(20, 0), kernel.NewDecimal(2, -2), 1
	want := views.Fief{
		ID: "fief-1", State: "active", Since: f.at, Agent: "agent-1", Sleeve: "sleeve-1", SleeveName: "Satellite", Account: "account-1", AccountName: "Agents",
		Mode: "autotrade", Lease: zloty(t, "5000"), Gains: "sweep", DrawdownLimit: &limit,
		Usage: views.FiefUsage{
			// Reserved is 5 units at 100 with 1 for the fee, and 1 for the fee of selling
			// them. The fee paid is a loss, not a cost.
			Reserved: zloty(t, "502"), Cost: zloty(t, "1000"), ExitReserve: zloty(t, "1"), Shortfall: zloty(t, "1"), Total: zloty(t, "1504"), Left: zloty(t, "3496"),
		},
		Value:    &views.FiefValue{Peak: zloty(t, "5000"), Value: zloty(t, "4999"), Fall: fall},
		Latest:   &views.FiefLatestValue{FiefValue: views.FiefValue{Peak: zloty(t, "5000"), Value: zloty(t, "4999"), Fall: fall}},
		Thesis:   views.FiefThesis{ID: fiefThesis, Text: views.FiefThesisVersion{Version: 2, Statement: "It still grows.", Horizon: "long_term"}, Approved: 1, Latest: 2, Versions: bothVersions()},
		Holdings: []views.FiefHolding{{Instrument: f.in, Quantity: quantity(10), Cost: zloty(t, "1000"), ExitReserve: zloty(t, "1")}},
		Tradable: []views.FiefTradable{{Instrument: f.in}},
		Rules: &views.FiefRules{
			Instruments: []ledger.Instrument{f.in}, MayBuy: true, MaySell: true, LargestBuy: zloty(t, "2000"), Expires: f.at.Add(30 * 24 * time.Hour),
			BandPercent: kernel.NewDecimal(10, 0), MaxOrders: 100, Window: time.Hour, MinTurnover: zloty(t, "1000"),
		},
		RulesVersion: 1, Connected: true, OpenOrders: &open,
		Reservations: []views.FiefReservation{{ID: "buy-2", Instrument: f.in, Quantity: quantity(5), Limit: zloty(t, "100"), Held: zloty(t, "502")}},
		AgentImage:   "registry.example/agent-1:1", AgentImageSince: f.at,
	}
	if diff := cmp.Diff(want, got, asViews()); diff != "" {
		t.Errorf("the page (-want +got):\n%s", diff)
	}
	f.exec(t, "UPDATE execution.broker_order SET broker_order_id = '' WHERE intent_id = 'buy-2'")
	if got, err = pages.Fief(t.Context(), "fief-1"); err != nil || got.OpenOrders != nil {
		t.Errorf("with an order whose row doesn't say which it is the page counts %v (%v), want it to say nothing", got.OpenOrders, err)
	}
	pages.theses = fiefNames{noThesis: true}
	if got, err = pages.Fief(t.Context(), "fief-1"); err != nil || got.Mode != "autotrade" || !cmp.Equal(views.FiefThesis{ID: fiefThesis, Approved: 1}, got.Thesis) {
		t.Errorf("with its thesis gone: %+v, %v, want the fief all the same", got.Thesis, err)
	}
	if _, err = pages.Fief(t.Context(), "fief-9"); !errors.Is(err, fiefview.ErrUnknownFief) {
		t.Errorf("a fief there isn't: %v, want ErrUnknownFief", err)
	}
}

// TestAFiefWithoutAValueSaysWhy reads a fief that nothing values, and one whose valuing fails: the
// page has the fief all the same, and why it has no value.
func TestAFiefWithoutAValueSaysWhy(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	for why, values := range map[string]fiefValuer{views.FiefNotValued: nil, views.FiefValueFailed: &worthNow{err: errStorageDown}} {
		pages := f.pages()
		pages.values = values
		got, err := pages.Fief(t.Context(), "fief-1")
		noErr(t, "reading the page", err)
		if got.Mode != "autotrade" {
			t.Errorf("%s: the fief is %+v, want it whole", why, got)
		}
		wantWorth(t, &got, nil, nil, &views.FiefValueUnknown{Why: why})
	}
}

// wantWorth checks the two values the page has, and why it has none.
func wantWorth(t *testing.T, got *views.Fief, value *views.FiefValue, latest *views.FiefLatestValue, unknown *views.FiefValueUnknown) {
	t.Helper()
	type worth struct {
		Value   *views.FiefValue
		Latest  *views.FiefLatestValue
		Unknown *views.FiefValueUnknown
	}
	if diff := cmp.Diff(worth{value, latest, unknown}, worth{got.Value, got.Latest, got.Unvalued}, asViews()); diff != "" {
		t.Errorf("what the fief is worth (-want +got):\n%s", diff)
	}
}

// bothVersions are the versions of the thesis that fiefNames has.
func bothVersions() []views.FiefThesisVersion {
	return []views.FiefThesisVersion{{Version: 1, Statement: "It grows."}, {Version: 2, Statement: "It still grows.", Horizon: "long_term"}}
}

// TestAFiefShowsItsThesisAsItIsNow reads a proposed fief, which has no approved version
// and shows the latest text, and an active one whose approved version no longer has the
// text the owner signed: the page then names that version and shows no text.
func TestAFiefShowsItsThesisAsItIsNow(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade) // the fixture's hash is of no text
	f.propose(t, "fief-2", "5000")
	for id, want := range map[string]views.FiefThesis{
		"fief-1": {ID: fiefThesis, Approved: 1},
		"fief-2": {ID: fiefThesis, Text: views.FiefThesisVersion{Version: 2, Statement: "It still grows.", Horizon: "long_term"}, Latest: 2, Versions: bothVersions()},
	} {
		got, err := f.pages().Fief(t.Context(), id)
		noErr(t, "reading the page", err)
		if diff := cmp.Diff(want, got.Thesis); diff != "" {
			t.Errorf("%s: the thesis (-want +got):\n%s", id, diff)
		}
	}
}

// TestAKillHoldsNoFiefThatIsOver kills everything while one fief is active, one is
// revoked, one is handed over and one closed: only the first says that a kill holds it.
func TestAKillHoldsNoFiefThatIsOver(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ctx := t.Context()
	for _, id := range []fiefs.ID{"active", "revoked", "handed-over"} {
		f.open(t, id, "1000", fiefs.ModeAutotrade)
	}
	noErr(t, "revoking", second(f.ledger.Revoke(ctx, revoking("revoked"))))
	noErr(t, "revoking", second(f.ledger.Revoke(ctx, revoking("handed-over"))))
	noErr(t, "handing over", second(f.ledger.HandOver(ctx, "handed-over")))
	f.propose(t, "closed", "1000")
	noErr(t, "rejecting", f.fiefs.Reject(ctx, "closed", ownerSessionID))
	noErr(t, "killing everything", second(ownerKills(ctx, f.ledger, fiefsapp.Scope{})))
	got, err := f.pages().List(ctx, "", 10)
	noErr(t, "listing", err)
	kills := map[string]int{}
	for i := range got {
		if got[i].Unreadable {
			t.Errorf("%s can't be read", got[i].ID)
		}
		kills[got[i].ID] = len(got[i].Kills)
	}
	if diff := cmp.Diff(map[string]int{"active": 1, "revoked": 0, "handed-over": 0, "closed": 0}, kills); diff != "" {
		t.Errorf("the kills over each (-want +got):\n%s", diff)
	}
}

// TestADamagedFiefHidesNoOther damages the rows of one fief in each way a fill
// meets: the list still has every fief, the damaged one named as such with its state
// and nothing else.
func TestADamagedFiefHidesNoOther(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	for _, id := range []fiefs.ID{"fief-1", "fief-2", "fief-3"} {
		f.open(t, id, "5000", fiefs.ModeAutotrade)
		f.later()
	}
	noErr(t, "revoking", second(f.ledger.Revoke(t.Context(), revoking("fief-3"))))
	_, err := f.ledger.HandOver(t.Context(), "fief-3")
	noErr(t, "handing over", err)
	for name, damage := range map[string]string{
		"totals that don't add up": "UPDATE fiefs.fief SET reserved = reserved + 1 WHERE fief_id = 'fief-2'",
		"a number nobody can read": "UPDATE fiefs.fief SET lease = repeat('9', 500)::numeric WHERE fief_id = 'fief-2'",
	} {
		f.exec(t, damage, "UPDATE fiefs.fief SET created_at = 'infinity' WHERE fief_id = 'fief-2'")
		got, err := f.pages().List(t.Context(), "", 10)
		noErr(t, "listing with "+name, err)
		ids := make([]string, 0, len(got))
		for i := range got {
			ids = append(ids, got[i].ID)
		}
		if diff := cmp.Diff([]string{"fief-2", "fief-1", "fief-3"}, ids); diff != "" {
			t.Errorf("%s: the list (-want +got):\n%s", name, diff)
		}
		want := views.Fief{ID: "fief-2", State: "active", Since: got[0].Since, Unreadable: true}
		if diff := cmp.Diff(want, got[0], asViews()); diff != "" {
			t.Errorf("%s: the damaged fief (-want +got):\n%s", name, diff)
		}
	}
}

// second returns the error of a call that also returns a value the test ignores.
func second[T any](_ T, err error) error { return err }

// TestTheFiefsComeAPageAtATime walks the list two at a time: each fief comes once,
// those that are over last, and a cursor that names no fief is refused.
func TestTheFiefsComeAPageAtATime(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	v := fiefview.New(everyone{}, f.pages(), f.pages())
	if found, err := v.Any(t.Context(), fiefview.Caller{}); found || err != nil {
		t.Errorf("Any with no fief = %v, %v", found, err)
	}
	for _, id := range []fiefs.ID{"fief-1", "fief-2", "fief-3", "fief-4", "fief-5"} {
		f.propose(t, id, "100") // all at one moment: their IDs then tell them apart
	}
	noErr(t, "rejecting", f.fiefs.Reject(t.Context(), "fief-5", ownerSessionID))
	if found, err := v.Any(t.Context(), fiefview.Caller{}); !found || err != nil {
		t.Errorf("Any with fiefs = %v, %v", found, err)
	}
	if diff := cmp.Diff([]string{"fief-4 fief-3", "fief-2 fief-1", "fief-5"}, listPages(t, v)); diff != "" {
		t.Errorf("the pages (-want +got):\n%s", diff)
	}
	if _, _, err := v.List(t.Context(), fiefview.Caller{}, fiefview.Page{Token: views.EncodeFiefCursor("fief-9")}); !errors.Is(err, views.ErrInvalidCursor) {
		t.Errorf("a cursor that names no fief: %v, want ErrInvalidCursor", err)
	}
}

// listPages are the fiefs' IDs, a page of two to a line.
func listPages(t *testing.T, v *fiefview.Views) []string {
	t.Helper()
	var pages []string
	token := ""
	for {
		got, next, err := v.List(t.Context(), fiefview.Caller{}, fiefview.Page{Size: 2, Token: token})
		noErr(t, "listing", err)
		ids := make([]string, 0, len(got))
		for i := range got {
			ids = append(ids, got[i].ID)
		}
		pages = append(pages, strings.Join(ids, " "))
		if next == "" {
			return pages
		}
		token = next
	}
}

// historyLines are the entries of a history in short.
func historyLines(got []views.FiefHistoryEntry) []string {
	var out []string
	for i := range got {
		e := &got[i]
		switch {
		case e.Transition != nil:
			out = append(out, strings.TrimSpace(e.Transition.From+" > "+e.Transition.To+" "+e.Transition.Suspension+e.Transition.Voided))
		case e.Terms != nil && e.Terms.Unreadable:
			out = append(out, e.Terms.Event+" unreadable")
		case e.Terms != nil:
			out = append(out, e.Terms.Event+" "+e.Terms.Mode+" "+e.Terms.Lease.String()+" "+e.Terms.DrawdownLimit.String()+"%")
		case e.Breach != nil:
			out = append(out, "breach "+e.Breach.Kind+" "+e.Breach.Fill)
		}
	}
	return out
}

// TestAFiefsHistoryHasEveryChangeOfState takes a fief through its life, whichever
// code changes its row: a kill that voids its approval, a kill that suspends it, a
// breach and its end. Every change of state is in its history with its reason, the
// latest first, as are the decisions on its terms; reserving and filling add none.
func TestAFiefsHistoryHasEveryChangeOfState(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ctx := t.Context()
	agent := fiefsapp.Scope{Agent: "agent-1"}
	step := func(doing string, err error) {
		t.Helper()
		noErr(t, doing, err)
		f.later()
	}
	f.propose(t, "fief-1", "5000")
	f.later()
	step("approving", f.fiefs.ApproveWithRules(ctx, "fief-1", terms(fiefs.ModeAutotrade), f.rules(t, func(*fiefs.RuleSpec) {})))
	step("killing", second(ownerKills(ctx, f.ledger, agent)))
	step("clearing", f.clear(t, agent, newApproval()))
	step("approving again", f.fiefs.ApproveWithRules(ctx, "fief-1", terms(fiefs.ModeAutotrade), f.rules(t, func(*fiefs.RuleSpec) {})))
	step("activating", f.fiefs.Activate(ctx, "fief-1"))
	i := f.place(t, "fief-1", "buy-1", execution.SideBuy, 5)
	over := f.fillOf(t, "exec-1", 5)
	over.Price = zloty(t, "101")
	step("filling past the limit", second(f.fill(t, i, over)))
	step("settling", second(f.ledger.Settle(ctx, i)))
	step("revoking", second(f.ledger.Revoke(ctx, revoking("fief-1"))))

	v := fiefview.New(everyone{}, f.pages(), f.pages())
	whole, next, err := v.History(ctx, fiefview.Caller{}, "fief-1", fiefview.Page{})
	noErr(t, "reading the history", err)
	want := []string{
		"suspended > revoked",
		"active > suspended reconciliation_mismatch",
		"breach past_limit exec-1",
		"approved > active",
		"proposed > approved",
		"approve autotrade 5000 PLN 20%",
		"approved > proposed kill",
		"proposed > approved",
		"approve autotrade 5000 PLN 20%",
		"> proposed",
	}
	got := historyLines(whole)
	// What else the fill broke is the budget's to say.
	got = withoutOther(got, "breach ", "breach past_limit exec-1")
	if diff := cmp.Diff(want, got); diff != "" || next != "" {
		t.Errorf("the history, next page %q (-want +got):\n%s", next, diff)
	}

	var paged []views.FiefHistoryEntry
	token := ""
	for {
		part, more, pageErr := v.History(ctx, fiefview.Caller{}, "fief-1", fiefview.Page{Size: 3, Token: token})
		noErr(t, "reading a page of the history", pageErr)
		paged = append(paged, part...)
		if more == "" {
			break
		}
		token = more
	}
	if diff := cmp.Diff(whole, paged, asViews()); diff != "" {
		t.Errorf("the history in pages of three (-whole +paged):\n%s", diff)
	}

	f.exec(t, asOwner("fiefs.decision", "UPDATE fiefs.decision SET lease = repeat('9', 500)::numeric WHERE decision_id = (SELECT min(decision_id) FROM fiefs.decision)")...)
	if whole, _, err = v.History(ctx, fiefview.Caller{}, "fief-1", fiefview.Page{}); err != nil || strings.Count(strings.Join(historyLines(whole), "\n"), "approve unreadable") != 1 {
		t.Errorf("with one decision damaged: %v, %v, want it named so and every other entry", historyLines(whole), err)
	}
	if err := second(f.pool.Exec(ctx, "DELETE FROM fiefs.transition")); codeOf(err) != "23001" {
		t.Errorf("deleting the history: %v, want it refused", err)
	}
}

// withoutOther returns lines without those that start with prefix, but for keep.
func withoutOther(lines []string, prefix, keep string) []string {
	var out []string
	for _, l := range lines {
		if !strings.HasPrefix(l, prefix) || l == keep {
			out = append(out, l)
		}
	}
	return out
}

// TestAFiefsOrdersSayWhatBecameOfThem lists an order a rule denied, one that waits for
// the owner, one denied by the owner and one filled in part, with a damaged one among
// them: each has its status, the denied one its rules, and the damaged one hides no
// other.
func TestAFiefsOrdersSayWhatBecameOfThem(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ctx := t.Context()
	f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)

	far := f.submission(t, "fief-1", "denied", execution.SideBuy, 1)
	far.Request.Limit = zloty(t, "150")
	i, err := f.ledger.Submit(ctx, far)
	noErr(t, "submitting past the band", err)
	if i.State != execution.StateRejected {
		t.Fatalf("an order far past the quote is %s, want it rejected", i.State)
	}
	f.later()
	part := f.submission(t, "fief-1", "part", execution.SideBuy, 5)
	part.MaxFee = zloty(t, "5") // a fee for each fill
	bought, err := f.ledger.Submit(ctx, part)
	noErr(t, "submitting", err)
	noErr(t, "approving", second(f.ledger.Approve(ctx, "part", newApproval())))
	noErr(t, "accepting", second(f.ledger.Accept(ctx, "part", orderOf(&bought))))
	noErr(t, "filling", second(f.fill(t, "part", f.fillOf(t, "exec-1", 2))))
	f.later()
	f.submit(t, "fief-1", "given-up", execution.SideBuy, 1)
	noErr(t, "denying", second(f.ledger.Deny(ctx, "given-up", ownerSessionID)))
	f.later()
	f.submit(t, "fief-1", "waits", execution.SideBuy, 1)

	f.exec(t, "UPDATE execution.intent SET isin = '?' WHERE intent_id = 'given-up'")
	v := fiefview.New(everyone{}, f.pages(), f.pages())
	got, more, err := v.Orders(ctx, fiefview.Caller{}, "fief-1", false, fiefview.Page{Size: 3})
	noErr(t, "listing the orders", err)
	last, end, err := v.Orders(ctx, fiefview.Caller{}, "fief-1", false, fiefview.Page{Size: 3, Token: more})
	noErr(t, "listing the rest", err)
	got = append(got, last...)
	want := []string{"waits awaiting_approval 0 of 1", "given-up released unreadable ", "part partially_filled 2 of 5", "denied rejected 0 of 1 price-band"}
	if diff := cmp.Diff(want, orderLines(got)); diff != "" || end != "" {
		t.Errorf("the orders, next page %q (-want +got):\n%s", end, diff)
	}
	checkDeniedAndFilled(t, f, got)
	waiting, _, err := v.Orders(ctx, fiefview.Caller{}, "fief-1", true, fiefview.Page{})
	if err != nil || len(waiting) != 1 || waiting[0].ID != "waits" {
		t.Errorf("what waits for the owner is %+v, %v, want the one order", waiting, err)
	}
	if _, _, err := v.Orders(ctx, fiefview.Caller{}, "fief-2", false, fiefview.Page{Token: more}); !errors.Is(err, views.ErrInvalidCursor) {
		t.Errorf("another fief's cursor: %v, want ErrInvalidCursor", err)
	}
}

// orderLines are orders in short.
func orderLines(got []views.FiefOrder) []string {
	lines := make([]string, 0, len(got))
	for i := range got {
		o := &got[i]
		line := o.ID + " " + o.Status + " " + o.Filled().String() + " of " + o.Quantity.String()
		if o.Unreadable {
			line = o.ID + " " + o.Status + " unreadable"
		}
		if !o.Decision.Allowed {
			line += " " + strings.Join(o.Decision.Rules, ",")
		}
		lines = append(lines, line)
	}
	return lines
}

// checkDeniedAndFilled checks what a decision and a fill say, of the third and the
// fourth order of TestAFiefsOrdersSayWhatBecameOfThem.
func checkDeniedAndFilled(t *testing.T, f *ledgerFixture, got []views.FiefOrder) {
	t.Helper()
	denied := &got[3].Decision
	if denied.Quote == nil || denied.Quote.Price.String() != "100 PLN" || denied.Quote.Basis != "session" || denied.Version != "test-1" {
		t.Errorf("the denied order's decision is %+v, want the price it was judged by and the rules' version", denied)
	}
	if fills := got[2].Fills; len(fills) != 1 || fills[0].Fee.String() != "1 PLN" || !fills[0].At.Equal(f.at.Add(-2*time.Minute)) {
		t.Errorf("the fills are %+v, want the one there is", fills)
	}
}

// TestTheFiefContractHasEveryWord checks that each word the fiefs and execution
// contexts keep a fief and its orders by has its value in the FiefService's contract:
// one without would show as unknown.
func TestTheFiefContractHasEveryWord(t *testing.T) {
	t.Parallel()
	check := func(values map[string]int32, prefix string, words ...string) {
		t.Helper()
		for _, w := range words {
			if values[prefix+strings.ToUpper(w)] == 0 {
				t.Errorf("the contract has no %s%s", prefix, strings.ToUpper(w))
			}
		}
	}
	check(viewsv1.FiefState_value, "FIEF_STATE_", wordsOf(fiefs.States())...)
	check(viewsv1.FiefMode_value, "FIEF_MODE_", wordsOf(fiefs.Modes())...)
	check(viewsv1.FiefSuspension_value, "FIEF_SUSPENSION_", wordsOf(fiefs.Suspensions())...)
	check(viewsv1.FiefVoiding_value, "FIEF_VOIDING_", wordsOf(fiefs.Voidings())...)
	check(viewsv1.FiefGains_value, "FIEF_GAINS_", string(fiefs.GainsSweep), string(fiefs.GainsCompound))
	check(viewsv1.FiefBreachKind_value, "FIEF_BREACH_KIND_", wordsOf(fiefs.Breaches())...)
	check(viewsv1.FiefQuoteBasis_value, "FIEF_QUOTE_BASIS_", wordsOf(fiefs.QuoteBases())...)
	check(viewsv1.FiefTermsEvent_value, "FIEF_TERMS_EVENT_", wordsOf([]fiefs.Event{
		fiefs.EventApprove, fiefs.EventChangeLease, fiefs.EventChangeMode, fiefs.EventChangeSettings, fiefs.EventReapprove,
	})...)
	check(viewsv1.FiefOrderStatus_value, "FIEF_ORDER_STATUS_", wordsOf(execution.OrderStates())...)
	// All but outside_fief, which waits for nobody.
	check(viewsv1.FiefKeptFillReason_value, "FIEF_KEPT_FILL_REASON_", wordsOf([]executionapp.Why{
		executionapp.WhyUnexplained, executionapp.WhyUnreadable, executionapp.WhyOtherAccount, executionapp.WhyUnknownIntent, executionapp.WhyInvalidOrder,
		executionapp.WhyFee, executionapp.WhyNoTime, executionapp.WhyTaken,
	})...)
	check(viewsv1.FiefHeldReason_value, "FIEF_HELD_REASON_", wordsOf(execution.HeldWhys())...)
	check(viewsv1.FiefUnaccounted_value, "FIEF_UNACCOUNTED_", wordsOf([]executionapp.Unaccounted{
		executionapp.UnaccountedNoAnswer, executionapp.UnaccountedForgotten, executionapp.UnaccountedFills,
	})...)
	// All but the reasons that a day has no value for, which the present never has.
	check(viewsv1.FiefValueUnknownReason_value, "FIEF_VALUE_UNKNOWN_REASON_", views.FiefNotValued, views.FiefValueFailed)
	check(viewsv1.FiefValueUnknownReason_value, "FIEF_VALUE_UNKNOWN_REASON_", wordsOf([]fiefs.UnknownWhy{
		fiefs.UnknownNoPrice, fiefs.UnknownPriceTooOld, fiefs.UnknownPriceBeforeBuy, fiefs.UnknownOtherCurrency, fiefs.UnknownNoCalendar,
		fiefs.UnknownPriceDisputed, fiefs.UnknownNoHistory, fiefs.UnknownFlowWaits,
	})...)
	for _, s := range execution.States() {
		if s != execution.StateSubmitted && s != execution.StateAwaitingApproval { // never stored, and worded for the owner
			check(viewsv1.FiefOrderStatus_value, "FIEF_ORDER_STATUS_", string(s))
		}
	}
}

func wordsOf[S ~string](in []S) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		out = append(out, string(s))
	}
	return out
}
