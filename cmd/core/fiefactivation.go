package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
)

// activateEvery is how long the activation waits after each round.
const activateEvery = 5 * time.Second

// lapseEvery is how long a core with trading off waits after each round of fiefLapsing.
const lapseEvery = time.Minute

// lapser closes the approved fiefs whose time is over: *fiefsapp.Fiefs.
type lapser interface {
	ExpireDue(ctx context.Context) ([]fiefs.ID, error)
}

// lifecycle makes an approved fief active, or closes it: *fiefsapp.Fiefs.
type lifecycle interface {
	lapser

	Activate(ctx context.Context, id fiefs.ID) error
	SameAgent(ctx context.Context, r *fiefsapp.Record) error
	FollowUpgrades(ctx context.Context, all fiefsapp.AccessStore, live fiefsapp.AgentInstalls) ([]fiefs.ID, error)
}

// leasedFiefs reads the fiefs that are leased to an agent: *fiefspg.Store.
type leasedFiefs interface {
	fiefsapp.AccessStore

	Now(ctx context.Context) (time.Time, error)
	ApprovedUntil(ctx context.Context, at time.Time) ([]fiefs.ID, error)
	Followable(ctx context.Context) ([]fiefs.ID, error)
	Read(ctx context.Context, id fiefs.ID) (fiefsapp.Record, error)
	Account(ctx context.Context, id fiefs.ID) (ledger.AccountID, fiefs.Mode, error)
}

// fiefActivation makes the fiefs active that the owner approved, and closes those that
// weren't within the seven days they have (D-239). It asks whether agents may run first
// (D-212), and while they may not, an approved fief waits. Two cores that do it at once make
// each fief active once, since the second finds it active. It also enters the upgrades of the
// fiefs' agents, whether agents may run or not.
type fiefActivation struct {
	fiefs  lifecycle
	leased leasedFiefs
	// live says which agents are installed as the API server has it now.
	live   fiefsapp.AgentInstalls
	mayRun func(ctx context.Context) error
	log    *quietFailures
}

// run makes a round at once and then every activateEvery, until ctx ends.
func (a *fiefActivation) run(ctx context.Context) { roundsOf(ctx, activateEvery, a.round) }

// fiefLapsing closes the approved fiefs whose seven days are over in a core with trading off,
// where nothing makes one active: their leases go back to the sleeve, and nothing is traded.
type fiefLapsing struct {
	fiefs lapser
	log   *quietFailures
}

// newFiefLapsing returns the closing over pool, with its audit entries in changes and SpiceDB
// told by acc.
func newFiefLapsing(pool *pgxpool.Pool, changes *outbox, acc *access, now func() time.Time, log *slog.Logger) *fiefLapsing {
	db := joined(pool)
	store := fiefspg.New(db)
	told := acc.telling(&tradingAudit{queue: changes, fiefs: store, theses: thesispg.New(db)}, changes.insert)
	// Closing a fief asks for no cash, account, value, kept fill or signer.
	return &fiefLapsing{fiefs: fiefsapp.New(store, nil, nil, nil, nil, nil, told), log: newQuietFailures(log, now)}
}

// run closes what is due at once and then every lapseEvery, until ctx ends.
func (l *fiefLapsing) run(ctx context.Context) {
	roundsOf(ctx, lapseEvery, func(ctx context.Context) { closeLapsed(ctx, l.fiefs, l.log) })
}

// roundsOf calls round at once and then at each tick of every, until ctx ends.
func roundsOf(ctx context.Context, every time.Duration, round func(context.Context)) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for ctx.Err() == nil {
		round(ctx)
		select {
		case <-tick.C:
		case <-ctx.Done():
		}
	}
}

// closeLapsed closes the approved fiefs whose time is over, and logs what it closed and couldn't.
func closeLapsed(ctx context.Context, of lapser, log *quietFailures) {
	closed, err := of.ExpireDue(ctx)
	for _, id := range closed {
		log.log.LogAttrs(ctx, slog.LevelInfo, "closed a fief that wasn't activated in time", slog.String("fief", string(id)))
	}
	if err != nil && ctx.Err() == nil {
		log.failed(ctx, "fiefs that weren't activated in time couldn't all be closed", err)
	}
}

// round goes over the approved fiefs once, each in a transaction of its own, so one that can't
// become active keeps no other from it. What fails is tried again by a later round.
func (a *fiefActivation) round(ctx context.Context) {
	a.upgrades(ctx)
	closeLapsed(ctx, a.fiefs, a.log)
	waiting, err := a.approved(ctx)
	if err != nil {
		if ctx.Err() == nil {
			a.log.failed(ctx, "the approved fiefs couldn't be listed", err)
		}
		return
	}
	if len(waiting) == 0 {
		return
	}
	if err := a.mayRun(ctx); err != nil {
		if ctx.Err() == nil {
			a.log.say(ctx, "approved fiefs wait, since no agent may run", "", slog.String("why", whyNoAgent(err)))
		}
		return
	}
	for _, id := range waiting {
		a.activate(ctx, id)
	}
}

// upgrades enters the upgrades of the fiefs' agents.
func (a *fiefActivation) upgrades(ctx context.Context) {
	upgraded, err := a.fiefs.FollowUpgrades(ctx, a.leased, a.live)
	for _, id := range upgraded {
		a.log.log.LogAttrs(ctx, slog.LevelInfo, "the agent of a fief was upgraded", slog.String("fief", string(id)))
	}
	if err != nil && ctx.Err() == nil {
		a.log.say(ctx, "whether the fiefs' agents were upgraded isn't known; it is looked at again", "upgrades/"+whyNoAgent(err), slog.String("why", whyNoAgent(err)))
	}
}

// activate makes the approved fief active, or says why not.
func (a *fiefActivation) activate(ctx context.Context, id fiefs.ID) {
	err := a.fiefs.Activate(ctx, id)
	switch {
	case err == nil:
		a.log.log.LogAttrs(ctx, slog.LevelInfo, "a fief is active", slog.String("fief", string(id)))
	case ctx.Err() != nil, errors.Is(err, fiefs.ErrTransition): // The second is active, or approved no more, by now.
	default:
		why := whyNoAgent(err)
		a.log.say(ctx, "an approved fief didn't become active; it is tried again", string(id)+"/"+why, slog.String("fief", string(id)), slog.String("why", why))
	}
}

// approved returns the fiefs that are approved now.
func (a *fiefActivation) approved(ctx context.Context) ([]fiefs.ID, error) {
	now, err := a.leased.Now(ctx)
	if err != nil {
		return nil, fmt.Errorf("the time: %w", err)
	}
	return a.leased.ApprovedUntil(ctx, now) //nolint:wrapcheck // the store says what failed
}

// whyNoAgent is what a log may say of err, which kept a fief's agent from being let in.
func whyNoAgent(err error) string {
	return kernel.LogSafe(err, errAgentsSwitchOff, errAgentsToggleOff, errAgentsNotKnown, fiefsapp.ErrAgentReplaced, fiefsapp.ErrAgentNotInstalled, fiefsapp.ErrAgentUnknown,
		fiefsapp.ErrKilled, fiefsapp.ErrApprovalLapsed, fiefsapp.ErrSignerGone, fiefsapp.ErrAgentsNotEnforced, fiefsapp.ErrAgentsOff, fiefsapp.ErrBusy, context.DeadlineExceeded)
}

// strangers returns the approved and the active fiefs whose agent isn't the one the owner
// leased them to: its plugin was uninstalled, or installed again. It fails while the installed
// plugins aren't known. A fief whose records can't be read is left out, since what that takes
// is told elsewhere.
func (a *fiefActivation) strangers(ctx context.Context) ([]attentionapp.LostAgent, error) {
	followed, err := a.leased.Followable(ctx)
	if err != nil {
		return nil, fmt.Errorf("the fiefs with an agent: %w", err)
	}
	waiting, err := a.approved(ctx)
	if err != nil {
		return nil, fmt.Errorf("the approved fiefs: %w", err)
	}
	var out []attentionapp.LostAgent
	for _, id := range append(followed, waiting...) {
		lost, err := a.stranger(ctx, id)
		if errors.Is(err, fiefsapp.ErrCorrupt) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("whether fief %s has its agent: %w", id, err)
		}
		if lost != nil {
			out = append(out, *lost)
		}
	}
	return out, nil
}

// stranger returns what strangers says of the fief, nil for one with its agent, and for one
// that is suspended: the owner approves that again before its agent does anything.
func (a *fiefActivation) stranger(ctx context.Context, id fiefs.ID) (*attentionapp.LostAgent, error) {
	r, err := a.leased.Read(ctx, id)
	if err != nil {
		return nil, err //nolint:wrapcheck // the caller says which fief
	}
	if s := r.Fief.State; s != fiefs.StateActive && s != fiefs.StateApproved {
		return nil, nil //nolint:nilnil // nothing to tell of
	}
	err = a.fiefs.SameAgent(ctx, &r)
	gone := errors.Is(err, fiefsapp.ErrAgentNotInstalled)
	if err == nil || (!gone && !errors.Is(err, fiefsapp.ErrAgentReplaced)) {
		return nil, err //nolint:wrapcheck // the caller says which fief
	}
	account, _, err := a.leased.Account(ctx, id)
	if err != nil {
		return nil, err //nolint:wrapcheck // the caller says which fief
	}
	return &attentionapp.LostAgent{Account: account, Fief: string(id), Agent: string(r.Agent), Gone: gone, Active: r.Fief.State == fiefs.StateActive}, nil
}
