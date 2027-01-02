package fiefview_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
)

// The ISINs of the review's holdings: one the fief may trade, one that only has a display name, and one
// nothing records.
const (
	isinTraded = "XX0000000010"
	isinNamed  = "XX0000000028"
	isinNobody = "XX0000000036"
)

// isinOf reads one of the test's ISINs.
func isinOf(s string) ledger.ISIN {
	isin, err := ledger.ParseISIN(s)
	if err != nil {
		panic(err)
	}
	return isin
}

// woken is the house with the wakes of the fief "open": the third has a review, the second none, and only
// its review is left of the first. The fief "other" has one wake.
type woken struct {
	*house

	// reading runs once each time something that the thesis grant guards is read.
	reading func()
	spans   [][2]time.Time
	plans   *views.FiefWakePlan
}

func newWoken() *woken {
	on := true
	return &woken{house: newHouse(), reading: func() {}, plans: &views.FiefWakePlan{Next: firstApproval(), EventWakes: 4, AgentsOn: &on}}
}

func wakesOf(fief string) []views.FiefWake {
	of := func(id string, number int64, state string, reviewed, forgotten bool) views.FiefWake {
		return views.FiefWake{
			ID: id, Number: number, Began: firstApproval().Add(time.Duration(number) * time.Minute), Cause: "event", Events: []string{"news_trigger"},
			State: state, Reviewed: reviewed, Forgotten: forgotten,
		}
	}
	switch fief {
	case "open":
		return []views.FiefWake{of("w3", 3, "done", true, false), of("w2", 2, "timed_out", false, false), of("w1", 1, "", true, true)}
	case "other":
		return []views.FiefWake{of("w9", 9, "done", true, false)}
	}
	return nil
}

func (w *woken) Wakes(_ context.Context, fief, after string, limit int) ([]views.FiefWake, error) {
	w.read = append(w.read, fief)
	all := wakesOf(fief)
	from := 0
	if after != "" {
		if from = slices.IndexFunc(all, func(x views.FiefWake) bool { return x.ID == after }) + 1; from == 0 {
			return nil, views.ErrInvalidCursor
		}
	}
	w.reading()
	return all[from:min(len(all), from+limit)], nil
}

func (w *woken) Wake(_ context.Context, fief, id string) (views.FiefWake, *views.FiefReview, error) {
	w.read = append(w.read, fief)
	all := wakesOf(fief)
	for i := range all {
		x := all[i]
		if x.ID != id {
			continue
		}
		var review *views.FiefReview
		if x.Reviewed {
			review = &views.FiefReview{
				Written: firstApproval(), ThesisVersion: 3, Holds: "yes", Nearest: secret,
				Records: &views.FiefReviewRecords{ValueUnknown: &views.FiefValueUnknown{Why: secret}},
			}
			for _, isin := range []string{isinTraded, isinNamed, isinNobody} {
				review.Holdings = append(review.Holdings, views.FiefReviewHolding{Instrument: views.FiefNamedInstrument{ISIN: isin}, Reason: secret})
			}
			if x.ID == "w3" {
				review.Proposal = &views.FiefThesisProposal{Statement: secret, Why: secret}
			}
		}
		w.reading()
		return x, review, nil
	}
	return views.FiefWake{}, nil, fiefview.ErrUnknownWake
}

func (w *woken) WakesNumbered(_ context.Context, fief string, numbers []int64) ([]views.FiefWake, error) {
	w.reading()
	return slices.DeleteFunc(wakesOf(fief), func(x views.FiefWake) bool { return !slices.Contains(numbers, x.Number) }), nil
}

func (*woken) ReviewBefore(context.Context, string, int64) (time.Time, error) {
	return firstApproval().Add(-time.Hour), nil
}

func (*woken) State(context.Context, string) (string, error) { return "active", nil }

func (w *woken) Plan(context.Context, string) (*views.FiefWakePlan, error) { return w.plans, nil }

func (*woken) WakeCounts(_ context.Context, _ string, numbers []int64) (map[int64]views.FiefIntentCounts, error) {
	out := map[int64]views.FiefIntentCounts{}
	for _, n := range numbers {
		out[n] = views.FiefIntentCounts{Allowed: int(n), Denied: 1}
	}
	return out, nil
}

func (*woken) Sent(context.Context, string, int64, int) ([]views.FiefOrder, error) {
	return []views.FiefOrder{{ID: orderNames()[0], Status: "rejected"}}, nil
}

func (w *woken) Happened(_ context.Context, _ string, from, to time.Time, _ int) (views.FiefHappened, error) {
	w.spans = append(w.spans, [2]time.Time{from, to})
	return views.FiefHappened{
		Orders: []views.FiefOrder{{ID: orderNames()[0], Fills: []views.FiefFill{{ID: "fill-" + secret}}}},
		Denied: []string{orderNames()[0]}, Ended: []string{orderNames()[0]},
		Filled: []views.FiefFillRef{{Order: orderNames()[0], Fill: "fill-" + secret}},
	}, nil
}

func (*woken) Symbols(context.Context, string, []string) (map[string]string, error) {
	return map[string]string{}, nil
}

func (*woken) Current(context.Context) (map[ledger.ISIN]string, error) {
	return map[ledger.ISIN]string{isinOf(isinTraded): "Traded", isinOf(isinNamed): "Named"}, nil
}

// Fief may trade one of the instruments of the review.
func (w *woken) Fief(ctx context.Context, id string) (views.Fief, error) {
	f, err := w.house.Fief(ctx, id)
	f.Tradable = []views.FiefTradable{{Instrument: ledger.Instrument{ISIN: isinOf(isinTraded), Symbol: "TRD"}}}
	return f, err
}

// Orders are the fief's three, each sent in one of its wakes.
func (w *woken) Orders(ctx context.Context, id string, awaiting bool, after string, limit int) ([]views.FiefOrder, error) {
	out, err := w.house.Orders(ctx, id, awaiting, after, limit)
	for i := range out {
		out[i].Wake = int64(3 - i)
	}
	return out, err
}

// AcceptedVersion says that the third wake's proposal was accepted as version 4.
func (w *woken) AcceptedVersion(_ context.Context, number int64) (int, error) {
	w.reading()
	if number == 3 {
		return 4, nil
	}
	return 0, nil
}

func (w *woken) views() *fiefview.Views {
	return fiefview.New(w, w, w).WithReaders(w, w).WithWakes(w, w, w, w)
}

// told is what a caller of the wakes, the third wake, the first one and the orders is told.
type told struct {
	list, third, first, orders string
}

func wakeLine(w *views.FiefWake) string {
	parts := []string{w.ID}
	if w.Withheld {
		parts = append(parts, "withheld")
	}
	if w.Cause != "" || len(w.Events) != 0 || w.End != "" {
		parts = append(parts, w.Cause, strings.Join(w.Events, "+"), string(w.End))
	}
	if w.Reviewed {
		parts = append(parts, "reviewed")
	}
	if w.Intents.Denied == 0 {
		parts = append(parts, "nocounts")
	}
	return strings.Join(parts, " ")
}

// asTold calls all four as by, and fails if anything that is told of the agent's review or its orders'
// names reaches a caller who is told that it is withheld.
func asTold(t *testing.T, w *woken, by string) told {
	t.Helper()
	v := w.views()
	return told{list: toldList(t, v, by), third: toldWake(t, v, by, "w3"), first: toldWake(t, v, by, "w1"), orders: toldOrders(t, v, by)}
}

func refused(err error) string { return "error: " + kernel.PublicTextOf(err).Error() }

func toldList(t *testing.T, v *fiefview.Views, by string) string {
	t.Helper()
	page, err := v.Wakes(t.Context(), as(by), "open", fiefview.Page{})
	if err != nil {
		return refused(err)
	}
	lines := make([]string, 0, len(page.Wakes))
	for i := range page.Wakes {
		lines = append(lines, wakeLine(&page.Wakes[i]))
	}
	if page.Withheld {
		lines = append(lines, "reviews withheld")
	}
	if page.Plan != nil {
		lines = append(lines, "plan")
	}
	return strings.Join(lines, "; ")
}

func toldWake(t *testing.T, v *fiefview.Views, by, id string) string {
	t.Helper()
	got, err := v.Wake(t.Context(), as(by), "open", id)
	if err != nil {
		return refused(err)
	}
	// A review and the spans around it are named by what is listed here; the rest is searched.
	if whole := fmt.Sprintf("%+v %+v", got.Wake, got.Orders); got.Wake.Withheld && strings.Contains(whole, secret) {
		t.Errorf("%s is told %s of the wake %s", by, whole, id)
	}
	parts := []string{wakeLine(&got.Wake)}
	for _, part := range []struct {
		name string
		has  bool
	}{{"review", got.Review != nil}, {"between", got.Between != nil}, {"since", got.Since != nil}} {
		if part.has {
			parts = append(parts, part.name)
		}
	}
	return strings.Join(parts, "; ")
}

func toldOrders(t *testing.T, v *fiefview.Views, by string) string {
	t.Helper()
	orders, _, err := v.Orders(t.Context(), as(by), "open", false, fiefview.Page{})
	if err != nil {
		return refused(err)
	}
	lines := make([]string, 0, len(orders))
	for i := range orders {
		lines = append(lines, strings.TrimSpace(string(orders[i].Review)+" "+orders[i].WakeID))
	}
	return strings.Join(lines, "; ")
}

func allTold() told {
	return told{
		list:   "w3 event news_trigger ended reviewed; w2 event news_trigger timed_out; w1 event news_trigger not_known reviewed; plan",
		third:  "w3 event news_trigger ended reviewed; review; between; since",
		first:  "w1 event news_trigger not_known reviewed; review; between; since",
		orders: "written w3; none w2; written w1",
	}
}

func accountOnly() told {
	return told{
		list:   "w3 withheld; w2 withheld; reviews withheld",
		third:  "w3 withheld",
		first:  "error: " + kernel.PublicTextOf(fiefview.ErrUnknownWake).Error(),
		orders: "withheld w3; withheld w2; withheld",
	}
}

func nothing(err error) told {
	s := "error: " + kernel.PublicTextOf(err).Error()
	return told{list: s, third: s, first: s, orders: s}
}

// TestAReviewFollowsTheThesisGrant asks as everybody for a fief's wakes, their reviews and the markers on
// its orders (D-297, D-298).
func TestAReviewFollowsTheThesisGrant(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]told{
		"owner":              allTold(),
		"viewer with theses": allTold(),
		"demo with theses":   allTold(),
		"viewer":             accountOnly(),
		"demo":               accountOnly(),
		"":                   nothing(fiefview.ErrNoSession),
		"a script token":     nothing(fiefview.ErrNoSession),
		"other viewer":       nothing(fiefview.ErrUnknownFief),
		"only the theses":    nothing(fiefview.ErrUnknownFief),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(want, asTold(t, newWoken(), name), cmp.AllowUnexported(told{})); diff != "" {
				t.Errorf("told (-want +got):\n%s", diff)
			}
		})
	}
}

// TestAWakeOfAnotherFiefIsNotFound answers a fief the viewer may not see as one there isn't, and gives no
// wake of another fief under the name of one they may.
func TestAWakeOfAnotherFiefIsNotFound(t *testing.T) {
	t.Parallel()
	w := newWoken()
	v := w.views()
	for _, fief := range []string{"other", "nothing"} {
		_, err := v.Wakes(t.Context(), as("viewer with theses"), fief, fiefview.Page{})
		_, one := v.Wake(t.Context(), as("viewer with theses"), fief, "w9")
		if !same(err, fiefview.ErrUnknownFief) && !errors.Is(err, fiefview.ErrUnknownFief) || !errors.Is(one, fiefview.ErrUnknownFief) {
			t.Errorf("of the fief %q: %v, %v", fief, err, one)
		}
	}
	if len(w.read) != 0 {
		t.Errorf("%v was read for a fief the viewer may not see", w.read)
	}
	for _, by := range []string{"owner", "viewer with theses"} {
		if _, err := v.Wake(t.Context(), as(by), "open", "w9"); !errors.Is(err, fiefview.ErrUnknownWake) {
			t.Errorf("another fief's wake as %s: %v", by, err)
		}
	}
}

// TestARevokedGrantIsNotAnsweredWithTheOldRight takes the thesis grant away while what it guards is read:
// none of it is given.
func TestARevokedGrantIsNotAnsweredWithTheOldRight(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]func(told) string{
		"list":   func(g told) string { return g.list },
		"wake":   func(g told) string { return g.third },
		"orders": func(g told) string { return g.orders },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newWoken()
			sight := w.sights["viewer with theses"]
			w.reading = func() { sight.Theses = nil }
			v, by := w.views(), "viewer with theses"
			got := told{}
			switch name {
			case "list":
				got.list = toldList(t, v, by)
			case "wake":
				got.third = toldWake(t, v, by, "w3")
			default:
				got.orders = toldOrders(t, v, by)
			}
			if diff := cmp.Diff(want(accountOnly()), want(got)); diff != "" {
				t.Errorf("told (-want +got):\n%s", diff)
			}
		})
	}
}

// TestAReadersPagesOfWakesAreFull gives a reader without the grant pages as full as the wakes they are told
// of allow: a forgotten one takes no place and ends no page.
func TestAReadersPagesOfWakesAreFull(t *testing.T) {
	t.Parallel()
	v := newWoken().views()
	for by, want := range map[string][]string{"viewer": {"w3", "w2"}, "owner": {"w3", "w2", "w1"}} {
		got, err := allOf(t, 1, func(p fiefview.Page) ([]string, string, error) {
			page, err := v.Wakes(t.Context(), as(by), "open", p)
			ids := make([]string, 0, len(page.Wakes))
			for i := range page.Wakes {
				ids = append(ids, page.Wakes[i].ID)
			}
			return ids, page.Next, err //nolint:wrapcheck // the test reads the call's own error
		})
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s is listed %v, %v, want %v", by, got, err, want)
		}
	}
}

// TestAWakeSaysWhatHappenedAroundItsReview cuts the history at the moments the reviews were written.
func TestAWakeSaysWhatHappenedAroundItsReview(t *testing.T) {
	t.Parallel()
	w := newWoken()
	got, err := w.views().Wake(t.Context(), as("owner"), "open", "w3")
	if err != nil {
		t.Fatal(err)
	}
	previous, written := firstApproval().Add(-time.Hour), firstApproval()
	if diff := cmp.Diff([][2]time.Time{{previous, written}, {written, {}}}, w.spans); diff != "" {
		t.Errorf("the spans asked for (-want +got):\n%s", diff)
	}
	at := func(s *views.FiefSpan) []time.Time {
		out := make([]time.Time, 0, len(s.History))
		for i := range s.History {
			out = append(out, s.History[i].At)
		}
		return out
	}
	if diff := cmp.Diff([]time.Time{written}, at(got.Between)); diff != "" {
		t.Errorf("the history between (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]time.Time{written.Add(time.Hour)}, at(got.Since)); diff != "" {
		t.Errorf("the history since (-want +got):\n%s", diff)
	}
}

// TestAReadersSpansKeepTheOwnersWords keeps what is the owner's alone from a reader in a wake's spans too.
func TestAReadersSpansKeepTheOwnersWords(t *testing.T) {
	t.Parallel()
	reader, err := newWoken().views().Wake(t.Context(), as("viewer with theses"), "open", "w3")
	if err != nil {
		t.Fatal(err)
	}
	if o := reader.Orders[0]; o.ID != views.FiefOrderAlias(orderNames()[0]) {
		t.Errorf("a reader's order is named %q", o.ID)
	}
	since, alias := reader.Since, views.FiefOrderAlias(orderNames()[0])
	got := []string{since.History[0].Transition.Voided, since.Filled[0].Fill.ID, since.Filled[0].Order.Fills[0].ID, since.Denied[0].ID, since.Ended[0].ID}
	if diff := cmp.Diff([]string{"withheld", "", "", alias, alias}, got); diff != "" {
		t.Errorf("a reader's span (-want +got):\n%s", diff)
	}
}

// TestAReviewsInstrumentsAreNamedFromTheCoresRecords names each by what the fief's records and the display
// names have, and says of one that it has no record of it.
func TestAReviewsInstrumentsAreNamedFromTheCoresRecords(t *testing.T) {
	t.Parallel()
	traded := views.FiefNamedInstrument{ISIN: isinTraded, Symbol: "TRD", Name: "Traded", Recorded: true}
	for by, named := range map[string]views.FiefNamedInstrument{
		"owner":              {ISIN: isinNamed, Name: "Named", Recorded: true},
		"viewer with theses": {ISIN: isinNamed},
	} {
		got, err := newWoken().views().Wake(t.Context(), as(by), "open", "w3")
		if err != nil {
			t.Fatal(err)
		}
		names := make([]views.FiefNamedInstrument, 0, len(got.Review.Holdings))
		for _, h := range got.Review.Holdings {
			names = append(names, h.Instrument)
		}
		if diff := cmp.Diff([]views.FiefNamedInstrument{traded, named, {ISIN: isinNobody}}, names); diff != "" {
			t.Errorf("as %s (-want +got):\n%s", by, diff)
		}
	}
}

// TestAPlanIsOfAnActiveFief says that agents are off where the core wakes nobody.
func TestAPlanIsOfAnActiveFief(t *testing.T) {
	t.Parallel()
	w := newWoken()
	w.plans = nil
	page, err := w.views().Wakes(t.Context(), as("owner"), "open", fiefview.Page{})
	if err != nil || page.Plan == nil || page.Plan.AgentsOn == nil || *page.Plan.AgentsOn {
		t.Errorf("the plan is %+v, %v", page.Plan, err)
	}
}

// TestAProposalGoesWithItsReview gives the text an agent proposes, and what it was accepted
// as, to those who are given the review (D-301).
func TestAProposalGoesWithItsReview(t *testing.T) {
	t.Parallel()
	for name, proposes := range map[string]bool{"owner": true, "viewer with theses": true, "demo with theses": true, "viewer": false, "demo": false} {
		got, err := newWoken().views().Wake(t.Context(), as(name), "open", "w3")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		has := got.Review != nil && got.Review.Proposal != nil
		if has != proposes || (has && got.Review.Proposal.AcceptedAs != 4) {
			t.Errorf("%s is given the proposal %t (%+v), want %t as version 4", name, has, got.Review, proposes)
		}
	}
}
