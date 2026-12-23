package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

const (
	// DefaultEnderTimeout is how long an ApprovalEnder may take, unless its
	// kind's rules say otherwise, and maxEnderTimeout the most they may say: less
	// than the pause before the next try, so no other try starts meanwhile.
	DefaultEnderTimeout = 10 * time.Second
	maxEnderTimeout     = 30 * time.Second
	// enderGrace is how long an ApprovalEnder whose time is up has to return.
	enderGrace = time.Second
	// ownerPatience is how long the owner's call waits for the contexts to let go
	// of what it ended. What is left is the job's (Approvals.SettleEnds).
	ownerPatience = 5 * time.Second
	// owedPage is how many owed ends SettleEnds reads at a time.
	owedPage = 100
)

// Errors of an ApprovalEnder that didn't return as it should.
var (
	// ErrEnderPanicked reports an ApprovalEnder that panicked.
	ErrEnderPanicked = errors.New("the context that asked panicked as it let go")
	// ErrEnderTimeout reports an ApprovalEnder that did not return in its time.
	ErrEnderTimeout = errors.New("the context that asked did not let go in time")
)

// FailedEnd is an owed end that a try left owed, and why.
type FailedEnd struct {
	identity.OwedEnd

	Err error
}

// ends has the contexts that asked let go of what they hold for approvals that
// ended, apart from the transactions that ended them.
type ends struct {
	store ApprovalStore
	kinds ApprovalKinds
	now   func() time.Time
}

// claim counts one more try of owed and sets the next, and reports whether this
// try is the caller's: not when another one was first.
//
// It commits before the context is asked (letGo). So of two replicas one asks,
// and a core that stops halfway doesn't try again at once.
func (e *ends) claim(ctx context.Context, owed *identity.OwedEnd) (bool, error) {
	won, err := e.store.ClaimEnd(ctx, owed, e.now().UTC().Add(owed.Pause()))
	if err != nil {
		return false, fmt.Errorf("claiming the end of approval %s: %w", owed.ID, err)
	}
	return won, nil
}

// letGo has the context that asked for the ended approval id let go, and notes
// that it did, in one transaction, or a savepoint of the one ctx carries. When
// something else noted it first, what the context did here is rolled back: it
// counts once.
func (e *ends) letGo(ctx context.Context, id identity.ApprovalID) error {
	err := within(ctx, e.store, func(ctx context.Context) error {
		ended, err := e.store.Approval(ctx, id)
		if err != nil {
			return fmt.Errorf("reading approval %s: %w", id, err)
		}
		if err := e.kinds.ended(ctx, &ended); err != nil {
			return err
		}
		if err := e.store.SettleEnd(ctx, id); err != nil {
			return fmt.Errorf("noting that approval %s was let go: %w", id, err)
		}
		return nil
	})
	if errors.Is(err, ErrEndSettled) {
		return nil
	}
	return err
}

// oweEnd notes in the transaction ctx carries that the context that asked for
// next, which ended at now, is still to let go of what it holds for it.
func oweEnd(ctx context.Context, store ApprovalEnds, kinds ApprovalKinds, next *identity.Approval, now time.Time) error {
	if !kinds.owes(next.Request.Item.Kind) {
		return nil
	}
	if err := store.OweEnd(ctx, next.Request.ID, now); err != nil {
		return fmt.Errorf("noting the owed end of approval %s: %w", next.Request.ID, err)
	}
	return nil
}

// letGoSoon has the contexts let go of ids, which the owner's call just ended
// and committed, so what they hold isn't held until the job's next run. A
// failure is no failure of that call: the end stands and stays owed, and the
// job, which tries again, reports it.
func (a *Auth) letGoSoon(ctx context.Context, ids ...identity.ApprovalID) {
	ctx, cancel := context.WithTimeout(ctx, ownerPatience)
	defer cancel()
	e := ends{store: a.store, kinds: a.kinds, now: a.now}
	for _, id := range ids {
		won, err := e.claim(ctx, &identity.OwedEnd{ID: id})
		if err != nil || (won && e.letGo(ctx, id) != nil && ctx.Err() != nil) {
			return // no time or no database left for the others
		}
	}
}

// SettleEnds has the contexts that asked let go of what they still hold for
// approvals that ended, for each whose next try has come, and returns those that
// failed, which stay owed. The ends tried least come first, and each try has a
// limit and a pause after it, so ends whose context always fails or hangs don't
// keep the others waiting. Several replicas may run it at once.
func (a *Approvals) SettleEnds(ctx context.Context) ([]FailedEnd, error) {
	var (
		e      = ends{store: a.store, kinds: a.kinds, now: a.now}
		now    = a.now().UTC()
		failed []FailedEnd
	)
	for {
		due, err := a.store.OwedEnds(ctx, now, owedPage)
		if err != nil {
			return failed, fmt.Errorf("listing the owed ends of approvals: %w", err)
		}
		if len(due) == 0 {
			return failed, nil
		}
		// Every one of them is claimed, here or elsewhere, until after now.
		left, err := e.tryAll(ctx, due)
		failed = append(failed, left...)
		if err != nil {
			return failed, err
		}
	}
}

// tryAll claims each of owed and has its context let go, and returns those that
// failed. It passes over one that another try claimed.
func (e *ends) tryAll(ctx context.Context, owed []identity.OwedEnd) ([]FailedEnd, error) {
	var failed []FailedEnd
	for i := range owed {
		won, err := e.claim(ctx, &owed[i])
		if err != nil {
			return failed, err
		}
		if !won {
			continue
		}
		if why := e.letGo(ctx, owed[i].ID); why != nil {
			failed = append(failed, FailedEnd{OwedEnd: owed[i], Err: why})
		}
	}
	return failed, nil
}

// settleSubject has the context that asked let go of what it still holds for
// ended approvals of item's kind and subject, in the transaction ctx carries. A
// new request comes only after it, so letting go of an old one never meets what
// is held for the new one.
func (a *Approvals) settleSubject(ctx context.Context, item *identity.ApprovalItem) error {
	owed, err := a.store.OwedEndsOf(ctx, item.Kind, item.Subject)
	if err != nil {
		return fmt.Errorf("looking for owed ends: %w", err)
	}
	e := ends{store: a.store, kinds: a.kinds, now: a.now}
	for _, id := range owed {
		if err := e.letGo(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// askEnder has ender let go for ended within limit. It runs apart, so one that
// panics or never returns ends neither the core nor the caller's wait; what it
// did is then the caller's to roll back.
func askEnder(ctx context.Context, ender ApprovalEnder, next *identity.Approval, limit time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	ended, done := *next, make(chan error, 1) // its own copy, which it may keep
	go func() {
		err := ErrEnderPanicked
		defer func() {
			if recover() != nil { // what it says may quote a record (GR-12)
				err = ErrEnderPanicked
			}
			done <- err
		}()
		err = ender.ApprovalEnded(ctx, &ended)
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	// One that heeds its context is about to return, and may still be using the
	// transaction.
	select {
	case err := <-done:
		return err
	case <-time.After(enderGrace):
		return ErrEnderTimeout
	}
}
