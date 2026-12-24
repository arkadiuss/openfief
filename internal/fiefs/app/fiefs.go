package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// Fiefs are the use cases that change a fief and none of its intents. Each
// runs in one transaction with its events, so a failure anywhere changes
// nothing (D-248).
type Fiefs struct {
	store  Store
	cash   SleeveCash
	valuer Valuer
	kept   KeptFills
	outbox Outbox
}

// New returns the use cases over store, whose time is theirs, with the sleeves'
// cash told by cash, what a fief is worth by valuer, the fills its books lack by kept
// and the events put in outbox.
func New(store Store, cash SleeveCash, valuer Valuer, kept KeptFills, outbox Outbox) *Fiefs {
	return &Fiefs{store: store, cash: cash, valuer: valuer, kept: kept, outbox: outbox}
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
}

// Propose stores a proposed fief. It counts against no sleeve until the owner
// approves it.
func (s *Fiefs) Propose(ctx context.Context, p *Proposal) error {
	if p.Agent == "" || p.Sleeve == "" || p.Thesis == "" {
		return fmt.Errorf("proposing a fief: %w", ErrInvalidProposal)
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
		if bad = s.store.Insert(ctx, r, at); bad != nil {
			return fmt.Errorf("storing it: %w", bad)
		}
		return s.publish(ctx, &Event{Kind: "fief.propose", Fief: p.ID, At: at})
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

// Approve approves a proposed fief on the owner's terms (fiefs.Fief.Approve),
// if its lease and the sleeve's others fit in the sleeve's cash (D-238), and
// fails with ErrSleeveCash otherwise. Approvals for one sleeve run one after
// another, so two can't count the same cash. A mode the account's trading
// connection doesn't allow fails with fiefs.ErrModeConnection (D-269), and terms
// that don't say what connection it has with fiefs.ErrUnknownConnection. While a
// kill stands over the fief it fails with ErrKilled, also for an approval that
// was under way when the kill began (D-275).
//
// An approval is used once (D-276): the same terms on it again change nothing, and
// fail with ErrApprovalSpent once they no longer hold, as when a kill voided the
// approval or the fief is stopped or closed. Anything else on it fails with
// ErrApprovalUsed.
func (s *Fiefs) Approve(ctx context.Context, id fiefs.ID, terms *fiefs.Terms) error {
	d := &Decision{
		Event: fiefs.EventApprove, Approval: terms.Approval, Connection: terms.Account,
		Asked: Asked(string(terms.Mode), string(terms.Gains), AskedMoney(terms.Ceiling), terms.DrawdownLimit.String()),
	}
	return s.fund(ctx, id, d, func(_ context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
		next, err := r.Fief.Approve(terms)
		return next, nil, err //nolint:wrapcheck // the caller says which change failed
	})
}

// ChangeLease changes an active fief's lease on the owner's approval by
// (fiefs.Fief.ChangeLease). A raise is checked against the sleeve's cash as a
// new fief is; lowering isn't, since it only makes room. The approval is used once,
// as Approve says, so repeating an old change never undoes a later one.
func (s *Fiefs) ChangeLease(ctx context.Context, id fiefs.ID, l fiefs.Lease, by fiefs.Approval) error {
	return s.fund(ctx, id, &Decision{Event: fiefs.EventChangeLease, Approval: by, Asked: AskedMoney(l.Amount())}, func(ctx context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
		now, err := s.Valuation(ctx, r)
		if err != nil {
			return fiefs.Fief{}, nil, err
		}
		next, after, err := r.Fief.ChangeLease(l, by, &now)
		return next, ValueAround(&now, &after), err
	})
}

// Reject closes a proposed fief the owner rejected.
func (s *Fiefs) Reject(ctx context.Context, id fiefs.ID) error {
	return s.move(ctx, id, fiefs.EventReject, (*fiefs.Fief).Reject)
}

// Withdraw closes a proposed fief its proposer withdrew.
func (s *Fiefs) Withdraw(ctx context.Context, id fiefs.ID) error {
	return s.move(ctx, id, fiefs.EventWithdraw, (*fiefs.Fief).Withdraw)
}

// Activate opens an approved fief's lease. It fails with ErrKilled while a
// kill stands over the fief.
func (s *Fiefs) Activate(ctx context.Context, id fiefs.ID) error {
	return s.move(ctx, id, fiefs.EventActivate, (*fiefs.Fief).Activate)
}

// Expire closes an approved fief that was not activated in time, which gives
// its lease back to the sleeve.
func (s *Fiefs) Expire(ctx context.Context, id fiefs.ID) error {
	return s.move(ctx, id, fiefs.EventExpire, (*fiefs.Fief).Expire)
}

// VoidApprovals takes the approvals of the fiefs back when the passkey that signed
// them is removed (D-276): each one approved and not yet active is proposed again
// (fiefs.Fief.VoidApproval). It returns those it voided. An approval already acted
// on stands, so a fief that isn't approved is left as it is, and doing it again
// changes nothing.
//
// The caller says which fiefs, since nothing here knows whose passkey signed what,
// and accepts no approval of that passkey any more by then: this can't see one
// still under way. Called in a transaction, that of the removal, it joins it. Each
// fief is a savepoint, so one that can't be read or stored keeps neither the others
// nor the removal: the error names it, it is still approved, and the caller has to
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
			switch err := s.voidApproval(ctx, id); {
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

// CheckTopUp fails with ErrSleeveCash when the sleeve can't afford a top-up of
// the fief r (D-238): when its leases, this fief's among them, are more than its
// cash. A top-up only gives the fief back what its lease lost, so what the
// leases may hold together covers every top-up of theirs. It changes neither the
// leases nor what the cash counts, so it needs no lock on the sleeve.
func (s *Fiefs) CheckTopUp(ctx context.Context, r *Record) error {
	return s.fits(ctx, r, r.Fief.Budget.Lease().Amount())
}

// voidApproval voids the approval of one fief for a removed passkey.
func (s *Fiefs) voidApproval(ctx context.Context, id fiefs.ID) error {
	const why = fiefs.VoidingPasskeyRemoved
	return s.inTx(ctx, fiefs.EventVoidApproval, func(ctx context.Context) error {
		e := &Event{Kind: "fief." + string(fiefs.EventVoidApproval), Voiding: why}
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

// move applies change, which needs no approval and no cash.
func (s *Fiefs) move(ctx context.Context, id fiefs.ID, event fiefs.Event, change func(*fiefs.Fief) (fiefs.Fief, error)) error {
	e := &Event{Kind: "fief." + string(event)}
	return s.inTx(ctx, event, func(ctx context.Context) error {
		return s.apply(ctx, id, e, nil, func(_ context.Context, r *Record) (fiefs.Fief, *FlowValue, error) {
			next, err := change(&r.Fief)
			return next, nil, err
		})
	})
}

// fund applies change, which may take more of the sleeve's cash. The sleeve is
// locked before the fief, and always in that order.
func (s *Fiefs) fund(ctx context.Context, id fiefs.ID, d *Decision, change changeFunc) error {
	r, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	return s.inTx(ctx, d.Event, func(ctx context.Context) error {
		// A fief never moves to another sleeve, so the one read is still its own.
		if err := s.store.LockSleeve(ctx, r.Sleeve); err != nil {
			return fmt.Errorf("locking the sleeve: %w", err)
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

// checkCash fails with ErrSleeveCash when next takes a lease the sleeve's cash
// doesn't cover with its other leases. The caller holds the sleeve's lock.
func (s *Fiefs) checkCash(ctx context.Context, was *Record, next *fiefs.Fief) error {
	before, after := was.Fief.Budget.Lease().Amount(), next.Budget.Lease().Amount()
	if was.Fief.State != fiefs.StateProposed && after.Amount().Cmp(before.Amount()) <= 0 {
		return nil
	}
	return s.fits(ctx, was, after)
}

// snapshots is how often the sleeve's leases and its cash are read again when a
// fief of the sleeve changed between them.
const snapshots = 10

// leasesAndCash returns what the sleeve's leases but the fief r's add up to and
// the sleeve's cash, both of one moment: a gain compounded between the two would
// raise one and not the other. No fief is held for it, so no fill waits. When no
// two readings of the leases around the cash are the same, it fails with
// ErrSleeveBusy.
func (s *Fiefs) leasesAndCash(ctx context.Context, r *Record, c kernel.Currency) (Commitment, error) {
	before, err := s.store.Leased(ctx, r.Sleeve, c, r.Fief.ID)
	if err != nil {
		return Commitment{}, fmt.Errorf("adding up the sleeve's leases: %w", err)
	}
	for range snapshots {
		cash, err := s.cash.SleeveCash(ctx, r.Sleeve, c)
		if err != nil {
			return Commitment{}, fmt.Errorf("asking for the sleeve's cash: %w", err)
		}
		after, err := s.store.Leased(ctx, r.Sleeve, c, r.Fief.ID)
		if err != nil {
			return Commitment{}, fmt.Errorf("adding up the sleeve's leases: %w", err)
		}
		if after.Changes == before.Changes {
			return Commitment{Leases: after.Total, Cash: cash}, nil
		}
		before = after
	}
	return Commitment{}, ErrSleeveBusy
}

// fits fails with ErrSleeveCash unless the fief r's lease, as lease, and the
// sleeve's others are within the sleeve's cash.
func (s *Fiefs) fits(ctx context.Context, r *Record, lease kernel.Money) error {
	now, err := s.leasesAndCash(ctx, r, lease.Currency())
	if err != nil {
		return err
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
	if event != "fief."+string(fiefs.EventApprove) && event != "fief."+string(fiefs.EventActivate) {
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
	e.Fief, e.At = id, at
	return s.publish(ctx, e)
}

// publish puts e in the outbox.
func (s *Fiefs) publish(ctx context.Context, e *Event) error {
	if err := s.outbox.Enqueue(ctx, []Event{*e}); err != nil {
		return fmt.Errorf("enqueuing the event: %w", err)
	}
	return nil
}
