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

// Errors of a cash flow's values.
var (
	// ErrFlowUnvalued reports a change that needs the fief's peak and value when
	// they aren't known: they can't be read, or an earlier flow has no value yet,
	// so the peak isn't what it should be (D-272).
	ErrFlowUnvalued = errors.New("the fief's value around a cash flow isn't known")
	// ErrNoFlowWaits reports a value for a flow that has one, or that isn't a
	// flow of the fief that moved money.
	ErrNoFlowWaits = errors.New("no such cash flow waits for its value")
	// ErrFlowOrder reports a value for a flow while an earlier one of the fief
	// has none: each peak is worked out from the one before.
	ErrFlowOrder = errors.New("an earlier cash flow has no value yet")
	// ErrPeakLowered reports a peak below the one the fief's last flow left. A
	// peak is never reset (D-267).
	ErrPeakLowered = errors.New("the fief's peak is below the one its last cash flow left")
)

// FlowKind says what a cash flow of a fief is.
type FlowKind string

// The kinds of flow, a closed set.
const (
	// FlowOpened: the fief's lease opened.
	FlowOpened FlowKind = "opened"
	// FlowRaised and FlowLowered: the owner changed the lease.
	FlowRaised  FlowKind = "raised"
	FlowLowered FlowKind = "lowered"
	// FlowCompounded: a gain raised the lease and stayed in the fief.
	FlowCompounded FlowKind = "compounded"
	// FlowSwept: a gain went to the sleeve.
	FlowSwept FlowKind = "swept"
	// FlowToppedUp: a top-up filled the shortfall, by this much.
	FlowToppedUp FlowKind = "topped_up"
)

// MovesValue says whether the flow moves money into or out of an open fief, so
// its value and its peak change with it (D-272). A lease that opens has no value
// before it, and a compounded gain moves nothing.
func (k FlowKind) MovesValue() bool { return k != FlowOpened && k != FlowCompounded }

// Flow is one cash flow of a fief or change of its lease. Its amount is
// positive.
type Flow struct {
	Kind   FlowKind
	Amount kernel.Money
}

// moved returns what the flow moved into the fief, negative for what left it.
func (f *Flow) moved() kernel.Money {
	if f.Kind == FlowSwept || f.Kind == FlowLowered {
		return f.Amount.Neg()
	}
	return f.Amount
}

// FlowID identifies a stored flow. A fief's flows are numbered in order.
type FlowID int64

// StoredFlow is a flow as the store keeps it, with the fill whose gain it is,
// if it is one.
type StoredFlow struct {
	Flow

	ID   FlowID
	Fief fiefs.ID
	Fill fiefs.FillID
	At   time.Time
}

// FlowValue is a fief's value just before and just after a flow, at the same
// prices, and its peak after it (D-272).
type FlowValue struct {
	Before kernel.Money
	After  kernel.Money
	Peak   kernel.Money
}

// ValueAround returns the value around a flow that took the fief from before to
// after, as the domain scaled it (fiefs.Valuation.Flow).
func ValueAround(before, after *fiefs.Valuation) *FlowValue {
	return &FlowValue{Before: before.Value, After: after.Value, Peak: after.Peak}
}

// Valuer tells what a fief is worth, which is outside this context: its peak,
// the highest value since r.Peak, the one its last flow left, and its value.
type Valuer interface {
	// Valuation returns the fief's peak and value now. It is asked inside a
	// transaction, so it makes no network call.
	Valuation(ctx context.Context, r *Record) (fiefs.Valuation, error)
	// BeforeFlow returns the fief's peak and value just before the flow f, which
	// is stored already: a sweep's with its fill booked and the gain still in the
	// fief. r is the fief as it is now. It is asked outside any transaction.
	BeforeFlow(ctx context.Context, r *Record, f *StoredFlow) (fiefs.Valuation, error)
}

// Valuation returns the fief's peak and value now, which any step that compares
// or moves its peak needs. It fails with ErrFlowUnvalued while a flow of the
// fief has no value, since the peak isn't moved for it yet.
func (s *Fiefs) Valuation(ctx context.Context, r *Record) (fiefs.Valuation, error) {
	if r.Unvalued {
		return fiefs.Valuation{}, fmt.Errorf("%w: an earlier one", ErrFlowUnvalued)
	}
	now, err := s.valuer.Valuation(ctx, r)
	if err != nil {
		return fiefs.Valuation{}, fmt.Errorf("%w: %w", ErrFlowUnvalued, err)
	}
	if err := r.checkPeak(&now); err != nil {
		return fiefs.Valuation{}, err
	}
	return now, nil
}

// checkPeak fails with ErrPeakLowered when the peak of v is below the one the
// fief's last flow left.
func (r *Record) checkPeak(v *fiefs.Valuation) error {
	if r.Peak.IsZero() {
		return nil
	}
	cmp, err := v.Peak.Cmp(r.Peak)
	if err != nil {
		return fmt.Errorf("comparing the fief's peaks: %w", err)
	}
	if cmp < 0 {
		return ErrPeakLowered
	}
	return nil
}

// UnvaluedFlows returns the flows of the fief that moved money and have no value
// yet, oldest first, or with no fief those of every fief. Only a sweep is ever
// among them: its fill is booked whether or not the fief can be valued.
func (s *Fiefs) UnvaluedFlows(ctx context.Context, fief fiefs.ID) ([]StoredFlow, error) {
	out, err := s.store.UnvaluedFlows(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("listing the cash flows with no value: %w", err)
	}
	return out, nil
}

// ValueFlow gives the fief's flow id its value, once: before is the fief's peak
// and value just before it (Valuer.BeforeFlow), which the domain scales by what
// the flow moved (fiefs.Valuation.Flow, D-272). It fails with ErrNoFlowWaits for a
// flow that has its value and with ErrFlowOrder while an earlier one has none.
func (s *Fiefs) ValueFlow(ctx context.Context, fief fiefs.ID, id FlowID, before *fiefs.Valuation) error {
	err := s.store.InTx(ctx, func(ctx context.Context) error {
		r, err := s.store.Lock(ctx, fief)
		if err != nil {
			return fmt.Errorf("locking the fief: %w", err)
		}
		waiting, err := s.store.UnvaluedFlows(ctx, fief)
		if err != nil {
			return fmt.Errorf("listing the cash flows with no value: %w", err)
		}
		f, err := nextFlow(waiting, id)
		if err != nil {
			return err
		}
		if bad := r.checkPeak(before); bad != nil {
			return bad
		}
		after, err := before.Flow(f.moved())
		if err != nil {
			return fmt.Errorf("moving the peak: %w", err)
		}
		at, err := s.now(ctx)
		if err != nil {
			return err
		}
		if err := s.store.SaveFlowValue(ctx, id, ValueAround(before, &after), at); err != nil {
			return fmt.Errorf("storing the value: %w", err)
		}
		return s.publish(ctx, &Event{Kind: "flow.valued", Fief: fief, Fill: f.Fill, At: at})
	})
	if err != nil {
		return fmt.Errorf("valuing a cash flow: %w", err)
	}
	return nil
}

// nextFlow returns the flow id, which must be the oldest of waiting.
func nextFlow(waiting []StoredFlow, id FlowID) (*StoredFlow, error) {
	i := slices.IndexFunc(waiting, func(f StoredFlow) bool { return f.ID == id })
	switch {
	case i < 0:
		return nil, ErrNoFlowWaits
	case i > 0:
		return nil, ErrFlowOrder
	}
	return &waiting[0], nil
}

// ValueFlows gives every flow of the fief that has no value yet its own, oldest
// first, as the Valuer tells it, and stops at the first it can't. It is safe to
// repeat, and at the same time as another.
func (s *Fiefs) ValueFlows(ctx context.Context, fief fiefs.ID) error {
	waiting, err := s.UnvaluedFlows(ctx, fief)
	if err != nil {
		return err
	}
	for i := range waiting {
		// Read anew each time: each flow leaves the peak the next one starts from.
		r, err := s.Get(ctx, fief)
		if err != nil {
			return err
		}
		before, err := s.valuer.BeforeFlow(ctx, &r, &waiting[i])
		if err != nil {
			return fmt.Errorf("%w: %w", ErrFlowUnvalued, err)
		}
		if err := s.ValueFlow(ctx, fief, waiting[i].ID, &before); err != nil && !errors.Is(err, ErrNoFlowWaits) {
			return err
		}
	}
	return nil
}

// Flows returns the cash flows of c, worked out from the two fiefs and the
// fill's booking, so that no use case can change a lease or a shortfall and
// leave its flow out. At most one of them moves value.
func (c *Change) Flows() []Flow {
	if c.Fill != nil {
		k := &c.Fill.Booking
		return positive(Flow{FlowCompounded, k.Compounded}, Flow{FlowSwept, k.Swept})
	}
	was, next := c.Was.Fief.Budget.Lease().Amount(), c.Next.Budget.Lease().Amount()
	if c.Was.Fief.State == fiefs.StateApproved && c.Next.State == fiefs.StateActive {
		return positive(Flow{FlowOpened, next})
	}
	less := func(a, b kernel.Money) kernel.Money {
		return kernel.NewMoney(a.Amount().Sub(b.Amount()), next.Currency())
	}
	// Outside a fill, only a top-up lowers the shortfall.
	filled := less(c.Was.Fief.Budget.Usage().Shortfall, c.Next.Budget.Usage().Shortfall)
	return positive(Flow{FlowRaised, less(next, was)}, Flow{FlowLowered, less(was, next)}, Flow{FlowToppedUp, filled})
}

// positive returns the flows of more than nothing.
func positive(fs ...Flow) []Flow {
	var out []Flow
	for i := range fs {
		if fs[i].Amount.Sign() > 0 {
			out = append(out, fs[i])
		}
	}
	return out
}
