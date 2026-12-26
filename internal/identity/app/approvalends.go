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
	// ownerPatience is how long the owner's call waits for the contexts to let go
	// of what it ended, of which the rest is the job's (Approvals.SettleEnds), and
	// how long a sign-in, or a wait for a context, may keep the owner (Auth.briefly).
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
	calls *Callbacks
}

// claim counts one more try of owed and sets the next, and reports whether this
// try is the caller's: not when another one was first.
//
// It commits before the context is asked (letGoApart). So of two replicas one asks,
// and a core that stops halfway doesn't try again at once.
func (e *ends) claim(ctx context.Context, owed *identity.OwedEnd) (bool, error) {
	won, err := e.store.ClaimEnd(ctx, owed, e.now().UTC().Add(owed.Pause()))
	if err != nil {
		return false, fmt.Errorf("claiming the end of approval %s: %w", owed.ID, err)
	}
	return won, nil
}

// letGoApart has the context that asked for the ended approval id let go, in a
// transaction of its own, and waits for it no longer than it may take.
//
// A goroutine owns that transaction from its start to its end, so when the wait
// is over nothing else touches it: an ApprovalEnder that ignores its limit is
// left alone with it, and when it returns after all, what it did is rolled back.
// Until then the database ends the transaction, and gives back what it locked,
// and the ApprovalEnder counts as hung (Callbacks).
func (e *ends) letGoApart(ctx context.Context, id identity.ApprovalID) error {
	ended, err := e.store.Approval(ctx, id)
	if err != nil {
		return fmt.Errorf("reading approval %s: %w", id, err)
	}
	kind := ended.Request.Item.Kind
	limit := e.kinds.enderTimeout(kind)
	try, ok := e.calls.start(ctx, id, kind, limit)
	if !ok {
		return fmt.Errorf("%w: earlier calls haven't returned", ErrEnderTimeout)
	}
	go func() {
		err := ErrEnderPanicked
		defer func() {
			if recover() != nil { // what it says may quote a record (GR-12)
				err = ErrEnderPanicked
			}
			e.calls.returned(try)
			try.done <- err
		}()
		err = within(ctx, e.store, func(ctx context.Context) error {
			if limitErr := e.store.LimitTransaction(ctx, limit+tryGrace); limitErr != nil {
				return fmt.Errorf("limiting the transaction: %w", limitErr)
			}
			return e.letGo(ctx, &ended)
		})
	}()
	if ok, err := e.calls.await(ctx, try, limit); ok {
		return err
	}
	return ErrEnderTimeout
}

// letGo has the context that asked for ended let go, and notes that it did, in
// one transaction, or a savepoint of the one ctx carries. When something else
// noted it first, what the context did here is rolled back: it counts once.
func (e *ends) letGo(ctx context.Context, ended *identity.Approval) error {
	id := ended.Request.ID
	err := within(ctx, e.store, func(ctx context.Context) error {
		if err := e.kinds.ended(ctx, ended); err != nil {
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

// oweVoids notes in the transaction ctx carries, which removes the passkey credentialID,
// which used approvals it signed the contexts that asked are still to take back as far as
// nothing acted on them (ApprovalRules.Voider), and returns those.
func (a *Auth) oweVoids(ctx context.Context, credentialID []byte) ([]identity.ApprovalID, error) {
	used, err := a.store.UsedApprovals(ctx, credentialID)
	if err != nil {
		return nil, fmt.Errorf("listing the used approvals of a passkey: %w", err)
	}
	return a.oweVoidsOf(ctx, used)
}

// endRound ends the round of approvals and every open request in the transaction ctx carries,
// and is oweVoids for the used approvals of that round, whichever passkey signed them. Those of
// an earlier round were taken back as that ended.
func (a *Auth) endRound(ctx context.Context) ([]identity.ApprovalID, error) {
	if err := a.store.EndApprovalRound(ctx); err != nil {
		return nil, fmt.Errorf("taking every approval back: %w", err)
	}
	used, err := a.store.UsedInEndedRound(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the used approvals: %w", err)
	}
	return a.oweVoidsOf(ctx, used)
}

// oweVoidsOf is oweVoids for the approvals used.
func (a *Auth) oweVoidsOf(ctx context.Context, used []identity.ApprovalSummary) ([]identity.ApprovalID, error) {
	var owed []identity.ApprovalID
	acted := a.actedOn(ctx, used)
	for i := range used {
		if !a.kinds.voids(used[i].Kind) || acted(&used[i]) {
			continue
		}
		if err := a.store.OweEnd(ctx, used[i].ID, a.now().UTC()); err != nil {
			return nil, fmt.Errorf("noting the owed voiding of approval %s: %w", used[i].ID, err)
		}
		owed = append(owed, used[i].ID)
	}
	return owed, nil
}

// actedOn returns which of used the contexts say were acted on already, as far as the kind
// says it (ApprovalRules.Unacted), asking each kind once. The passkey is gone from the
// transaction ctx carries by then, so nothing is acted on any more that isn't already. A
// context that can't tell keeps no passkey from being removed: none of its kind counts as
// acted on then.
func (a *Auth) actedOn(ctx context.Context, used []identity.ApprovalSummary) func(*identity.ApprovalSummary) bool {
	open := map[identity.ApprovalKind]map[identity.ApprovalID]bool{}
	for i := range used {
		kind := used[i].Kind
		unacted := a.kinds[kind].Unacted
		if _, asked := open[kind]; asked || unacted == nil {
			continue
		}
		open[kind] = nil
		var ids []identity.ApprovalID
		err := within(ctx, a.store, func(ctx context.Context) error {
			var err error
			ids, err = unacted(ctx)
			return err
		})
		if err != nil {
			continue
		}
		open[kind] = make(map[identity.ApprovalID]bool, len(ids))
		for _, id := range ids {
			open[kind][id] = true
		}
	}
	return func(s *identity.ApprovalSummary) bool { return open[s.Kind] != nil && !open[s.Kind][s.ID] }
}

// letGoSoon has the contexts let go of ids, which the owner's call just ended
// and committed, so what they hold isn't held until the job's next run. A
// failure is no failure of that call: the end stands and stays owed, and the
// job, which tries again, reports it.
func (a *Auth) letGoSoon(ctx context.Context, ids ...identity.ApprovalID) {
	ctx, cancel := context.WithTimeout(ctx, ownerPatience)
	defer cancel()
	e := ends{store: a.contexts, kinds: a.kinds, now: a.now, calls: a.callbacks}
	for _, id := range ids {
		won, err := e.claim(ctx, &identity.OwedEnd{ID: id})
		if err != nil || (won && e.letGoApart(ctx, id) != nil && ctx.Err() != nil) {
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
		e      = ends{store: a.store, kinds: a.kinds, now: a.now, calls: a.calls}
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
		if why := e.letGoApart(ctx, owed[i].ID); why != nil {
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
	e := ends{store: a.store, kinds: a.kinds, now: a.now, calls: a.calls}
	for _, id := range owed {
		ended, err := a.store.Approval(ctx, id)
		if err != nil {
			return fmt.Errorf("reading approval %s: %w", id, err)
		}
		if err := e.letGo(ctx, &ended); err != nil {
			return err
		}
	}
	return nil
}

// askEnder has ender let go for ended within limit, and fails when it panics or
// returns later than that, whatever it says then.
func askEnder(ctx context.Context, ender ApprovalEnder, ended *identity.Approval, limit time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	if err := callEnder(ctx, ender, ended); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ErrEnderTimeout
	}
	return nil
}

// callEnder calls ender with its own copy of approval, and reports a panic as
// ErrEnderPanicked.
func callEnder(ctx context.Context, ender ApprovalEnder, approval *identity.Approval) error {
	ended, err := *approval, ErrEnderPanicked
	func() {
		defer func() {
			if recover() != nil { // what it says may quote a record (GR-12)
				err = ErrEnderPanicked
			}
		}()
		err = ender.ApprovalEnded(ctx, &ended)
	}()
	if err != nil {
		return fmt.Errorf("letting go: %w", err)
	}
	return nil
}
