package main

import (
	"context"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
)

const (
	// usualStep is how long the core waits between two syncs unless its owner sets another
	// time, and minStep the shortest wait that counts as one, so that a retry minutes after
	// a sync doesn't make the rest of the day look full of them.
	usualStep, minStep = 6 * time.Hour, time.Hour
	// dayLong is how long EODHD's quota lasts.
	dayLong = 24 * time.Hour
	// maxFailures is how many turns of the later classes may fail one after the other
	// before a sync leaves the rest of them to the next one.
	maxFailures = 3
)

// laterMarks are what the watermark keeps of the classes after held, while there is
// something held to protect the day's quota for.
type laterMarks struct {
	// At is when the last sync ran, and Before the one before it. At's date in GMT is the
	// quota day of Answered.
	At     time.Time `json:"at"`
	Before time.Time `json:"before,omitzero"`
	// Answered are the ISINs and index names of those classes that EODHD answered that day.
	Answered []string `json:"answered,omitempty"`
}

// step is how far apart the syncs seem to be at one that runs at now. The core doesn't
// tell, so it is the shorter of the last two waits: a sync by hand only makes more syncs
// expected than there will be. One wait alone never says more than usualStep, since the
// core may just have been down.
func (l *laterMarks) step(now time.Time) time.Duration {
	if l == nil || !l.At.Before(now) {
		return usualStep
	}
	step := now.Sub(l.At)
	if l.Before.IsZero() || !l.Before.Before(l.At) {
		step = min(step, usualStep)
	} else {
		step = min(step, l.At.Sub(l.Before))
	}
	return max(step, minStep)
}

// next are the marks a sync at now leaves.
func (l *laterMarks) next(now time.Time) *laterMarks {
	if l == nil {
		return &laterMarks{At: now}
	}
	out := laterMarks{At: now, Before: l.At}
	if quotaDay(l.At).Equal(quotaDay(now)) {
		out.Answered = slices.Clone(l.Answered)
	}
	return &out
}

// quotaDay is when the day of EODHD's quota that t is in began: midnight GMT.
func quotaDay(t time.Time) time.Time { return t.UTC().Truncate(dayLong) }

// syncsLeft is how many more syncs the quota day of now is to have when they are step apart.
func syncsLeft(now time.Time, step time.Duration) int {
	return int(quotaDay(now).Add(dayLong).Sub(now) / step)
}

// room is how many requests the later classes' turns may cost, and the reason that those
// which don't fit are counted under.
type room struct {
	requests int
	short    connectorv1.MissingPricesKind
}

// roomIn returns the room that u, EODHD's usage as read on a day the connector sent asked
// requests itself, leaves beside what the owner holds and targets, which cost requests in
// this sync and which each of the day's left syncs asks for again (D-93). It keeps back
// one sync more than those, for a retry, a holding bought today or a listing that
// has to be looked for again.
func roomIn(u eodhd.Usage, asked, cost, left int) room {
	free := u.DailyLimit - max(u.Requests, asked) - cost*(left+1)
	return room{requests: max(free, 0), short: connectorv1.MissingPricesKind_MISSING_PRICES_KIND_QUOTA_USED_UP}
}

// roomBesideHeld returns the room the later classes have after the held ones took their
// turns. When EODHD's usage can't be read, only a sync that no other is to follow that
// day may ask for them, so none of a holding's requests can be missing afterwards.
func (s *syncRun) roomBesideHeld(ctx context.Context) room {
	now, cost := s.now.UTC(), s.src.asked
	left := syncsLeft(now, s.marks.Later.step(now))
	s.marks.Later = s.marks.Later.next(now)
	uctx, cancel := s.bounded(ctx)
	defer cancel()
	u, err := s.src.Usage(uctx, s.today)
	if err == nil {
		return roomIn(u, s.src.asked, cost, left)
	}
	// The reason stays out of the log: the answer it is about names the account's owner.
	s.usageUnknown = true
	out := room{short: connectorv1.MissingPricesKind_MISSING_PRICES_KIND_OTHER}
	if left == 0 {
		out.requests = math.MaxInt
	}
	return out
}

// bounded returns ctx for a request that the held classes don't need: it ends after half
// the time the sync has left, at most requestTimeout, so that slow answers never cost the
// sync what it fetched already.
func (s *syncRun) bounded(ctx context.Context) (context.Context, context.CancelFunc) {
	limit := requestTimeout
	if d, ok := ctx.Deadline(); ok {
		limit = min(limit, time.Until(d)/2) //nolint:mnd // half
	}
	return context.WithTimeout(ctx, limit)
}

// later takes the turns of the classes after held, of which there were held turns, as
// long as there is room for them, those EODHD hasn't answered yet that day first. One
// that fails costs only its own price: it is counted, and the rest is delivered. After
// maxFailures in a row the others wait for the next sync. When EODHD answered nothing at
// all in the sync, the failure is the sync's.
func (s *syncRun) later(ctx context.Context, turns []turn, held int) error {
	if len(turns) == 0 {
		return nil
	}
	free, turns := s.share(ctx, turns, held)
	start, answered, inARow := s.src.asked, held > 0, 0
	var failure error
	for i := range turns {
		if turns[i].cost > free.requests-(s.src.asked-start) {
			s.leave(turns[i:], free.short)
			return nil
		}
		err := s.takeLater(ctx, &turns[i])
		if err == nil {
			answered, inARow = true, 0
			continue
		}
		if reason := refusalOf(err); reason != nil {
			return s.refuse(reason, err, turns[i:], !answered)
		}
		if ctx.Err() != nil {
			return err
		}
		if failure == nil {
			failure = err
		}
		s.missing.add(connectorv1.MissingPricesKind_MISSING_PRICES_KIND_OTHER, turns[i].class)
		s.failed++
		inARow++
		if inARow == maxFailures {
			s.leave(turns[i+1:], connectorv1.MissingPricesKind_MISSING_PRICES_KIND_OTHER)
			break
		}
	}
	if answered {
		return nil
	}
	return failure
}

// share returns the room for turns of the later classes and the order they take it in:
// beside held turns of what the owner holds or targets, roomBesideHeld and
// unansweredFirst, and without any, all they ask for, as they come.
func (s *syncRun) share(ctx context.Context, turns []turn, held int) (room, []turn) {
	if held == 0 {
		return room{requests: math.MaxInt}, turns
	}
	return s.roomBesideHeld(ctx), s.unansweredFirst(turns)
}

// takeLater takes t (bounded), and notes that EODHD answered it today unless it is one of
// the missing prices, which every sync counts again.
func (s *syncRun) takeLater(ctx context.Context, t *turn) error {
	tctx, cancel := s.bounded(ctx)
	defer cancel()
	missing := s.missing.total()
	if err := t.fetch(tctx, t.from); err != nil {
		return err
	}
	if l := s.marks.Later; l != nil && s.missing.total() == missing && !slices.Contains(l.Answered, t.key) {
		l.Answered = append(l.Answered, t.key)
	}
	return nil
}

// refuse ends a sync at err, EODHD's refusal reason of the first of turns: they wait for
// the next sync. Too many requests in a minute, before anything was answered, are the
// sync's error, so the core tries again after its first wait. A quota that is
// used up already isn't: a retry before midnight GMT would get nothing, and the owner is
// told why.
func (s *syncRun) refuse(reason, err error, turns []turn, first bool) error {
	if first && !errors.Is(reason, eodhd.ErrQuotaUsedUp) {
		return err
	}
	s.refused = reason
	s.leave(turns, missingKindOf(reason))
	return nil
}

// leave leaves turns to the next sync, where they come first in their class, and counts
// them under kind. Those EODHD answered already today have their prices.
func (s *syncRun) leave(turns []turn, kind connectorv1.MissingPricesKind) {
	for i := range turns {
		if turns[i].class != held && s.answeredToday(&turns[i]) {
			continue
		}
		s.marks.Waiting = append(s.marks.Waiting, turns[i].key)
		s.missing.add(kind, turns[i].class)
	}
}

// answeredToday reports whether EODHD answered t, of a later class, this quota day.
func (s *syncRun) answeredToday(t *turn) bool {
	return s.marks.Later != nil && quotaDay(s.marks.Later.At).Equal(quotaDay(s.now)) && slices.Contains(s.marks.Later.Answered, t.key)
}

// unansweredFirst returns turns with those EODHD answered already today last.
func (s *syncRun) unansweredFirst(turns []turn) []turn {
	var first, last []turn
	for i := range turns {
		if s.answeredToday(&turns[i]) {
			last = append(last, turns[i])
		} else {
			first = append(first, turns[i])
		}
	}
	return slices.Concat(first, last)
}
