package fiefview

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/views"
)

// readerBatch is how many fiefs are asked about for a reader at a time.
const readerBatch = 100

// readerOf returns nil for the owner, the reader whose session by is, and an error for anybody
// else.
func (v *Views) readerOf(ctx context.Context, by Caller) (*identity.Caller, error) {
	err := v.checkOwner(ctx, by)
	if err == nil || v.readers == nil || !errors.Is(err, ErrNotOwner) {
		return nil, err
	}
	reader, err := v.readers.Reader(ctx, by.Origin, by.SessionToken)
	if err != nil {
		return nil, fmt.Errorf("checking the reader: %w", err)
	}
	return &reader, nil
}

// sees says whether reader may see the fief id, false for one there isn't.
func (v *Views) sees(ctx context.Context, reader identity.Caller, id string) (bool, error) {
	if !names(id) || id == "" {
		return false, nil
	}
	ok, err := v.rights.MayOnFief(ctx, reader, identity.FiefActionView, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: id})
	if err != nil {
		return false, fmt.Errorf("asking who may see a fief: %w", err)
	}
	return ok, nil
}

// check returns ErrUnknownFief unless reader may see the fief id.
func (v *Views) check(ctx context.Context, reader identity.Caller, id string) error {
	ok, err := v.sees(ctx, reader, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrUnknownFief
	}
	return nil
}

// seen returns the first limit fiefs after the fief after that reader may see. A fief after that
// they may not see is one there isn't.
func (v *Views) seen(ctx context.Context, reader identity.Caller, after string, limit int) ([]string, error) {
	if after != "" {
		if err := v.check(ctx, reader, after); errors.Is(err, ErrUnknownFief) {
			return nil, fmt.Errorf("listing the fiefs: %w: no such fief", views.ErrInvalidCursor)
		} else if err != nil {
			return nil, err
		}
	}
	var out []string
	for {
		ids, err := v.fiefs.IDs(ctx, after, readerBatch)
		if err != nil {
			return nil, fmt.Errorf("listing the fiefs: %w", err)
		}
		some, err := v.seenOf(ctx, reader, ids, limit-len(out))
		if err != nil {
			return nil, err
		}
		if out = append(out, some...); len(out) == limit || len(ids) < readerBatch {
			return out, nil
		}
		after = ids[len(ids)-1]
	}
}

// seenOf returns the first limit of ids that reader may see.
func (v *Views) seenOf(ctx context.Context, reader identity.Caller, ids []string, limit int) ([]string, error) {
	out := make([]string, 0, min(limit, len(ids)))
	for _, id := range ids {
		ok, err := v.sees(ctx, reader, id)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		if out = append(out, id); len(out) == limit {
			break
		}
	}
	return out, nil
}

// listFor is List for a reader.
func (v *Views) listFor(ctx context.Context, reader identity.Caller, after string, size int) ([]views.Fief, string, error) {
	seen, err := v.seen(ctx, reader, after, size+1)
	if err != nil {
		return nil, "", err
	}
	ids, more := cut(seen, size)
	got, err := v.fiefs.These(ctx, ids)
	if err != nil {
		return nil, "", fmt.Errorf("listing the fiefs: %w", err)
	}
	out := make([]views.Fief, 0, len(got))
	for i := range got {
		f, err := v.given(ctx, reader, &got[i])
		if err != nil {
			return nil, "", err
		}
		out = append(out, f)
	}
	if !more {
		return out, "", nil
	}
	return out, views.EncodeFiefCursor(ids[size-1]), nil
}

// fiefFor is Fief for a reader.
func (v *Views) fiefFor(ctx context.Context, reader identity.Caller, id string) (views.Fief, error) {
	if err := v.check(ctx, reader, id); err != nil {
		return views.Fief{}, err
	}
	got, err := v.fiefs.Fief(ctx, id)
	if err != nil {
		return views.Fief{}, fmt.Errorf("reading the fief: %w", err)
	}
	return v.given(ctx, reader, &got)
}

// given returns what of f reader is given, with its thesis if they have the grant.
func (v *Views) given(ctx context.Context, reader identity.Caller, f *views.Fief) (views.Fief, error) {
	out := f.ForReader()
	if f.Unreadable {
		return out, nil
	}
	ok, err := v.readsThesis(ctx, reader, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: f.ID})
	if err != nil {
		return views.Fief{}, err
	}
	if !ok {
		return out, nil
	}
	if len(f.Thesis.Versions) == 0 { // it can't be read, and the reader is told so
		return out.WithThesis(&views.FiefThesis{ID: f.Thesis.ID, Approved: f.Thesis.Approved}), nil
	}
	// The thesis may have gone on without the fief: the reader gets the latest version that a
	// fief they have the grant for followed.
	for i := len(f.Thesis.Versions) - 1; i >= 0; i-- {
		number := f.Thesis.Versions[i].Version
		ok, err := v.readsThesis(ctx, reader, identity.FiefRecord{Kind: identity.FiefRecordThesisVersion, ID: f.Thesis.ID, Version: number})
		if err != nil {
			return views.Fief{}, err
		}
		if t, there := f.Thesis.At(number); ok && there {
			return out.WithThesis(&t), nil
		}
	}
	return out, nil
}

func (v *Views) readsThesis(ctx context.Context, reader identity.Caller, r identity.FiefRecord) (bool, error) {
	ok, err := v.rights.MayOnFief(ctx, reader, identity.FiefActionViewThesis, r)
	if err != nil {
		return false, fmt.Errorf("asking who may read a thesis: %w", err)
	}
	return ok, nil
}

// ordersFor is Orders for a reader, whose tokens name an order by its alias.
func (v *Views) ordersFor(ctx context.Context, reader identity.Caller, fief, after string, size int) ([]views.FiefOrder, string, error) {
	if err := v.check(ctx, reader, fief); err != nil {
		return nil, "", err
	}
	if after != "" {
		var err error
		if after, err = v.orders.OrderOf(ctx, fief, after); err != nil {
			return nil, "", fmt.Errorf("listing the fief's orders: %w", err)
		}
	}
	got, err := v.orders.Orders(ctx, fief, false, after, size+1)
	if err != nil {
		return nil, "", fmt.Errorf("listing the fief's orders: %w", err)
	}
	got, more := cut(got, size)
	out := make([]views.FiefOrder, 0, len(got))
	for i := range got {
		out = append(out, got[i].ForReader())
	}
	if err := v.mark(ctx, &reader, fief, out); err != nil {
		return nil, "", err
	}
	if !more {
		return out, "", nil
	}
	return out, views.EncodeFiefCursor(out[size-1].ID), nil
}

// historyFor is History for a reader. What happened before the fief's first approval is the
// owner's alone, as the fief was (D-297).
func (v *Views) historyFor(ctx context.Context, reader identity.Caller, fief string, before *views.FiefHistoryCursor, size int) ([]views.FiefHistoryEntry, string, error) {
	if err := v.check(ctx, reader, fief); err != nil {
		return nil, "", err
	}
	from, err := v.fiefs.FirstApproval(ctx, fief)
	if err != nil {
		return nil, "", fmt.Errorf("reading the fief's first approval: %w", err)
	}
	if from.IsZero() {
		return nil, "", ErrUnknownFief
	}
	got, err := v.fiefs.History(ctx, fief, before, size+1)
	if err != nil {
		return nil, "", fmt.Errorf("reading the fief's history: %w", err)
	}
	for i := range got { // the latest come first
		if got[i].At.Before(from) {
			got = got[:i]
			break
		}
	}
	out, next := entriesOf(got, size)
	for i := range out {
		out[i] = out[i].ForReader()
	}
	return out, next, nil
}
