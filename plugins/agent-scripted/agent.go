package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/arkadiuss/openfief/plugins/agent-scripted/script"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

const (
	// history is how many days of closes the agent asks for: the 20 trading days
	// that script.Trade waits for, with room for holidays.
	history = 60
	// tries is how often it sends an intent whose answer got lost, and retryAfter how
	// long it waits in between.
	tries      = 3
	retryAfter = 2 * time.Second
)

// errNotTaken reports an intent the core didn't take although nothing stands in the
// agent's way: a mistake of the script's or a fault of the core's.
var errNotTaken = errors.New("the core didn't take an intent")

// agent plays a script.
type agent struct {
	cfg        *script.Config
	log        *slog.Logger
	retryAfter time.Duration
}

// wake plays the script once, and ends the wake with a review of what it read and did (D-298).
func (a *agent) wake(ctx context.Context, w *openfief.Wake) error {
	if w.Details().GetCause() == agentv1.WakeCause_WAKE_CAUSE_EVENTS && !a.cfg.Script.WakesOnEvents() {
		// The script sends nothing then, and still says where the fief stands.
		view, err := look(ctx, w)
		if err != nil {
			a.unreviewed(ctx, err)
			return nil
		}
		a.review(ctx, w, view, nil)
		return nil
	}
	view, err := look(ctx, w)
	if err != nil {
		return blameless(err)
	}
	plan, err := script.Decide(a.cfg, view)
	if err != nil {
		a.log.ErrorContext(ctx, "the script can't run in this fief", "error", openfief.LogSafe(err,
			script.ErrNoLimits, script.ErrNoPrice, script.ErrUnfit, script.ErrUnknown))
		return fmt.Errorf("decide: %w", err)
	}
	a.log.InfoContext(ctx, "the script decided", "intents", len(plan.Intents), "left_out", plan.LeftOut)
	sent := &answered{to: w}
	if err := a.send(ctx, sent, &plan); err != nil {
		return blameless(err)
	}
	a.review(ctx, w, view, sent.answers())
	return nil
}

// reviewer writes a wake's review, as openfief.Wake does.
type reviewer interface {
	Details() *agentv1.Wake
	LastReview() *agentv1.WrittenReview
	OpenIntents(ctx context.Context) ([]*agentv1.Intent, error)
	WriteReview(ctx context.Context, r *agentv1.Review) error
}

// review writes the wake's review. One that can't be written changes nothing else: the wake ends
// as it would have, and its intents stand.
func (a *agent) review(ctx context.Context, w reviewer, view *script.View, answers []*agentv1.Intent) {
	open, err := w.OpenIntents(ctx)
	if err == nil {
		err = w.WriteReview(ctx, script.Review(a.cfg.Script, view, &script.Done{
			Events: w.Details().GetEvents(), Last: w.LastReview(), Answers: answers, Open: open,
		}))
	}
	if err != nil {
		a.unreviewed(ctx, err)
	}
}

// unreviewed logs a review that wasn't written by its error's kind alone: the text could hold
// what the agent knows of the owner (GR-12).
func (a *agent) unreviewed(ctx context.Context, err error) {
	a.log.WarnContext(ctx, "the wake's review wasn't written", "error", openfief.LogSafe(err))
}

// answered keeps the intents the core answered with, for the review.
type answered struct {
	to submitter

	mu  sync.Mutex
	got []*agentv1.Intent
}

// Submit sends the intent and keeps the answer.
func (s *answered) Submit(ctx context.Context, in *openfief.NewIntent) (*agentv1.Intent, error) {
	got, err := s.to.Submit(ctx, in)
	if err == nil && got != nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.got = append(s.got, got)
	}
	return got, err //nolint:wrapcheck // send reads it as the core's own
}

// answers returns the intents kept so far.
func (s *answered) answers() []*agentv1.Intent {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.got)
}

// look reads all that a script goes by.
func look(ctx context.Context, w *openfief.Wake) (*script.View, error) {
	d := w.Details()
	at := d.GetEndsAt()
	if d.GetDueAt() != nil {
		at = d.GetDueAt()
	}
	fief, err := w.Fief(ctx)
	if err != nil {
		return nil, fmt.Errorf("look at the fief: %w", err)
	}
	thesis, err := w.Thesis(ctx)
	if err != nil {
		return nil, fmt.Errorf("look at the thesis: %w", err)
	}
	open, err := w.OpenIntents(ctx)
	if err != nil {
		return nil, fmt.Errorf("look at the open intents: %w", err)
	}
	view := &script.View{WakeID: d.GetId(), At: at.AsTime(), Due: d.GetDueAt() != nil, Fief: fief, ThesisVersion: thesis.GetVersion(), Open: open}
	from, to := view.At.AddDate(0, 0, -history).Format(time.DateOnly), view.At.Format(time.DateOnly)
	for _, in := range instruments(fief) {
		closes, err := w.Prices(ctx, in, from, to)
		if err != nil {
			return nil, fmt.Errorf("look at the prices: %w", err)
		}
		view.Series = append(view.Series, script.Series{Instrument: in, Closes: closes})
	}
	return view, nil
}

// instruments returns what the fief may buy or holds, each once.
func instruments(f *agentv1.Fief) []*agentv1.Instrument {
	out := slices.Clone(f.GetInstruments())
	for _, h := range f.GetHoldings() {
		in := h.GetInstrument()
		if !slices.ContainsFunc(out, func(o *agentv1.Instrument) bool {
			return o.GetIsin() == in.GetIsin() && o.GetSymbol() == in.GetSymbol()
		}) {
			out = append(out, in)
		}
	}
	return out
}

// submitter sends an intent, as openfief.Wake does.
type submitter interface {
	Submit(ctx context.Context, in *openfief.NewIntent) (*agentv1.Intent, error)
}

// send sends the plan's intents. One after another, it stops at the first that shows
// that no other will be taken.
func (a *agent) send(ctx context.Context, to submitter, plan *script.Plan) error {
	if plan.AtOnce {
		return a.sendAtOnce(ctx, to, plan.Intents)
	}
	var failed error
	for _, in := range plan.Intents {
		err := a.submit(ctx, to, in)
		if errors.Is(err, errNotTaken) {
			failed = err
			continue
		}
		if closed(err) {
			break
		}
		if err != nil {
			return err
		}
	}
	return failed
}

// sendAtOnce starts to send every intent before any of them has an answer.
func (a *agent) sendAtOnce(ctx context.Context, to submitter, intents []*openfief.NewIntent) error {
	var (
		wg   sync.WaitGroup
		errs = make([]error, len(intents))
	)
	for i, in := range intents {
		wg.Go(func() {
			if err := a.submit(ctx, to, in); !closed(err) {
				errs[i] = err
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

// submit sends one intent, again under the same ID when its answer got lost. That the
// ID is taken then says that it arrived. A rule's denial is an answer like any other.
func (a *agent) submit(ctx context.Context, to submitter, in *openfief.NewIntent) error {
	var err error
	for try := range tries {
		if try > 0 && !wait(ctx, a.retryAfter) {
			return err
		}
		_, err = to.Submit(ctx, in)
		if _, refused := openfief.CallRefusal(err); err == nil || refused {
			return err //nolint:wrapcheck // the caller reads the refusal and wraps the rest
		}
		if refused, ok := errors.AsType[*openfief.IntentRefusedError](err); ok {
			return answer(refused)
		}
	}
	return fmt.Errorf("send an intent: %w", err)
}

// answer says what an intent that wasn't taken means for the wake: nil to go on, the
// refusal itself when no other intent will be taken now (closed), and errNotTaken
// when something is wrong.
func answer(refused *openfief.IntentRefusedError) error {
	switch refused.Refusal {
	case agentv1.IntentRefusal_INTENT_REFUSAL_ID_TAKEN, agentv1.IntentRefusal_INTENT_REFUSAL_UNAVAILABLE:
		return nil
	case agentv1.IntentRefusal_INTENT_REFUSAL_KILLED, agentv1.IntentRefusal_INTENT_REFUSAL_DRAFT_ONLY,
		agentv1.IntentRefusal_INTENT_REFUSAL_NOT_ACTIVE, agentv1.IntentRefusal_INTENT_REFUSAL_RATE_LIMITED:
		return refused
	case agentv1.IntentRefusal_INTENT_REFUSAL_UNSPECIFIED, agentv1.IntentRefusal_INTENT_REFUSAL_INVALID,
		agentv1.IntentRefusal_INTENT_REFUSAL_FAILED:
	}
	return errNotTaken
}

// closed reports whether err is an intent refused because the fief takes none now.
func closed(err error) bool {
	_, ok := errors.AsType[*openfief.IntentRefusedError](err)
	return ok
}

// blameless returns nil for a call the core refused because agents are off, a kill
// stands or the fief isn't active: the wake is done then, and nothing failed. A wake
// whose time was up did fail.
func blameless(err error) error {
	switch reason, _ := openfief.CallRefusal(err); reason {
	case agentv1.CallRefusalReason_CALL_REFUSAL_REASON_AGENTS_OFF, agentv1.CallRefusalReason_CALL_REFUSAL_REASON_KILLED,
		agentv1.CallRefusalReason_CALL_REFUSAL_REASON_FIEF_NOT_ACTIVE:
		return nil
	case agentv1.CallRefusalReason_CALL_REFUSAL_REASON_UNSPECIFIED, agentv1.CallRefusalReason_CALL_REFUSAL_REASON_WAKE_OVER:
	}
	return err
}

// wait waits for d and reports whether ctx still runs.
func wait(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}
