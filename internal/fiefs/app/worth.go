package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// StoredBook is what a fief had after one change of it, by the time the change was
// stored, with the fill that made it, if one did.
type StoredBook struct {
	fiefs.Book

	At   time.Time
	Fill fiefs.FillID
}

// Booked returns what the fief has after c, or nil when that is what it had before. The
// opening of a fief is a change too, so an open fief has one for all the time it is open.
func (c *Change) Booked() *StoredBook {
	if s := c.Next.State; s != fiefs.StateActive && s != fiefs.StateSuspended && s != fiefs.StateRevoked {
		return nil
	}
	was, next := c.Was.Fief.Budget.Book(), c.Next.Budget.Book()
	if c.Was.Fief.State != fiefs.StateApproved && next.Equal(&was) {
		return nil
	}
	out := &StoredBook{Book: next, At: c.At}
	if c.Fill != nil {
		out.Fill = c.Fill.ID
	}
	return out
}

// DayValue is what a fief was worth at the end of a day.
type DayValue struct {
	Day   kernel.Date
	Value kernel.Money
}

// ValuedFlow is a cash flow that moved value, with the value around it, nil while it has
// none.
type ValuedFlow struct {
	ID    FlowID
	At    time.Time
	Value *FlowValue
}

// ValueHistory is all that a fief's peak follows from, every part oldest first. Nothing in it
// ever changes, so the peak that comes of it is never lowered (D-267).
type ValueHistory struct {
	// Opened is the lease the fief opened with, and OpenedAt when, both zero for one that
	// never did.
	Opened   kernel.Money
	OpenedAt time.Time
	// ActiveSince is when the fief last became active.
	ActiveSince time.Time
	Books       []StoredBook
	Flows       []ValuedFlow
	Days        []DayValue
}

// ValueStore keeps the history of the fiefs' values.
type ValueStore interface {
	Clock

	// ValueHistory returns the fief's, as of one moment.
	ValueHistory(ctx context.Context, fief fiefs.ID) (ValueHistory, error)
	// UnvaluedFlows returns the fief's flows that moved money and have no value, oldest first.
	UnvaluedFlows(ctx context.Context, fief fiefs.ID) ([]StoredFlow, error)
	// SaveDayValues adds what the fief was worth at the end of days that have no value.
	SaveDayValues(ctx context.Context, fief fiefs.ID, days []DayValue, at time.Time) error
}

// Closes tells the closes that a fief's holdings are valued by.
type Closes interface {
	// ClosesAt returns what is known of the latest close of each instrument at each of the
	// moments, in their order: of a session that had closed by then, from what is stored
	// now. It may be asked inside a transaction, so it makes no network call. What isn't
	// known of one instrument is said in its Close, and an error is of all of them.
	ClosesAt(ctx context.Context, ins []ledger.Instrument, moments []time.Time) ([]map[ledger.Instrument]fiefs.Close, error)
}

// survey is a fief's history with every day in it that can be valued.
type survey struct {
	history ValueHistory
	// added are the days that had no value, and missed those that still have none.
	added  []DayValue
	missed []MissedDay
	// value is what the fief is worth at the moment asked for, or unknown why it isn't
	// known, by closes that aren't too old.
	value   kernel.Money
	unknown *fiefs.ValueUnknownError
	// closes are those of that moment.
	closes map[ledger.Instrument]fiefs.Close
	// oldest is the day of the oldest close behind the value.
	oldest kernel.Date
	// disputed are the closes that another source disputes, of that moment and of the days that
	// had no value.
	disputed []DisputedClose
}

// DisputedClose is the close of a day that nothing is valued by until the owner acknowledges how
// another source's differs from it (D-112).
type DisputedClose struct {
	Instrument ledger.Instrument
	Day        kernel.Date
}

// Worth tells what fiefs are worth, from what they held and the stored closes, and keeps
// their peaks. It is the Valuer of the use cases.
type Worth struct {
	store  ValueStore
	closes Closes
	// loc is the time zone whose midnight ends a day.
	loc *time.Location
}

var _ Valuer = (*Worth)(nil)

// NewWorth returns the Worth over store and closes, whose days end at midnight in loc.
func NewWorth(store ValueStore, closes Closes, loc *time.Location) *Worth {
	return &Worth{store: store, closes: closes, loc: loc}
}

// MissedDay is a day a fief has no value for, and why.
type MissedDay struct {
	Day kernel.Date
	Why *fiefs.ValueUnknownError
}

// UnvaluedSweep is the oldest gain swept out of a fief that has no value. While it has none
// the fief's peak isn't known, so its drawdown limit is checked against nothing.
type UnvaluedSweep struct {
	Flow FlowID
	// Since is the day it was swept.
	Since kernel.Date
	// Why is why it has no value. For fiefs.UnknownNoPrice it may never get one: only a close
	// from before the sweep gives it one, and none may ever be stored.
	Why *fiefs.ValueUnknownError
}

// Look is what looking at a fief's value found.
type Look struct {
	// Found are the fief's peak and value at the end of each day to judge, oldest first,
	// and then its value now, if that is known. The days are those that got their value by
	// this look and every later one, since a value that came late may have raised the peak
	// they are measured from; none is from before the fief last became active, as the owner
	// judged it then. The value now is by the latest closes, however old they are
	// (fiefs.Book.LatestValue).
	Found []fiefs.Valuation
	// Unknown is why the value now isn't known, nil when it is.
	Unknown *fiefs.ValueUnknownError
	// Unvalued is the sweep that keeps it from being known, if one does.
	Unvalued *UnvaluedSweep
	// Missed are the days still without a value. The last session's is always one of them
	// until the close after it is stored.
	Missed []MissedDay
}

// Look values the fief r at the end of every day since it opened that has no value yet,
// and now, and stores the days' values. Only those raise the peak, and never the value
// now: after a fill it is made of the fill's own price and of an earlier close, and its
// closes may still be corrected. A day whose close may be, too, has no value yet
// (fiefs.Book.DayValue), and is judged as the value now until then. A day that
// can't be valued is left out and tried again by the next look, so that a price
// acknowledged later still counts for its own day. It has to be called with the fief
// locked, in the transaction that acts on what it finds, or a fall could be stored and
// never judged. A fief that isn't open has nothing to look at.
func (w *Worth) Look(ctx context.Context, r *Record) (Look, error) {
	if r.Fief.State != fiefs.StateActive && r.Fief.State != fiefs.StateSuspended {
		return Look{}, nil
	}
	if r.Unvalued {
		return w.waits(ctx, r.Fief.ID)
	}
	at, err := w.store.Now(ctx)
	if err != nil {
		return Look{}, fmt.Errorf("reading the time: %w", err)
	}
	book := &StoredBook{Book: r.Fief.Budget.Book(), At: at}
	s, err := w.survey(ctx, r, book)
	if unknown, ok := errors.AsType[*fiefs.ValueUnknownError](err); ok {
		return Look{Unknown: unknown}, nil
	}
	if err != nil {
		return Look{}, err
	}
	if len(s.added) > 0 {
		if err = w.store.SaveDayValues(ctx, r.Fief.ID, s.added, at); err != nil {
			return Look{}, fmt.Errorf("storing the days' values: %w", err)
		}
	}
	return s.look(book, w.loc)
}

// look returns what the survey, made of the fief as it is now, found.
func (s *survey) look(now *StoredBook, loc *time.Location) (Look, error) {
	peak, found, err := s.history.follow(now.At, 0, loc)
	if err != nil {
		return Look{}, err
	}
	bought, err := s.history.bought(loc)
	if err != nil {
		return Look{}, err
	}
	out := Look{Missed: s.missed, Found: s.judged(found, loc)}
	value, err := now.LatestValue(s.closes, bought)
	if unknown, ok := errors.AsType[*fiefs.ValueUnknownError](err); ok {
		out.Unknown = unknown
		return out, nil
	}
	if err != nil {
		return Look{}, fmt.Errorf("the value now: %w", err)
	}
	out.Found = append(out.Found, fiefs.Valuation{Peak: peak, Value: value})
	return out, nil
}

// bought returns the day the fief last bought each instrument.
func (h *ValueHistory) bought(loc *time.Location) (map[ledger.Instrument]kernel.Date, error) {
	out := map[ledger.Instrument]kernel.Date{}
	var before map[ledger.Instrument]kernel.Quantity
	for i := range h.Books {
		b := &h.Books[i]
		day, err := dayOf(b.At, loc)
		if err != nil {
			return nil, err
		}
		for in, units := range b.Units {
			if units.Decimal().Cmp(before[in].Decimal()) > 0 {
				out[in] = day
			}
		}
		before = b.Units
	}
	return out, nil
}

// judged returns those of found, a valuation for each day of the history, that a look
// that added s.added has to judge (Look.Found).
func (s *survey) judged(found []fiefs.Valuation, loc *time.Location) []fiefs.Valuation {
	if len(s.added) == 0 {
		return nil
	}
	for i, d := range s.history.Days {
		if !d.Day.Before(s.added[0].Day) && endOf(d.Day, loc).After(s.history.ActiveSince) {
			return found[i:]
		}
	}
	return nil
}

// Valuation returns the fief's peak and value now (Valuer). The peak takes in every day
// that can be valued, also one that no look has stored yet. Oldest is of the same closes
// that give the value.
func (w *Worth) Valuation(ctx context.Context, r *Record) (Valued, error) {
	at, err := w.store.Now(ctx)
	if err != nil {
		return Valued{}, fmt.Errorf("reading the time: %w", err)
	}
	return w.valuation(ctx, r, 0, &StoredBook{Book: r.Fief.Budget.Book(), At: at})
}

// WorthNow is what a fief is worth now for the owner's page. The two values are apart: Strict
// may raise the peak and value a flow, and Latest only says what the drawdown limit is checked
// by (Look).
type WorthNow struct {
	// Strict is the peak and the value that Valuation returns, nil when a close is too old or
	// missing.
	Strict *fiefs.Valuation
	// Latest is the peak and the value by the latest closes, however old they are
	// (fiefs.Book.LatestValue), nil when Unknown says why it isn't known.
	Latest  *fiefs.Valuation
	Unknown *fiefs.ValueUnknownError
	// Oldest is the day of the oldest close that Latest is by, zero for a fief that holds only
	// cash.
	Oldest kernel.Date
	// Disputed are the closes that the value now or that of a day without one needs and that
	// another source disputes, the newest first. They are known whatever else keeps the value
	// from being known, but for a fief whose holdings weren't stored.
	Disputed []DisputedClose
}

// Current returns what the open fief r is worth now. It is Look without what Look stores and
// judges: it stores no value and needs no lock, so the days it values are valued again. The one
// thing that it may have stored is the source of an instrument whose prices nothing had asked for
// yet, which the first to ask records (D-94).
func (w *Worth) Current(ctx context.Context, r *Record) (WorthNow, error) {
	at, err := w.store.Now(ctx)
	if err != nil {
		return WorthNow{}, fmt.Errorf("reading the time: %w", err)
	}
	book := &StoredBook{Book: r.Fief.Budget.Book(), At: at}
	s, err := w.survey(ctx, r, book)
	if unknown, ok := errors.AsType[*fiefs.ValueUnknownError](err); ok {
		return WorthNow{Unknown: unknown}, nil
	}
	if err != nil {
		return WorthNow{}, err
	}
	if r.Unvalued {
		return WorthNow{Unknown: &fiefs.ValueUnknownError{Why: fiefs.UnknownFlowWaits}, Disputed: s.disputed}, nil
	}
	look, err := s.look(book, w.loc)
	if err != nil || look.Unknown != nil {
		return WorthNow{Unknown: look.Unknown, Disputed: s.disputed}, err
	}
	latest := look.Found[len(look.Found)-1]
	out := WorthNow{Latest: &latest, Oldest: book.OldestClose(s.closes), Disputed: s.disputed}
	if s.unknown == nil {
		out.Strict = &fiefs.Valuation{Peak: latest.Peak, Value: s.value}
	}
	return out, nil
}

// BeforeFlow returns the fief's peak and value just before the flow f (Valuer): by what
// the fief held then, with what f moved out of it still in it, at the last closes before
// it.
func (w *Worth) BeforeFlow(ctx context.Context, r *Record, f *StoredFlow) (fiefs.Valuation, error) {
	h, err := w.store.ValueHistory(ctx, r.Fief.ID)
	if err != nil {
		return fiefs.Valuation{}, fmt.Errorf("reading the fief's history: %w", err)
	}
	i := slices.IndexFunc(h.Books, func(b StoredBook) bool { return f.Fill != "" && b.Fill == f.Fill })
	if i < 0 {
		return fiefs.Valuation{}, &fiefs.ValueUnknownError{Why: fiefs.UnknownNoHistory}
	}
	book := h.Books[i]
	if book.Cash, err = book.Cash.Sub(f.moved()); err != nil {
		return fiefs.Valuation{}, fmt.Errorf("putting back what the flow moved: %w", err)
	}
	v, err := w.valuation(ctx, r, f.ID, &book)
	return v.Valuation, err
}

// waits returns the look at a fief with a sweep that has no value yet.
func (w *Worth) waits(ctx context.Context, fief fiefs.ID) (Look, error) {
	why := &fiefs.ValueUnknownError{Why: fiefs.UnknownFlowWaits}
	flows, err := w.store.UnvaluedFlows(ctx, fief)
	if err != nil {
		return Look{}, fmt.Errorf("listing the flows without a value: %w", err)
	}
	if len(flows) == 0 {
		return Look{Unknown: why}, nil
	}
	since, err := dayOf(flows[0].At, w.loc)
	if err != nil {
		return Look{}, err
	}
	return Look{Unknown: why, Unvalued: &UnvaluedSweep{Flow: flows[0].ID, Since: since, Why: why}}, nil
}

// valuation returns the fief's peak and value when it had what book says, before the flow
// before, or now for none.
func (w *Worth) valuation(ctx context.Context, r *Record, before FlowID, book *StoredBook) (Valued, error) {
	s, err := w.survey(ctx, r, book)
	if err != nil {
		return Valued{}, err
	}
	if s.unknown != nil {
		return Valued{}, s.unknown
	}
	peak, _, err := s.history.follow(book.At, before, w.loc)
	if err != nil {
		return Valued{}, err
	}
	return Valued{Valuation: fiefs.Valuation{Peak: peak, Value: s.value}, Oldest: s.oldest}, nil
}

// survey values the fief at every day over by book.At that has no value yet, and as book
// has it then. It fails with a *fiefs.ValueUnknownError for a fief whose holdings weren't
// stored from its opening on: its peak would be made up.
func (w *Worth) survey(ctx context.Context, r *Record, book *StoredBook) (*survey, error) {
	h, err := w.store.ValueHistory(ctx, r.Fief.ID)
	if err != nil {
		return nil, fmt.Errorf("reading the fief's history: %w", err)
	}
	if !h.whole() {
		return nil, &fiefs.ValueUnknownError{Why: fiefs.UnknownNoHistory}
	}
	days, err := h.unvaluedDays(book.At, w.loc)
	if err != nil {
		return nil, err
	}
	// Each day by the book it ended with, then the moment asked for by its own.
	books := make([]*fiefs.Book, 0, len(days)+1)
	moments := make([]time.Time, 0, len(days)+1)
	for _, d := range days {
		end := endOf(d, w.loc)
		books, moments = append(books, h.bookAt(end)), append(moments, end)
	}
	books, moments = append(books, &book.Book), append(moments, book.At)
	closes, err := w.closes.ClosesAt(ctx, heldIn(books), moments)
	if err != nil {
		return nil, fmt.Errorf("reading the closes: %w", err)
	}
	if len(closes) != len(moments) {
		return nil, errClosesShort
	}
	s := &survey{history: h, closes: closes[len(days)], disputed: disputedIn(books, closes)}
	s.value, err = book.Value(s.closes)
	s.unknown, _ = errors.AsType[*fiefs.ValueUnknownError](err)
	s.oldest = book.OldestClose(closes[len(days)])
	// Whether a close is final depends on what the fief has now, also before a past flow.
	now := r.Fief.Budget.Book()
	s.addDays(days, books, closes, &now)
	return s, nil
}

// disputedIn returns the disputed ones of the closes of what each of the books holds, the newest
// day first.
func disputedIn(books []*fiefs.Book, closes []map[ledger.Instrument]fiefs.Close) []DisputedClose {
	var out []DisputedClose
	for i, b := range books {
		for in := range b.Units {
			if c := closes[i][in]; c.Unknown == fiefs.UnknownPriceDisputed && !slices.Contains(out, DisputedClose{Instrument: in, Day: c.Day}) {
				out = append(out, DisputedClose{Instrument: in, Day: c.Day})
			}
		}
	}
	slices.SortFunc(out, func(a, b DisputedClose) int {
		return cmp.Or(b.Day.Compare(a.Day), cmp.Compare(a.Instrument.String(), b.Instrument.String()))
	})
	return out
}

// addDays gives each of days its value, by what the fief held at its end and the closes
// then, or notes why it has none. now is what the fief has at present.
func (s *survey) addDays(days []kernel.Date, books []*fiefs.Book, closes []map[ledger.Instrument]fiefs.Close, now *fiefs.Book) {
	for i, d := range days {
		value, err := books[i].DayValue(closes[i], now)
		if why, ok := errors.AsType[*fiefs.ValueUnknownError](err); ok {
			s.missed = append(s.missed, MissedDay{Day: d, Why: why})
			continue
		}
		s.added = append(s.added, DayValue{Day: d, Value: value})
	}
	s.history.Days = slices.Concat(s.history.Days, s.added)
	slices.SortFunc(s.history.Days, func(a, b DayValue) int { return a.Day.Compare(b.Day) })
}

// whole says whether what the fief held is known from its opening on.
func (h *ValueHistory) whole() bool {
	return !h.OpenedAt.IsZero() && len(h.Books) > 0 && !h.Books[0].At.After(h.OpenedAt)
}

// errClosesShort reports closes that aren't one set for each moment asked for.
var errClosesShort = errors.New("the closes aren't of every moment asked for")

// heldIn returns every instrument the books hold.
func heldIn(books []*fiefs.Book) []ledger.Instrument {
	var out []ledger.Instrument
	for _, b := range books {
		for in := range b.Units {
			if !slices.Contains(out, in) {
				out = append(out, in)
			}
		}
	}
	return out
}

// unvaluedDays returns the days that are over by at and on which the fief was open to the
// end, but for those that have a value.
func (h *ValueHistory) unvaluedDays(at time.Time, loc *time.Location) ([]kernel.Date, error) {
	first, err := dayOf(h.OpenedAt, loc)
	if err != nil {
		return nil, err
	}
	valued := map[kernel.Date]bool{}
	for _, d := range h.Days {
		valued[d.Day] = true
	}
	var out []kernel.Date
	for d := first; !endOf(d, loc).After(at); d = d.AddDays(1) {
		if !valued[d] {
			out = append(out, d)
		}
	}
	return out, nil
}

// bookAt returns what the fief had just before at. The history has a book by then.
func (h *ValueHistory) bookAt(at time.Time) *fiefs.Book {
	out := &h.Books[0].Book
	for i := range h.Books {
		if h.Books[i].At.Before(at) {
			out = &h.Books[i].Book
		}
	}
	return out
}

// follow returns the fief's peak at the time at, before the flow before if that isn't
// zero, and its valuation at the end of each day of the history that was over by then. The
// peak starts at the lease the fief opened with, which it was worth then. A day's value
// above it raises it, and a flow scales it (D-272). It is never below the one that a flow
// stored, whatever is known since.
func (h *ValueHistory) follow(at time.Time, before FlowID, loc *time.Location) (kernel.Money, []fiefs.Valuation, error) {
	now := fiefs.Valuation{Peak: h.Opened, Value: h.Opened}
	var found []fiefs.Valuation
	days := h.Days
	// over raises the peak by the days that were over by until.
	over := func(until time.Time) error {
		for ; len(days) > 0 && !endOf(days[0].Day, loc).After(until); days = days[1:] {
			next, err := now.At(days[0].Value)
			if err != nil {
				return fmt.Errorf("a day's value: %w", err)
			}
			now, found = next, append(found, next)
		}
		return nil
	}
	for i := range h.Flows {
		f := &h.Flows[i]
		if f.Value == nil || (before != 0 && f.ID >= before) {
			continue
		}
		if err := over(f.At); err != nil {
			return kernel.Money{}, nil, err
		}
		if err := f.Value.scale(&now); err != nil {
			return kernel.Money{}, nil, err
		}
	}
	err := over(at)
	return now.Peak, found, err
}

// scale moves now over the flow v is the value around.
func (v *FlowValue) scale(now *fiefs.Valuation) error {
	moved, err := v.After.Sub(v.Before)
	if err != nil {
		return fmt.Errorf("a flow's value: %w", err)
	}
	now.Value = v.Before
	next, err := now.Flow(moved)
	if err != nil {
		return fmt.Errorf("a flow's value: %w", err)
	}
	// Never below the peak it left, whatever was known of the days before it then.
	kept, err := next.At(v.Peak)
	if err != nil {
		return fmt.Errorf("a flow's peak: %w", err)
	}
	*now = fiefs.Valuation{Peak: kept.Peak, Value: next.Value}
	return nil
}

// dayOf returns the day it is in loc at the time at.
func dayOf(at time.Time, loc *time.Location) (kernel.Date, error) {
	year, month, day := at.In(loc).Date()
	d, err := kernel.NewDate(year, month, day)
	if err != nil {
		return kernel.Date{}, fmt.Errorf("the day it is: %w", err)
	}
	return d, nil
}

// endOf returns when the day d is over in loc.
func endOf(d kernel.Date, loc *time.Location) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day()+1, 0, 0, 0, 0, loc)
}
