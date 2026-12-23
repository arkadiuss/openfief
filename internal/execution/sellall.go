package execution

import (
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// The decision every sell-all intent carries: the owner's own confirmation,
// not a policy's, allowed it.
const (
	SellAllRule    RuleID = "owner.sell-all"
	SellAllVersion string = "owner-confirmed"
)

// SellAll reserves the owner's sell-all of a suspended or revoked fief
// (fiefs.Fief.SellAll, which says when it is refused) and returns a sale
// intent for each exit, by ISIN: a complete exit of one holding, named by its
// reservation, allowed by SellAllRule. The owner's confirmation is the
// approval, so each intent goes as far as it takes it: a fief in manual mode
// has no trading connection, so its intents await the owner, who places them
// by hand; any other fief's are routed, following approve_each's path,
// whatever mode its agent had, draft_only included (D-245, D-246). Nothing calls it but the owner's confirmation; a
// refused sell-all reserves nothing and returns no intent.
func SellAll(f *fiefs.Fief, r *fiefs.SellAllRequest, fees fiefs.FeeSchedule) (fiefs.Fief, []Intent, error) {
	next, exits, err := f.SellAll(r, fees)
	if err != nil {
		return fiefs.Fief{}, nil, fmt.Errorf("selling all: %w", err)
	}
	mode, path := fiefs.ModeApproveEach, []func(*Intent) (Intent, error){(*Intent).AwaitApproval, (*Intent).Approve}
	if f.Mode == fiefs.ModeManual {
		mode, path = fiefs.ModeManual, []func(*Intent) (Intent, error){(*Intent).AwaitApproval}
	}
	allow, err := NewPolicyDecision(OutcomeAllow, SellAllVersion, SellAllRule)
	if err != nil {
		return fiefs.Fief{}, nil, err
	}
	intents := make([]Intent, 0, len(exits))
	for _, e := range exits {
		i, err := Submit(&Request{
			ID: IntentID(e.Reservation), Fief: f.ID, Instrument: e.Instrument, Side: SideSell,
			Quantity: e.Units, Limit: e.Limit, Mode: mode,
		})
		if err != nil {
			return fiefs.Fief{}, nil, err
		}
		d, err := allow.WithReservation(e.Reservation)
		if err != nil {
			return fiefs.Fief{}, nil, err
		}
		if i, err = i.Reserve(&d); err != nil {
			return fiefs.Fief{}, nil, err
		}
		for _, step := range path {
			if i, err = step(&i); err != nil {
				return fiefs.Fief{}, nil, err
			}
		}
		intents = append(intents, i)
	}
	return next, intents, nil
}
