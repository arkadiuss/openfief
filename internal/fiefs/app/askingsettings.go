package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// SettingsChange is a change of an active fief's gains setting, ceiling and drawdown limit as
// the owner is asked to approve it, with those it has now (D-244, D-265). Loosening one makes
// the whole change one to approve, so it names all three, also what it tightens.
type SettingsChange struct {
	Leased

	// Mode is what the agent does with them on its own.
	Mode fiefs.Mode
	// Lease is the fief's lease, zero for a fief whose gains compound: such a lease moves with
	// every gain, and the ceiling in Was says how far.
	Lease   kernel.Money
	Was, To fiefs.Settings
}

// Same reports whether c and d say the same.
func (c *SettingsChange) Same(d *SettingsChange) bool {
	return c.Leased == d.Leased && c.Mode == d.Mode && sameMoney(c.Lease, d.Lease) && sameSettings(&c.Was, &d.Was) && sameSettings(&c.To, &d.To)
}

func sameSettings(a, b *fiefs.Settings) bool {
	return a.Gains == b.Gains && sameMoney(a.Ceiling, b.Ceiling) && a.DrawdownLimit.Equal(b.DrawdownLimit)
}

// SettingsChanger changes a fief's settings with what a narrower drawdown limit does to it,
// which the execution context does, in the transaction ctx carries.
type SettingsChanger interface {
	ChangeSettings(ctx context.Context, id fiefs.ID, to *fiefs.Settings, by fiefs.Approval) error
}

// AskSettingsChange asks for the approval of the settings to of the active fief id, all three
// as they are to be. A change that loosens none of them needs none, and fails with
// ErrNoApprovalNeeded. A suspended fief gets looser ones with its reactivation
// (ReapprovalTerms).
func (a *Asking) AskSettingsChange(ctx context.Context, owner OwnerSessionID, id fiefs.ID, to *fiefs.Settings) (RequestID, error) {
	out, err := ask(ctx, a, owner, a.settingsChange(id, to), a.requests.RequestSettingsChange)
	if err != nil {
		return "", fmt.Errorf("asking for looser settings: %w", err)
	}
	return out, nil
}

// TakeSettingsChange is TakeNewFief for a change of the settings.
func (a *Asking) TakeSettingsChange(ctx context.Context, by fiefs.Approval, signed *SettingsChange, approve func(context.Context, *SettingsChange) error) error {
	if err := take(ctx, a, by, signed, a.settingsChange(signed.Fief, &signed.To), approve); err != nil {
		return fmt.Errorf("taking the approval of looser settings: %w", err)
	}
	return nil
}

// settingsChange is the change of the settings of the fief id to to.
func (a *Asking) settingsChange(id fiefs.ID, to *fiefs.Settings) *asked[SettingsChange] {
	return &asked[SettingsChange]{
		// It takes no cash, so it holds none.
		hold: func(ctx context.Context) (Record, error) { return a.holdUnkilled(ctx, id) },
		content: func(_ context.Context, r *Record) (*SettingsChange, error) {
			out := &SettingsChange{Leased: leased(r), Mode: r.Fief.Mode, Was: fiefs.Settings{DrawdownLimit: r.Fief.DrawdownLimit}, To: *to}
			out.Was.Gains, out.Was.Ceiling = gainsOf(r)
			lease := r.Fief.Budget.Lease().Amount()
			if out.Was.Gains != fiefs.GainsCompound {
				out.Lease = lease
			}
			if to.Ceiling.IsZero() {
				out.To.Ceiling = kernel.Money{}
			}
			if !out.Was.Loosens(&out.To) {
				return nil, fmt.Errorf("%w: no setting is loosened", ErrNoApprovalNeeded)
			}
			// Gains may have raised the lease since the owner chose the ceiling.
			if c := out.To.Ceiling; c.Currency() == lease.Currency() && c.Amount().Cmp(lease.Amount()) < 0 {
				return nil, fmt.Errorf("%w: the lease is above the new ceiling", fiefs.ErrAboveCeiling)
			}
			return out, nil
		},
		apply: func(ctx context.Context, c *SettingsChange, by fiefs.Approval) error {
			return a.ledger.ChangeSettings(ctx, id, &c.To, by)
		},
		same: (*SettingsChange).Same,
	}
}
