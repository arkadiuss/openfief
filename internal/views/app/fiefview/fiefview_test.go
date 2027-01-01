package fiefview_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
)

// owners knows one session, the owner's.
type owners struct{}

func (owners) CheckOwner(_ context.Context, _, token string) error {
	switch token {
	case "owner":
		return nil
	case "":
		return fiefview.ErrNoSession
	}
	return fiefview.ErrNotOwner
}

// records has n fiefs, orders and entries, named 0 to n-1, and counts what is read.
type records struct{ n, reads int }

func (r *records) Any(context.Context) (bool, error) { r.reads++; return r.n > 0, nil }

func (r *records) List(_ context.Context, after string, limit int) ([]views.Fief, error) {
	r.reads++
	var out []views.Fief
	for i := r.from(after); i < min(r.n, r.from(after)+limit); i++ {
		out = append(out, views.Fief{ID: strconv.Itoa(i)})
	}
	return out, nil
}

func (r *records) Fief(_ context.Context, id string) (views.Fief, error) {
	r.reads++
	if r.from(id) > r.n {
		return views.Fief{}, fiefview.ErrUnknownFief
	}
	return views.Fief{ID: id}, nil
}

func (r *records) History(_ context.Context, _ string, before *views.FiefHistoryCursor, limit int) ([]fiefview.Entry, error) {
	r.reads++
	from := 0
	if before != nil {
		from = int(before.Seq) + 1
	}
	var out []fiefview.Entry
	for i := from; i < min(r.n, from+limit); i++ {
		c := views.FiefHistoryCursor{Kind: "transition", Seq: int64(i)}
		c.At = c.At.AddDate(1, 0, 0)
		out = append(out, fiefview.Entry{FiefHistoryEntry: views.FiefHistoryEntry{Transition: &views.FiefTransition{To: strconv.Itoa(i)}}, Cursor: c})
	}
	return out, nil
}

func (r *records) Orders(_ context.Context, _ string, _ bool, after string, limit int) ([]views.FiefOrder, error) {
	r.reads++
	var out []views.FiefOrder
	for i := r.from(after); i < min(r.n, r.from(after)+limit); i++ {
		out = append(out, views.FiefOrder{ID: strconv.Itoa(i)})
	}
	return out, nil
}

func (r *records) IDs(ctx context.Context, after string, limit int) ([]string, error) {
	got, err := r.List(ctx, after, limit)
	out := make([]string, 0, len(got))
	for i := range got {
		out = append(out, got[i].ID)
	}
	return out, err
}

func (r *records) These(_ context.Context, ids []string) ([]views.Fief, error) {
	r.reads++
	out := make([]views.Fief, 0, len(ids))
	for _, id := range ids {
		out = append(out, views.Fief{ID: id})
	}
	return out, nil
}

func (r *records) FirstApproval(context.Context, string) (time.Time, error) {
	r.reads++
	return time.Time{}, nil
}

func (r *records) OrderOf(context.Context, string, string) (string, error) {
	r.reads++
	return "", views.ErrInvalidCursor
}

func (r *records) Waiting(context.Context, string) (views.FiefWaiting, error) {
	r.reads++
	return views.FiefWaiting{Missing: []views.FiefMissingTransaction{{Order: "o"}}}, nil
}

func (r *records) from(after string) int {
	if after == "" {
		return 0
	}
	i, err := strconv.Atoi(after)
	if err != nil {
		return r.n
	}
	return i + 1
}

// pages are the three lists, each as the names of a page's rows.
func pages(v *fiefview.Views) map[string]func(fiefview.Caller, fiefview.Page) ([]string, string, error) {
	return map[string]func(fiefview.Caller, fiefview.Page) ([]string, string, error){
		"fiefs": func(by fiefview.Caller, p fiefview.Page) ([]string, string, error) {
			got, next, err := v.List(context.Background(), by, p)
			ids := make([]string, 0, len(got))
			for i := range got {
				ids = append(ids, got[i].ID)
			}
			return ids, next, err //nolint:wrapcheck // the test checks what it wraps
		},
		"orders": func(by fiefview.Caller, p fiefview.Page) ([]string, string, error) {
			got, next, err := v.Orders(context.Background(), by, "0", false, p)
			ids := make([]string, 0, len(got))
			for i := range got {
				ids = append(ids, got[i].ID)
			}
			return ids, next, err //nolint:wrapcheck // the test checks what it wraps
		},
		"history": func(by fiefview.Caller, p fiefview.Page) ([]string, string, error) {
			got, next, err := v.History(context.Background(), by, "0", p)
			ids := make([]string, 0, len(got))
			for i := range got {
				ids = append(ids, got[i].Transition.To)
			}
			return ids, next, err //nolint:wrapcheck // the test checks what it wraps
		},
	}
}

func TestNothingIsReadForAnyoneButTheOwner(t *testing.T) {
	t.Parallel()
	r := &records{n: 3}
	v := fiefview.New(owners{}, r, r)
	for token, want := range map[string]error{"": fiefview.ErrNoSession, "viewer": fiefview.ErrNotOwner} {
		by := fiefview.Caller{SessionToken: token}
		if _, err := v.Any(t.Context(), by); !errors.Is(err, want) {
			t.Errorf("%q, any: %v", token, err)
		}
		if _, err := v.Fief(t.Context(), by, "0"); !errors.Is(err, want) {
			t.Errorf("%q, a fief: %v", token, err)
		}
		if got, err := v.Waiting(t.Context(), by, "0"); !errors.Is(err, want) || len(got.Missing) != 0 {
			t.Errorf("%q, what waits: %v", token, err)
		}
		for name, list := range pages(v) {
			// The refusal comes before what is wrong with the page.
			if _, _, err := list(by, fiefview.Page{Size: -1}); !errors.Is(err, want) {
				t.Errorf("%q, %s: %v", token, name, err)
			}
		}
	}
	if r.reads != 0 {
		t.Errorf("%d reads", r.reads)
	}
}

// TestAnIDNoFiefCanHaveNamesNone asks for a fief by an ID with a NUL, which no store
// keeps: there is none, and no store is asked.
func TestAnIDNoFiefCanHaveNamesNone(t *testing.T) {
	t.Parallel()
	r := &records{n: 3}
	v := fiefview.New(owners{}, r, r)
	by, id := fiefview.Caller{SessionToken: "owner"}, "0\x00"
	if _, err := v.Fief(t.Context(), by, id); !errors.Is(err, fiefview.ErrUnknownFief) {
		t.Errorf("the fief: %v, want ErrUnknownFief", err)
	}
	if _, err := v.Waiting(t.Context(), by, id); !errors.Is(err, fiefview.ErrUnknownFief) {
		t.Errorf("what waits: %v, want ErrUnknownFief", err)
	}
	if got, next, err := v.Orders(t.Context(), by, id, false, fiefview.Page{}); len(got) != 0 || next != "" || err != nil {
		t.Errorf("its orders: %v, %q, %v, want none", got, next, err)
	}
	if got, next, err := v.History(t.Context(), by, id, fiefview.Page{}); len(got) != 0 || next != "" || err != nil {
		t.Errorf("its history: %v, %q, %v, want none", got, next, err)
	}
	if r.reads != 0 {
		t.Errorf("%d reads", r.reads)
	}
}

// walk reads a list two rows at a time, and returns the rows and how many pages they
// took.
func walk(t *testing.T, by fiefview.Caller, list func(fiefview.Caller, fiefview.Page) ([]string, string, error)) (all []string, count int) { //nolint:nonamedreturns // they say which is which
	t.Helper()
	token := ""
	for count = 1; ; count++ {
		got, next, err := list(by, fiefview.Page{Size: 2, Token: token})
		if err != nil {
			t.Fatal(err)
		}
		all, token = append(all, got...), next
		if next == "" {
			return all, count
		}
	}
}

func TestTheListsComeAPageAtATime(t *testing.T) {
	t.Parallel()
	r := &records{n: 5}
	v := fiefview.New(owners{}, r, r)
	by := fiefview.Caller{SessionToken: "owner"}
	for name, list := range pages(v) {
		all, count := walk(t, by, list)
		if want := []string{"0", "1", "2", "3", "4"}; !slices.Equal(all, want) || count != 3 {
			t.Errorf("%s: %v in %d pages", name, all, count)
		}
		// A full last page has no next.
		if _, next, err := list(by, fiefview.Page{Size: 5}); next != "" || err != nil {
			t.Errorf("%s: a page after the last, %q, %v", name, next, err)
		}
		if _, _, err := list(by, fiefview.Page{Size: 101}); !errors.Is(err, views.ErrInvalidPageSize) {
			t.Errorf("%s: %v", name, err)
		}
		if _, _, err := list(by, fiefview.Page{Token: "!"}); !errors.Is(err, views.ErrInvalidCursor) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestAFiefIsFoundOrUnknown(t *testing.T) {
	t.Parallel()
	r := &records{n: 5}
	v := fiefview.New(owners{}, r, r)
	by := fiefview.Caller{SessionToken: "owner"}
	if found, err := v.Any(t.Context(), by); !found || err != nil {
		t.Errorf("any: %t, %v", found, err)
	}
	if _, err := v.Fief(t.Context(), by, "9"); !errors.Is(err, fiefview.ErrUnknownFief) {
		t.Errorf("a fief there isn't: %v", err)
	}
}
