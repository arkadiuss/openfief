// Package fiefview holds the views' use cases of the fiefs (docs/DESIGN.md
// D-55): the list, a fief's page, its orders, its history and the wakes of its
// agent with their reviews (D-298). They only read.
//
// The owner reads all of it. A viewer and a demo session are readers (D-297):
// each fief is asked about for them before anything of it is read, one they may
// not see is one there isn't, and what they get of one is views.Fief.ForReader.
// What an agent wrote in a review, and whether it wrote one, follows the thesis grant.
// What waits for the owner is the owner's alone. Nobody else reads any of it, and
// the read API (D-137) serves none of it.
//
// The views context imports neither the fiefs context nor execution. What they
// keep comes through the ports here, which cmd/core implements over their
// stores.
package fiefview

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views"
)

// Errors of the use cases.
var (
	// ErrNoSession reports a session token that is missing, unknown, expired or
	// revoked.
	ErrNoSession error = &kernel.RefusalError{
		Text:   "no valid session",
		Public: kernel.TextNoSession,
	}
	// ErrNotOwner reports a valid session that may not make the call: one that is
	// neither the owner's nor a reader's, a reader's where only the owner may ask, or
	// one from an origin the core doesn't serve.
	ErrNotOwner error = &kernel.RefusalError{
		Text:   "only the owner may see the fiefs",
		Public: kernel.TextNotOwner,
	}
	// ErrUnknownFief reports a fief there isn't.
	ErrUnknownFief error = &kernel.RefusalError{
		Text:   "no such fief",
		Public: "There is no such fief. Reload the page.",
	}
)

// Owners checks that a session is the owner's (D-66, D-79); the identity context
// answers it in cmd/core, with errors wrapping ErrNoSession or ErrNotOwner.
type Owners interface {
	CheckOwner(ctx context.Context, origin, sessionToken string) error
}

// Readers says who reads by a session that is not the owner's; the identity context
// answers it in cmd/core.
type Readers interface {
	// Reader returns the viewer or the demo session of a session that is valid on
	// origin, and an error wrapping ErrNoSession or ErrNotOwner for any other.
	Reader(ctx context.Context, origin, sessionToken string) (identity.Caller, error)
}

// Rights says what a reader may do with a fief's records (D-297). An error is a
// refusal; identityapp.FiefAuthorizer has it.
type Rights interface {
	MayOnFief(ctx context.Context, c identity.Caller, a identity.FiefAction, r identity.FiefRecord) (bool, error)
}

// Fiefs reads the fiefs. One whose record can't be read is returned as
// unreadable, never as an error, so that it hides no other.
type Fiefs interface {
	// Any says whether there is a fief.
	Any(ctx context.Context) (bool, error)
	// List returns at most limit fiefs after the fief after, or from the first when
	// it is empty, and an error wrapping views.ErrInvalidCursor when there is no
	// such fief.
	List(ctx context.Context, after string, limit int) ([]views.Fief, error)
	// Fief returns the fief id, or an error wrapping ErrUnknownFief.
	Fief(ctx context.Context, id string) (views.Fief, error)
	// IDs returns the IDs of what List returns, and fails as it does.
	IDs(ctx context.Context, after string, limit int) ([]string, error)
	// These returns the fiefs ids as List does, in their order, without those there
	// aren't.
	These(ctx context.Context, ids []string) ([]views.Fief, error)
	// FirstApproval returns when the owner first approved the fief, the zero time when
	// they never did.
	FirstApproval(ctx context.Context, id string) (time.Time, error)
	// History returns at most limit entries of the fief's history before the cursor,
	// or from the latest when it is nil, each with its cursor.
	History(ctx context.Context, id string, before *views.FiefHistoryCursor, limit int) ([]Entry, error)
}

// Entry is an entry of a fief's history with the cursor of the page it would
// end.
type Entry struct {
	views.FiefHistoryEntry

	Cursor views.FiefHistoryCursor
}

// Orders reads what the agents of the fiefs asked to trade. One whose record
// can't be read is returned as unreadable, never as an error.
type Orders interface {
	// Orders returns at most limit of the fief's orders, the latest first, after the
	// one named after, or from the latest when it is empty; with awaiting, only those
	// that wait for the owner. It returns an error wrapping views.ErrInvalidCursor
	// when the fief has no such order.
	Orders(ctx context.Context, fief string, awaiting bool, after string, limit int) ([]views.FiefOrder, error)
	// OrderOf returns the ID of the fief's order that views.FiefOrderAlias names
	// alias, or an error wrapping views.ErrInvalidCursor when it has none.
	OrderOf(ctx context.Context, fief, alias string) (string, error)
	// Waiting returns what else of the fief waits for the owner, or an error wrapping
	// ErrUnknownFief. It answers for a fief whose own record can't be read.
	Waiting(ctx context.Context, fief string) (views.FiefWaiting, error)
}

// Views are the use cases.
type Views struct {
	owners  Owners
	readers Readers
	rights  Rights
	fiefs   Fiefs
	orders  Orders
	wakes   wakePorts
}

// New returns the use cases over their ports, for the owner alone.
func New(owners Owners, fiefs Fiefs, orders Orders) *Views {
	return &Views{owners: owners, fiefs: fiefs, orders: orders}
}

// WithReaders returns v for readers too, each with what rights says they may see.
func (v *Views) WithReaders(readers Readers, rights Rights) *Views {
	out := *v
	out.readers, out.rights = readers, rights
	return &out
}

// Caller is who asks: the session's token and the origin it came from.
type Caller struct {
	Origin, SessionToken string
}

// Page asks for a page of a list: its size, 0 for the default, and the token of
// the page before it, empty for the first.
type Page struct {
	Size  int
	Token string
}

// Any says whether there is a fief that the caller may see.
func (v *Views) Any(ctx context.Context, by Caller) (bool, error) {
	reader, err := v.readerOf(ctx, by)
	if err != nil {
		return false, err
	}
	if reader != nil {
		first, seenErr := v.seen(ctx, *reader, "", 1)
		return len(first) > 0, seenErr
	}
	found, err := v.fiefs.Any(ctx)
	if err != nil {
		return false, fmt.Errorf("looking for a fief: %w", err)
	}
	return found, nil
}

// List returns a page of the fiefs, and the token of the next, empty on the last.
func (v *Views) List(ctx context.Context, by Caller, p Page) ([]views.Fief, string, error) {
	reader, err := v.readerOf(ctx, by)
	if err != nil {
		return nil, "", err
	}
	size, after, err := p.after()
	if err != nil {
		return nil, "", err
	}
	if reader != nil {
		return v.listFor(ctx, *reader, after, size)
	}
	got, err := v.fiefs.List(ctx, after, size+1)
	if err != nil {
		return nil, "", fmt.Errorf("listing the fiefs: %w", err)
	}
	out, more := cut(got, size)
	if !more {
		return out, "", nil
	}
	return out, views.EncodeFiefCursor(out[size-1].ID), nil
}

// Fief returns the fief id, or an error wrapping ErrUnknownFief.
func (v *Views) Fief(ctx context.Context, by Caller, id string) (views.Fief, error) {
	reader, err := v.readerOf(ctx, by)
	if err != nil {
		return views.Fief{}, err
	}
	if !names(id) {
		return views.Fief{}, ErrUnknownFief
	}
	if reader != nil {
		return v.fiefFor(ctx, *reader, id)
	}
	got, err := v.fiefs.Fief(ctx, id)
	if err != nil {
		return views.Fief{}, fmt.Errorf("reading the fief: %w", err)
	}
	return got, nil
}

// Orders returns a page of the fief's orders, only those that wait for the owner
// with awaiting, and the token of the next, empty on the last. Of a fief there isn't
// the owner gets none, and a reader an error wrapping ErrUnknownFief. No reader may ask
// with awaiting.
func (v *Views) Orders(ctx context.Context, by Caller, fief string, awaiting bool, p Page) ([]views.FiefOrder, string, error) {
	reader, err := v.readerOf(ctx, by)
	if err != nil {
		return nil, "", err
	}
	if reader != nil && awaiting {
		return nil, "", ErrNotOwner
	}
	size, after, err := p.after()
	if err != nil {
		return nil, "", err
	}
	if reader != nil {
		return v.ordersFor(ctx, *reader, fief, after, size)
	}
	if !names(fief) {
		return nil, "", nil
	}
	got, err := v.orders.Orders(ctx, fief, awaiting, after, size+1)
	if err != nil {
		return nil, "", fmt.Errorf("listing the fief's orders: %w", err)
	}
	out, more := cut(got, size)
	if err := v.mark(ctx, nil, fief, out); err != nil {
		return nil, "", err
	}
	if !more {
		return out, "", nil
	}
	return out, views.EncodeFiefCursor(out[size-1].ID), nil
}

// Waiting returns what of the fief waits for the owner besides its approval and the orders that
// wait for theirs, or an error wrapping ErrUnknownFief.
func (v *Views) Waiting(ctx context.Context, by Caller, fief string) (views.FiefWaiting, error) {
	if err := v.checkOwner(ctx, by); err != nil {
		return views.FiefWaiting{}, err
	}
	if !names(fief) {
		return views.FiefWaiting{}, ErrUnknownFief
	}
	got, err := v.orders.Waiting(ctx, fief)
	if err != nil {
		return views.FiefWaiting{}, fmt.Errorf("reading what of the fief waits for the owner: %w", err)
	}
	return got, nil
}

// History returns a page of the fief's history, the latest first, and the token of
// the next, empty on the last. A reader's goes back to the fief's first approval. Of a
// fief there isn't the owner gets none, and a reader an error wrapping ErrUnknownFief.
func (v *Views) History(ctx context.Context, by Caller, fief string, p Page) ([]views.FiefHistoryEntry, string, error) {
	reader, err := v.readerOf(ctx, by)
	if err != nil {
		return nil, "", err
	}
	size, err := views.FiefPageSize(p.Size)
	if err != nil {
		return nil, "", fmt.Errorf("paging: %w", err)
	}
	before, err := views.ParseFiefHistoryCursor(p.Token)
	if err != nil {
		return nil, "", fmt.Errorf("paging: %w", err)
	}
	if reader != nil {
		return v.historyFor(ctx, *reader, fief, before, size)
	}
	if !names(fief) {
		return nil, "", nil
	}
	got, err := v.fiefs.History(ctx, fief, before, size+1)
	if err != nil {
		return nil, "", fmt.Errorf("reading the fief's history: %w", err)
	}
	out, next := entriesOf(got, size)
	return out, next, nil
}

// entriesOf returns at most size of got, and the token of the page after them, empty when they
// are all.
func entriesOf(got []Entry, size int) (out []views.FiefHistoryEntry, next string) { //nolint:nonamedreturns // they say which is which
	got, more := cut(got, size)
	out = make([]views.FiefHistoryEntry, 0, len(got))
	for i := range got {
		out = append(out, got[i].FiefHistoryEntry)
	}
	if !more {
		return out, ""
	}
	return out, got[size-1].Cursor.Encode()
}

func (v *Views) checkOwner(ctx context.Context, by Caller) error {
	if err := v.owners.CheckOwner(ctx, by.Origin, by.SessionToken); err != nil {
		return fmt.Errorf("checking the owner: %w", err)
	}
	return nil
}

// after returns the page's size and the ID the page before it ended with.
func (p Page) after() (size int, id string, err error) { //nolint:nonamedreturns // they say which is which
	if size, err = views.FiefPageSize(p.Size); err != nil {
		return 0, "", fmt.Errorf("paging: %w", err)
	}
	if id, err = views.ParseFiefCursor(p.Token); err != nil {
		return 0, "", fmt.Errorf("paging: %w", err)
	}
	return size, id, nil
}

// names says whether id can be a fief's: a store keeps no text with a NUL, and fails
// when it is asked for one.
func names(id string) bool { return !strings.ContainsRune(id, 0) }

// cut returns at most size of rows, and whether there are more.
func cut[T any](rows []T, size int) ([]T, bool) {
	if len(rows) <= size {
		return rows, false
	}
	return rows[:size], true
}
