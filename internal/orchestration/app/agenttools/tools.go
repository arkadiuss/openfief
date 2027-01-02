// Package agenttools holds what an agent may do in one of its wakes (docs/DESIGN.md D-234,
// D-253): read the wake, its own fief and thesis and the prices of what the fief trades, and
// send, read and withdraw its intents. The intents' rules are the order gateway's (D-240), which
// it reaches through a port, as everything outside orchestration.
//
// Every call is checked in one place (Tools.in) before anything is read or done.
package agenttools

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	"github.com/arkadiuss/openfief/internal/orchestration/app"
)

var (
	// ErrMayNot is one answer for everything that isn't the caller's: a wake that isn't its own
	// or that there is none of, a fief leased to another install, an instrument its fief doesn't
	// trade.
	ErrMayNot = errors.New("the caller may not do that")
	// ErrTooMany reports an agent that makes more calls than the core takes from one.
	ErrTooMany = errors.New("the agent makes too many calls")
	// ErrMalformed reports a request the contract doesn't allow.
	ErrMalformed = errors.New("the request is malformed")
	// ErrUnknownIntent reports an intent the install of the agent never sent.
	ErrUnknownIntent = errors.New("the agent never sent that intent")
)

// Reason is why a fief's own agent may not call now.
type Reason string

// The reasons, a closed set.
const (
	ReasonWakeOver      Reason = "wake_over"
	ReasonAgentsOff     Reason = "agents_off"
	ReasonKilled        Reason = "killed"
	ReasonFiefNotActive Reason = "fief_not_active"
)

// NotNowError reports a call that the fief's own agent may not make now.
type NotNowError struct{ Reason Reason }

func (e *NotNowError) Error() string { return "the agent may not call now: " + string(e.Reason) }

// Caller is the install of an agent's plugin that makes a call, as its token proved.
type Caller struct {
	Agent fiefsapp.AgentID
	// Install is the UID of the install.
	Install string
}

// Wakes are the agents' wakes: *app.Wakes.
type Wakes interface {
	Named(ctx context.Context, agent fiefsapp.AgentID, name app.WakeName) (app.Wake, error)
	Call(ctx context.Context, id app.WakeID, call func(ctx context.Context) error) error
	WriteReview(ctx context.Context, id app.WakeID, install string, thesisVersion int, r *orchestration.Review) error
	LatestReview(ctx context.Context, fief fiefs.ID, install string) (*app.WrittenReview, error)
}

// Fiefs reads the agents' fiefs.
type Fiefs interface {
	// Leased says whether the fief is leased to the install and that one is there now, and fails
	// while it can't tell.
	Leased(ctx context.Context, fief fiefs.ID, install string) (bool, error)
	// Fief returns the fief as it is now.
	Fief(ctx context.Context, fief fiefs.ID) (Fief, error)
	// Thesis returns the latest version of its thesis.
	Thesis(ctx context.Context, fief fiefs.ID) (Thesis, error)
}

// Prices reads the stored prices.
type Prices interface {
	// Closes returns the instrument's closes from the day from through the day to, oldest first,
	// without those in doubt.
	Closes(ctx context.Context, in Instrument, from, to kernel.Date) ([]Price, error)
}

// Sender is the install of a fief's agent, whose own intents alone it reads and withdraws: what an
// earlier install sent is another agent's (D-307).
type Sender struct {
	Fief    fiefs.ID
	Install string
	// Wake is the wake an intent is sent in, set for Submit alone.
	Wake app.WakeID
}

// Page asks for intents: at most Limit, the latest first, after the one the agent calls After if
// it isn't empty, and with Open only those that may still be filled.
type Page struct {
	Open  bool
	After string
	Limit int
}

// Intents is the order gateway as an agent reaches it. An intent's ID is always the agent's own.
type Intents interface {
	// Submit sends the intent.
	Submit(ctx context.Context, by Sender, i *NewIntent) (Answer, error)
	// Intent fails with ErrUnknownIntent for one the sender never sent, whoever else did.
	Intent(ctx context.Context, by Sender, id string) (Intent, error)
	// List fails with ErrUnknownIntent when After is none of the sender's.
	List(ctx context.Context, by Sender, p Page) ([]Intent, error)
	// Withdraw has the intent ended or its order cancelled, and changes nothing of one that has
	// ended or that only the owner can cancel. It fails with ErrUnknownIntent as Intent does.
	Withdraw(ctx context.Context, by Sender, id string) error
	// SentAs returns what the sender called the intent that an event names, and nothing for one it
	// never sent, such as an earlier install's (D-307).
	SentAs(by Sender, event string) string
}

// Deps are what the tools work with.
type Deps struct {
	Wakes   Wakes
	Fiefs   Fiefs
	Prices  Prices
	Intents Intents
	// Run is how long a wake may take (orchestration.Limits).
	Run time.Duration
	Now func() time.Time
}

// Tools are the calls an agent may make.
type Tools struct {
	Deps

	calls callLimits
}

// New returns the tools.
func New(d *Deps) *Tools { return &Tools{Deps: *d, calls: newCallLimits(d.Now)} }

// Wake returns the wake the agent calls name.
func (t *Tools) Wake(ctx context.Context, c Caller, name string) (Wake, error) {
	var out Wake
	err := t.in(ctx, c, name, func(ctx context.Context, w *app.Wake) error {
		out = Wake{Name: string(w.Name), Cause: w.Cause, Due: w.Due, NoPrices: w.NoPrices, Ends: w.Started.Add(t.Run)}
		for _, e := range w.Events {
			told := Event{Kind: e.Kind}
			if id := e.Intent(); id != "" {
				told.Intent = t.Intents.SentAs(Sender{Fief: w.Fief, Install: c.Install}, id)
			}
			out.Events = append(out.Events, told)
		}
		var bad error
		out.LastReview, bad = t.Wakes.LatestReview(ctx, w.Fief, c.Install)
		return bad //nolint:wrapcheck // in says what failed
	})
	return out, err
}

// Fief returns the agent's fief as it is now.
func (t *Tools) Fief(ctx context.Context, c Caller, wake string) (Fief, error) {
	var out Fief
	err := t.in(ctx, c, wake, func(ctx context.Context, w *app.Wake) error {
		var bad error
		out, bad = t.Fiefs.Fief(ctx, w.Fief)
		return bad //nolint:wrapcheck // in says what failed
	})
	return out, err
}

// Thesis returns the latest version of the thesis the fief follows.
func (t *Tools) Thesis(ctx context.Context, c Caller, wake string) (Thesis, error) {
	var out Thesis
	err := t.in(ctx, c, wake, func(ctx context.Context, w *app.Wake) error {
		var bad error
		out, bad = t.Fiefs.Thesis(ctx, w.Fief)
		return bad //nolint:wrapcheck // in says what failed
	})
	return out, err
}

// MaxPriceDays is how far apart the first and the last day of a request for prices may be.
const MaxPriceDays = 400

// Closes returns the closes of an instrument the fief may buy or holds, from the day from through
// to. For any other it fails with ErrMayNot, whether or not there are prices of it.
func (t *Tools) Closes(ctx context.Context, c Caller, wake string, in Instrument, from, to kernel.Date) ([]Price, error) {
	var out []Price
	err := t.in(ctx, c, wake, func(ctx context.Context, w *app.Wake) error {
		f, bad := t.Fiefs.Fief(ctx, w.Fief)
		switch {
		case bad != nil:
			return bad //nolint:wrapcheck // in says what failed
		case !f.shows(in):
			return ErrMayNot
		case from.IsZero() || to.IsZero() || to.Before(from) || to.After(from.AddDays(MaxPriceDays)):
			return ErrMalformed
		}
		out, bad = t.Prices.Closes(ctx, in, from, to)
		return bad //nolint:wrapcheck // as above
	})
	return out, err
}

// Submit sends the agent's intent to the order gateway and returns its answer. i is nil for one
// the contract doesn't allow, which is refused as invalid and gets no further.
//
// The gateway asks again for whatever lets the agent call, in the transaction that stores the
// intent. When the call is refused only after it, the intent may have been taken all the same
// (app.Wakes.Call).
func (t *Tools) Submit(ctx context.Context, c Caller, wake string, i *NewIntent) (Answer, error) {
	var out Answer
	err := t.in(ctx, c, wake, func(ctx context.Context, w *app.Wake) error {
		if i == nil {
			out = Answer{Refusal: RefusalInvalid}
			return nil
		}
		var bad error
		out, bad = t.Intents.Submit(ctx, Sender{Fief: w.Fief, Install: c.Install, Wake: w.ID}, i)
		return bad //nolint:wrapcheck // in says what failed
	})
	return out, err
}

// Intent returns the intent the agent calls id.
func (t *Tools) Intent(ctx context.Context, c Caller, wake, id string) (Intent, error) {
	var out Intent
	err := t.in(ctx, c, wake, func(ctx context.Context, w *app.Wake) error {
		var bad error
		out, bad = t.Intents.Intent(ctx, Sender{Fief: w.Fief, Install: c.Install}, id)
		return bad //nolint:wrapcheck // in says what failed
	})
	return out, err
}

const (
	// defaultPage is how many intents a page has unless the agent says.
	defaultPage = 20
	// maxPage is the most it may ask for.
	maxPage = 100
)

// List returns a page of the agent's intents and whether more follow. A Limit of 0 means the
// default.
func (t *Tools) List(ctx context.Context, c Caller, wake string, p Page) ([]Intent, bool, error) {
	var out []Intent
	if p.Limit == 0 {
		p.Limit = defaultPage
	}
	size := p.Limit
	err := t.in(ctx, c, wake, func(ctx context.Context, w *app.Wake) error {
		if size < 0 || size > maxPage {
			return ErrMalformed
		}
		p.Limit++ // one more, to know whether there is any
		var bad error
		out, bad = t.Intents.List(ctx, Sender{Fief: w.Fief, Install: c.Install}, p)
		if errors.Is(bad, ErrUnknownIntent) {
			return ErrMalformed
		}
		return bad //nolint:wrapcheck // in says what failed
	})
	if err != nil || len(out) <= size {
		return out, false, err
	}
	return out[:size], true, nil
}

// Withdraw takes the intent back that the agent calls id, and returns it as it is then: a cancel
// takes a while, and one that ended or that only the owner can cancel stays as it was.
func (t *Tools) Withdraw(ctx context.Context, c Caller, wake, id string) (Intent, error) {
	var out Intent
	err := t.in(ctx, c, wake, func(ctx context.Context, w *app.Wake) error {
		by := Sender{Fief: w.Fief, Install: c.Install}
		bad := t.Intents.Withdraw(ctx, by, id)
		if bad == nil {
			out, bad = t.Intents.Intent(ctx, by, id)
		}
		return bad //nolint:wrapcheck // in says what failed
	})
	return out, err
}

// WriteReview writes the agent's review in the wake, with the thesis version the fief follows
// now (D-298). r is nil for one the contract doesn't allow. It fails with
// orchestration.ErrInvalidReview for one over a limit, and with
// orchestration.ErrReviewWritten when the wake has another one.
func (t *Tools) WriteReview(ctx context.Context, c Caller, wake string, r *orchestration.Review) error {
	return t.in(ctx, c, wake, func(ctx context.Context, w *app.Wake) error {
		if r == nil {
			return ErrMalformed
		}
		if err := r.Check(); err != nil {
			return err //nolint:wrapcheck // in says what failed
		}
		th, err := t.Fiefs.Thesis(ctx, w.Fief)
		if err != nil {
			return err //nolint:wrapcheck // as above
		}
		return t.Wakes.WriteReview(ctx, w.ID, c.Install, th.Version, r)
	})
}

// in makes a call for the agent in the wake it calls name, which gives it the wake. In this order
// it checks that the agent hasn't made too many calls, that the wake is one of its own, that the
// wake's fief is leased to this very install, and what app.Wakes.Call does, before the call and
// after it.
func (t *Tools) in(ctx context.Context, c Caller, name string, call func(ctx context.Context, w *app.Wake) error) error {
	done, err := t.calls.take(ctx, c)
	if err != nil {
		return err
	}
	defer done()
	w, err := t.Wakes.Named(ctx, c.Agent, app.WakeName(name))
	if errors.Is(err, app.ErrUnknownWake) {
		return ErrMayNot
	}
	if err != nil {
		return fmt.Errorf("an agent's call: %w", err)
	}
	leased, err := t.Fiefs.Leased(ctx, w.Fief, c.Install)
	if err != nil {
		return fmt.Errorf("an agent's call: %w", err)
	}
	if !leased {
		return ErrMayNot
	}
	err = t.Wakes.Call(ctx, w.ID, func(ctx context.Context) error { return call(ctx, &w) })
	if refused, ok := errors.AsType[*app.CallRefusedError](err); ok {
		return notNow(refused.Block)
	}
	if err != nil {
		return fmt.Errorf("an agent's call: %w", err)
	}
	return nil
}

// notNow returns what an agent is told whose call was refused for the block, BlockNone for a wake
// that is over. A fief that isn't its own any more is ErrMayNot, as for any other caller.
func notNow(b orchestration.Block) error {
	reason := ReasonWakeOver
	switch b {
	case orchestration.BlockNone, orchestration.BlockUnknown:
	case orchestration.BlockAgentsOff, orchestration.BlockNoPermissions:
		reason = ReasonAgentsOff
	case orchestration.BlockKill:
		reason = ReasonKilled
	case orchestration.BlockFiefNotActive, orchestration.BlockFiefOver:
		reason = ReasonFiefNotActive
	case orchestration.BlockAgentLost, orchestration.BlockNotGranted:
		return ErrMayNot
	}
	return &NotNowError{Reason: reason}
}
