package app

import (
	"context"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/ledger"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
)

// CatchUps tells which sources of market data are still delivering the
// history they already hold, such as a new connector instance.
type CatchUps interface {
	CatchingUp(ctx context.Context, source string) (bool, error)
}

// WithCatchUps lets a valuation status say which of the inputs it lacks are
// still loading. Without it, none is.
func WithCatchUps(c CatchUps) Option {
	return func(v *Views) { v.catchUps = c }
}

// status returns account's valuation status, with each input that is on its
// way marked as loading (markLoading).
func (v *Views) status(ctx context.Context, account ledger.AccountID) (valuationapp.ValuationStatus, error) {
	s, err := v.statuses.Status(ctx, account)
	if err != nil {
		return valuationapp.ValuationStatus{}, fmt.Errorf("loading valuation status: %w", err)
	}
	s.Account = account
	one := []valuationapp.ValuationStatus{s}
	if err := v.markLoading(ctx, one); err != nil {
		return valuationapp.ValuationStatus{}, err
	}
	return one[0], nil
}

// markLoading marks each input of statuses whose source is catching up, and
// asks about each source once.
func (v *Views) markLoading(ctx context.Context, statuses []valuationapp.ValuationStatus) error {
	if v.catchUps == nil {
		return nil
	}
	loading := map[string]bool{"": false}
	for i := range statuses {
		s := &statuses[i]
		missing := slices.Clone(s.Missing)
		for j := range missing {
			src := missing[j].Source
			if _, asked := loading[src]; !asked {
				is, err := v.catchUps.CatchingUp(ctx, src)
				if err != nil {
					return fmt.Errorf("loading valuation status: whether %s is catching up: %w", src, err)
				}
				loading[src] = is
			}
			missing[j].Loading = loading[src]
		}
		s.Missing = missing
	}
	return nil
}
