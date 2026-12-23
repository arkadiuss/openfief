package app

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// Fiefs are the use cases that change a fief and none of its intents. Each
// runs in one transaction with its events, so a failure anywhere changes
// nothing (D-248).
type Fiefs struct {
	store  Store
	cash   SleeveCash
	flows  FlowValuer
	outbox Outbox
	now    func() time.Time
}

// New returns the use cases over store, with the sleeves' cash told by cash,
// a fief's value around a lease change by flows, the events put in outbox and the time taken from now.
func New(store Store, cash SleeveCash, flows FlowValuer, outbox Outbox, now func() time.Time) *Fiefs {
	return &Fiefs{store: store, cash: cash, flows: flows, outbox: outbox, now: now}
}

// Proposal is a new fief as the owner or an agent proposes it: a lease of a
// sleeve's to one agent for one thesis (D-239).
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
	at := s.now().UTC()
	r := &Record{Fief: f, Agent: p.Agent, Sleeve: p.Sleeve, Thesis: p.Thesis}
	err = s.store.InTx(ctx, func(ctx context.Context) error {
		if bad := s.store.Insert(ctx, r, at); bad != nil {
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
// another, so two can't count the same cash. on says whether the fief's account
// has a trading connection: which modes that allows (P-75) is the domain's to
// say, and until it does, on is only kept with the decision.
func (s *Fiefs) Approve(ctx context.Context, id fiefs.ID, terms *fiefs.Terms, on Connection) error {
	if err := on.Check(); err != nil {
		return fmt.Errorf("approving a fief: %w", err)
	}
	t := *terms
	t.Account = fiefs.Connection(on)
	return s.fund(ctx, id, &Decision{Event: fiefs.EventApprove, Approval: t.Approval, Connection: on}, func(_ context.Context, r *Record) (fiefs.Fief, error) { return r.Fief.Approve(&t) })
}

// ChangeLease changes an active fief's lease on the owner's approval by
// (fiefs.Fief.ChangeLease). A raise is checked against the sleeve's cash as a
// new fief is; lowering isn't, since it only makes room.
func (s *Fiefs) ChangeLease(ctx context.Context, id fiefs.ID, l fiefs.Lease, by fiefs.Approval) error {
	return s.fund(ctx, id, &Decision{Event: fiefs.EventChangeLease, Approval: by}, func(ctx context.Context, r *Record) (fiefs.Fief, error) {
		now, err := s.flows.Valuation(ctx, r)
		if err != nil {
			return fiefs.Fief{}, fmt.Errorf("%w: %w", ErrFlowUnvalued, err)
		}
		next, _, err := r.Fief.ChangeLease(l, by, &now)
		return next, err //nolint:wrapcheck // the caller says which change failed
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

// Activate opens an approved fief's lease. It fails with ErrGlobalKill while a
// global kill stands.
func (s *Fiefs) Activate(ctx context.Context, id fiefs.ID) error {
	return s.move(ctx, id, fiefs.EventActivate, (*fiefs.Fief).Activate)
}

// Expire closes an approved fief that was not activated in time, which gives
// its lease back to the sleeve.
func (s *Fiefs) Expire(ctx context.Context, id fiefs.ID) error {
	return s.move(ctx, id, fiefs.EventExpire, (*fiefs.Fief).Expire)
}

// Close closes an active or suspended fief that holds nothing and reserves
// nothing (fiefs.Fief.Close), so it has no intent left open either.
func (s *Fiefs) Close(ctx context.Context, id fiefs.ID) error {
	return s.move(ctx, id, fiefs.EventClose, (*fiefs.Fief).Close)
}

// move applies change, which needs no approval and no cash.
func (s *Fiefs) move(ctx context.Context, id fiefs.ID, event fiefs.Event, change func(*fiefs.Fief) (fiefs.Fief, error)) error {
	e := &Event{Kind: "fief." + string(event)}
	return s.inTx(ctx, event, func(ctx context.Context) error {
		return s.apply(ctx, id, e, nil, func(_ context.Context, r *Record) (fiefs.Fief, error) { return change(&r.Fief) })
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
		return s.apply(ctx, id, &Event{Kind: "fief." + string(d.Event), Approval: d.Approval}, d, func(ctx context.Context, r *Record) (fiefs.Fief, error) {
			next, err := change(ctx, r)
			if err != nil {
				return fiefs.Fief{}, err
			}
			if err := s.checkCash(ctx, r, &next); err != nil {
				return fiefs.Fief{}, err
			}
			return next, nil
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
	c := after.Currency()
	others, err := s.store.Leased(ctx, was.Sleeve, c, next.ID)
	if err != nil {
		return fmt.Errorf("adding up the sleeve's leases: %w", err)
	}
	total, err := others.Add(after)
	if err != nil {
		return fmt.Errorf("adding up the sleeve's leases: %w", err)
	}
	cash, err := s.cash.SleeveCash(ctx, was.Sleeve, c)
	if err != nil {
		return fmt.Errorf("asking for the sleeve's cash: %w", err)
	}
	over, err := total.Cmp(cash)
	if err != nil {
		return fmt.Errorf("comparing with the sleeve's cash: %w", err)
	}
	if over > 0 {
		return ErrSleeveCash
	}
	return nil
}

// changeFunc computes a fief's next state inside the transaction that stores
// it.
type changeFunc func(ctx context.Context, r *Record) (fiefs.Fief, error)

// inTx runs fn in one transaction and says which change failed.
func (s *Fiefs) inTx(ctx context.Context, event fiefs.Event, fn func(context.Context) error) error {
	if err := s.store.InTx(ctx, fn); err != nil {
		return fmt.Errorf("changing a fief (%s): %w", event, err)
	}
	return nil
}

// apply locks the fief id, changes it and stores it with the event e and the
// decision d, if it is one.
func (s *Fiefs) apply(ctx context.Context, id fiefs.ID, e *Event, d *Decision, change changeFunc) error {
	stands, err := s.store.GlobalKillStands(ctx)
	if err != nil {
		return fmt.Errorf("reading the global kill: %w", err)
	}
	r, err := s.store.Lock(ctx, id)
	if err != nil {
		return fmt.Errorf("locking the fief: %w", err)
	}
	next, err := change(ctx, &r)
	if err != nil {
		return err
	}
	if err := CheckActivation(stands, &r.Fief, &next); err != nil {
		return err
	}
	at := s.now().UTC()
	c := &Change{Was: &r, Next: next, Lots: r.Lots, Decision: d, At: at}
	if err := c.ValueFlow(ctx, s.flows); err != nil {
		return err
	}
	if err := s.store.Save(ctx, c); err != nil {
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
