package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/thesis"
	"github.com/arkadiuss/openfief/internal/thesis/app"
)

// memStore is an in-memory app.Store with the versions' rules of the real one.
type memStore struct {
	mu       sync.Mutex
	versions map[string][]thesis.Version
	order    []string
	// accepted are the wakes that have their version.
	accepted map[int64]bool
}

func (m *memStore) Accept(ctx context.Context, id string, base int, wake int64, at time.Time, d *thesis.Draft, within func(context.Context) error) error {
	if m.accepted[wake] {
		return nil
	}
	if err := m.Save(ctx, id, base, at, d, within); err != nil {
		return err
	}
	if m.accepted == nil {
		m.accepted = map[int64]bool{}
	}
	m.accepted[wake] = true
	return nil
}

func (m *memStore) Save(ctx context.Context, id string, base int, at time.Time, d *thesis.Draft, within func(context.Context) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	have := m.versions[id]
	if err := versionsAgree(base, len(have)); err != nil {
		return err
	}
	if within != nil {
		if err := within(ctx); err != nil {
			return err
		}
	}
	if m.versions == nil {
		m.versions = map[string][]thesis.Version{}
	}
	if base == 0 {
		m.order = append(m.order, id)
	}
	m.versions[id] = append(have, thesis.Version{Number: base + 1, SavedAt: at, Draft: *d})
	return nil
}

// versionsAgree is the real store's rule: a new thesis has no versions, an edit
// is made on the latest one.
func versionsAgree(base, have int) error {
	switch {
	case base == 0 && have > 0, base > 0 && have != base && have > 0:
		return thesis.ErrStale
	case base > 0 && have == 0:
		return thesis.ErrNotFound
	}
	return nil
}

func (m *memStore) Get(_ context.Context, id string) (thesis.Thesis, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.versions[id]) == 0 {
		return thesis.Thesis{}, thesis.ErrNotFound
	}
	return thesis.Thesis{ID: id, Versions: slices.Clone(m.versions[id])}, nil
}

func (m *memStore) List(context.Context) ([]thesis.Summary, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []thesis.Summary
	for _, id := range slices.Backward(m.order) {
		vs := m.versions[id]
		out = append(out, thesis.Summary{ID: id, Version: len(vs), CreatedAt: vs[0].SavedAt, UpdatedAt: vs[len(vs)-1].SavedAt, Draft: vs[len(vs)-1].Draft})
	}
	return out, nil
}

// owners admits the session token "owner" only.
type owners struct{}

func (owners) OwnerSession(_ context.Context, _, token string) (string, error) {
	switch token {
	case "owner":
		return "aaaaaaaaaaaaaaaa", nil
	case "read":
		return "", app.ErrNotOwner
	}
	return "", app.ErrNoSession
}

// audit records the changes it is asked to, or fails.
type audit struct {
	got  []app.Change
	fail error
}

func (a *audit) RecordChange(_ context.Context, c *app.Change) error {
	if a.fail != nil {
		return a.fail
	}
	a.got = append(a.got, *c)
	return nil
}

// day is the time every change is stamped with.
func day() time.Time { return time.Date(2026, 11, 21, 9, 0, 0, 0, time.UTC) }

func setup() (*app.Theses, *memStore, *audit) {
	store, au := &memStore{}, &audit{}
	n := 0
	ids := func() (string, error) {
		n++
		return fmt.Sprintf("%016x", n), nil
	}
	return app.New(store, owners{}, au, ids, day, &proposals{}, &proposals{}), store, au
}

func draft() *thesis.Draft {
	return &thesis.Draft{
		Statement: "Services revenue keeps growing.", Instruments: []string{"EXMP"}, Horizon: thesis.HorizonLongTerm,
		Invalidation: []string{"Growth stalls for two quarters."}, Sources: []string{"The holdings card."},
	}
}

func TestSaveAndEditKeepEveryVersionAndAuditEach(t *testing.T) {
	t.Parallel()
	theses, _, au := setup()
	ctx := t.Context()

	saved, err := theses.Save(ctx, "o", "owner", draft())
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if len(saved.Versions) != 1 || saved.Versions[0].Number != 1 {
		t.Fatalf("Save() versions = %+v, want version 1 only", saved.Versions)
	}
	edit := draft()
	edit.Statement = "Services revenue keeps growing, and margins widen."
	edited, err := theses.Edit(ctx, "o", "owner", saved.ID, 1, edit)
	if err != nil {
		t.Fatalf("Edit() error = %v", err)
	}
	if len(edited.Versions) != 2 || edited.Latest().Draft.Statement != edit.Statement || edited.Versions[0].Draft.Statement != draft().Statement {
		t.Fatalf("Edit() versions = %+v, want the new text on top of the old", edited.Versions)
	}
	want := []app.Change{
		{At: day(), Session: "aaaaaaaaaaaaaaaa", Thesis: saved.ID, Version: 1, Edited: false},
		{At: day(), Session: "aaaaaaaaaaaaaaaa", Thesis: saved.ID, Version: 2, Edited: true},
	}
	if diff := cmp.Diff(want, au.got); diff != "" {
		t.Errorf("audit entries mismatch (-want +got):\n%s", diff)
	}
}

func TestEditRefusals(t *testing.T) {
	t.Parallel()
	theses, store, au := setup()
	ctx := t.Context()
	saved, err := theses.Save(ctx, "o", "owner", draft())
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if _, err := theses.Edit(ctx, "o", "owner", saved.ID, 1, draft()); err != nil {
		t.Fatalf("Edit() error = %v", err)
	}
	broken := draft()
	broken.Horizon = "medium_term"
	tests := []struct {
		name string
		id   string
		base int
		d    *thesis.Draft
		want error
	}{
		{"an edit of a version that is no longer the latest", saved.ID, 1, draft(), thesis.ErrStale},
		{"an edit of a thesis that does not exist", "ffffffffffffffff", 1, draft(), thesis.ErrNotFound},
		{"an id of the wrong shape", "../etc/passwd", 1, draft(), thesis.ErrNotFound},
		{"a base below 1", saved.ID, 0, draft(), thesis.ErrNotFound},
		{"a draft that breaks a rule", saved.ID, 2, broken, thesis.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			before, entries := len(store.versions[saved.ID]), len(au.got)
			if _, err := theses.Edit(ctx, "o", "owner", tt.id, tt.base, tt.d); !errors.Is(err, tt.want) {
				t.Fatalf("Edit() error = %v, want %v", err, tt.want)
			}
			if len(store.versions[saved.ID]) != before || len(au.got) != entries {
				t.Errorf("a refused edit stored or audited something")
			}
		})
	}
}

func TestAnEntryTheLogCannotTakeKeepsTheVersionOut(t *testing.T) {
	t.Parallel()
	theses, store, au := setup()
	au.fail = kernel.ErrAuditUnavailable
	_, err := theses.Save(t.Context(), "o", "owner", draft())
	if !errors.Is(err, kernel.ErrAuditUnavailable) {
		t.Fatalf("Save() error = %v, want ErrAuditUnavailable", err)
	}
	if len(store.versions) != 0 {
		t.Errorf("a save whose entry failed was stored")
	}
}

func TestEveryCallIsTheOwnersAlone(t *testing.T) {
	t.Parallel()
	theses, _, _ := setup()
	ctx := t.Context()
	saved, err := theses.Save(ctx, "o", "owner", draft())
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	calls := map[string]func(token string) error{
		"Save": func(tok string) error { return wrap(theses.Save(ctx, "o", tok, draft())) },
		"Edit": func(tok string) error { return wrap(theses.Edit(ctx, "o", tok, saved.ID, 1, draft())) },
		"Get":  func(tok string) error { return wrap(theses.Get(ctx, "o", tok, saved.ID)) },
		"List": func(tok string) error { return wrap(theses.List(ctx, "o", tok)) },
	}
	for name, call := range calls {
		t.Run(name+" refuses a read-scoped session", func(t *testing.T) {
			t.Parallel()
			if err := call("read"); !errors.Is(err, app.ErrNotOwner) {
				t.Errorf("%s() error = %v, want ErrNotOwner", name, err)
			}
		})
		t.Run(name+" refuses no session", func(t *testing.T) {
			t.Parallel()
			if err := call("nobody"); !errors.Is(err, app.ErrNoSession) {
				t.Errorf("%s() error = %v, want ErrNoSession", name, err)
			}
		})
	}
}

// wrap returns the error of a call, wrapped, whatever it returned.
func wrap[T any](_ T, err error) error {
	if err != nil {
		return fmt.Errorf("the call: %w", err)
	}
	return nil
}

func TestGetAndList(t *testing.T) {
	t.Parallel()
	theses, _, _ := setup()
	ctx := t.Context()
	a, err := theses.Save(ctx, "o", "owner", draft())
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	other := draft()
	other.Statement = "Another claim."
	b, err := theses.Save(ctx, "o", "owner", other)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	list, err := theses.List(ctx, "o", "owner")
	if err != nil || len(list) != 2 || list[0].ID != b.ID || list[1].ID != a.ID {
		t.Fatalf("List() = %+v, %v, want the newest first", list, err)
	}
	if _, err := theses.Get(ctx, "o", "owner", "ffffffffffffffff"); !errors.Is(err, thesis.ErrNotFound) {
		t.Errorf("Get(unknown) error = %v, want ErrNotFound", err)
	}
}

// proposals answers what wake-1 and wake-2 of fief-1 propose for thesis 1, and counts the reads.
type proposals struct {
	reads int
	base  int
	text  string
}

func (p *proposals) Proposed(_ context.Context, fief, wake string) (app.Proposal, error) {
	p.reads++
	number := map[string]int64{"wake-1": 1, "wake-2": 2}[wake]
	if fief != "fief-1" || number == 0 {
		return app.Proposal{}, app.ErrNoProposal
	}
	d := draft()
	d.Statement = p.text
	return app.Proposal{Wake: number, Base: p.base, Draft: *d}, nil
}

func (p *proposals) ThesisOf(context.Context, string) (string, error) {
	p.reads++
	return fmt.Sprintf("%016x", 1), nil
}

// errLogDown is the error of an audit log that takes nothing.
var errLogDown = errors.New("the log is down")

// accepting is a thesis saved at version 1, and proposals for it.
func accepting(t *testing.T) (*app.Theses, *memStore, *audit, *proposals) {
	t.Helper()
	store, au, p := &memStore{}, &audit{}, &proposals{base: 1, text: "Demand  widens."}
	theses := app.New(store, owners{}, au, func() (string, error) { return fmt.Sprintf("%016x", 1), nil }, day, p, p)
	if _, err := theses.Save(t.Context(), "origin", "owner", draft()); err != nil {
		t.Fatal(err)
	}
	return theses, store, au, p
}

// TestAcceptIsTheOwnersAlone reads nothing for another session, and stores nothing for a fief
// and a wake that propose nothing or without an audit entry.
func TestAcceptIsTheOwnersAlone(t *testing.T) {
	t.Parallel()
	theses, store, au, p := accepting(t)
	ctx := t.Context()
	for token, want := range map[string]error{"read": app.ErrNotOwner, "": app.ErrNoSession} {
		if _, err := theses.Accept(ctx, "origin", token, "fief-1", "wake-1"); !errors.Is(err, want) {
			t.Errorf("by %q: %v, want %v", token, err, want)
		}
	}
	if p.reads != 0 || len(au.got) != 1 {
		t.Fatalf("a caller who isn't the owner had %d reads and %d entries", p.reads, len(au.got)-1)
	}
	for _, bad := range [][2]string{{"", "wake-1"}, {"fief-1", ""}, {"fief-\x00", "wake-1"}, {"fief-2", "wake-1"}, {"fief-1", "wake-3"}} {
		if _, err := theses.Accept(ctx, "origin", "owner", bad[0], bad[1]); !errors.Is(err, app.ErrNoProposal) || !errors.Is(err, thesis.ErrNotFound) {
			t.Errorf("accepting %q: %v, want no proposal", bad, err)
		}
	}
	au.fail = errLogDown
	if _, err := theses.Accept(ctx, "origin", "owner", "fief-1", "wake-1"); !errors.Is(err, errLogDown) {
		t.Errorf("without an entry: %v", err)
	}
	if got := store.versions[fmt.Sprintf("%016x", 1)]; len(got) != 1 {
		t.Errorf("%d versions, want the saved one", len(got))
	}
}

// TestAccept has the owner accept a proposed text: it becomes the next version once, with an
// entry that names the fief and the wake; one under an old version stores nothing.
func TestAccept(t *testing.T) {
	t.Parallel()
	theses, store, au, _ := accepting(t)
	ctx := t.Context()
	for range 2 {
		got, err := theses.Accept(ctx, "origin", "owner", "fief-1", "wake-1")
		if err != nil || got.Latest().Number != 2 || got.Latest().Draft.Statement != "Demand widens." {
			t.Fatalf("Accept = %+v, %v; want version 2 with the tidied text", got.Latest(), err)
		}
	}
	want := app.Change{At: day(), Session: "aaaaaaaaaaaaaaaa", Thesis: fmt.Sprintf("%016x", 1), Version: 2, Edited: true, Fief: "fief-1", Wake: 1}
	if diff := cmp.Diff([]app.Change{want}, au.got[1:]); diff != "" {
		t.Errorf("the entries (-want +got):\n%s", diff)
	}
	_, err := theses.Accept(ctx, "origin", "owner", "fief-1", "wake-2")
	if !errors.Is(err, thesis.ErrStale) || !strings.Contains(string(kernel.PublicTextOf(err)), "proposed for") {
		t.Errorf("a proposal under an old version: %v", err)
	}
	if got := store.versions[fmt.Sprintf("%016x", 1)]; len(got) != 2 || len(au.got) != 2 {
		t.Errorf("%d versions and %d entries, want the accepted one and no more", len(got), len(au.got))
	}
}

// TestAcceptChecksTheTextAsAnyOther stores nothing for a proposal that is no thesis.
func TestAcceptChecksTheTextAsAnyOther(t *testing.T) {
	t.Parallel()
	theses, store, au, p := accepting(t)
	p.text = "Put 5000 PLN into it."
	if _, err := theses.Accept(t.Context(), "origin", "owner", "fief-1", "wake-1"); !errors.Is(err, thesis.ErrInvalid) {
		t.Errorf("a proposal that is no thesis: %v", err)
	}
	if got := store.versions[fmt.Sprintf("%016x", 1)]; len(got) != 1 || len(au.got) != 1 {
		t.Errorf("%d versions and %d entries, want the saved one and its entry", len(got), len(au.got))
	}
}
