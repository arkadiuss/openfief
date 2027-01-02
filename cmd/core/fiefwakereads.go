package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
)

// fiefWakes reads the wakes of the fiefs' agents, and their reviews, for fiefview over the
// orchestration context's store.
type fiefWakes struct {
	store *orchestrationpg.Store
	pages *fiefPages
	// agents wake the fiefs' agents, nil while the core's trading is off: nobody is woken then.
	agents *agentWakes
}

var (
	_ fiefview.Reviews     = (*fiefWakes)(nil)
	_ fiefview.Trades      = fiefTrades{}
	_ fiefview.Acceptances = acceptedTheses{}
)

// acceptedTheses answers fiefview's Acceptances from the theses' own store.
type acceptedTheses struct{ store *thesispg.Store }

// AcceptedVersion returns the version accepted from the wake.
func (a acceptedTheses) AcceptedVersion(ctx context.Context, number int64) (int, error) {
	return a.store.AcceptedVersion(ctx, number) //nolint:wrapcheck // the store says what it did
}

// Wakes returns at most limit of the fief's wakes after the one named after.
func (w *fiefWakes) Wakes(ctx context.Context, fief, after string, limit int) ([]views.FiefWake, error) {
	got, err := w.store.ListedWakes(ctx, fiefs.ID(fief), orchestrationapp.WakeName(after), limit)
	if errors.Is(err, orchestrationapp.ErrUnknownWake) {
		return nil, fmt.Errorf("%w: no such wake", views.ErrInvalidCursor)
	}
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	return wakeViews(got), nil
}

// Wake returns the fief's wake named id with its review.
func (w *fiefWakes) Wake(ctx context.Context, fief, id string) (views.FiefWake, *views.FiefReview, error) {
	got, err := w.store.ListedWake(ctx, fiefs.ID(fief), orchestrationapp.WakeName(id))
	if errors.Is(err, orchestrationapp.ErrUnknownWake) {
		return views.FiefWake{}, nil, fiefview.ErrUnknownWake
	}
	if err != nil {
		return views.FiefWake{}, nil, err //nolint:wrapcheck // the store says what it did
	}
	written, err := w.store.ReviewOf(ctx, got.ID)
	if err != nil {
		return views.FiefWake{}, nil, err //nolint:wrapcheck // the store says what it did
	}
	review := reviewView(written)
	if review != nil {
		records, err := w.store.RecordsOf(ctx, got.ID)
		if err != nil {
			return views.FiefWake{}, nil, err //nolint:wrapcheck // the store says what it did
		}
		review.Records = recordsView(records)
	}
	return wakeView(&got), review, nil
}

// WakesNumbered returns those of the fief's wakes with these numbers that there are.
func (w *fiefWakes) WakesNumbered(ctx context.Context, fief string, numbers []int64) ([]views.FiefWake, error) {
	ids := make([]orchestrationapp.WakeID, 0, len(numbers))
	for _, n := range numbers {
		ids = append(ids, orchestrationapp.WakeID(n))
	}
	got, err := w.store.WakesNumbered(ctx, fiefs.ID(fief), ids)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	return wakeViews(got), nil
}

// ReviewBefore returns when the review before the wake was written.
func (w *fiefWakes) ReviewBefore(ctx context.Context, fief string, number int64) (time.Time, error) {
	return w.store.ReviewWrittenBefore(ctx, fiefs.ID(fief), orchestrationapp.WakeID(number)) //nolint:wrapcheck // the store says what it did
}

// State returns the fief's state.
func (w *fiefWakes) State(ctx context.Context, fief string) (string, error) {
	l, err := w.pages.fiefs.Listed(ctx, fiefs.ID(fief))
	if errors.Is(err, fiefsapp.ErrUnknownFief) {
		return "", fiefview.ErrUnknownFief
	}
	return string(l.State), err
}

// Plan returns when the fief's agent is woken. What can't be told is left out.
func (w *fiefWakes) Plan(ctx context.Context, fief string) (*views.FiefWakePlan, error) {
	if w.agents == nil {
		return nil, nil //nolint:nilnil // the core wakes nobody
	}
	out := &views.FiefWakePlan{}
	plan, err := w.agents.Plan(ctx, fiefs.ID(fief))
	if err != nil {
		w.pages.log.LogAttrs(ctx, slog.LevelError, "when a fief's agent is woken can't be told", slog.String("error", kernel.LogSafe(err)))
	} else {
		out.Next, out.EventWakes = plan.Next, plan.EventWakes
	}
	if on, err := w.agents.Switches.AgentsOn(ctx); err == nil {
		out.AgentsOn = &on
	}
	return out, nil
}

func wakeViews(got []orchestrationapp.ListedWake) []views.FiefWake {
	out := make([]views.FiefWake, 0, len(got))
	for i := range got {
		out = append(out, wakeView(&got[i]))
	}
	return out
}

func wakeView(w *orchestrationapp.ListedWake) views.FiefWake {
	return views.FiefWake{
		ID: string(w.Name), Number: int64(w.ID), Began: w.Began, Cause: string(w.Cause), Events: eventWords(w.Events),
		State: string(w.State), Failure: string(w.Failure), Block: string(w.Block), Reviewed: w.Reviewed, Forgotten: w.Forgotten,
	}
}

func eventWords(kinds []orchestration.EventKind) []string {
	out := make([]string, 0, len(kinds))
	for _, k := range kinds {
		out = append(out, string(k))
	}
	return out
}

// reviewView copies a review, nil for none. The agent's symbol of a holding is left out: the core names
// an instrument from its own records.
func reviewView(w *orchestrationapp.WrittenReview) *views.FiefReview {
	if w == nil {
		return nil
	}
	r := &w.Review
	out := &views.FiefReview{Written: w.Written, ThesisVersion: w.ThesisVersion, Holds: string(r.Holds), Nearest: r.Nearest}
	for _, c := range r.Changes {
		out.Changes = append(out.Changes, views.FiefReviewChange{Change: c.Change, Sources: c.Sources})
	}
	for _, h := range r.Holdings {
		out.Holdings = append(out.Holdings, views.FiefReviewHolding{Instrument: views.FiefNamedInstrument{ISIN: h.ISIN}, Reason: h.Reason})
	}
	for _, i := range r.Intentions {
		out.Intentions = append(out.Intentions, views.FiefReviewIntention{Intention: i.Intention, WaitsFor: i.WaitsFor})
	}
	if !r.LooksAgain.IsZero() {
		out.LooksAgain = r.LooksAgain.String()
	}
	if p := r.Proposal; p != nil {
		d := &p.Draft
		out.Proposal = &views.FiefThesisProposal{
			Statement: d.Statement, Instruments: d.Instruments, Horizon: string(d.Horizon),
			Invalidation: d.Invalidation, Sources: d.Sources, Why: p.Why,
		}
	}
	return out
}

// recordsView copies a review's records, nil for none kept.
func recordsView(r *orchestrationapp.ReviewRecords) *views.FiefReviewRecords {
	if r == nil {
		return nil
	}
	out := &views.FiefReviewRecords{
		Fall: r.Fall, DrawdownLimit: r.Limit(), ValueUnknown: unknownView(r.ValueUnknown), FallUnknown: unknownView(r.FallUnknown),
		LimitUnknown: unknownView(r.LimitUnknown), HoldingsUnknown: unknownView(r.HoldingsUnknown),
	}
	if v := r.Value; v != nil {
		out.Value = &views.FiefRecordedValue{Value: v.Value, Peak: v.Peak, PricedOn: v.PricedOn, ByOldPrices: v.ByOldPrices}
	}
	for _, h := range r.Holdings {
		out.Holdings = append(out.Holdings, views.FiefHolding{Instrument: instrumentView(h.Instrument), Quantity: h.Units, Cost: h.Cost})
	}
	return out
}

// instrumentView reads the instrument a record names. One whose ISIN doesn't read keeps its symbol.
func instrumentView(in orchestrationapp.Instrument) ledger.Instrument {
	isin, _ := ledger.ParseISIN(in.ISIN) //nolint:errcheck // an unread ISIN is the zero one
	return ledger.Instrument{ISIN: isin, Symbol: in.Symbol}
}

func unknownView(u orchestrationapp.Unknown) *views.FiefValueUnknown {
	if u.Why == "" {
		return nil
	}
	return &views.FiefValueUnknown{Why: u.Why, Instrument: instrumentView(u.Instrument), Day: u.Day}
}

// fiefTrades reads what the intents sent in the wakes became, for fiefview over execution's store.
type fiefTrades struct{ pages *fiefPages }

// WakeCounts counts the intents of each of the fief's wakes.
func (t fiefTrades) WakeCounts(ctx context.Context, fief string, numbers []int64) (map[int64]views.FiefIntentCounts, error) {
	got, err := t.pages.intents.CountsOfWakes(ctx, fiefs.ID(fief), numbers)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	out := make(map[int64]views.FiefIntentCounts, len(got))
	for _, c := range got {
		out[c.Wake] = views.FiefIntentCounts{Allowed: c.Allowed, Denied: c.Denied, Unreadable: c.Unreadable}
	}
	return out, nil
}

// Sent returns at most limit of the orders of the intents sent in the wake.
func (t fiefTrades) Sent(ctx context.Context, fief string, number int64, limit int) ([]views.FiefOrder, error) {
	listed, err := t.pages.intents.OfWake(ctx, fiefs.ID(fief), number, limit)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	return t.pages.ordersOf(ctx, fiefs.ID(fief), listed)
}

// Happened returns what became of the fief's intents in the span.
func (t fiefTrades) Happened(ctx context.Context, fief string, from, to time.Time, limit int) (views.FiefHappened, error) {
	id := fiefs.ID(fief)
	got, err := t.pages.intents.Happened(ctx, id, from, to, limit)
	if err != nil {
		return views.FiefHappened{}, err //nolint:wrapcheck // the store says what it did
	}
	out := views.FiefHappened{Denied: intentWords(got.Denied), Ended: intentWords(got.Ended)}
	named := append(append([]execution.IntentID{}, got.Denied...), got.Ended...)
	for _, f := range got.Filled {
		out.Filled = append(out.Filled, views.FiefFillRef{Order: string(f.Intent), Fill: string(f.Fill)})
		named = append(named, f.Intent)
	}
	listed, err := t.pages.intents.Named(ctx, id, named)
	if err != nil {
		return views.FiefHappened{}, err //nolint:wrapcheck // the store says what it did
	}
	out.Orders, err = t.pages.ordersOf(ctx, id, listed)
	return out, err
}

func intentWords(ids []execution.IntentID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, string(id))
	}
	return out
}

// Symbols returns the symbol of each of isins that an intent of the fief has one for.
func (t fiefTrades) Symbols(ctx context.Context, fief string, isins []string) (map[string]string, error) {
	return t.pages.intents.LastSymbols(ctx, fiefs.ID(fief), isins) //nolint:wrapcheck // the store says what it did
}
