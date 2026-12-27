package main

import (
	"context"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// RequestSettingsChange puts looser settings before the owner.
func (f *fiefApprovals) RequestSettingsChange(ctx context.Context, owner fiefsapp.OwnerSessionID, c *fiefsapp.SettingsChange) (fiefsapp.RequestID, error) {
	return requestFief(ctx, f.approvals, owner, settingsChangeFormat(), c)
}

func settingsChangeFormat() fiefFormat[fiefsapp.SettingsChange, approvals.SettingsChange] {
	return fiefFormat[fiefsapp.SettingsChange, approvals.SettingsChange]{
		kind: approvals.KindSettingsChange, format: approvals.FormatSettingsChange,
		subject: func(c *fiefsapp.SettingsChange) string { return string(c.Fief) }, to: signedLooserSettings, from: looserSettingsOf,
	}
}

// signedLooserSettings returns c in the format the owner signs.
func signedLooserSettings(c *fiefsapp.SettingsChange) approvals.SettingsChange {
	return approvals.SettingsChange{
		Fief: string(c.Fief), Agent: string(c.Agent), Sleeve: string(c.Sleeve), Thesis: signedThesis(&c.Leased), Account: string(c.Account),
		Mode: string(c.Mode), Lease: signedIfAny(c.Lease), Was: signedSettings(&c.Was), To: signedSettings(&c.To),
	}
}

func signedSettings(s *fiefs.Settings) approvals.Settings {
	return approvals.Settings{Gains: string(s.Gains), Ceiling: signedIfAny(s.Ceiling), DrawdownLimit: s.DrawdownLimit.String()}
}

// looserSettingsOf returns the change of the settings that c says.
func looserSettingsOf(c *approvals.SettingsChange) (*fiefsapp.SettingsChange, error) {
	p := &parts{}
	out := &fiefsapp.SettingsChange{
		Leased: leasedOf(c.Fief, c.Agent, c.Sleeve, &c.Thesis, c.Account), Mode: fiefs.Mode(c.Mode),
		Lease: p.money(c.Lease), Was: p.settings(&c.Was), To: p.settings(&c.To),
	}
	return out, p.err
}

func (p *parts) settings(s *approvals.Settings) fiefs.Settings {
	return fiefs.Settings{Gains: fiefs.Gains(s.Gains), Ceiling: p.money(s.Ceiling), DrawdownLimit: part(p, s.DrawdownLimit, kernel.ParseDecimal)}
}

// ChangeSettings changes the fief's settings, and suspends it when it is past a narrower
// drawdown limit already.
func (l fiefLedger) ChangeSettings(ctx context.Context, id fiefs.ID, to *fiefs.Settings, by fiefs.Approval) error {
	_, _, err := l.ledger.ChangeSettings(ctx, id, to, by)
	return err //nolint:wrapcheck // the budget ledger says what failed
}
