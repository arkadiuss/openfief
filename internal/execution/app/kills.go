package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// The bounds of a kill's transactions, whatever the connection's own timeouts say,
// so that nothing stuck holds one up: how long each waits for a lock, a statement
// takes, and the whole transaction may.
const (
	killStatement = 5 * time.Second
	killStep      = 15 * time.Second
	// barrierWait is also the longest a change that asks for authority waits behind
	// a kill, only to be refused.
	barrierWait = 2 * time.Second
)

// fiefWaits returns how long a kill waits for a fief's row each time it tries: the
// first is short, so that a stuck fief holds up the others for a moment only.
func fiefWaits() []time.Duration { return []time.Duration{200 * time.Millisecond, 3 * time.Second} }

// Told is given a fief a kill stopped, or couldn't, with its orders to cancel, as
// soon as that is so. A fief it couldn't stop at first may be told again. It is
// called for one fief after the other and never twice at once, on a goroutine of its
// own: however long it takes, the kill goes on stopping the next fief meanwhile, and
// only returns once every call has.
type Told func(fief fiefs.ID, out Outcome)

// telling calls a Told for each outcome in turn, without holding up who adds them.
type telling struct {
	tell Told
	// last is closed once the last outcome added is told.
	last chan struct{}
}

// newTelling returns the telling of tell.
func newTelling(tell Told) *telling {
	last := make(chan struct{})
	close(last)
	return &telling{tell: tell, last: last}
}

// add has the outcome told after those before it. One goroutine alone adds them.
func (t *telling) add(fief fiefs.ID, out *Outcome) {
	before, done := t.last, make(chan struct{})
	t.last = done
	go func() {
		defer close(done)
		<-before
		t.tell(fief, *out)
	}()
}

// wait returns once every outcome added is told.
func (t *telling) wait() { <-t.last }

// Kill takes the authority of every fief in k's scope and says, for each, which orders
// to cancel (D-245, D-275): an active fief is suspended, its agent's intents not
// yet routed are released, those waiting for the owner included, and a fief
// approved and not yet active goes back to proposed. What waits for the owner's
// approval about any of them is ended, so that it can't be approved once the kill is
// cleared. It sells nothing.
//
// It is KillEach, with all the outcomes at the end. An error leaves the kill
// standing and unfinished, unless it couldn't be recorded, and the caller cancels
// every outcome's orders whatever the error.
func (l *BudgetLedger) Kill(ctx context.Context, k *fiefsapp.SignedKill) (map[fiefs.ID]Outcome, error) {
	out := map[fiefs.ID]Outcome{}
	err := l.KillEach(ctx, k, func(fief fiefs.ID, o Outcome) { out[fief] = o })
	return out, err
}

// KillEach is Kill, telling each fief's outcome as soon as the fief is done (Told).
//
// The kill is recorded first, in a transaction of its own that waits for no other
// but for its audit entry's place in the queue. From its commit it stands until ClearKill: every change that
// gives authority, an intent taken or routed among them, reads it itself, whatever
// the fief's state still says, and is refused. Every kill is recorded, also of a
// scope that is killed already.
//
// Then it waits for the changes that read the kills before that, a short while
// (fiefsapp.Kills), and stops each fief in a transaction of its own, waiting for no
// lock for long. So one fief that is stuck, or a change of any other, holds up none.
// What it couldn't do it returns as an error: the kill then stays unfinished, which
// is stored, and ResumeKills goes on with it, in any replica. It ends when no fief
// in the scope is active or approved and none can become so.
//
// Only the owner kills, and signs it with their passkey (D-275): without that signature it fails
// with fiefsapp.ErrKillUnsigned, and nothing is recorded or stopped. The caller has verified it.
// The signature is stored with the kill, and the audit entry names the session it was signed in.
// A signature kills once: given again, it goes on with the kill it is stored with, and does
// nothing once that is cleared.
//
// The end of ctx stops none of it. Call it outside any transaction: in one, the
// kill would stand only once that commits. A scope of an agent and a sleeve at once
// fails with fiefsapp.ErrInvalidScope. A kill that can't be recorded still stops the
// fiefs it finds, but doesn't stand: it fails with fiefsapp.ErrKillUnrecorded, and has
// to be repeated.
//
// One process works on a scope once at a time. A kill of a scope that is being worked
// on is recorded at once all the same, then shares the next time with every other one
// that waits for it, and is told all its fiefs.
func (l *BudgetLedger) KillEach(ctx context.Context, k *fiefsapp.SignedKill, tell Told) error {
	if err := k.Check(); err != nil {
		return fmt.Errorf("killing: %w", err)
	}
	ctx = context.WithoutCancel(ctx)
	told := newTelling(tell)
	defer told.wait()
	unrecorded := l.recordKill(ctx, k)
	err := l.finishKill(ctx, k.Scope, unrecorded == nil, told)
	switch {
	case unrecorded != nil && err != nil:
		// That it doesn't stand is what the caller has to act on.
		return fmt.Errorf("killing: %w (and stopping the fiefs: %s)", unrecorded, err.Error())
	case unrecorded != nil:
		return fmt.Errorf("killing: %w", unrecorded)
	case err != nil:
		return fmt.Errorf("killing: %w", err)
	}
	return nil
}

// ResumeKills goes on with every kill that stands and isn't finished, as KillEach
// does after recording one, and tells each fief's outcome, whose orders the caller
// cancels. It is safe to repeat and to run in several replicas at once. Whatever
// runs the gateway calls it at its start and every few seconds, until it returns no
// error. A fief whose rows can't be read is stopped too, so only a lock that is held
// or a database or an outbox that fails keeps a kill unfinished.
func (l *BudgetLedger) ResumeKills(ctx context.Context, tell Told) error {
	kills, err := l.standing(ctx)
	if err != nil {
		return fmt.Errorf("resuming the kills: %w", err)
	}
	var (
		scopes []fiefsapp.Scope
		failed []error
		told   = newTelling(tell)
	)
	defer told.wait()
	for i := range kills {
		if k := &kills[i]; !k.Finished && !slices.Contains(scopes, k.Scope) {
			scopes = append(scopes, k.Scope)
			failed = append(failed, l.finishKill(context.WithoutCancel(ctx), k.Scope, true, told))
		}
	}
	if err := errors.Join(failed...); err != nil {
		return fmt.Errorf("resuming the kills: %w", err)
	}
	return nil
}

// ClearKill ends the kill of the scope that the owner saw, on their approval by,
// with those of that scope that stood when it was recorded, and no other: a fief under two scopes' stays
// killed until both are cleared, and a kill that began since keeps standing and
// fails this with fiefsapp.ErrKillChanged. seen is the newest one the owner was
// shown (fiefsapp.Fiefs.Kills).
//
// It activates no fief: each stays suspended until the owner approves it again
// (Reapprove), which is another approval. It fails with fiefsapp.ErrKillUnfinished
// until the kill is finished (ResumeKills). An approval is used once (D-276): the same
// clear on it again changes nothing, and fails with fiefsapp.ErrApprovalSpent while
// the scope is killed all the same, by a later kill or one the owner hadn't seen.
// Another clear on it fails with fiefsapp.ErrApprovalUsed.
func (l *BudgetLedger) ClearKill(ctx context.Context, scope fiefsapp.Scope, seen fiefsapp.KillID, by fiefs.Approval) error {
	if by == "" {
		return fmt.Errorf("clearing a kill: %w", fiefs.ErrApprovalNeeded)
	}
	if err := scope.Check(); err != nil {
		return fmt.Errorf("clearing a kill: %w", err)
	}
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		at, err := l.now(ctx)
		if err != nil {
			return err
		}
		changed, err := l.fiefs.ClearKill(ctx, &fiefsapp.KillClear{Scope: scope, Seen: seen, Approval: by, At: at})
		if err != nil || !changed {
			return err //nolint:wrapcheck // wrapped below
		}
		return l.publish(ctx, []fiefsapp.Event{{Kind: fiefsapp.KindKillCleared, Scope: scope, Kill: seen, Approval: by, At: at}})
	})
	if err != nil {
		return fmt.Errorf("clearing a kill: %w", err)
	}
	return nil
}

// within runs one bounded transaction of a kill, waiting for a lock for wait.
func (l *BudgetLedger) within(ctx context.Context, wait time.Duration, fn func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, killStep)
	defer cancel()
	return l.fiefs.InTxWithin(ctx, wait, killStatement, fn) //nolint:wrapcheck // the caller says what failed
}

// recordKill records the kill in its own transaction, with the event its audit entry is
// made of (D-250): no kill stands without its entry. One whose entry can't be queued isn't
// recorded, and is stopped and told as one the database can't store. What may fail or wait,
// such as telling others of it (tellKills), isn't in it.
//
// One whose signature is stored already was recorded by a try that didn't learn of it, with its
// entry.
func (l *BudgetLedger) recordKill(ctx context.Context, k *fiefsapp.SignedKill) error {
	ctx, cancel := context.WithTimeout(ctx, killStep)
	defer cancel()
	err := l.fiefs.InTxToRecord(ctx, barrierWait, killStatement, func(ctx context.Context) error {
		id, first, err := l.fiefs.RecordKill(ctx, k)
		if err != nil || !first {
			return err //nolint:wrapcheck // wrapped below
		}
		at, err := l.now(ctx)
		if err != nil {
			return err
		}
		return l.publish(ctx, []fiefsapp.Event{{Kind: fiefsapp.KindKillRecorded, Scope: k.Scope, Kill: id, Session: k.Signature.Session, At: at}})
	})
	if err != nil {
		return fmt.Errorf("%w: %w", fiefsapp.ErrKillUnrecorded, err)
	}
	return nil
}

// standing lists the kills not cleared, in a bounded transaction.
func (l *BudgetLedger) standing(ctx context.Context) ([]fiefsapp.StandingKill, error) {
	var out []fiefsapp.StandingKill
	err := l.within(ctx, barrierWait, func(ctx context.Context) error {
		var err error
		out, err = l.fiefs.StandingKills(ctx)
		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return nil, fmt.Errorf("listing the kills: %w", err)
	}
	return out, nil
}

// finishKill does all that recording a kill of the scope leaves to do, with whoever
// else in this process asks for the scope (killRuns).
func (l *BudgetLedger) finishKill(ctx context.Context, scope fiefsapp.Scope, recorded bool, told *telling) error {
	return l.runs.join(scope, recorded, told, func(run *killRun) error { return l.finishScope(ctx, scope, run) })
}

// finishScope does all that recording the kills of the scope leaves to do, and records
// that the scope's kills are finished if all of it went well. Only the kills listed
// before the barrier are: a later one has a barrier of its own to pass. A run for
// kills that were all recorded stops nothing once they are cleared.
func (l *BudgetLedger) finishScope(ctx context.Context, scope fiefsapp.Scope, run *killRun) error {
	ids, untold := l.tellKills(ctx, scope)
	unpassed := l.within(ctx, barrierWait, func(ctx context.Context) error { return l.fiefs.PassBarrier(ctx, scope) })
	missed := l.stopScope(ctx, scope, run)
	if failed := errors.Join(untold, unpassed, missed); failed != nil || len(ids) == 0 {
		return failed
	}
	err := l.within(ctx, barrierWait, func(ctx context.Context) error {
		if cleared := l.checkStands(ctx, scope); cleared != nil {
			return cleared
		}
		return l.fiefs.FinishKills(ctx, scope, ids)
	})
	if err != nil && !errors.Is(err, errCleared) {
		return fmt.Errorf("finishing the kill: %w", err)
	}
	return nil
}

// tellKills returns the kills of the scope that aren't finished, each told, and an
// error for those that couldn't be.
func (l *BudgetLedger) tellKills(ctx context.Context, scope fiefsapp.Scope) ([]fiefsapp.KillID, error) {
	all, err := l.standing(ctx)
	failed := []error{err}
	var ids []fiefsapp.KillID
	for i := range all {
		k := &all[i]
		if k.Scope != scope || k.Finished {
			continue
		}
		ids = append(ids, k.ID)
		if !k.Told {
			failed = append(failed, l.tellKill(ctx, k))
		}
	}
	return ids, errors.Join(failed...)
}

// tellKill puts the kill's event in the outbox, once.
func (l *BudgetLedger) tellKill(ctx context.Context, k *fiefsapp.StandingKill) error {
	err := l.within(ctx, barrierWait, func(ctx context.Context) error {
		if first, err := l.fiefs.TellKill(ctx, k.ID); err != nil || !first {
			return err //nolint:wrapcheck // wrapped below
		}
		return l.publish(ctx, []fiefsapp.Event{{Kind: fiefsapp.KindKillStands, Scope: k.Scope, Kill: k.ID, At: k.At}})
	})
	if err != nil {
		return fmt.Errorf("telling the kill: %w", err)
	}
	return nil
}

// stopScope stops every fief in scope that has something to stop, and tells each.
// Those it can't lock at once are tried again after the others.
func (l *BudgetLedger) stopScope(ctx context.Context, scope fiefsapp.Scope, run *killRun) error {
	var ids []fiefs.ID
	err := l.within(ctx, barrierWait, func(ctx context.Context) error {
		var err error
		ids, err = l.fiefs.InScope(ctx, scope)
		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return fmt.Errorf("listing the fiefs to stop: %w", err)
	}
	var stands func(context.Context) error
	if run.recorded {
		stands = func(ctx context.Context) error { return l.checkStands(ctx, scope) }
	}
	var failed []error
	for _, wait := range fiefWaits() {
		if ids, failed = l.stopEach(ctx, ids, wait, stands, run.told); len(ids) == 0 {
			break
		}
	}
	return errors.Join(errors.Join(failed...), l.voidProposed(ctx, scope, stands))
}

// voidProposed ends what waits for the owner about the fiefs in scope that are only
// proposed: they have no authority to take, but the approval of one would give it some
// once the kill is cleared. It ends once the kill was cleared. Asking for such an approval
// reads the kills first, so past the barrier none is asked for any more.
func (l *BudgetLedger) voidProposed(ctx context.Context, scope fiefsapp.Scope, stands func(context.Context) error) error {
	var ids []fiefs.ID
	err := l.within(ctx, barrierWait, func(ctx context.Context) error {
		var err error
		ids, err = l.fiefs.Proposed(ctx, scope)
		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return fmt.Errorf("listing the proposed fiefs: %w", err)
	}
	var failed []error
	for _, id := range ids {
		err := l.within(ctx, barrierWait, func(ctx context.Context) error {
			if err := l.requests.VoidRequests(ctx, id); err != nil || stands == nil {
				return err //nolint:wrapcheck // wrapped below
			}
			// Last, so that a request made since the kill was cleared is left alone.
			return stands(ctx)
		})
		if errors.Is(err, errCleared) {
			return nil
		}
		if err != nil {
			failed = append(failed, fmt.Errorf("ending what waits about fief %s: %w", id, err))
		}
	}
	return errors.Join(failed...)
}

// stopEach stops the fiefs, waiting for each no longer than wait, and returns those
// it couldn't stop, with why. It ends once the kill was cleared.
func (l *BudgetLedger) stopEach(
	ctx context.Context, ids []fiefs.ID, wait time.Duration, stands func(context.Context) error, told []*telling,
) ([]fiefs.ID, []error) {
	var (
		left   []fiefs.ID
		failed []error
	)
	for _, id := range ids {
		out, err := l.stopOne(ctx, id, wait, stands)
		if errors.Is(err, errCleared) {
			return nil, nil
		}
		if err != nil {
			left, failed = append(left, id), append(failed, fmt.Errorf("killing fief %s: %w", id, err))
		}
		for _, t := range told {
			t.add(id, &out)
		}
	}
	return left, failed
}

// errCleared reports that another replica finished the kill and the owner cleared
// it meanwhile.
var errCleared = errors.New("the kill was cleared")

// checkStands fails with errCleared once no kill of the scope stands.
func (l *BudgetLedger) checkStands(ctx context.Context, scope fiefsapp.Scope) error {
	kills, err := l.fiefs.StandingKills(ctx)
	if err != nil {
		return fmt.Errorf("reading the kills: %w", err)
	}
	if !slices.ContainsFunc(kills, func(k fiefsapp.StandingKill) bool { return k.Scope == scope }) {
		return errCleared
	}
	return nil
}

// stopOne stops one fief for a kill in its own transaction, unless stands, asked
// once the fief is stopped and held, fails: a fief approved again after the kill was
// cleared stays active. One it can't stop has an outcome with no Fief, and its
// orders all the same, read apart from the fief: the kill stands by then, so its
// agent gets no other. What waits for the owner about the fief is ended with it, last,
// as every change that uses an approval takes the fief first.
func (l *BudgetLedger) stopOne(ctx context.Context, fief fiefs.ID, wait time.Duration, stands func(context.Context) error) (Outcome, error) {
	var out Outcome
	err := l.within(ctx, wait, func(ctx context.Context) error {
		var err error
		out, err = l.stop(ctx, fief, fiefs.SuspensionKill, func(_ context.Context, s *step) error { return s.kill() })
		if err == nil && stands != nil {
			err = stands(ctx)
		}
		if err != nil {
			return err
		}
		return l.requests.VoidRequests(ctx, fief)
	})
	if err == nil || errors.Is(err, errCleared) {
		return out, err
	}
	out = Outcome{OpenOrders: OpenOrders{NotListed: []OpenOrder{{}}}}
	unlisted := l.within(ctx, wait, func(ctx context.Context) error {
		out.OpenOrders = l.openOrders(ctx, fief)
		return nil
	})
	return out, errors.Join(err, unlisted)
}

// kill does to the fief what a kill does: it suspends an active one, whose agent's
// intents not yet routed halt then releases, and voids the approval of one not yet
// active. Any other has no authority left to take.
func (s *step) kill() error {
	if s.was.Fief.State != fiefs.StateApproved {
		return s.suspend(fiefs.SuspensionKill)
	}
	next, err := s.was.Fief.VoidApproval(fiefs.VoidingKill)
	if err != nil {
		return fmt.Errorf("the fief: %w", err)
	}
	s.next, s.event, s.voiding = next, fiefsapp.KindFiefVoidApproval, fiefs.VoidingKill
	return nil
}
