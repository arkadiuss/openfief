package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Errors about asking for the owner's approval, and about taking it.
var (
	// ErrAskedOtherwise reports an approval of a change that isn't the one there would be
	// now: the fief, or what the change starts from, is another than what the owner
	// signed. They have to ask anew.
	ErrAskedOtherwise = errors.New("the fief is no longer as the owner signed it")
	// ErrNoThesisVersion reports a version of a thesis that isn't there.
	ErrNoThesisVersion = errors.New("no such version of the thesis")
	// ErrNoApprovalNeeded reports a change that needs no approval: a lease that stays as
	// it is, a mode that isn't more autonomous, or settings none of which is looser.
	ErrNoApprovalNeeded = errors.New("the change needs no approval")
	// ErrTooMuchByHand reports a suspended fief of which one approval can't name all that the
	// owner has to judge: they settled too much by hand, or an agent or a broker gave an order
	// or a fill too long an ID. Making the fief active again would leave some of it unsigned,
	// so what is left to do is to revoke it.
	ErrTooMuchByHand = errors.New("the orders and fills to judge are more than an approval can name")
	// ErrTooManyRules reports a rule set, or a change of one, that says more than an approval
	// can hold: it lists too many instruments.
	ErrTooManyRules = errors.New("the rule set lists more than an approval can name")
	// ErrIntentsWait reports a mode that can't change while an intent waits for the owner.
	ErrIntentsWait = errors.New("an intent waits for the owner")
)

// errRehearsed rolls back a change that was only tried.
var errRehearsed = errors.New("tried")

// rehearsal is the approval a change is tried on. Nothing of it is ever kept.
const rehearsal fiefs.Approval = "0000000000000000"

// Asking is how the owner asks for the changes of a fief that need their approval, a
// new fief, a lease change, a move to a more autonomous mode, a looser rule set, looser settings (D-244) and
// making a suspended fief active again (D-270), and to clear a kill (D-275), and how the
// approval, once they give it, makes the change.
//
// Only the owner asks: each needs the ID of the session they act in, and nothing an agent
// reaches may call these. Nothing here can tell whose session an ID is, so the caller has
// to hand over the ID of a session it authenticated as the owner's (OwnerSessionID). It
// is what the audit log then says asked. Asking tries the change and takes it
// back, so what is put before the owner is something that could be done then. Taking the
// approval checks it all again, by the same rules and with the fief held, and does it
// once: the change, the approval used up and the events are one transaction.
type Asking struct {
	fiefs    *Fiefs
	theses   ThesisVersions
	ledger   Ledger
	requests Requests
}

// NewAsking returns the use cases over fiefs, with the versions of theses told by
// theses, what touches a fief's intents as well changed by budgets, and each request put before
// the owner by requests.
func NewAsking(changes *Fiefs, theses ThesisVersions, budgets Ledger, requests Requests) *Asking {
	return &Asking{fiefs: changes, theses: theses, ledger: budgets, requests: requests}
}

// FiefTerms are the owner's terms of a new fief, before they sign them.
type FiefTerms struct {
	// agentUID is the install of the agent's plugin the owner signed for, empty before they
	// were asked.
	agentUID string
	// ThesisVersion is the number of the version of the fief's thesis they read.
	ThesisVersion int
	// Account may be empty when the fief names one already or its sleeve has only one that
	// takes the mode (D-285).
	Account ledger.AccountID
	Mode    fiefs.Mode
	// Gains is sweep when it is empty.
	Gains         fiefs.Gains
	Ceiling       kernel.Money
	DrawdownLimit kernel.Decimal
	Rules         fiefs.RuleSet
}

// AskNewFief asks for the approval of the proposed fief id on the terms.
func (a *Asking) AskNewFief(ctx context.Context, owner OwnerSessionID, id fiefs.ID, terms *FiefTerms) (RequestID, error) {
	out, err := ask(ctx, a, owner, a.newFief(id, terms), a.requests.RequestNewFief)
	if err != nil {
		return "", fmt.Errorf("asking for a new fief: %w", err)
	}
	return out, nil
}

// AskLeaseChange asks for the approval of a new lease of the active fief id.
func (a *Asking) AskLeaseChange(ctx context.Context, owner OwnerSessionID, id fiefs.ID, to fiefs.Lease) (RequestID, error) {
	out, err := ask(ctx, a, owner, a.leaseChange(id, to.Amount()), a.requests.RequestLeaseChange)
	if err != nil {
		return "", fmt.Errorf("asking for a lease change: %w", err)
	}
	return out, nil
}

// AskModeChange asks for the approval of a more autonomous mode of the active fief id. A
// mode that isn't needs none, and fails with ErrNoApprovalNeeded.
func (a *Asking) AskModeChange(ctx context.Context, owner OwnerSessionID, id fiefs.ID, to fiefs.Mode) (RequestID, error) {
	out, err := ask(ctx, a, owner, a.modeChange(id, to), a.requests.RequestModeChange)
	if err != nil {
		return "", fmt.Errorf("asking for a mode change: %w", err)
	}
	return out, nil
}

// TakeNewFief approves the fief as signed says, on the owner's approval by. approve uses
// the approval up for the content it is given, made anew from what is stored, and is
// called within the transaction, the caller's when ctx carries one, once the change is
// made: when it fails, nothing changes. A signed content that is no longer what the fief
// would be approved with fails with ErrAskedOtherwise. RefusalOf says of a failure
// whether a rule denied the change.
func (a *Asking) TakeNewFief(ctx context.Context, by fiefs.Approval, signed *NewFief, approve func(context.Context, *NewFief) error) error {
	c := a.newFief(signed.Fief, &FiefTerms{
		agentUID: signed.Install.UID, ThesisVersion: signed.Version.Number, Account: signed.Account, Mode: signed.Mode,
		Gains: signed.Gains, Ceiling: signed.Ceiling, DrawdownLimit: signed.DrawdownLimit, Rules: signed.Rules,
	})
	if err := take(ctx, a, by, signed, c, approve); err != nil {
		return fmt.Errorf("taking the approval of a new fief: %w", err)
	}
	return nil
}

// TakeLeaseChange is TakeNewFief for a lease change.
func (a *Asking) TakeLeaseChange(ctx context.Context, by fiefs.Approval, signed *LeaseChange, approve func(context.Context, *LeaseChange) error) error {
	if err := take(ctx, a, by, signed, a.leaseChange(signed.Fief, signed.To), approve); err != nil {
		return fmt.Errorf("taking the approval of a lease change: %w", err)
	}
	return nil
}

// TakeModeChange is TakeNewFief for a mode change.
func (a *Asking) TakeModeChange(ctx context.Context, by fiefs.Approval, signed *ModeChange, approve func(context.Context, *ModeChange) error) error {
	if err := take(ctx, a, by, signed, a.modeChange(signed.Fief, signed.To), approve); err != nil {
		return fmt.Errorf("taking the approval of a mode change: %w", err)
	}
	return nil
}

// asked is one change of one fief, of a kind whose content is a T.
type asked[T any] struct {
	// hold takes the locks the change needs, in its order, and returns the fief.
	hold func(ctx context.Context) (Record, error)
	// content says what the change is, given the fief as it is held.
	content func(ctx context.Context, r *Record) (*T, error)
	// apply makes the change on the approval by.
	apply func(ctx context.Context, c *T, by fiefs.Approval) error
	same  func(c, d *T) bool
}

// ask puts the change c before the owner through request, once it was tried.
func ask[T any](ctx context.Context, a *Asking, owner OwnerSessionID, c *asked[T], request func(context.Context, OwnerSessionID, *T) (RequestID, error)) (RequestID, error) {
	if _, err := owner.Actor(); err != nil {
		return "", err
	}
	var out RequestID
	err := a.fiefs.store.InTx(ctx, func(ctx context.Context) error {
		r, err := c.hold(ctx)
		if err != nil {
			return err
		}
		content, err := c.content(ctx, &r)
		if err != nil {
			return err
		}
		if denied := a.try(ctx, func(ctx context.Context) error { return c.apply(ctx, content, rehearsal) }); denied != nil {
			return denied
		}
		out, err = request(ctx, owner, content)
		return err
	})
	if err != nil {
		return "", err //nolint:wrapcheck // the caller says which change failed
	}
	return out, nil
}

// try runs change and rolls back whatever it did, leaving the transaction ctx carries as
// it was.
func (a *Asking) try(ctx context.Context, change func(context.Context) error) error {
	err := a.fiefs.store.InTx(ctx, func(ctx context.Context) error { return cmp.Or(change(ctx), errRehearsed) })
	if errors.Is(err, errRehearsed) {
		return nil
	}
	return err //nolint:wrapcheck // the caller says which change failed
}

// takeLockWait is how long taking an approval waits for a lock. It is well below what the
// approvals give a taker (identity's DefaultTakerTimeout), so that a fief held by another
// change is known to be busy, and the request waits, before the taker is cut off, which
// says nothing.
const takeLockWait = 3 * time.Second

// take makes the change c on the approval by, when it is still the one signed.
func take[T any](ctx context.Context, a *Asking, by fiefs.Approval, signed *T, c *asked[T], approve func(context.Context, *T) error) error {
	return a.fiefs.store.InTxWaiting(ctx, takeLockWait, func(ctx context.Context) error { //nolint:wrapcheck // the caller says which change failed
		r, err := c.hold(ctx)
		if err != nil {
			return err
		}
		now, err := c.content(ctx, &r)
		if err != nil {
			return err
		}
		if !c.same(now, signed) {
			return ErrAskedOtherwise
		}
		if err := c.apply(ctx, now, by); err != nil {
			return err
		}
		return approve(ctx, now)
	})
}

// newFief is the approval of the proposed fief id on the terms.
func (a *Asking) newFief(id fiefs.ID, terms *FiefTerms) *asked[NewFief] {
	account := terms.Account
	return &asked[NewFief]{
		hold: func(ctx context.Context) (Record, error) {
			r, err := a.fiefs.Get(ctx, id)
			if err != nil {
				return Record{}, err
			}
			on, err := a.fiefs.choose(ctx, r.Sleeve, cmp.Or(terms.Account, r.Fief.Account), terms.Mode)
			if err != nil {
				return Record{}, err
			}
			account = on.ID
			return a.hold(ctx, id, r.Sleeve, account, fiefs.EventApprove)
		},
		content: func(ctx context.Context, r *Record) (*NewFief, error) {
			version, err := a.theses.ThesisVersion(ctx, r.Thesis, terms.ThesisVersion)
			if err != nil {
				return nil, fmt.Errorf("reading the thesis: %w", err)
			}
			agent, err := a.fiefs.AgentInstall(ctx, r, terms.agentUID)
			if err != nil {
				return nil, err
			}
			out := &NewFief{
				Leased: leased(r), Install: agent, Lease: r.Fief.Budget.Lease().Amount(), Mode: terms.Mode, Gains: cmp.Or(terms.Gains, fiefs.GainsSweep),
				DrawdownLimit: terms.DrawdownLimit, Rules: terms.Rules,
			}
			if !terms.Ceiling.IsZero() {
				out.Ceiling = terms.Ceiling
			}
			out.Account, out.Version = account, version
			return out, nil
		},
		apply: func(ctx context.Context, f *NewFief, by fiefs.Approval) error {
			return a.fiefs.ApproveWithRules(ctx, id, &fiefs.Terms{
				Approval: by, AgentUID: f.Install.UID, Account: f.Account, Mode: f.Mode, Thesis: f.Version,
				Gains: f.Gains, Ceiling: f.Ceiling, DrawdownLimit: f.DrawdownLimit,
			}, &f.Rules)
		},
		same: (*NewFief).Same,
	}
}

// leaseChange is the change of the lease of the fief id to the amount to.
func (a *Asking) leaseChange(id fiefs.ID, to kernel.Money) *asked[LeaseChange] {
	return &asked[LeaseChange]{
		hold: func(ctx context.Context) (Record, error) {
			r, err := a.fiefs.Get(ctx, id)
			if err != nil {
				return Record{}, err
			}
			if err := a.fiefs.lockCash(ctx, id, r.Sleeve, r.Fief.Account); err != nil {
				return Record{}, err
			}
			return a.holdUnkilled(ctx, id)
		},
		content: func(_ context.Context, r *Record) (*LeaseChange, error) {
			from := r.Fief.Budget.Lease().Amount()
			if sameMoney(from, to) {
				return nil, fmt.Errorf("%w: the fief has that lease", ErrNoApprovalNeeded)
			}
			gains, ceiling := gainsOf(r)
			return &LeaseChange{Leased: leased(r), From: from, To: to, Mode: r.Fief.Mode, Gains: gains, Ceiling: ceiling}, nil
		},
		apply: func(ctx context.Context, c *LeaseChange, by fiefs.Approval) error {
			lease, err := fiefs.NewLease(c.To)
			if err != nil {
				return fmt.Errorf("the lease: %w", err)
			}
			return a.fiefs.ChangeLease(ctx, id, lease, by)
		},
		same: (*LeaseChange).Same,
	}
}

// modeChange is the move of the fief id to the mode to.
func (a *Asking) modeChange(id fiefs.ID, to fiefs.Mode) *asked[ModeChange] {
	return &asked[ModeChange]{
		// It takes no cash, so it holds none.
		hold: func(ctx context.Context) (Record, error) { return a.holdUnkilled(ctx, id) },
		content: func(_ context.Context, r *Record) (*ModeChange, error) {
			if !r.Fief.Mode.Raises(to) {
				return nil, fmt.Errorf("%w: the mode is no more autonomous", ErrNoApprovalNeeded)
			}
			out := &ModeChange{Leased: leased(r), From: r.Fief.Mode, To: to}
			if out.Gains, out.Ceiling = gainsOf(r); out.Gains != fiefs.GainsCompound {
				out.Lease = r.Fief.Budget.Lease().Amount()
			}
			return out, nil
		},
		apply: func(ctx context.Context, c *ModeChange, by fiefs.Approval) error {
			return a.ledger.ChangeMode(ctx, id, c.To, by)
		},
		same: (*ModeChange).Same,
	}
}

// hold holds the cash of the sleeve and of the account, the kills over the fief when the
// event gives it authority, and the fief, in the order every approval takes them.
func (a *Asking) hold(ctx context.Context, id fiefs.ID, sleeve SleeveID, account ledger.AccountID, event fiefs.Event) (Record, error) {
	if err := a.fiefs.lockCash(ctx, id, sleeve, account); err != nil {
		return Record{}, err
	}
	if _, err := a.fiefs.kills(ctx, id, KindOfFiefEvent(event)); err != nil {
		return Record{}, err
	}
	r, err := a.fiefs.store.Lock(ctx, id)
	if err != nil {
		return Record{}, fmt.Errorf("locking the fief: %w", err)
	}
	return r, nil
}

// holdUnkilled holds the kills over the fief and then the fief, and fails with ErrKilled
// while one stands. A kill ends what waits for the owner about each fief as it reaches it
// (D-275). Until then its record alone keeps a change from being asked for or taken, also one
// that isn't authority by itself, such as a larger lease.
func (a *Asking) holdUnkilled(ctx context.Context, id fiefs.ID) (Record, error) {
	kills, err := a.fiefs.store.KillsOver(ctx, id)
	if err != nil {
		return Record{}, fmt.Errorf("reading the kills: %w", err)
	}
	if standing := kills.Check(); standing != nil {
		return Record{}, fmt.Errorf("changing a fief: %w", standing)
	}
	r, err := a.fiefs.store.Lock(ctx, id)
	if err != nil {
		return Record{}, fmt.Errorf("locking the fief: %w", err)
	}
	return r, nil
}

// gainsOf returns what becomes of the gains of the fief of r, with the ceiling they may
// raise its lease to, zero when they don't.
func gainsOf(r *Record) (fiefs.Gains, kernel.Money) {
	ceiling, compounds := r.Fief.Budget.Ceiling()
	if !compounds {
		ceiling = kernel.Money{}
	}
	return r.Fief.Budget.Gains(), ceiling
}

// leased says whose the fief of r is.
func leased(r *Record) Leased {
	return Leased{Fief: r.Fief.ID, Agent: r.Agent, Sleeve: r.Sleeve, Thesis: r.Thesis, Version: r.ThesisVersion, Account: r.Fief.Account}
}
