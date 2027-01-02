package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/thesis"
)

// Theses are the draft theses use cases (D-229), each checked against the
// owner's session: a session that is not the owner's reads and writes
// nothing.
type Theses struct {
	store  Store
	owners Owners
	audit  Auditor
	ids    IDs
	now    func() time.Time
	// proposals and fiefs are what Accept reads.
	proposals Proposals
	fiefs     FiefTheses
}

// New returns the use cases over store, with the owner's session checked by
// owners, every save and edit entered in the audit log through audit, new
// thesis IDs made by ids and the time taken from now. What the agents propose
// is read from proposals, and a fief's thesis from fiefs.
func New(store Store, owners Owners, audit Auditor, ids IDs, now func() time.Time, proposals Proposals, fiefs FiefTheses) *Theses {
	return &Theses{store: store, owners: owners, audit: audit, ids: ids, now: now, proposals: proposals, fiefs: fiefs}
}

// Save stores draft as a new thesis, version 1, and returns it. A draft that
// breaks a rule is an error wrapping thesis.ErrInvalid.
func (t *Theses) Save(ctx context.Context, origin, sessionToken string, draft *thesis.Draft) (thesis.Thesis, error) {
	session, err := t.owner(ctx, origin, sessionToken)
	if err != nil {
		return thesis.Thesis{}, err
	}
	d, err := thesis.New(draft)
	if err != nil {
		return thesis.Thesis{}, fmt.Errorf("saving a draft thesis: %w", err)
	}
	id, err := t.ids()
	if err != nil {
		return thesis.Thesis{}, fmt.Errorf("making a thesis ID: %w", err)
	}
	if err := t.store.Save(ctx, id, 0, t.now().UTC(), &d, t.recording(&Change{Session: session, Thesis: id, Version: 1})); err != nil {
		return thesis.Thesis{}, fmt.Errorf("saving a draft thesis: %w", err)
	}
	return t.Get(ctx, origin, sessionToken, id)
}

// Edit stores draft as the version after base of the thesis id, keeping the
// earlier versions, and returns the thesis. base is the version the owner
// edited; when the thesis has a newer one the error wraps thesis.ErrStale and
// nothing is stored. A draft that breaks a rule wraps thesis.ErrInvalid, and
// a thesis that does not exist thesis.ErrNotFound.
func (t *Theses) Edit(ctx context.Context, origin, sessionToken, id string, base int, draft *thesis.Draft) (thesis.Thesis, error) {
	session, err := t.owner(ctx, origin, sessionToken)
	if err != nil {
		return thesis.Thesis{}, err
	}
	if !validID(id) || base < 1 {
		return thesis.Thesis{}, fmt.Errorf("editing a draft thesis: %w", thesis.ErrNotFound)
	}
	d, err := thesis.New(draft)
	if err != nil {
		return thesis.Thesis{}, fmt.Errorf("editing a draft thesis: %w", err)
	}
	if err := t.store.Save(ctx, id, base, t.now().UTC(), &d, t.recording(&Change{Session: session, Thesis: id, Version: base + 1, Edited: true})); err != nil {
		return thesis.Thesis{}, fmt.Errorf("editing a draft thesis: %w", err)
	}
	return t.Get(ctx, origin, sessionToken, id)
}

// Accept makes the text that the fief's agent proposed in the review of the wake the
// next version of the fief's thesis, and returns the thesis. Nothing but the owner's
// session reaches it (D-301): it takes no text, and a review is never written over, so
// the wake says which text the owner saw.
//
// The proposal's base is the version the review was written under; when the thesis has a
// newer one the error wraps thesis.ErrStale and nothing is stored. The text is checked by
// thesis.New as any other. A wake accepted before stores nothing and gets the thesis as
// it is. A wake with no proposal is an error wrapping ErrNoProposal.
func (t *Theses) Accept(ctx context.Context, origin, sessionToken, fief, wake string) (thesis.Thesis, error) {
	session, err := t.owner(ctx, origin, sessionToken)
	if err != nil {
		return thesis.Thesis{}, err
	}
	if !named(fief) || !named(wake) {
		return thesis.Thesis{}, fmt.Errorf("accepting a proposed thesis: %w", ErrNoProposal)
	}
	p, err := t.proposals.Proposed(ctx, fief, wake)
	if err != nil {
		return thesis.Thesis{}, fmt.Errorf("reading the proposed thesis: %w", err)
	}
	id, err := t.fiefs.ThesisOf(ctx, fief)
	if err != nil {
		return thesis.Thesis{}, fmt.Errorf("reading the fief's thesis: %w", err)
	}
	d, err := thesis.New(&p.Draft)
	if err != nil {
		return thesis.Thesis{}, fmt.Errorf("accepting a proposed thesis: %w", err)
	}
	c := &Change{Session: session, Thesis: id, Version: p.Base + 1, Edited: true, Fief: fief, Wake: p.Wake}
	err = t.store.Accept(ctx, id, p.Base, p.Wake, t.now().UTC(), &d, t.recording(c))
	if errors.Is(err, thesis.ErrStale) {
		err = kernel.Refuse(err, "The thesis has a newer version than the one this text was proposed for, so nothing was changed. Edit the thesis yourself if you still want the change.")
	}
	if err != nil {
		return thesis.Thesis{}, fmt.Errorf("accepting a proposed thesis: %w", err)
	}
	return t.Get(ctx, origin, sessionToken, id)
}

// named reports whether id can be an ID at all: not empty and without a NUL, which the
// database takes in no text.
func named(id string) bool { return id != "" && !strings.ContainsRune(id, 0) }

// Get returns the thesis id with every version, or an error wrapping
// thesis.ErrNotFound.
func (t *Theses) Get(ctx context.Context, origin, sessionToken, id string) (thesis.Thesis, error) {
	if _, err := t.owner(ctx, origin, sessionToken); err != nil {
		return thesis.Thesis{}, err
	}
	if !validID(id) {
		return thesis.Thesis{}, fmt.Errorf("reading a draft thesis: %w", thesis.ErrNotFound)
	}
	got, err := t.store.Get(ctx, id)
	if err != nil {
		return thesis.Thesis{}, fmt.Errorf("reading a draft thesis: %w", err)
	}
	return got, nil
}

// List returns the draft theses as their latest versions, the most recently
// changed first.
func (t *Theses) List(ctx context.Context, origin, sessionToken string) ([]thesis.Summary, error) {
	if _, err := t.owner(ctx, origin, sessionToken); err != nil {
		return nil, err
	}
	got, err := t.store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the draft theses: %w", err)
	}
	return got, nil
}

// owner checks that the session on origin is the owner's and returns its ID.
func (t *Theses) owner(ctx context.Context, origin, sessionToken string) (string, error) {
	id, err := t.owners.OwnerSession(ctx, origin, sessionToken)
	if err != nil {
		return "", fmt.Errorf("the draft theses: %w", err)
	}
	return id, nil
}

// recording returns the hook that writes the audit entry of a change inside
// the transaction that stores it.
func (t *Theses) recording(c *Change) func(context.Context) error {
	return func(ctx context.Context) error {
		c.At = t.now().UTC()
		if err := t.audit.RecordChange(ctx, c); err != nil {
			return fmt.Errorf("recording a change of a draft thesis: %w", err)
		}
		return nil
	}
}

// idLen is the length of a thesis ID: 16 hex digits.
const idLen = 16

// validID reports whether id has the shape of a thesis ID, so a malformed one
// is not found without asking the store.
func validID(id string) bool {
	if len(id) != idLen {
		return false
	}
	for _, c := range id {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
