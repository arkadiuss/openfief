package app

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/arkadiuss/openfief/internal/identity"
)

// signatureRefused returns err, after entering the signature it refuses in the
// audit log, as approvalRefused does for an approval: a failed write is joined to
// the refusal. Only the owner's session gets here, and only with a ceremony it
// began, which is over now, so there is at most one entry for each begun.
func (a *Auth) signatureRefused(ctx context.Context, s *identity.Session, action identity.AuditAction, refs []identity.Ref, err error) error {
	if auditErr := a.enterRefused(ctx, ownerActor(s), action, refs); auditErr != nil {
		return fmt.Errorf("%w (the refusal could not be audited: %w)", err, auditErr)
	}
	return err
}

// killRefused returns err at once and enters the refusal afterwards, so that a
// kill's answer never waits for the audit log (D-275). A failed write is told to
// what WithUnaudited gave.
func (a *Auth) killRefused(ctx context.Context, s *identity.Session, scope *identity.KillScope, err error) error {
	actor, refs := ownerActor(s), scope.SignedRefs()
	a.later.run(func() {
		if auditErr := a.enterRefused(ctx, actor, identity.ActionKillSigned, refs); auditErr != nil && a.unaudited != nil {
			a.unaudited(auditErr)
		}
	})
	return err
}

// signersOf is signers for a signature being handed in: that the owner has no
// passkey here any more refuses it, which refused is told.
func (a *Auth) signersOf(ctx context.Context, o identity.Origin, refused func(error) error) (identity.Person, []identity.Passkey, error) {
	person, keys, err := a.signers(ctx, o)
	if errors.Is(err, ErrNoPasskeyHere) {
		err = refused(err)
	}
	return person, keys, err
}

// enterRefused enters a refused signature, also when the caller gave up, and
// waits no longer than ownerPatience.
func (a *Auth) enterRefused(ctx context.Context, actor identity.Actor, action identity.AuditAction, refs []identity.Ref) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), ownerPatience)
	defer cancel()
	return a.briefly(ctx, func(ctx context.Context) error {
		return a.record(ctx, actor, action, identity.OutcomeRefused, refs...)
	})
}

// WithUnaudited has failed called with why the entry of a refused kill couldn't
// be written, which its caller no longer hears.
func WithUnaudited(failed func(error)) AuthOption {
	return func(a *Auth) { a.unaudited = failed }
}

// DrainAudit waits for the entries still being written after their answers, or
// until ctx ends. Later ones are written before their answers. A process calls it
// as it stops, once it takes no more calls.
func (a *Auth) DrainAudit(ctx context.Context) error {
	select {
	case <-a.later.close():
		return nil
	case <-ctx.Done():
		return fmt.Errorf("waiting for audit entries: %w", ctx.Err())
	}
}

// afterAnswers runs what is left to do once a call has its answer, and lets a
// process wait for it.
type afterAnswers struct {
	mu      sync.Mutex
	closed  bool
	running sync.WaitGroup
}

// run runs fn in the background, or here once close was called.
func (l *afterAnswers) run(fn func()) {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		fn()
		return
	}
	l.running.Add(1)
	l.mu.Unlock()
	go func() {
		defer l.running.Done()
		fn()
	}()
}

// close returns a channel that closes once everything run in the background is
// done.
func (l *afterAnswers) close() <-chan struct{} {
	l.mu.Lock()
	l.closed = true
	l.mu.Unlock()
	done := make(chan struct{})
	go func() {
		l.running.Wait()
		close(done)
	}()
	return done
}
