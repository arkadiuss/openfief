package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// ErrFlowUnvalued reports a change that moves money between a fief and its
// sleeve without the fief's value around it, which the drawdown limit's peak
// needs (P-78).
var ErrFlowUnvalued = errors.New("the fief's value around a cash flow isn't known")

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
// its value and its peak change with it (P-78). A lease that opens has no value
// before it, and a compounded gain moves nothing.
func (k FlowKind) MovesValue() bool { return k != FlowOpened && k != FlowCompounded }

// Flow is one cash flow of a fief or change of its lease. Its amount is
// positive.
type Flow struct {
	Kind   FlowKind
	Amount kernel.Money
}

// FlowValue is a fief's value just before and just after a flow, at the same
// prices, and its peak after it (P-78).
type FlowValue struct {
	Before kernel.Money
	After  kernel.Money
	Peak   kernel.Money
}

// FlowValuer values a fief around a cash flow and moves its peak with it. The
// rule is P-78's and the domain's to work out; this is where it is called.
type FlowValuer interface {
	// Valuation returns the fief's peak and value now, which the domain's own
	// steps ask for. It is asked inside a transaction, so it makes no network
	// call.
	Valuation(ctx context.Context, r *Record) (fiefs.Valuation, error)
	// ValueFlow returns the value of the fief around f, which takes it from was
	// to next. A sweep comes after the fill it is of, so its value before is with
	// the fill booked. It is asked inside the change's transaction, so it makes no
	// network call.
	ValueFlow(ctx context.Context, was *Record, next *fiefs.Fief, f *Flow) (FlowValue, error)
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

// ValueFlow sets c's Value with v when a flow of c moves value, and leaves it
// when none does.
func (c *Change) ValueFlow(ctx context.Context, v FlowValuer) error {
	flows := c.Flows()
	for i := range flows {
		if !flows[i].Kind.MovesValue() {
			continue
		}
		value, err := v.ValueFlow(ctx, c.Was, &c.Next, &flows[i])
		if err != nil {
			return fmt.Errorf("%w: %w", ErrFlowUnvalued, err)
		}
		c.Value = &value
	}
	return nil
}
