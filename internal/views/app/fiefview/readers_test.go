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

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
)

// secret is in each text a reader may have only with the thesis grant.
const secret = "margins"

// firstApproval is when each of the house's fiefs was first approved.
func firstApproval() time.Time { return time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC) }

// house is the fiefs of a household with who may see them, as the authorization model answers: by
// identity.FiefLinks.MayOnFief. Its sessions are the owner's and the readers'.
type house struct {
	links  []identity.FiefLinks
	sights map[string]*identity.FiefSight
	down   bool
	asked  int
	read   []string
}

// newHouse has a fief on each of two accounts, one that is over and whose thesis went on without it,
// and one that is only proposed.
func newHouse() *house {
	brokerage, both := map[string]struct{}{"brokerage": {}}, map[string]struct{}{"brokerage": {}, "bonds": {}}
	return &house{
		links: []identity.FiefLinks{
			{ID: "proposed", Thesis: "t-" + secret},
			{ID: "open", Thesis: "t-" + secret, Version: 3, Followed: []int{2, 3}, Account: "brokerage"},
			{ID: "other", Thesis: "t-" + secret, Version: 3, Account: "bonds"},
			{ID: "over", Thesis: "t-" + secret, Followed: []int{1}, Account: "brokerage"},
		},
		sights: map[string]*identity.FiefSight{
			"viewer":             {Accounts: brokerage},
			"other viewer":       {Accounts: map[string]struct{}{"elsewhere": {}}},
			"viewer with theses": {Accounts: brokerage, Theses: brokerage},
			"only the theses":    {Theses: brokerage},
			"demo":               {Accounts: both},
			"demo with theses":   {Accounts: both, Theses: brokerage},
		},
	}
}

func (*house) CheckOwner(ctx context.Context, origin, token string) error {
	return owners{}.CheckOwner(ctx, origin, token)
}

func (h *house) Reader(_ context.Context, _, token string) (identity.Caller, error) {
	switch {
	case h.sights[token] == nil && token != "revoked":
		return identity.Caller{}, fmt.Errorf("a script token: %w", fiefview.ErrNoSession)
	case strings.HasPrefix(token, "demo"):
		return identity.Caller{Holder: identity.HolderDemoSession, ID: token}, nil
	}
	return identity.Caller{Holder: identity.HolderViewer, ID: token}, nil
}

func (h *house) MayOnFief(_ context.Context, c identity.Caller, a identity.FiefAction, r identity.FiefRecord) (bool, error) {
	h.asked++
	if h.down {
		return true, kernel.ErrAuthzUnavailable // an answer beside an error counts for nothing
	}
	sight := h.sights[c.ID]
	return sight != nil && slices.ContainsFunc(h.links, func(l identity.FiefLinks) bool { return l.MayOnFief(c, *sight, a, r) }), nil
}

func (h *house) Any(context.Context) (bool, error) { return len(h.links) > 0, nil }

func (h *house) IDs(_ context.Context, after string, limit int) ([]string, error) {
	from := 0
	if after != "" {
		if from = h.index(after) + 1; from == 0 {
			return nil, views.ErrInvalidCursor
		}
	}
	var out []string
	for i := from; i < min(len(h.links), from+limit); i++ {
		out = append(out, h.links[i].ID)
	}
	return out, nil
}

func (h *house) List(ctx context.Context, after string, limit int) ([]views.Fief, error) {
	ids, err := h.IDs(ctx, after, limit)
	if err != nil {
		return nil, err
	}
	return h.These(ctx, ids)
}

func (h *house) These(_ context.Context, ids []string) ([]views.Fief, error) {
	out := make([]views.Fief, 0, len(ids))
	for _, id := range ids {
		out = append(out, h.fief(id))
	}
	return out, nil
}

func (h *house) Fief(_ context.Context, id string) (views.Fief, error) {
	if h.index(id) < 0 {
		return views.Fief{}, fiefview.ErrUnknownFief
	}
	return h.fief(id), nil
}

func (*house) FirstApproval(context.Context, string) (time.Time, error) { return firstApproval(), nil }

// History has an entry on each side of the first approval and one at it, the latest first.
func (h *house) History(_ context.Context, id string, before *views.FiefHistoryCursor, limit int) ([]fiefview.Entry, error) {
	h.read = append(h.read, id)
	var out []fiefview.Entry
	for i := 1; i >= -1; i-- {
		at := firstApproval().Add(time.Duration(i) * time.Hour)
		if before != nil && !at.Before(before.At) {
			continue
		}
		out = append(out, fiefview.Entry{
			FiefHistoryEntry: views.FiefHistoryEntry{At: at, Transition: &views.FiefTransition{To: "proposed", Voided: "taken_back"}},
			Cursor:           views.FiefHistoryCursor{At: at, Kind: "transition"},
		})
	}
	return out[:min(limit, len(out))], nil
}

// Orders has three orders, each named by the agent.
func (h *house) Orders(_ context.Context, id string, _ bool, after string, limit int) ([]views.FiefOrder, error) {
	h.read = append(h.read, id)
	all := orderNames()
	from := slices.Index(all, after) + 1
	page := all[from:min(len(all), from+limit)]
	out := make([]views.FiefOrder, 0, len(page))
	for _, name := range page {
		out = append(out, views.FiefOrder{ID: name, Status: "awaiting_approval", Unaccounted: "forgotten"})
	}
	return out, nil
}

func orderNames() []string {
	return []string{"1-" + secret + ".mark", "2-" + secret + ".mark", "3-" + secret + ".mark"}
}

func (*house) OrderOf(_ context.Context, _, alias string) (string, error) {
	for _, name := range orderNames() {
		if views.FiefOrderAlias(name) == alias {
			return name, nil
		}
	}
	return "", views.ErrInvalidCursor
}

func (h *house) Waiting(_ context.Context, id string) (views.FiefWaiting, error) {
	h.read = append(h.read, id)
	return views.FiefWaiting{}, nil
}

func (h *house) fief(id string) views.Fief {
	h.read = append(h.read, id)
	versions := make([]views.FiefThesisVersion, 0, 3)
	for i := range 3 {
		versions = append(versions, views.FiefThesisVersion{Version: i + 1, Statement: fmt.Sprintf("%s %d", secret, i+1)})
	}
	return views.Fief{
		ID: id, State: "active", Agent: "agent-1", Thesis: views.NewFiefThesis("t-"+secret, versions, 1), Voided: "passkey_removed",
		Reservations: []views.FiefReservation{{ID: "buy-on-" + secret + ".mark"}},
	}
}

func (h *house) index(id string) int {
	return slices.IndexFunc(h.links, func(l identity.FiefLinks) bool { return l.ID == id })
}

func (h *house) views() *fiefview.Views {
	return fiefview.New(h, h, h).WithReaders(h, h)
}

func as(token string) fiefview.Caller { return fiefview.Caller{SessionToken: token} }

// allOf reads every page of a list, size rows at a time, and fails on an empty page or one that isn't
// full before the last: each would tell that something is hidden.
func allOf[T any](t *testing.T, size int, read func(fiefview.Page) ([]T, string, error)) ([]T, error) {
	t.Helper()
	var all []T
	for token := ""; ; {
		got, next, err := read(fiefview.Page{Size: size, Token: token})
		if err != nil {
			return nil, err
		}
		if all = append(all, got...); next == "" {
			if token != "" && len(got) == 0 {
				t.Errorf("the last page is empty")
			}
			return all, nil
		}
		if len(got) != size {
			t.Errorf("a page of %d with more after it, want %d", len(got), size)
		}
		token = next
	}
}

// TestWhoReadsWhichFief runs each kind of caller against the list, a fief, its orders and its
// history: a reader gets the fiefs on the accounts they may view, never a proposed one, and any
// other is to them as one there isn't.
func TestWhoReadsWhichFief(t *testing.T) {
	t.Parallel()
	for who, want := range map[string]string{
		"owner": "proposed open other over", "viewer": "open over", "viewer with theses": "open over", "other viewer": "", "only the theses": "",
		"demo": "open other over", "demo with theses": "open other over",
	} {
		checkList(t, who, want)
		if who != "owner" {
			checkEachFief(t, who, strings.Fields(want))
		}
	}
}

// checkList checks that who's list has the fiefs want, however many come at a time.
func checkList(t *testing.T, who, want string) {
	t.Helper()
	v := newHouse().views()
	for _, size := range []int{1, 2, 3, 100} {
		got, err := allOf(t, size, func(p fiefview.Page) ([]views.Fief, string, error) { return v.List(t.Context(), as(who), p) })
		ids := make([]string, 0, len(got))
		for i := range got {
			ids = append(ids, got[i].ID)
		}
		if strings.Join(ids, " ") != want || err != nil {
			t.Errorf("%s, %d at a time: %v, %v, want %q", who, size, ids, err, want)
		}
	}
	if found, err := v.Any(t.Context(), as(who)); found != (want != "") || err != nil {
		t.Errorf("%s: any = %v, %v", who, found, err)
	}
}

// checkEachFief checks that the calls about each fief answer who if they may see it, and otherwise as if
// there were none, without having read it.
func checkEachFief(t *testing.T, who string, want []string) {
	t.Helper()
	h := newHouse()
	for _, id := range []string{"proposed", "open", "other", "over", "none", "", "\x00"} {
		seen := slices.Contains(want, id)
		for name, err := range callsAbout(t, h.views(), who, id) {
			if (seen && err != nil) || (!seen && !same(err, fiefview.ErrUnknownFief)) {
				t.Errorf("%s, %s of %q: %v; seen %v", who, name, id, err, seen)
			}
		}
		if !seen && slices.Contains(h.read, id) {
			t.Errorf("%s: %q was read before anybody said that they may see it", who, id)
		}
	}
}

// same says whether err is want, with nothing that tells more.
func same(err, want error) bool { return err != nil && err.Error() == want.Error() }

// callsAbout are the outcomes of the calls about the fief id.
func callsAbout(t *testing.T, v *fiefview.Views, who, id string) map[string]error {
	t.Helper()
	out := map[string]error{}
	_, out["the fief"] = v.Fief(t.Context(), as(who), id)
	_, _, out["the orders"] = v.Orders(t.Context(), as(who), id, false, fiefview.Page{})
	_, _, out["the history"] = v.History(t.Context(), as(who), id, fiefview.Page{})
	return out
}

// TestWhatWaitsForTheOwnerIsTheirsAlone asks for it as a reader who sees the fief: the answer is the
// same for a fief there isn't.
func TestWhatWaitsForTheOwnerIsTheirsAlone(t *testing.T) {
	t.Parallel()
	h := newHouse()
	for _, id := range []string{"open", "proposed", "none"} {
		if _, err := h.views().Waiting(t.Context(), as("viewer with theses"), id); !errors.Is(err, fiefview.ErrNotOwner) {
			t.Errorf("what waits of %s: %v", id, err)
		}
		if _, _, err := h.views().Orders(t.Context(), as("demo"), id, true, fiefview.Page{}); !errors.Is(err, fiefview.ErrNotOwner) {
			t.Errorf("the orders of %s that wait: %v", id, err)
		}
	}
	if len(h.read) != 0 {
		t.Errorf("read %v", h.read)
	}
}

// TestNoOtherSessionReads refuses a token that is no session, and everybody but the owner on use cases
// without readers.
func TestNoOtherSessionReads(t *testing.T) {
	t.Parallel()
	h := newHouse()
	if _, _, err := h.views().List(t.Context(), as("a script token"), fiefview.Page{}); !errors.Is(err, fiefview.ErrNoSession) {
		t.Errorf("a script token: %v", err)
	}
	if _, _, err := fiefview.New(h, h, h).List(t.Context(), as("viewer"), fiefview.Page{}); !errors.Is(err, fiefview.ErrNotOwner) {
		t.Errorf("without readers: %v", err)
	}
	if h.asked != 0 || len(h.read) != 0 {
		t.Errorf("asked %d times, read %v", h.asked, h.read)
	}
}

// TestAThesisNeedsItsGrant checks which text of the thesis each reader gets: none without the grant for
// the fief's account, and with it the latest version that the fief followed. No other field holds a
// word of the thesis or of the agent's names for its orders.
func TestAThesisNeedsItsGrant(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		who, fief string
		version   int
	}{
		{"viewer", "open", 0},
		{"viewer with theses", "open", 3},
		{"viewer with theses", "over", 1},
		{"demo", "open", 0},
		{"demo with theses", "open", 3},
		{"demo with theses", "other", 0},
	} {
		h := newHouse()
		if tt.fief == "over" { // the versions of the open one are another account's, so no grant is for them
			h.links[1].Account = "bonds"
		}
		got, err := h.views().Fief(t.Context(), as(tt.who), tt.fief)
		if err != nil {
			t.Fatal(err)
		}
		if got.Thesis.Text.Version != tt.version || got.Thesis.Latest != tt.version || got.ThesisWithheld != (tt.version == 0) || len(got.Thesis.Versions) != tt.version {
			t.Errorf("%s, %s: version %d of %d, withheld %v; want version %d", tt.who, tt.fief, got.Thesis.Text.Version, got.Thesis.Latest, got.ThesisWithheld, tt.version)
		}
		got.Thesis = views.FiefThesis{Versions: got.Thesis.Versions[:0]}
		if text := fmt.Sprintf("%+v", got); strings.Contains(text, secret) || got.Voided != views.FiefVoidedWithheld {
			t.Errorf("%s, %s: %s", tt.who, tt.fief, text)
		}
	}
}

// TestAThesisThatCantBeReadIsNotWithheld tells a reader with the grant so, and one without only that they
// have none.
func TestAThesisThatCantBeReadIsNotWithheld(t *testing.T) {
	t.Parallel()
	for who, withheld := range map[string]bool{"viewer": true, "viewer with theses": false} {
		h := &unreadThesis{newHouse()}
		got, err := fiefview.New(h, h, h).WithReaders(h, h).Fief(t.Context(), as(who), "open")
		if err != nil || got.ThesisWithheld != withheld || got.Thesis.Text.Version != 0 || (got.Thesis.ID == "") != withheld {
			t.Errorf("%s: %+v, withheld %v, %v", who, got.Thesis, got.ThesisWithheld, err)
		}
	}
}

// unreadThesis is a house whose theses can't be read.
type unreadThesis struct{ *house }

func (h *unreadThesis) Fief(ctx context.Context, id string) (views.Fief, error) {
	f, err := h.house.Fief(ctx, id)
	f.Thesis = views.NewFiefThesis(f.Thesis.ID, nil, 1)
	return f, err
}

// TestAReadersOrdersAndHistory checks that a reader pages through all the orders by names that aren't
// the agent's, and through the history from the first approval on, without why an approval was
// voided.
func TestAReadersOrdersAndHistory(t *testing.T) {
	t.Parallel()
	v := newHouse().views()
	for size := 1; size <= 4; size++ {
		checkReadersOrders(t, v, size)
		history, err := allOf(t, size, func(p fiefview.Page) ([]views.FiefHistoryEntry, string, error) {
			return v.History(t.Context(), as("viewer"), "open", p)
		})
		if err != nil || len(history) != 2 || history[1].At != firstApproval() || history[0].Transition.Voided != views.FiefVoidedWithheld {
			t.Errorf("the history, %d at a time: %+v, %v", size, history, err)
		}
	}
	if _, _, err := v.Orders(t.Context(), as("viewer"), "open", false, fiefview.Page{Token: views.EncodeFiefCursor(orderNames()[0])}); !errors.Is(err, views.ErrInvalidCursor) {
		t.Errorf("a token by the agent's name: %v, want ErrInvalidCursor", err)
	}
}

// checkReadersOrders reads the orders, size at a time.
func checkReadersOrders(t *testing.T, v *fiefview.Views, size int) {
	t.Helper()
	orders, err := allOf(t, size, func(p fiefview.Page) ([]views.FiefOrder, string, error) {
		return v.Orders(t.Context(), as("viewer"), "open", false, p)
	})
	got := make([]string, 0, len(orders))
	for i := range orders {
		got = append(got, orders[i].ID+" "+orders[i].Unaccounted)
	}
	want := make([]string, 0, len(orderNames()))
	for _, name := range orderNames() {
		want = append(want, views.FiefOrderAlias(name)+" forgotten")
	}
	if diff := cmp.Diff(want, got); diff != "" || err != nil {
		t.Errorf("the orders, %d at a time: %v (-want +got):\n%s", size, err, diff)
	}
}

// TestAGrantEndsWithTheNextCall takes a reader's grants away between two pages: the next call answers as
// if the fief had never been there.
func TestAGrantEndsWithTheNextCall(t *testing.T) {
	t.Parallel()
	h := newHouse()
	v := h.views()
	_, next, err := v.List(t.Context(), as("viewer"), fiefview.Page{Size: 1})
	if err != nil || next == "" {
		t.Fatalf("the first page: %q, %v", next, err)
	}
	h.sights["viewer"] = &identity.FiefSight{}
	_, _, gone := v.List(t.Context(), as("viewer"), fiefview.Page{Size: 1, Token: next})
	_, _, never := v.List(t.Context(), as("viewer"), fiefview.Page{Size: 1, Token: views.EncodeFiefCursor("none")})
	if !errors.Is(gone, views.ErrInvalidCursor) || !same(gone, never) {
		t.Errorf("the next page: %v; of a fief there never was: %v", gone, never)
	}
	for name, err := range callsAbout(t, v, "viewer", "open") {
		if !same(err, fiefview.ErrUnknownFief) {
			t.Errorf("%s: %v", name, err)
		}
	}
	h.sights["viewer with theses"].Theses = nil
	if got, err := v.Fief(t.Context(), as("viewer with theses"), "open"); err != nil || !got.ThesisWithheld {
		t.Errorf("the thesis is withheld = %v, %v", got.ThesisWithheld, err)
	}
}

// TestWithoutAnAnswerThereIsNoFief has the authorization model down: every call of a reader's fails,
// with the same error for a fief there is and one there isn't, and nothing is read. The owner's go on.
func TestWithoutAnAnswerThereIsNoFief(t *testing.T) {
	t.Parallel()
	h := newHouse()
	h.down = true
	v := h.views()
	of := callsAbout(t, v, "viewer with theses", "open")
	for name, err := range callsAbout(t, v, "viewer with theses", "none") {
		if !errors.Is(err, kernel.ErrAuthzUnavailable) || !same(of[name], err) {
			t.Errorf("%s: %v, and of a fief there is %v", name, err, of[name])
		}
	}
	if got, _, err := v.List(t.Context(), as("viewer"), fiefview.Page{}); len(got) != 0 || !errors.Is(err, kernel.ErrAuthzUnavailable) {
		t.Errorf("the list: %v, %v", got, err)
	}
	if found, err := v.Any(t.Context(), as("demo")); found || !errors.Is(err, kernel.ErrAuthzUnavailable) {
		t.Errorf("any: %v, %v", found, err)
	}
	if len(h.read) != 0 {
		t.Errorf("read %v", h.read)
	}
	checkList(t, "owner", "proposed open other over")
}

// TestHiddenFiefsAreSkippedAPageAtATime has more hidden fiefs than are asked about at once before one that is
// seen.
func TestHiddenFiefsAreSkippedAPageAtATime(t *testing.T) {
	t.Parallel()
	h := &house{sights: newHouse().sights}
	for i := range 250 {
		h.links = append(h.links, identity.FiefLinks{ID: fmt.Sprintf("hidden-%d", i), Thesis: "t-" + secret, Account: "bonds"})
	}
	h.links = append(h.links, identity.FiefLinks{ID: "open", Thesis: "t-" + secret, Account: "brokerage"})
	got, next, err := h.views().List(t.Context(), as("viewer"), fiefview.Page{Size: 1})
	if err != nil || next != "" || len(got) != 1 || got[0].ID != "open" {
		t.Errorf("%v, %q, %v", got, next, err)
	}
	if !slices.Equal(h.read, []string{"open"}) {
		t.Errorf("read %v", h.read)
	}
}
