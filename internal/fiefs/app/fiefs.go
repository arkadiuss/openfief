package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Fiefs are the use cases that change a fief and none of its intents. Each
// runs in one transaction with its events, so a failure anywhere changes
// nothing (D-248).
type Fiefs struct {
	store    Store
	cash     SleeveCash
	accounts Accounts
	valuer   Valuer
	kept     KeptFills
	signers  Signers
	outbox   Outbox
	// agents says whether a fief may become active; without it none does.
	agents AgentSwitch
	// installs says which install an approval leases a fief to; without it none is approved.
	installs AgentInstalls
	evals    AgentEvals
	// feeRules say what the broker of an account without a trading connection charges; without
	// it no fief is approved there.
	feeRules FeeRules
	// manual says that the orders placed by hand are served.
	manual bool
}

// New returns the use cases over store, whose time is theirs, with the sleeves'
// cash told by cash, their accounts by accounts, what a fief is worth by valuer, the fills its books lack by kept,
// whether the passkey behind an approval still works by signers, and the events put in
// outbox.
func New(store Store, cash SleeveCash, accounts Accounts, valuer Valuer, kept KeptFills, signers Signers, outbox Outbox) *Fiefs {
	return &Fiefs{store: store, cash: cash, accounts: accounts, valuer: valuer, kept: kept, signers: signers, outbox: outbox}
}

// Proposal is a new fief as the owner or an agent proposes it: a lease of a
// sleeve's to one agent for one thesis (D-239).
//
// Agent must be the ID of the agent's instance, which whoever creates the
// proposal has to see to: it is stored as given, and a kill of an agent reaches
// every fief with that ID. A plugin's name would kill all its instances at once.
type Proposal struct {
	ID     fiefs.ID
	Agent  AgentID
	Sleeve SleeveID
	Thesis string
	Lease  fiefs.Lease
	// Account is the account the fief is to trade in, when the owner says it already.
	// It never changes after that (D-285), so a caller passes on no agent's choice: with
	// none here the owner names it at the approval.
	Account ledger.AccountID
	// Session is the owner's session when they propose it, for the audit entry. Without
	// one it is the agent's proposal, and the entry names the agent: a caller that acts for
	// the owner always gives it.
	Session OwnerSessionID
}

// proposer returns who made a change of a proposal in the owner's session: nobody else, or
// without a session the fief's agent.
func proposer(session OwnerSessionID) Party {
	if session == "" {
		return PartyAgent
	}
	return PartyCore
}

// Propose stores a proposed fief. It counts against no sleeve until the owner
// approves it.
//
// It names the proposal's account, and none yet when the proposal has none, also when
// the sleeve has only one: the owner names it with their approval, and the sleeve may
// have others by then (AccountFor). A proposal whose IDs aren't plain ones
// (kernel.IsRecordID) fails with ErrInvalidProposal: the owner reads them where they
// sign, so none may hide or fake a part of it. A sleeve with no account fails with
// fiefs.ErrNoAccount, and an account of another sleeve with fiefs.ErrAccountSleeve.
func (s *Fiefs) Propose(ctx context.Context, p *Proposal) error {
	for _, id := range []string{string(p.ID), string(p.Agent), string(p.Sleeve), p.Thesis, cmp.Or(string(p.Account), "none")} {
		if !kernel.IsRecordID(id) {
			return fmt.Errorf("proposing a fief: %w", ErrInvalidProposal)
		}
	}
	f, err := fiefs.Propose(p.ID, p.Lease)
	if err != nil {
		return fmt.Errorf("proposing a fief: %w", err)
	}
	r := &Record{Fief: f, Agent: p.Agent, Sleeve: p.Sleeve, Thesis: p.Thesis}
	err = s.store.InTx(ctx, func(ctx context.Context) error {
		at, bad := s.now(ctx)
		if bad != nil {
			return bad
		}
		if _, bad = s.choose(ctx, p.Sleeve, p.Account, ""); bad != nil && !errors.Is(bad, fiefs.ErrAccountNeeded) {
			return bad
		}
		r.Fief.Account = p.Account
		if bad = s.store.Insert(ctx, r, at); bad != nil {
			return fmt.Errorf("storing it: %w", bad)
		}
		return s.publish(ctx, &Event{Kind: "fief.propose", Fief: p.ID, Thesis: p.Thesis, At: at, Session: p.Session, By: proposer(p.Session)})
	})
	if err != nil {
		return fmt.Errorf("proposing a fief: %w", err)
	}
	return nil
}

// Get returns the fief id.
func (s *Fiefs) Get(ctx context.Context, id fiefs.ID) (Record, error) {
	r, err := s.store.Read(ctx, id)
	if err != nil {
		return Record{}, fmt.Errorf("reading a fief: %w", err)
	}
	return r, nil
}

// AccountFor returns the account the owner's approval of the proposed fief in mode has
// to name (fiefs.Terms.Account): the fief's own, or the only one of its sleeve that
// allows the mode. It fails with fiefs.ErrAccountNeeded when the owner has to pick one
// of several. Whoever prepares the approval asks it before the owner signs, since the
// account is part of what they sign (D-285) and Approve fills in none.
func (s *Fiefs) AccountFor(ctx context.Context, id fiefs.ID, mode fiefs.Mode) (ledger.AccountID, error) {
	r, err := s.Get(ctx, id)
	if err != nil {
		return "", err
	}
	if !mode.Valid() {
		return "", fmt.Errorf("%w: unknown mode", fiefs.ErrInvalidFief)
	}
	if bad := s.ServesMode(mode); bad != nil {
		return "", bad
	}
	on, err := s.choose(ctx, r.Sleeve, r.Fief.Account, mode)
	return on.ID, err
}

// Approve approves a proposed fief on the owner's terms (fiefs.Fief.Approve),
// if its lease and the sleeve's others fit in the sleeve's cash (D-238), and
// fails with ErrSleeveCash otherwise. It fails with fiefs.ErrAccountCash when the
// account's cash doesn't cover what its fiefs have left to spend, this one's lease
// included (D-285). Approvals for one sleeve, and for one account, run one after
// another, so two can't count the same cash.
//
// The terms name the account, one of the sleeve's, and terms.Connection is ignored: the
// account's own is asked for (Accounts). A mode it doesn't allow fails with
// fiefs.ErrModeConnection (D-269), and one that isn't known with
// fiefs.ErrUnknownConnection. Manual fails with ErrManualNotServed in a core that doesn't serve
// it. Any mode but draft_only fails with ErrNotEvaluated for an agent
// whose version hasn't passed the agent eval (D-256). While a
// kill stands over the fief it fails with ErrKilled, also for an approval that
// was under way when the kill began (D-275).
//
// An approval is used once (D-276): the same terms on it again change nothing, and
// fail with ErrApprovalSpent once they no longer hold, as when a kill voided the
// approval or the fief is stopped or closed. Anything else on it fails with
// ErrApprovalUsed.
func (s *Fiefs) Approve(ctx context.Context, id fiefs.ID, terms *fiefs.Terms) error {
	d := &Decision{
		Event: fiefs.EventApprove, Approval: terms.Approval, Thesis: terms.Thesis,
		Asked: Asked(string(terms.Mode), string(terms.Gains), AskedMoney(terms.Ceiling), terms.DrawdownLimit.String(), string(terms.Account),
			strconv.Itoa(terms.Thesis.Number), terms.Thesis.SHA256, cmp.Or(terms.AgentUID, "-")),
	}
	return s.fund(ctx, id, terms.Account, d, func(ctx context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
		asked := *terms
		if err := s.ServesMode(asked.Mode); err != nil {
			return fiefs.Fief{}, nil, err
		}
		if asked.Account != "" {
			on, err := s.choose(ctx, r.Sleeve, asked.Account, asked.Mode)
			if err != nil {
				return fiefs.Fief{}, nil, err
			}
			if err := s.feesKnown(ctx, &on, r.Fief.Budget.Lease().Currency()); err != nil {
				return fiefs.Fief{}, nil, err
			}
			asked.Connection, d.Connection = on.Connection, on.Connection
		}
		agent, err := s.AgentInstall(ctx, r, asked.AgentUID)
		if err != nil {
			return fiefs.Fief{}, nil, err
		}
		if bad := s.evaluated(ctx, &agent, asked.Account, asked.Mode); bad != nil {
			return fiefs.Fief{}, nil, bad
		}
		d.Agent = agent
		next, err := r.Fief.Approve(&asked)
		return next, nil, err //nolint:wrapcheck // the caller says which change failed
	})
}

// ChangeLease changes an active fief's lease on the owner's approval by
// (fiefs.Fief.ChangeLease). A raise is checked against the sleeve's cash and the
// account's as a new fief is, and only for the agent the fief is leased to (SameAgent);
// lowering isn't, since it only makes room. The approval is used once,
// as Approve says, so repeating an old change never undoes a later one.
func (s *Fiefs) ChangeLease(ctx context.Context, id fiefs.ID, l fiefs.Lease, by fiefs.Approval) error {
	d := &Decision{Event: fiefs.EventChangeLease, Approval: by, Asked: AskedMoney(l.Amount())}
	return s.fund(ctx, id, "", d, func(ctx context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
		now, err := s.Valuation(ctx, r)
		if err != nil {
			return fiefs.Fief{}, nil, err
		}
		next, after, err := r.Fief.ChangeLease(l, by, &now)
		if err != nil {
			return fiefs.Fief{}, nil, err //nolint:wrapcheck // the caller says which change failed
		}
		return next, ValueAround(&now, &after), s.raiseFor(ctx, r, l)
	})
}

// Reject closes a proposed fief the owner rejected, in the session ownerSession, whose ID
// the caller authenticated. It fails with fiefs.ErrOwnerNeeded without.
func (s *Fiefs) Reject(ctx context.Context, id fiefs.ID, ownerSession OwnerSessionID) error {
	if _, err := ownerSession.Actor(); err != nil {
		return fmt.Errorf("rejecting a fief: %w", err)
	}
	return s.move(ctx, id, &Event{Kind: "fief." + string(fiefs.EventReject), Session: ownerSession}, fiefs.EventReject, (*fiefs.Fief).Reject)
}

// Withdraw closes a proposed fief its proposer withdrew: the owner in the session
// ownerSession, or with none its agent. The audit entry names whichever it is, so a caller
// that acts for the owner always gives their session.
func (s *Fiefs) Withdraw(ctx context.Context, id fiefs.ID, ownerSession OwnerSessionID) error {
	return s.move(ctx, id, &Event{Kind: "fief." + string(fiefs.EventWithdraw), Session: ownerSession, By: proposer(ownerSession)}, fiefs.EventWithdraw, (*fiefs.Fief).Withdraw)
}

// Activate opens an approved fief's lease. It fails with ErrNoRuleSet unless the
// fief's approval gave it a rule set (ApproveWithRules), since its scope is set by then
// (D-239), with ErrKilled while a kill stands over the fief, with ErrAgentsOff while agents
// are off (D-212), and with ErrApprovalLapsed once it was approved seven days ago. It fails as
// SameAgent does unless the agent installed now is the one the owner approved.
//
// It fails with ErrSignerGone once the passkey that signed the approval is removed, or the
// owner took their approvals back, also while the approval isn't voided yet (D-276). Either of
// these that comes meanwhile waits until the fief is active or isn't, so a fief never becomes
// active on an approval already gone.
func (s *Fiefs) Activate(ctx context.Context, id fiefs.ID) error {
	e := &Event{Kind: "fief." + string(fiefs.EventActivate)}
	return s.inTx(ctx, fiefs.EventActivate, func(ctx context.Context) error {
		if err := s.mayActivate(ctx); err != nil {
			return err
		}
		return s.apply(ctx, id, e, nil, func(ctx context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
			next, err := r.Fief.Activate()
			if err != nil {
				return fiefs.Fief{}, nil, err //nolint:wrapcheck // the caller says which change failed
			}
			if lapsed := s.stillLasts(ctx, id); lapsed != nil {
				return fiefs.Fief{}, nil, lapsed
			}
			if other := s.SameAgent(ctx, r); other != nil {
				return fiefs.Fief{}, nil, other
			}
			return next, nil, s.standsApproved(ctx, id)
		})
	})
}

// Expire closes an approved fief that isn't to be activated, whenever it was approved, which
// gives its lease back to the sleeve. ExpireDue closes those whose time is up.
func (s *Fiefs) Expire(ctx context.Context, id fiefs.ID) error {
	return s.move(ctx, id, &Event{Kind: "fief." + string(fiefs.EventExpire)}, fiefs.EventExpire, (*fiefs.Fief).Expire)
}

// VoidApprovals takes the approvals of the fiefs back when the passkey that signed
// them is removed (D-276): each one approved and not yet active is proposed again
// (fiefs.Fief.VoidApproval). It returns those it voided. An approval already acted
// on stands, so a fief that isn't approved is left as it is, and doing it again
// changes nothing.
//
// The caller says which fiefs, since nothing here knows whose passkey signed what,
// and accepts no approval of that passkey any more by then: this can't see one
// still under way. The core calls it right after a removal, for one fief at a time
// (VoidApprovalSignedAs). Called in a transaction it joins it. Each
// fief is a savepoint, so one that can't be read or stored keeps none of the others:
// the error names it, it is still approved, and the caller has to
// call again for it once it is repaired. When the transaction fails nothing is
// returned as voided.
func (s *Fiefs) VoidApprovals(ctx context.Context, ids []fiefs.ID) ([]fiefs.ID, error) {
	// One order for the locks, a kill's.
	ids = slices.Compact(slices.Sorted(slices.Values(ids)))
	var (
		voided []fiefs.ID
		failed []error
	)
	err := s.store.InTx(ctx, func(ctx context.Context) error {
		for _, id := range ids {
			switch err := s.voidApproval(ctx, id, fiefs.VoidingPasskeyRemoved, ""); {
			case err == nil:
				voided = append(voided, id)
			case !errors.Is(err, fiefs.ErrTransition):
				failed = append(failed, fmt.Errorf("fief %s: %w", id, err))
			}
		}
		return nil
	})
	if err != nil {
		// Nothing is voided then, whatever kept each fief's from being: only err counts.
		return nil, fmt.Errorf("voiding approvals: %w", err)
	}
	if len(failed) > 0 {
		return voided, fmt.Errorf("voiding approvals: %w", errors.Join(failed...))
	}
	return voided, nil
}

// Close closes an active or suspended fief that holds nothing and reserves
// nothing (fiefs.Fief.Close), so it has no intent left open either. Only the
// owner closes one: ownerSession is the ID of their session, which the caller
// authenticated (OwnerSessionID), and it fails with fiefs.ErrOwnerNeeded without. It
// fails with ErrFillKept while a fill of its orders is kept, since the fief may hold
// what its books lack.
func (s *Fiefs) Close(ctx context.Context, id fiefs.ID, ownerSession OwnerSessionID) error {
	by, err := ownerSession.Actor()
	if err != nil {
		return fmt.Errorf("closing a fief: %w", err)
	}
	e := &Event{Kind: "fief." + string(fiefs.EventClose), Session: ownerSession}
	return s.inTx(ctx, fiefs.EventClose, func(ctx context.Context) error {
		return s.apply(ctx, id, e, nil, func(ctx context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
			next, err := r.Fief.Close(by)
			if err != nil {
				return fiefs.Fief{}, nil, err //nolint:wrapcheck // the caller says which change failed
			}
			return next, nil, s.noneKept(ctx, id)
		})
	})
}

// Connection says whether the account the fief of r names has a trading connection now,
// which decides the modes the fief can have (D-269). It fails with
// fiefs.ErrAccountSleeve when the account is no longer one of the sleeve's.
func (s *Fiefs) Connection(ctx context.Context, r *Record) (fiefs.Connection, error) {
	on, err := s.choose(ctx, r.Sleeve, r.Fief.Account, "")
	return on.Connection, err
}

// LockCash holds the cash of the fief's sleeve and account against every other approval
// until the transaction ctx carries ends. It comes before the kills over the fief and the
// fief itself.
func (s *Fiefs) LockCash(ctx context.Context, id fiefs.ID) error {
	r, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	return s.lockCash(ctx, id, r.Sleeve, r.Fief.Account)
}

// CheckReapproval fails with fiefs.ErrAccountCash when the account's cash doesn't cover
// what its fiefs have left to spend, that of the fief as it is active again included
// (D-285), with a top-up or without: what the account lacks isn't spendable again. With a
// top-up it also fails with ErrSleeveCash when the sleeve's leases, this fief's among
// them, are more than its cash (D-238): a top-up only gives the fief back what its lease
// lost, so what the leases may hold together covers every top-up of theirs. The caller
// holds the locks of both (LockCash). The fief becomes active again, so it fails with
// ErrAgentsOff while agents are off (D-212), and with ErrNotEvaluated in a mode that the version its
// agent runs may not trade in (D-256), or the core doesn't serve (ServesMode).
func (s *Fiefs) CheckReapproval(ctx context.Context, was *Record, next *fiefs.Fief, toppedUp bool) error {
	if err := s.mayActivate(ctx); err != nil {
		return err
	}
	if err := s.ServesMode(next.Mode); err != nil {
		return err
	}
	if err := s.MayTrade(ctx, was, next.Mode); err != nil {
		return err
	}
	if toppedUp {
		if err := s.fits(ctx, was, was.Fief.Budget.Lease().Amount()); err != nil {
			return err
		}
	}
	return s.backed(ctx, next)
}

// voidApproval voids the approval of one fief for the cause why, by the owner in their session, or by
// the core when there is none.
func (s *Fiefs) voidApproval(ctx context.Context, id fiefs.ID, why fiefs.Voiding, session OwnerSessionID) error {
	return s.inTx(ctx, fiefs.EventVoidApproval, func(ctx context.Context) error {
		e := &Event{Kind: "fief." + string(fiefs.EventVoidApproval), Voiding: why, Session: session}
		return s.apply(ctx, id, e, nil, func(_ context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
			next, err := r.Fief.VoidApproval(why)
			return next, nil, err //nolint:wrapcheck // the caller says which change failed
		})
	})
}

// noneKept fails with ErrFillKept while a fill of the fief's orders is kept that isn't
// in its books. The caller holds the fief.
func (s *Fiefs) noneKept(ctx context.Context, id fiefs.ID) error {
	kept, err := s.kept.KeptFills(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the kept fills: %w", err)
	}
	if len(kept) > 0 {
		return fmt.Errorf("%w: %s", ErrFillKept, kept[0])
	}
	return nil
}

// move applies change, which needs no approval and no cash, and announces it as e.
func (s *Fiefs) move(ctx context.Context, id fiefs.ID, e *Event, event fiefs.Event, change func(*fiefs.Fief) (fiefs.Fief, error)) error {
	return s.inTx(ctx, event, func(ctx context.Context) error {
		return s.apply(ctx, id, e, nil, func(_ context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
			next, err := change(&r.Fief)
			return next, nil, err
		})
	})
}

// choose returns the account that a fief of the sleeve names (fiefs.ChooseAccount).
func (s *Fiefs) choose(ctx context.Context, sleeve SleeveID, named ledger.AccountID, mode fiefs.Mode) (fiefs.SleeveAccount, error) {
	of, err := s.accounts.SleeveAccounts(ctx, sleeve)
	if err != nil {
		return fiefs.SleeveAccount{}, fmt.Errorf("listing the sleeve's accounts: %w", err)
	}
	return fiefs.ChooseAccount(of, named, mode) //nolint:wrapcheck // it says what is wrong with the account
}

// fund applies change, which may take more of the cash of the sleeve and of the
// account, the fief's own when it is empty. The sleeve is locked before the account and
// that before the fief, and always in that order.
func (s *Fiefs) fund(ctx context.Context, id fiefs.ID, account ledger.AccountID, d *Decision, change changeFunc) error {
	r, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	return s.inTx(ctx, d.Event, func(ctx context.Context) error {
		// A fief never moves to another sleeve, so the one read is still its own.
		if err := s.lockCash(ctx, id, r.Sleeve, account); err != nil {
			return err
		}
		return s.apply(ctx, id, &Event{Kind: "fief." + string(d.Event), Approval: d.Approval}, d, func(ctx context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
			next, value, err := change(ctx, r)
			if err != nil {
				return fiefs.Fief{}, nil, err
			}
			if err := s.checkCash(ctx, r, &next); err != nil {
				return fiefs.Fief{}, nil, err
			}
			return next, value, nil
		})
	})
}

// lockCash holds the sleeve's cash and then the account's, the fief's own when it is
// empty, against every other approval until the transaction ends.
func (s *Fiefs) lockCash(ctx context.Context, id fiefs.ID, sleeve SleeveID, account ledger.AccountID) error {
	if err := s.store.LockSleeve(ctx, sleeve); err != nil {
		return fmt.Errorf("locking the sleeve: %w", err)
	}
	if account == "" {
		// Only an approval names it, and none is under way while the sleeve is held.
		var err error
		if account, _, err = s.store.Account(ctx, id); err != nil {
			return fmt.Errorf("reading the fief's account: %w", err)
		}
	}
	if err := s.store.LockAccount(ctx, account); err != nil {
		return fmt.Errorf("locking the account: %w", err)
	}
	return nil
}

// checkCash fails with ErrSleeveCash when next takes a lease the sleeve's cash
// doesn't cover with its other leases, and with fiefs.ErrAccountCash when its account's
// cash doesn't cover what is left to spend of it and of the account's others. The caller
// holds the locks of both.
func (s *Fiefs) checkCash(ctx context.Context, was *Record, next *fiefs.Fief) error {
	before, after := was.Fief.Budget.Lease().Amount(), next.Budget.Lease().Amount()
	if was.Fief.State != fiefs.StateProposed && after.Amount().Cmp(before.Amount()) <= 0 {
		return nil
	}
	if err := s.fits(ctx, was, after); err != nil {
		return err
	}
	return s.backed(ctx, next)
}

// backed fails with fiefs.ErrAccountCash unless the cash of the fief next's account
// covers what it and the account's other fiefs have left to spend.
func (s *Fiefs) backed(ctx context.Context, next *fiefs.Fief) error {
	left := next.Budget.LeftToSpend()
	c := left.Currency()
	now, err := oneMoment(ErrAccountBusy,
		func() (Leases, error) { return s.store.LeftToSpend(ctx, next.Account, c, next.ID) },
		func() (kernel.Money, error) { return s.accounts.AccountCash(ctx, next.Account, c) })
	if err != nil {
		return fmt.Errorf("comparing with the account's cash: %w", err)
	}
	return fiefs.CheckAccountCash(now.Leases, left, now.Cash) //nolint:wrapcheck // it says what is wrong
}

// snapshots is how often the leases and the cash are read again when one of the fiefs
// changed between them.
const snapshots = 10

// oneMoment returns what leases adds up to and what cash returns, both of one moment: a
// gain compounded between the two would raise one and not the other. No fief is held
// for it, so no fill waits. When no two readings of the leases around the cash are the
// same, it fails with busy.
func oneMoment(busy error, leases func() (Leases, error), cash func() (kernel.Money, error)) (Commitment, error) {
	before, err := leases()
	if err != nil {
		return Commitment{}, fmt.Errorf("adding up the leases: %w", err)
	}
	for range snapshots {
		has, err := cash()
		if err != nil {
			return Commitment{}, fmt.Errorf("asking for the cash: %w", err)
		}
		after, err := leases()
		if err != nil {
			return Commitment{}, fmt.Errorf("adding up the leases: %w", err)
		}
		if after.Changes == before.Changes {
			return Commitment{Leases: after.Total, Cash: has}, nil
		}
		before = after
	}
	return Commitment{}, busy
}

// fits fails with ErrSleeveCash unless the fief r's lease, as lease, and the
// sleeve's others are within the sleeve's cash.
func (s *Fiefs) fits(ctx context.Context, r *Record, lease kernel.Money) error {
	c := lease.Currency()
	now, err := oneMoment(ErrSleeveBusy,
		func() (Leases, error) { return s.store.Leased(ctx, r.Sleeve, c, r.Fief.ID) },
		func() (kernel.Money, error) { return s.cash.SleeveCash(ctx, r.Sleeve, c) })
	if err != nil {
		return fmt.Errorf("comparing with the sleeve's cash: %w", err)
	}
	total, err := now.Leases.Add(lease)
	if err != nil {
		return fmt.Errorf("adding up the sleeve's leases: %w", err)
	}
	over, err := total.Cmp(now.Cash)
	if err != nil {
		return fmt.Errorf("comparing with the sleeve's cash: %w", err)
	}
	if over > 0 {
		return ErrSleeveCash
	}
	return nil
}

// changeFunc computes a fief's next state inside the transaction that stores
// it, with the value around the flow it is, if it may be one.
type changeFunc func(ctx context.Context, r *Record) (fiefs.Fief, *FlowValue, error)

// inTx runs fn in one transaction and says which change failed.
func (s *Fiefs) inTx(ctx context.Context, event fiefs.Event, fn func(context.Context) error) error {
	if err := s.store.InTx(ctx, fn); err != nil {
		return fmt.Errorf("changing a fief (%s): %w", event, err)
	}
	return nil
}

// kills returns the kills over the fief for a change that gives it authority, the
// event, and Unasked for any other, which has no reason to wait for them.
func (s *Fiefs) kills(ctx context.Context, id fiefs.ID, event string) (Standing, error) {
	switch event {
	case "fief." + string(fiefs.EventApprove), "fief." + string(fiefs.EventActivate), "fief." + string(fiefs.EventReapprove):
	default:
		return Unasked(), nil
	}
	kills, err := s.store.KillsOver(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("reading the kills: %w", err)
	}
	return kills, nil
}

// repeated says whether the decision d on the fief f, which the caller holds, is
// stored already (Decision.Repeats).
func (s *Fiefs) repeated(ctx context.Context, f *fiefs.Fief, d *Decision) (bool, error) {
	if d == nil || d.Approval == "" {
		return false, nil
	}
	stored, err := s.store.Decided(ctx, d.Approval)
	if err != nil {
		return false, fmt.Errorf("reading what the approval decided: %w", err)
	}
	return d.Repeats(f, stored)
}

// now returns the database's time.
func (s *Fiefs) now(ctx context.Context) (time.Time, error) {
	at, err := s.store.Now(ctx)
	if err != nil {
		return time.Time{}, fmt.Errorf("reading the time: %w", err)
	}
	return at.UTC(), nil
}

// apply locks the fief id, changes it and stores it with the event e and the
// decision d, if it is one and isn't stored already.
func (s *Fiefs) apply(ctx context.Context, id fiefs.ID, e *Event, d *Decision, change changeFunc) error {
	kills, err := s.kills(ctx, id, e.Kind)
	if err != nil {
		return err
	}
	r, err := s.store.Lock(ctx, id)
	if err != nil {
		return fmt.Errorf("locking the fief: %w", err)
	}
	if done, bad := s.repeated(ctx, &r.Fief, d); done || bad != nil {
		return bad
	}
	next, value, err := change(ctx, &r)
	if err != nil {
		return err
	}
	if refused := CheckAuthority(kills, &r.Fief, &next); refused != nil {
		return refused
	}
	at, err := s.now(ctx)
	if err != nil {
		return err
	}
	if err = s.store.Save(ctx, &Change{Was: &r, Next: next, Lots: r.Lots, Decision: d, Value: value, At: at}); err != nil {
		return fmt.Errorf("storing the fief: %w", err)
	}
	e.Fief, e.At, e.Thesis = id, at, r.Thesis
	return s.publish(ctx, e)
}

// publish puts e in the outbox.
func (s *Fiefs) publish(ctx context.Context, e *Event) error {
	if err := s.outbox.Enqueue(ctx, []Event{*e}); err != nil {
		return fmt.Errorf("enqueuing the event: %w", err)
	}
	return nil
}
