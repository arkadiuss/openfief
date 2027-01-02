// Package fiefchange holds the use cases of what the owner decides about their fiefs
// (docs/DESIGN.md D-239, D-250, D-265, D-270): proposing one, changing it, approving it again and
// ending it. All of it is the owner's alone.
//
// The views context imports neither the fiefs context, nor execution, nor identity. What they do
// comes through Core, which cmd/core implements.
package fiefchange

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views"
)

// Errors of the use cases.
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
		Text:   "only the owner may change a fief",
		Public: kernel.TextNotOwner,
	}
	// ErrNotServed reports a core that takes no change of a fief.
	ErrNotServed error = &kernel.RefusalError{
		Text:   "this core changes no fief",
		Public: "Trading is off in this OpenFief, so no fief can be changed.",
	}
	// ErrUnknownFief reports a fief that isn't there.
	ErrUnknownFief error = &kernel.RefusalError{
		Text:   "no such fief",
		Public: "There is no such fief, so nothing was changed. Go back to your fiefs.",
	}
	// ErrInvalid reports a value that a fief can't have. Nothing was changed.
	ErrInvalid error = &kernel.RefusalError{
		Text:   "a value that a fief can't have",
		Public: "Something in the form can't be right, so nothing was changed. Check each field.",
	}
	// ErrExists reports a new fief under an ID that is taken: it was proposed already.
	ErrExists error = &kernel.RefusalError{
		Text:   "the fief exists",
		Public: "This fief is proposed already, so nothing was changed. Look at its page.",
	}
	// ErrNoCalendar reports a schedule that can't be set because when the fief's market
	// closes isn't known.
	ErrNoCalendar error = &kernel.RefusalError{
		Text:   "the fief's trading calendar can't be read",
		Public: "OpenFief can't tell when this fief's market closes now, so nothing was changed. Try again later.",
	}
	// ErrNotEmpty reports a fief to close that holds something or has an order open.
	ErrNotEmpty error = &kernel.RefusalError{
		Text:   "the fief isn't empty",
		Public: "The fief still holds something, or one of its orders is still open, so it can't be closed.",
	}
	// ErrLooserWhileSuspended reports a change that would give the agent of a suspended
	// fief more.
	ErrLooserWhileSuspended error = &kernel.RefusalError{
		Text:   "a suspended fief is only made stricter",
		Public: "The fief is suspended, so it can only be made stricter here. For more, approve it again.",
	}
	// ErrAskedTooOften reports as many requests of a kind for one fief in the last hour as
	// there may be. Only time helps.
	ErrAskedTooOften error = &kernel.RefusalError{
		Text:   "too many requests for a fief within an hour",
		Public: "You asked for this too often within the last hour, so nothing was asked for now. Try again in an hour.",
	}
	// ErrTooManyWait reports as many requests of a kind that wait for the owner as may.
	ErrTooManyWait error = &kernel.RefusalError{
		Text:   "too many requests of a kind wait for the owner",
		Public: "Too many requests of this kind wait for you, so nothing was asked for now. Decide on some of them first.",
	}
	// ErrNoPasskey reports an owner without a passkey on the origin's host.
	ErrNoPasskey error = &kernel.RefusalError{
		Text:   "no passkey on this host",
		Public: "You have no passkey on this host, so nothing was revoked. Open OpenFief where you have one.",
	}
	// ErrNotSigned reports a signature that isn't one of the revocation by a passkey the
	// owner has now. Nothing was revoked.
	ErrNotSigned error = &kernel.RefusalError{
		Text:   "the passkey did not confirm the revocation",
		Public: "Your passkey didn't confirm this, so nothing was revoked. Start again.",
	}
	// ErrCeremonyOver reports a ceremony that is used, expired or another session's.
	// Nothing was revoked.
	ErrCeremonyOver error = &kernel.RefusalError{
		Text:   "the revocation was begun too long ago, or used already",
		Public: "This was started too long ago or used already, so nothing was revoked. Start again.",
	}
)

// RefusedError reports a change that a rule of the fiefs refused. Later says why the same change may
// pass later, and is empty when it can't. Both are words of closed sets and name no value.
type RefusedError struct{ Rule, Later string }

// Error names the rule.
func (e *RefusedError) Error() string {
	if e.Later != "" {
		return "the rule " + e.Rule + " can't be checked now: " + e.Later
	}
	return "refused by the rule " + e.Rule
}

// PublicText says that a rule refused it. A page has words of its own for each rule.
func (e *RefusedError) PublicText() kernel.PublicText {
	if e.Later != "" {
		return "OpenFief can't do this now, so nothing was changed. Try again later."
	}
	return "A rule of the fief doesn't allow this, so nothing was changed. Look at the fief as it is now."
}

// Caller is who asks: the session's token and the origin it came from.
type Caller struct {
	Origin, SessionToken string
}

// Ceremony is a revocation that waits for the owner's signature: the options for the browser, and what
// names it in Revoke.
type Ceremony struct {
	ID        string
	Options   []byte
	ExpiresAt time.Time
}

// Owners tells whose session it is (D-66, D-79); the identity context answers it in cmd/core, with
// errors wrapping ErrNoSession or ErrNotOwner.
type Owners interface {
	// OwnerSession returns the ID of the owner's session, which the audit log names (D-250).
	OwnerSession(ctx context.Context, origin, sessionToken string) (string, error)
}

// Core is what the other contexts do for a change. Each session is the ID of one of the owner's,
// checked already. An error is one of this package's, a *RefusedError, or a failure after which nobody
// can say whether the change was made.
type Core interface {
	// Served says whether the others work.
	Served() bool
	// ServesManual says whether a fief can get manual mode, in which the owner places the orders.
	ServesManual() bool
	Proposing
	Changing
	Ending
}

// Proposing is what makes a new fief.
type Proposing interface {
	Choices(ctx context.Context) (views.FiefChoices, error)
	// Propose stores the fief with the request for its approval, and returns the request's ID.
	Propose(ctx context.Context, session string, p *views.FiefProposal) (string, error)
	AskApproval(ctx context.Context, session, fief string, on *views.FiefConditions) (string, error)
	Reject(ctx context.Context, session, fief string) error
	TakeBack(ctx context.Context, session, fief string) error
}

// Changing changes a fief that is active or suspended.
type Changing interface {
	ChangeLease(ctx context.Context, session, fief string, to kernel.Money) (string, error)
	ChangeMode(ctx context.Context, session, fief, to string) (views.FiefChanged, error)
	// ChangeRules changes the rules of the version seen.
	ChangeRules(ctx context.Context, session, fief string, seen int, to *views.FiefRules) (views.FiefChanged, error)
	// ChangeSettings changes the settings seen to to.
	ChangeSettings(ctx context.Context, session, fief string, seen, to *views.FiefSettings) (views.FiefChanged, error)
	// AskReapproval asks to put back what the exit-fee reserves lack too, whatever on says.
	AskReapproval(ctx context.Context, session, fief string, on *views.FiefReapproval) (string, error)
	// WakeSettings returns what wakes the fief's agent, and SetWakeSettings sets what on
	// has of it, all or nothing.
	WakeSettings(ctx context.Context, fief string) (views.FiefWakeSettings, error)
	SetWakeSettings(ctx context.Context, session, fief string, on *views.FiefWakeChange) error
}

// Ending ends one for good.
type Ending interface {
	// BeginRevocation asks for the owner's signature of revoking the fief.
	BeginRevocation(ctx context.Context, by Caller, fief string) (Ceremony, error)
	// Revoke verifies the signature and revokes the fief it is of, whose ID it returns. It checks
	// the session itself.
	Revoke(ctx context.Context, by Caller, ceremony string, credential []byte) (string, error)
	Close(ctx context.Context, session, fief string) error
}

// Changes are the use cases.
type Changes struct {
	owners Owners
	core   Core
}

// New returns the use cases over their ports.
func New(owners Owners, core Core) *Changes { return &Changes{owners: owners, core: core} }

// Served fails with ErrNotServed when the core takes no change.
func (c *Changes) Served(ctx context.Context, by Caller) error {
	_, err := c.session(ctx, by)
	return err
}

// ServesManual says whether a form may offer manual mode.
func (c *Changes) ServesManual() bool { return c.core.ServesManual() }

// Choices returns what a new fief can be made of.
func (c *Changes) Choices(ctx context.Context, by Caller) (views.FiefChoices, error) {
	return in(ctx, c, by, "reading what a fief can be made of", func(string) (views.FiefChoices, error) { return c.core.Choices(ctx) })
}

// Propose proposes a fief and asks for its approval.
func (c *Changes) Propose(ctx context.Context, by Caller, p *views.FiefProposal) (string, error) {
	return in(ctx, c, by, "proposing a fief", func(session string) (string, error) { return c.core.Propose(ctx, session, p) })
}

// AskApproval asks for the approval of a proposed fief.
func (c *Changes) AskApproval(ctx context.Context, by Caller, fief string, on *views.FiefConditions) (string, error) {
	return in(ctx, c, by, "asking for a fief's approval", func(session string) (string, error) { return c.core.AskApproval(ctx, session, fief, on) })
}

// Reject closes a fief that is only proposed.
func (c *Changes) Reject(ctx context.Context, by Caller, fief string) error {
	return c.do(ctx, by, "rejecting a fief", func(session string) error { return c.core.Reject(ctx, session, fief) })
}

// TakeBack takes the approval of a fief back that isn't active yet.
func (c *Changes) TakeBack(ctx context.Context, by Caller, fief string) error {
	return c.do(ctx, by, "taking a fief's approval back", func(session string) error { return c.core.TakeBack(ctx, session, fief) })
}

// ChangeLease asks for the approval of another lease.
func (c *Changes) ChangeLease(ctx context.Context, by Caller, fief string, to kernel.Money) (string, error) {
	return in(ctx, c, by, "asking for another lease", func(session string) (string, error) { return c.core.ChangeLease(ctx, session, fief, to) })
}

// ChangeMode sets a less autonomous mode, or asks for the approval of a more autonomous one.
func (c *Changes) ChangeMode(ctx context.Context, by Caller, fief, to string) (views.FiefChanged, error) {
	return in(ctx, c, by, "changing a fief's mode", func(session string) (views.FiefChanged, error) { return c.core.ChangeMode(ctx, session, fief, to) })
}

// ChangeRules tightens the rules of the version seen, or asks for the approval of looser ones.
func (c *Changes) ChangeRules(ctx context.Context, by Caller, fief string, seen int, to *views.FiefRules) (views.FiefChanged, error) {
	return in(ctx, c, by, "changing a fief's rules", func(session string) (views.FiefChanged, error) {
		return c.core.ChangeRules(ctx, session, fief, seen, to)
	})
}

// ChangeSettings tightens the settings seen, or asks for the approval of looser ones.
func (c *Changes) ChangeSettings(ctx context.Context, by Caller, fief string, seen, to *views.FiefSettings) (views.FiefChanged, error) {
	return in(ctx, c, by, "changing a fief's settings", func(session string) (views.FiefChanged, error) {
		return c.core.ChangeSettings(ctx, session, fief, seen, to)
	})
}

// AskReapproval asks for the approval that makes a suspended fief active again.
func (c *Changes) AskReapproval(ctx context.Context, by Caller, fief string, on *views.FiefReapproval) (string, error) {
	return in(ctx, c, by, "asking for a fief's re-approval", func(session string) (string, error) { return c.core.AskReapproval(ctx, session, fief, on) })
}

// WakeSettings returns what wakes a fief's agent.
func (c *Changes) WakeSettings(ctx context.Context, by Caller, fief string) (views.FiefWakeSettings, error) {
	return in(ctx, c, by, "reading a fief's wake settings", func(string) (views.FiefWakeSettings, error) { return c.core.WakeSettings(ctx, fief) })
}

// SetWakeSettings sets what wakes a fief's agent. It gives the agent nothing more, so the
// owner's session is enough (D-304).
func (c *Changes) SetWakeSettings(ctx context.Context, by Caller, fief string, on *views.FiefWakeChange) error {
	return c.do(ctx, by, "changing a fief's wake settings", func(session string) error { return c.core.SetWakeSettings(ctx, session, fief, on) })
}

// BeginRevocation asks for the owner's signature of revoking the fief.
func (c *Changes) BeginRevocation(ctx context.Context, by Caller, fief string) (Ceremony, error) {
	return in(ctx, c, by, "beginning to revoke a fief", func(string) (Ceremony, error) { return c.core.BeginRevocation(ctx, by, fief) })
}

// Revoke revokes the fief that the credential, the owner's signature, is of, and returns its ID. The
// caller hanging up doesn't stop it: every wait in it has its own end.
func (c *Changes) Revoke(ctx context.Context, by Caller, ceremony string, credential []byte) (string, error) {
	if !c.core.Served() {
		return "", ErrNotServed
	}
	fief, err := c.core.Revoke(context.WithoutCancel(ctx), by, ceremony, credential)
	if err != nil {
		return "", fmt.Errorf("revoking a fief: %w", err)
	}
	return fief, nil
}

// Close closes a fief that holds nothing.
func (c *Changes) Close(ctx context.Context, by Caller, fief string) error {
	return c.do(ctx, by, "closing a fief", func(session string) error { return c.core.Close(ctx, session, fief) })
}

// session returns the ID of the owner's session, on a core that takes changes.
func (c *Changes) session(ctx context.Context, by Caller) (string, error) {
	id, err := c.owners.OwnerSession(ctx, by.Origin, by.SessionToken)
	if err != nil {
		return "", fmt.Errorf("checking the owner: %w", err)
	}
	if !c.core.Served() {
		return "", ErrNotServed
	}
	return id, nil
}

func (c *Changes) do(ctx context.Context, by Caller, what string, change func(session string) error) error {
	_, err := in(ctx, c, by, what, func(session string) (struct{}, error) { return struct{}{}, change(session) })
	return err
}

// in runs change, which is what, in the owner's session.
func in[T any](ctx context.Context, c *Changes, by Caller, what string, change func(session string) (T, error)) (T, error) { //nolint:ireturn // T is what the change answers with
	var none T
	session, err := c.session(ctx, by)
	if err != nil {
		return none, err
	}
	out, err := change(session)
	if err != nil {
		return none, fmt.Errorf("%s: %w", what, err)
	}
	return out, nil
}
