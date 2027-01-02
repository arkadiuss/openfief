package fiefview

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views"
)

// ErrUnknownWake reports a wake the fief has not, or one the caller is not told of.
var ErrUnknownWake error = &kernel.RefusalError{
	Text:   "no such wake",
	Public: "There is no such wake. Reload the page.",
}

// wakeLimit is how many orders a wake's page holds, and how many of each thing that happened in a span.
const wakeLimit = 100

// Reviews reads the wakes of the fiefs' agents and what they wrote in them (D-298).
type Reviews interface {
	// Wakes returns at most limit of the fief's wakes, the newest first, those forgotten that left a
	// review among them, after the one with the ID after, or from the newest when it is empty. It returns
	// an error wrapping views.ErrInvalidCursor when the fief has no such wake.
	Wakes(ctx context.Context, fief, after string, limit int) ([]views.FiefWake, error)
	// Wake returns the fief's wake with the ID and its review, nil when it has none, or an error wrapping
	// ErrUnknownWake.
	Wake(ctx context.Context, fief, id string) (views.FiefWake, *views.FiefReview, error)
	// WakesNumbered returns those of the fief's wakes with these numbers that there are.
	WakesNumbered(ctx context.Context, fief string, numbers []int64) ([]views.FiefWake, error)
	// ReviewBefore returns when the review before the wake with the number was written, zero when none was.
	ReviewBefore(ctx context.Context, fief string, number int64) (time.Time, error)
	// State returns the fief's state, or an error wrapping ErrUnknownFief.
	State(ctx context.Context, fief string) (string, error)
	// Plan returns when the fief's agent is woken, nil where the core wakes nobody.
	Plan(ctx context.Context, fief string) (*views.FiefWakePlan, error)
}

// Trades reads what the intents sent in the wakes became.
type Trades interface {
	// WakeCounts counts the intents of each of the fief's wakes with these numbers that sent any.
	WakeCounts(ctx context.Context, fief string, numbers []int64) (map[int64]views.FiefIntentCounts, error)
	// Sent returns at most limit of the orders of the intents sent in the wake, in the order they were.
	Sent(ctx context.Context, fief string, number int64, limit int) ([]views.FiefOrder, error)
	// Happened returns what became of the fief's intents after from and, unless to is zero, until to:
	// at most limit of each kind, the latest first.
	Happened(ctx context.Context, fief string, from, to time.Time, limit int) (views.FiefHappened, error)
	// Symbols returns the symbol of each of isins that an intent of the fief has one for.
	Symbols(ctx context.Context, fief string, isins []string) (map[string]string, error)
}

// Names reads the instruments' display names (D-197).
type Names interface {
	Current(ctx context.Context) (map[ledger.ISIN]string, error)
}

// Acceptances tells which of the texts the agents proposed the owner accepted (D-301).
type Acceptances interface {
	// AcceptedVersion returns the version of the thesis that was accepted from the wake with the number,
	// and 0 when none was.
	AcceptedVersion(ctx context.Context, number int64) (int, error)
}

// wakePorts are what the wakes and their reviews are read from.
type wakePorts struct {
	reviews Reviews
	trades  Trades
	names   Names
	// accepted is asked of a review that proposes a text.
	accepted Acceptances
}

// WithWakes returns v with the wakes of the fiefs' agents, their reviews and their intents, and which of
// their proposed texts were accepted; names may be nil, and no instrument then has a name.
func (v *Views) WithWakes(reviews Reviews, trades Trades, names Names, accepted Acceptances) *Views {
	out := *v
	out.wakes = wakePorts{reviews: reviews, trades: trades, names: names, accepted: accepted}
	return &out
}

// WakePage is a page of a fief's wakes.
type WakePage struct {
	Wakes []views.FiefWake
	// Next is the token of the page after, empty on the last.
	Next string
	// Withheld says that the caller has no thesis grant for the fief: see views.FiefWake.
	Withheld bool
	Plan     *views.FiefWakePlan
}

// Wakes returns a page of the fief's wakes, the newest first. Of a fief there isn't the owner gets none,
// and a reader an error wrapping ErrUnknownFief.
//
// What the thesis grant guards is read before the grant is asked about, so that nothing read is given by a
// grant that was revoked before it was read. Without the grant a forgotten wake isn't listed at all: the
// list has it for its review alone.
func (v *Views) Wakes(ctx context.Context, by Caller, fief string, p Page) (WakePage, error) {
	reader, err := v.readerOfFief(ctx, by, fief)
	if err != nil {
		return WakePage{}, err
	}
	size, after, err := p.after()
	if err != nil {
		return WakePage{}, err
	}
	if reader == nil && !names(fief) {
		return WakePage{}, nil
	}
	got, plan, err := v.listed(ctx, fief, after, size+1)
	if err != nil {
		return WakePage{}, err
	}
	thesis, err := v.mayReadReviews(ctx, reader, fief)
	if err != nil {
		return WakePage{}, err
	}
	if !thesis {
		plan = nil
		if got, err = v.kept(ctx, fief, got, size+1); err != nil {
			return WakePage{}, err
		}
	}
	got, more := cut(got, size)
	if failed := v.count(ctx, fief, got); failed != nil {
		return WakePage{}, failed
	}
	return pageOfWakes(got, more, thesis, plan), nil
}

// readerOfFief returns who reads, nil for the owner, and for a reader an error unless they may see the fief.
func (v *Views) readerOfFief(ctx context.Context, by Caller, fief string) (*identity.Caller, error) {
	reader, err := v.readerOf(ctx, by)
	if err != nil || reader == nil {
		return nil, err
	}
	if err := v.check(ctx, *reader, fief); err != nil {
		return nil, err
	}
	return reader, nil
}

// listed reads at most limit of the fief's wakes after the one named after, and when its agent is woken.
func (v *Views) listed(ctx context.Context, fief, after string, limit int) ([]views.FiefWake, *views.FiefWakePlan, error) {
	got, err := v.wakes.reviews.Wakes(ctx, fief, after, limit)
	if err != nil {
		return nil, nil, fmt.Errorf("listing the fief's wakes: %w", err)
	}
	plan, err := v.plan(ctx, fief)
	return got, plan, err
}

// pageOfWakes returns the page of got as a caller with or without the thesis grant gets it, with a token for
// the page after when there are more.
func pageOfWakes(got []views.FiefWake, more, thesis bool, plan *views.FiefWakePlan) WakePage {
	out := WakePage{Wakes: make([]views.FiefWake, 0, len(got)), Withheld: !thesis, Plan: plan}
	for i := range got {
		got[i].End = views.EndOfFiefWake(got[i].State, got[i].Failure, got[i].Block)
		out.Wakes = append(out.Wakes, got[i].ForReader(thesis))
	}
	if more {
		out.Next = views.EncodeFiefCursor(got[len(got)-1].ID)
	}
	return out
}

// kept returns the first limit of got, and of the wakes after it, that aren't forgotten; got is a read of
// limit wakes.
func (v *Views) kept(ctx context.Context, fief string, got []views.FiefWake, limit int) ([]views.FiefWake, error) {
	var out []views.FiefWake
	for {
		for i := range got {
			if !got[i].Forgotten && len(out) < limit {
				out = append(out, got[i])
			}
		}
		if len(out) == limit || len(got) < limit {
			return out, nil
		}
		var err error
		if got, err = v.wakes.reviews.Wakes(ctx, fief, got[len(got)-1].ID, limit); err != nil {
			return nil, fmt.Errorf("listing the fief's wakes: %w", err)
		}
	}
}

// count gives each of wakes what became of its intents.
func (v *Views) count(ctx context.Context, fief string, wakes []views.FiefWake) error {
	if len(wakes) == 0 {
		return nil
	}
	numbers := make([]int64, 0, len(wakes))
	for i := range wakes {
		numbers = append(numbers, wakes[i].Number)
	}
	counts, err := v.wakes.trades.WakeCounts(ctx, fief, numbers)
	if err != nil {
		return fmt.Errorf("counting the intents of the wakes: %w", err)
	}
	for i := range wakes {
		wakes[i].Intents = counts[wakes[i].Number]
	}
	return nil
}

// plan returns when the fief's agent is woken, nil for a fief that isn't active: nobody wakes its agent.
func (v *Views) plan(ctx context.Context, fief string) (*views.FiefWakePlan, error) {
	state, err := v.wakes.reviews.State(ctx, fief)
	if errors.Is(err, ErrUnknownFief) || (err == nil && state != "active") {
		return nil, nil //nolint:nilnil // nobody is woken, which is no failure
	}
	if err != nil {
		return nil, fmt.Errorf("reading the fief's state: %w", err)
	}
	plan, err := v.wakes.reviews.Plan(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("reading when the fief's agent is woken: %w", err)
	}
	if plan == nil { // the core wakes nobody, as while its trading is off
		off := false
		plan = &views.FiefWakePlan{AgentsOn: &off}
	}
	return plan, nil
}

// mayReadReviews says whether the caller, the owner when reader is nil, has the thesis grant for the fief,
// which is what its agent's reviews follow (D-297).
func (v *Views) mayReadReviews(ctx context.Context, reader *identity.Caller, fief string) (bool, error) {
	if reader == nil {
		return true, nil
	}
	return v.readsThesis(ctx, *reader, identity.FiefRecord{Kind: identity.FiefRecordFief, ID: fief})
}

// WakeDetail is a wake with its review and what its intents became.
type WakeDetail struct {
	Wake views.FiefWake
	// Review is nil when the wake has none, or when the wake says that it is withheld.
	Review *views.FiefReview
	// Orders are those of the intents sent in the wake, MoreOrders when there are more than these.
	Orders     []views.FiefOrder
	MoreOrders bool
	// Between is what happened between the review before this one and this one, nil without both. Since is
	// what happened since this one.
	Between, Since *views.FiefSpan
}

// Wake returns the fief's wake with the ID, or an error wrapping ErrUnknownWake; a reader who may not see
// the fief gets one wrapping ErrUnknownFief. It reads what the thesis grant guards before it asks about the
// grant, as Wakes does.
func (v *Views) Wake(ctx context.Context, by Caller, fief, id string) (WakeDetail, error) {
	reader, err := v.readerOfFief(ctx, by, fief)
	if err != nil {
		return WakeDetail{}, err
	}
	if !names(fief) || !names(id) || id == "" {
		return WakeDetail{}, ErrUnknownWake
	}
	out, err := v.detail(ctx, fief, id, reader == nil)
	if err != nil {
		return WakeDetail{}, err
	}
	thesis, err := v.mayReadReviews(ctx, reader, fief)
	if err != nil {
		return WakeDetail{}, err
	}
	if !thesis {
		if out.Wake.Forgotten {
			return WakeDetail{}, ErrUnknownWake
		}
		out.Review, out.Between, out.Since = nil, nil, nil
	}
	out.Wake = out.Wake.ForReader(thesis)
	if reader != nil {
		keepForReader(&out)
	}
	return out, nil
}

// keepForReader takes out of the wake what is the owner's alone of its orders and spans.
func keepForReader(out *WakeDetail) {
	for i := range out.Orders {
		out.Orders[i] = out.Orders[i].ForReader()
	}
	for _, span := range []*views.FiefSpan{out.Between, out.Since} {
		if span != nil {
			*span = span.ForReader()
		}
	}
}

// detail reads all of the wake, as the owner gets it.
func (v *Views) detail(ctx context.Context, fief, id string, owner bool) (WakeDetail, error) {
	w, review, err := v.wakes.reviews.Wake(ctx, fief, id)
	if err != nil {
		return WakeDetail{}, fmt.Errorf("reading the wake: %w", err)
	}
	one := []views.FiefWake{w}
	if failed := v.count(ctx, fief, one); failed != nil {
		return WakeDetail{}, failed
	}
	out := WakeDetail{Wake: one[0], Review: review}
	out.Wake.End = views.EndOfFiefWake(w.State, w.Failure, w.Block)
	sent, err := v.wakes.trades.Sent(ctx, fief, w.Number, wakeLimit+1)
	if err != nil {
		return WakeDetail{}, fmt.Errorf("reading the orders of the wake: %w", err)
	}
	out.Orders, out.MoreOrders = cut(sent, wakeLimit)
	if review == nil {
		return out, nil
	}
	if failed := v.completed(ctx, fief, w.Number, review, owner); failed != nil {
		return WakeDetail{}, failed
	}
	previous, err := v.wakes.reviews.ReviewBefore(ctx, fief, w.Number)
	if err != nil {
		return WakeDetail{}, fmt.Errorf("reading the review before: %w", err)
	}
	if !previous.IsZero() {
		if out.Between, err = v.span(ctx, fief, previous, review.Written); err != nil {
			return WakeDetail{}, err
		}
	}
	if out.Since, err = v.span(ctx, fief, review.Written, time.Time{}); err != nil {
		return WakeDetail{}, err
	}
	return out, nil
}

// span returns what the core recorded of the fief after from and, unless to is zero, until to.
func (v *Views) span(ctx context.Context, fief string, from, to time.Time) (*views.FiefSpan, error) {
	var before *views.FiefHistoryCursor
	if !to.IsZero() {
		// An entry of the moment to is still in: the database counts in microseconds.
		before = &views.FiefHistoryCursor{At: to.Add(time.Microsecond)}
	}
	entries, err := v.fiefs.History(ctx, fief, before, wakeLimit+1)
	if err != nil {
		return nil, fmt.Errorf("reading the fief's history: %w", err)
	}
	history := make([]views.FiefHistoryEntry, 0, len(entries))
	for i := range entries { // the latest come first
		if !entries[i].At.After(from) {
			break
		}
		history = append(history, entries[i].FiefHistoryEntry)
	}
	happened, err := v.wakes.trades.Happened(ctx, fief, from, to, wakeLimit+1)
	if err != nil {
		return nil, fmt.Errorf("reading what became of the fief's orders: %w", err)
	}
	out := views.NewFiefSpan(history, &happened, wakeLimit)
	return &out, nil
}

// completed adds to the review of the wake numbered number what isn't stored with it: the names
// of its instruments, and which version its proposal was accepted as.
func (v *Views) completed(ctx context.Context, fief string, number int64, review *views.FiefReview, owner bool) error {
	if err := v.named(ctx, fief, review, owner); err != nil {
		return err
	}
	p := review.Proposal
	if p == nil {
		return nil
	}
	var err error
	if p.AcceptedAs, err = v.wakes.accepted.AcceptedVersion(ctx, number); err != nil {
		return fmt.Errorf("reading whether the proposed text was accepted: %w", err)
	}
	return nil
}

// named names the instruments of a review from the core's records.
func (v *Views) named(ctx context.Context, fief string, review *views.FiefReview, owner bool) error {
	if len(review.Holdings) == 0 {
		return nil
	}
	isins := make([]string, 0, len(review.Holdings))
	for i := range review.Holdings {
		isins = append(isins, review.Holdings[i].Instrument.ISIN)
	}
	record, err := v.fiefs.Fief(ctx, fief)
	if err != nil && !errors.Is(err, ErrUnknownFief) {
		return fmt.Errorf("reading the fief: %w", err)
	}
	traded, err := v.wakes.trades.Symbols(ctx, fief, isins)
	if err != nil {
		return fmt.Errorf("reading what the fief traded: %w", err)
	}
	var display map[ledger.ISIN]string
	if v.wakes.names != nil {
		if display, err = v.wakes.names.Current(ctx); err != nil {
			return fmt.Errorf("loading instrument names: %w", err)
		}
	}
	symbols := views.FiefRecordedSymbols(&record, traded)
	for i, isin := range isins {
		review.Holdings[i].Instrument = views.NameFiefInstrument(isin, symbols, display, owner)
	}
	return nil
}

// mark marks each order with the wake that sent it and whether that has a review, as far as the caller is
// told (views.MarkFiefOrders).
func (v *Views) mark(ctx context.Context, reader *identity.Caller, fief string, orders []views.FiefOrder) error {
	var numbers []int64
	for i := range orders {
		if orders[i].Wake != 0 {
			numbers = append(numbers, orders[i].Wake)
		}
	}
	if v.wakes.reviews == nil || len(numbers) == 0 {
		return nil
	}
	got, err := v.wakes.reviews.WakesNumbered(ctx, fief, numbers)
	if err != nil {
		return fmt.Errorf("reading the wakes of the orders: %w", err)
	}
	thesis, err := v.mayReadReviews(ctx, reader, fief)
	if err != nil {
		return err
	}
	views.MarkFiefOrders(orders, got, thesis)
	return nil
}
