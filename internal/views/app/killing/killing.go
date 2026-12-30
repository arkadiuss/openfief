// Package killing holds the use cases of the owner's kills (docs/DESIGN.md D-245,
// D-275): what a kill would stop, killing with the owner's passkey, and the kills
// that stand. All of it is the owner's alone.
//
// The views context imports neither the fiefs context, nor execution, nor
// identity. What they do comes through Core, which cmd/core implements.
package killing

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/views"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// Errors of the use cases, besides views.ErrInvalidKillScope.
var (
	// ErrNoSession reports a session token that is missing, unknown, expired or
	// revoked.
	ErrNoSession error = &kernel.RefusalError{
		Text:   "no valid session",
		Public: kernel.TextNoSession,
	}
	// ErrNotOwner reports a valid session without owner scope, or an origin the core
	// doesn't serve the owner on.
	ErrNotOwner error = &kernel.RefusalError{
		Text:   "only the owner may kill agents",
		Public: kernel.TextNotOwner,
	}
	// ErrNoPasskey reports an owner without a passkey on the origin's host.
	ErrNoPasskey error = &kernel.RefusalError{
		Text:   "no passkey on this host",
		Public: "You have no passkey on this host, so nothing was killed or cleared. Open OpenFief where you have one.",
	}
	// ErrNotSigned reports a signature that isn't one of the kill by a passkey the
	// owner has now. Nothing was stopped.
	ErrNotSigned error = &kernel.RefusalError{
		Text:   "the passkey did not confirm the kill",
		Public: "Your passkey didn't confirm this, so nothing was done. Start again.",
	}
	// ErrCeremonyOver reports a ceremony that is used, expired or another session's.
	// Nothing was stopped.
	ErrCeremonyOver error = &kernel.RefusalError{
		Text:   "the kill was begun too long ago, or used already",
		Public: "This was started too long ago or used already, so nothing was done. Start again.",
	}
	// ErrChanged reports a kill to clear that isn't the newest standing in its scope.
	ErrChanged error = &kernel.RefusalError{
		Text:   "not the kill that stands now",
		Public: "The kill has changed since you opened the page, so nothing was done. Reload the page.",
	}
	// ErrUnfinished reports a kill to clear that hasn't stopped every fief.
	ErrUnfinished error = &kernel.RefusalError{
		Text:   "the kill isn't finished",
		Public: "The kill isn't finished yet, so it can't be cleared. Wait until its orders are done.",
	}
	// ErrClearingNotServed reports a core that serves no approval that clears a kill.
	ErrClearingNotServed error = &kernel.RefusalError{
		Text:   "this core can't clear a kill",
		Public: "This core can't clear a kill, so it still stands.",
	}
)

// Caller is who asks: the session's token and the origin it came from.
type Caller struct {
	Origin, SessionToken string
}

// Ceremony is a kill that waits for the owner's signature: the options for the
// browser, and what names it in Kill.
type Ceremony struct {
	ID        string
	Options   []byte
	ExpiresAt time.Time
}

// Owners checks that a session is the owner's (D-66, D-79); the identity context
// answers it in cmd/core, with errors wrapping ErrNoSession or ErrNotOwner.
type Owners interface {
	CheckOwner(ctx context.Context, origin, sessionToken string) error
}

// Core is what the other contexts do for a kill.
type Core interface {
	// Standing returns the kills that stand, the oldest first.
	Standing(ctx context.Context) ([]views.StandingKill, error)
	// ClearingServed says whether AskClear works.
	ClearingServed() bool
	// Preview returns what a kill of the scope would stop now.
	Preview(ctx context.Context, scope views.KillScope) (views.KillPreview, error)
	// Begin asks for the owner's signature of a kill of the scope. It checks the
	// session itself, and fails with ErrNoPasskey when there is none to sign with.
	Begin(ctx context.Context, by Caller, scope views.KillScope) (Ceremony, error)
	// Kill verifies the signature and kills what it is of. It checks the session itself.
	// With an error (ErrNotSigned, ErrCeremonyOver, ErrNoPasskey or one of the session)
	// nothing was stopped; whatever else fails is the result's outcome.
	Kill(ctx context.Context, by Caller, ceremony string, credential []byte) (views.KillResult, error)
	// AskClear puts clearing the kill seen of the scope before the owner and returns the
	// request's ID. It checks the session itself.
	AskClear(ctx context.Context, by Caller, scope views.KillScope, seen int64) (string, error)
}

// Kills are the use cases.
type Kills struct {
	owners Owners
	core   Core
}

// New returns the use cases over their ports.
func New(owners Owners, core Core) *Kills { return &Kills{owners: owners, core: core} }

// Standing returns the kills that stand, the oldest first, and whether the owner
// can ask to clear one.
func (k *Kills) Standing(ctx context.Context, by Caller) ([]views.StandingKill, bool, error) {
	if err := k.checkOwner(ctx, by); err != nil {
		return nil, false, err
	}
	got, err := k.core.Standing(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("listing the kills: %w", err)
	}
	return got, k.core.ClearingServed(), nil
}

// Preview returns what a kill of the scope would stop now.
func (k *Kills) Preview(ctx context.Context, by Caller, scope views.KillScope) (views.KillPreview, error) {
	if err := k.checkOwner(ctx, by); err != nil {
		return views.KillPreview{}, err
	}
	if err := scope.Validate(); err != nil {
		return views.KillPreview{}, fmt.Errorf("previewing a kill: %w", err)
	}
	got, err := k.core.Preview(ctx, scope)
	if err != nil {
		return views.KillPreview{}, fmt.Errorf("previewing a kill: %w", err)
	}
	return got, nil
}

// Begin asks for the owner's signature of a kill of the scope.
func (k *Kills) Begin(ctx context.Context, by Caller, scope views.KillScope) (Ceremony, error) {
	if err := k.checkOwner(ctx, by); err != nil {
		return Ceremony{}, err
	}
	if err := scope.Validate(); err != nil {
		return Ceremony{}, fmt.Errorf("beginning a kill: %w", err)
	}
	got, err := k.core.Begin(ctx, by, scope)
	if err != nil {
		return Ceremony{}, fmt.Errorf("beginning a kill: %w", err)
	}
	return got, nil
}

// Kill kills what the credential, the owner's signature, is of. The caller hanging up
// doesn't stop it: every wait in it has its own end.
func (k *Kills) Kill(ctx context.Context, by Caller, ceremony string, credential []byte) (views.KillResult, error) {
	got, err := k.core.Kill(context.WithoutCancel(ctx), by, ceremony, credential)
	if err != nil {
		return views.KillResult{}, fmt.Errorf("killing: %w", err)
	}
	return got, nil
}

// AskClear asks for the approval that clears the kill seen of the scope.
func (k *Kills) AskClear(ctx context.Context, by Caller, scope views.KillScope, seen int64) (string, error) {
	if err := k.checkOwner(ctx, by); err != nil {
		return "", err
	}
	if err := scope.Validate(); err != nil {
		return "", fmt.Errorf("asking to clear a kill: %w", err)
	}
	if !k.core.ClearingServed() {
		return "", ErrClearingNotServed
	}
	id, err := k.core.AskClear(ctx, by, scope, seen)
	if err != nil {
		return "", fmt.Errorf("asking to clear a kill: %w", err)
	}
	return id, nil
}

func (k *Kills) checkOwner(ctx context.Context, by Caller) error {
	if err := k.owners.CheckOwner(ctx, by.Origin, by.SessionToken); err != nil {
		return fmt.Errorf("checking the owner: %w", err)
	}
	return nil
}
