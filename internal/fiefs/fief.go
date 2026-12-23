package fiefs

import (
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// Errors about a fief as a whole.
var (
	// ErrInvalidFief reports a fief proposed without an ID, or a suspension
	// without one of P-24's causes.
	ErrInvalidFief = errors.New("invalid fief")
	// ErrNotActive reports a reservation asked of a fief that is not active:
	// only an active fief's token is valid (P-24).
	ErrNotActive = errors.New("the fief is not active")
	// ErrBudgetClosed reports a fill or a release booked to a fief whose lease
	// is not open, or a sale booked to a fief that no longer owns its
	// holdings.
	ErrBudgetClosed = errors.New("the fief's budget is not open")
	// ErrNotSettled reports closing a fief that still holds a reservation or
	// holdings: P-24 closes a fief only once its holdings are exited and its
	// capital returned.
	ErrNotSettled = errors.New("the fief still holds reservations or holdings")
)

// ID identifies a fief.
type ID string

// Fief is a revocable capital lease from the offensive sleeve to one agent
// for one thesis (glossary: Fief). It carries its state in the lifecycle of
// P-24 and the budget of its lease (P-12); the other attributes P-26 lists, such
// as its token scope and approval tier, come with the code that uses them.
// Not decided.
type Fief struct {
	ID    ID
	State State
	// Suspension is why the fief is suspended, while it is.
	Suspension Suspension
	Budget     Budget
}

// Propose returns a new fief in state proposed, with the lease asked for and
// nothing reserved (P-24).
func Propose(id ID, lease Lease) (Fief, error) {
	if id == "" {
		return Fief{}, fmt.Errorf("%w: a fief needs an ID", ErrInvalidFief)
	}
	if lease.Currency().IsZero() {
		return Fief{}, fmt.Errorf("%w: a fief needs a lease", ErrInvalidLease)
	}
	return Fief{ID: id, State: StateProposed, Budget: NewBudget(lease)}, nil
}

// Approve moves a proposed fief to approved.
func (f *Fief) Approve() (Fief, error) { return f.move(EventApprove) }

// Reject closes a proposed fief the owner rejected.
func (f *Fief) Reject() (Fief, error) { return f.move(EventReject) }

// Withdraw closes a proposed fief its proposer withdrew.
func (f *Fief) Withdraw() (Fief, error) { return f.move(EventWithdraw) }

// Activate moves an approved fief to active: its token is issued and its lease
// opened.
func (f *Fief) Activate() (Fief, error) { return f.move(EventActivate) }

// Expire closes an approved fief that was not activated in time.
func (f *Fief) Expire() (Fief, error) { return f.move(EventExpire) }

// ChangeLease replaces an active fief's lease after the owner approved the
// change. A lease below what the fief uses fails with ErrNotAvailable.
func (f *Fief) ChangeLease(l Lease) (Fief, error) {
	next, err := f.move(EventChangeLease)
	if err != nil {
		return Fief{}, err
	}
	budget, err := f.Budget.ChangeLease(l)
	if err != nil {
		return Fief{}, err
	}
	next.Budget = budget
	return next, nil
}

// Suspend suspends an active fief for one of P-24's causes.
func (f *Fief) Suspend(why Suspension) (Fief, error) {
	if !slices.Contains(Suspensions(), why) {
		return Fief{}, fmt.Errorf("%w: unknown cause of a suspension", ErrInvalidFief)
	}
	next, err := f.move(EventSuspend)
	if err != nil {
		return Fief{}, err
	}
	next.Suspension = why
	return next, nil
}

// Reapprove makes a suspended fief active again, on the owner's approval.
func (f *Fief) Reapprove() (Fief, error) { return f.move(EventReapprove) }

// Revoke withdraws an active or suspended fief's authority for good. It
// leaves the budget as it is: fills and releases of orders still at the broker
// are booked after it, and the holdings pass to the owner outside the fief.
func (f *Fief) Revoke() (Fief, error) { return f.move(EventRevoke) }

// Close ends an active or suspended fief whose holdings are exited and
// capital returned, and fails with ErrNotSettled while its budget holds a
// reservation or holdings.
func (f *Fief) Close() (Fief, error) {
	next, err := f.move(EventClose)
	if err != nil {
		return Fief{}, err
	}
	if !f.Budget.Settled() {
		return Fief{}, ErrNotSettled
	}
	return next, nil
}

// Reserve holds notional of the lease for one intent. Only an active fief
// reserves (P-24); Budget.Reserve says the rest.
func (f *Fief) Reserve(id ReservationID, notional kernel.Money) (Fief, error) {
	if f.State != StateActive {
		return Fief{}, fmt.Errorf("%w: %s", ErrNotActive, f.State)
	}
	budget, err := f.Budget.Reserve(id, notional)
	if err != nil {
		return Fief{}, err
	}
	next := *f
	next.Budget = budget
	return next, nil
}

// Commit books a fill. It works in every state an order can still be at the
// broker in, active, suspended and revoked, since a fill the broker made has
// to be booked; Budget.Commit says the rest.
func (f *Fief) Commit(id ReservationID, p Purchase) (Fief, error) {
	if err := f.budgetOpen(StateActive, StateSuspended, StateRevoked); err != nil {
		return Fief{}, err
	}
	budget, err := f.Budget.Commit(id, p)
	if err != nil {
		return Fief{}, err
	}
	next := *f
	next.Budget = budget
	return next, nil
}

// Release ends a reservation, in the same states as Commit, since a
// cancellation always goes through; Budget.Release says the rest.
func (f *Fief) Release(id ReservationID) (Fief, kernel.Money, error) {
	if err := f.budgetOpen(StateActive, StateSuspended, StateRevoked); err != nil {
		return Fief{}, kernel.Money{}, err
	}
	budget, released, err := f.Budget.Release(id)
	if err != nil {
		return Fief{}, kernel.Money{}, err
	}
	next := *f
	next.Budget = budget
	return next, released, nil
}

// Sell books a sale of the fief's holdings while the fief owns them: active
// or suspended (P-24's suspended to closed exits them). It returns what is
// swept to the offensive sleeve; Budget.Sell says the rest.
func (f *Fief) Sell(s *Sale) (Fief, kernel.Money, error) {
	if err := f.budgetOpen(StateActive, StateSuspended); err != nil {
		return Fief{}, kernel.Money{}, err
	}
	budget, swept, err := f.Budget.Sell(s)
	if err != nil {
		return Fief{}, kernel.Money{}, err
	}
	next := *f
	next.Budget = budget
	return next, swept, nil
}

// move applies event to the fief's state, and clears the cause of a
// suspension once the fief leaves suspended.
func (f *Fief) move(event Event) (Fief, error) {
	to, err := Transition(f.State, event)
	if err != nil {
		return Fief{}, err
	}
	next := *f
	next.State = to
	if to != StateSuspended {
		next.Suspension = ""
	}
	return next, nil
}

// budgetOpen fails with ErrBudgetClosed unless the fief is in one of states.
func (f *Fief) budgetOpen(states ...State) error {
	if !slices.Contains(states, f.State) {
		return fmt.Errorf("%w: %s", ErrBudgetClosed, f.State)
	}
	return nil
}
