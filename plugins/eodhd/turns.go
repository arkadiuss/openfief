package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
)

// turn is one instrument or index of a sync that has days to ask for.
type turn struct {
	// key is its ISIN or name, and mark its mark, empty without one.
	key, mark string
	// from is the first day to ask for.
	from kernel.Date
	// fetch adds its values from the day from to the sync.
	fetch func(ctx context.Context, from kernel.Date) error
}

// turns returns the turns of t's instruments and indices that are due, in the order the
// sync takes them (inOrder).
func (s *syncRun) turns(t *targets) []turn {
	var out []turn
	add := func(marks map[string]string, key string, fetch func(ctx context.Context, from kernel.Date) error) {
		if from, due := nextFrom(marks, key, s.start, s.today); due {
			out = append(out, turn{key: key, mark: marks[key], from: from, fetch: fetch})
		}
	}
	for i := range t.instruments {
		in := &t.instruments[i]
		add(s.marks.Prices, in.isin.String(), func(ctx context.Context, from kernel.Date) error { return s.instrument(ctx, in, from) })
	}
	for _, ix := range t.indices {
		add(s.marks.Indices, ix.name, func(ctx context.Context, from kernel.Date) error { return s.index(ctx, ix, from) })
	}
	return inOrder(out, s.marks.Waiting)
}

// inOrder sorts turns: first those EODHD refused in the last sync, in waiting's order,
// then the oldest mark first, one without a mark before all, and those of one mark as
// they came.
//
// So nobody waits for ever, however little of the quota is left each time: whoever is
// refused goes to the end of the line of the refused and is overtaken by none that comes
// later. The mark alone wouldn't do. An instrument EODHD doesn't list never gets one, and
// a delisted one keeps its last, so a few of them would come first in every sync.
func inOrder(turns []turn, waiting []string) []turn {
	place := func(t *turn) int {
		if i := slices.Index(waiting, t.key); i >= 0 {
			return i
		}
		return len(waiting)
	}
	slices.SortStableFunc(turns, func(a, b turn) int {
		return cmp.Or(cmp.Compare(place(&a), place(&b)), cmp.Compare(a.mark, b.mark))
	})
	return turns
}

// fetch takes turns one after the other. When EODHD refuses one, it asks for nothing
// more: the refused turn and those after it keep their marks and wait for the next sync,
// and one problem counts them. A refusal of the first turn is the sync's error, as any
// other failure is: with nothing done there is nothing to keep.
func (s *syncRun) fetch(ctx context.Context, turns []turn) error {
	s.marks.Waiting = nil
	for i := range turns {
		err := turns[i].fetch(ctx, turns[i].from)
		reason := refusalOf(err)
		if err != nil && (i == 0 || reason == nil) {
			return err
		}
		if reason == nil {
			continue
		}
		s.refused = reason
		for j := range turns[i:] {
			s.marks.Waiting = append(s.marks.Waiting, turns[i+j].key)
		}
		s.problems = append(s.problems, ingest.Unsupported("EODHD", fmt.Sprintf(
			"%s: %d of %d instruments and indices got no new prices; they come first in the next sync", reason, len(turns)-i, len(turns))))
		return nil
	}
	return nil
}

// refusalOf returns which of EODHD's refusals to answer further requests err is, nil for
// any other error: the quota of the day used up, or too many requests in a minute. The
// connector doesn't wait out the second, which would hold the sync's time: the rest comes
// first in the next sync.
func refusalOf(err error) error {
	for _, refusal := range []error{eodhd.ErrQuotaUsedUp, eodhd.ErrTooManyRequests} {
		if errors.Is(err, refusal) {
			return refusal
		}
	}
	return nil
}
