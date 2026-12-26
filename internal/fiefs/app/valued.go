package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// Valued is a fief's peak and value now, with how old the prices behind the value are.
type Valued struct {
	fiefs.Valuation

	// Oldest is the day of the oldest close behind the value, zero for a fief that holds
	// nothing.
	Oldest kernel.Date
}

// Valued returns the fief's peak and value now, with the day of the oldest price behind
// it. It fails as Valuation does.
func (s *Fiefs) Valued(ctx context.Context, r *Record) (Valued, error) {
	if r.Unvalued {
		return Valued{}, fmt.Errorf("%w: an earlier one", ErrFlowUnvalued)
	}
	now, err := s.valuer.Valuation(ctx, r)
	if err != nil {
		return Valued{}, fmt.Errorf("%w: %w", ErrFlowUnvalued, err)
	}
	if err := r.checkPeak(&now.Valuation); err != nil {
		return Valued{}, err
	}
	return now, nil
}
