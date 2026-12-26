package main

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
)

// turn is one instrument or index of a sync that has days to ask for.
type turn struct {
	class class
	// key is its ISIN or name, and mark its mark, empty without one.
	key, mark string
	// from is the first day to ask for.
	from kernel.Date
	// cost is how many requests it takes: two while its listing has to be found, else one.
	cost int
	// fetch adds its values from the day from to the sync.
	fetch func(ctx context.Context, from kernel.Date) error
}

// turns returns the turns of t's instruments and indices that are due, in the order the
// sync takes them (inOrder).
func (s *syncRun) turns(t *targets) []turn {
	var out []turn
	add := func(c class, marks map[string]string, key string, cost int, fetch func(ctx context.Context, from kernel.Date) error) {
		if from, due := nextFrom(marks, key, s.start, s.today); due {
			out = append(out, turn{class: c, key: key, mark: marks[key], from: from, cost: cost, fetch: fetch})
		}
	}
	for i := range t.instruments {
		in, cost := &t.instruments[i], 2
		if _, kept := s.marks.listing(in, s.today); kept {
			cost = 1
		}
		add(in.class, s.marks.Prices, in.isin.String(), cost, func(ctx context.Context, from kernel.Date) error { return s.instrument(ctx, in, from) })
	}
	for _, ix := range t.indices {
		add(ix.class, s.marks.Indices, ix.name, 1, func(ctx context.Context, from kernel.Date) error { return s.index(ctx, ix, from) })
	}
	return inOrder(out, s.marks.Waiting)
}

// inOrder sorts turns by class, and those of a class: first those EODHD refused in the last sync, in waiting's order,
// then the oldest mark first, one without a mark before all, and those of one mark as
// they came.
//
// So nobody of the first class waits for ever, however little of the quota is left each time: whoever is
// refused goes to the end of the line of the refused and is overtaken by none that comes
// later. The mark alone wouldn't do. An instrument EODHD doesn't list never gets one, and
// a delisted one keeps its last, so a few of them would come first in every sync. A later
// class gets what the ones before it leave, which on a small quota may be nothing: the
// count of missing prices says so (missing).
func inOrder(turns []turn, waiting []string) []turn {
	place := func(t *turn) int {
		if i := slices.Index(waiting, t.key); i >= 0 {
			return i
		}
		return len(waiting)
	}
	slices.SortStableFunc(turns, func(a, b turn) int {
		return cmp.Or(cmp.Compare(a.class, b.class), cmp.Compare(place(&a), place(&b)), cmp.Compare(a.mark, b.mark))
	})
	return turns
}

// fetch takes turns, which come in classes, one after the other: first those of what the
// owner holds or targets, then the others, in what room those leave (later). When EODHD
// refuses one, it asks for nothing more: the refused turn and those after it
// keep their marks, wait for the next sync and are counted as missing prices (refuse).
// Any other failure of a held one fails the sync, so the core retries it.
func (s *syncRun) fetch(ctx context.Context, turns []turn) error {
	s.marks.Waiting = nil
	first := slices.IndexFunc(turns, func(t turn) bool { return t.class != held })
	if first < 0 {
		first = len(turns)
	}
	for i := range turns[:first] {
		err := turns[i].fetch(ctx, turns[i].from)
		if err == nil {
			continue
		}
		if reason := refusalOf(err); reason != nil {
			return s.refuse(reason, err, turns[i:], i == 0)
		}
		return err
	}
	return s.later(ctx, turns[first:], first)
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
