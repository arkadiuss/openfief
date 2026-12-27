package main

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// limitOf are the settings of a fief whose gains are swept, with a drawdown limit of percent.
func limitOf(percent int64) func(*testing.T) *fiefs.Settings {
	return func(*testing.T) *fiefs.Settings {
		return &fiefs.Settings{Gains: fiefs.GainsSweep, DrawdownLimit: kernel.NewDecimal(percent, 0)}
	}
}

// compounding is limitOf with gains that raise the lease up to the ceiling.
func compounding(ceiling string, percent int64) func(*testing.T) *fiefs.Settings {
	return func(t *testing.T) *fiefs.Settings {
		t.Helper()
		return &fiefs.Settings{Gains: fiefs.GainsCompound, Ceiling: zloty(t, ceiling), DrawdownLimit: kernel.NewDecimal(percent, 0)}
	}
}

// askSettings asks for the settings of fief-1, whose own are sweep and 20%.
func askSettings(to func(*testing.T) *fiefs.Settings) func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error) {
	return func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
		t.Helper()
		return w.served.asking.AskSettingsChange(t.Context(), ownerSessionID, "fief-1", to(t))
	}
}

// settingsRules are what keeps an approval of looser settings from being taken.
func settingsRules() map[string]refusedChange {
	const kind = "settings change"
	sets := func(to func(*testing.T) *fiefs.Settings) func(*testing.T, *fiefApprovalWorld) {
		return func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			_, _, err := w.ledger.ChangeSettings(t.Context(), "fief-1", to(t), newApproval())
			noErr(t, "changing the settings", err)
		}
	}
	return map[string]refusedChange{
		"settings: tightened by now": {kind, sets(limitOf(15)), "changed_since", ""},
		"settings: loosened by now":  {kind, sets(limitOf(30)), "changed_since", ""},
		"settings: those by now":     {kind, sets(limitOf(25)), "changed_since", ""},
		"settings: it compounds":     {kind, sets(compounding("9000", 20)), "changed_since", ""},
		"settings: suspended by now": {kind, suspends(fiefs.SuspensionReconciliation), "fief_state", ""},
		"settings: a larger lease": {kind, func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			noErr(t, "changing the lease", leaseTo("6000")(t.Context(), t, w.ledgerFixture, "fief-1", newApproval()))
		}, "changed_since", ""},
		"settings: another mode": {kind, func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			noErr(t, "lowering the mode", modeTo(fiefs.ModeDraftOnly)(t.Context(), t, w.ledgerFixture, "fief-1", ""))
		}, "changed_since", ""},
		"settings: a kill stands": {kind, func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.records(t, fiefsapp.Scope{Agent: "agent-1"}) }, "kill", ""},
	}
}

// TestOneLooserSettingNeedsTheApprovalOfAll checks that a change which loosens one setting and
// tightens another is asked for, signed and made as a whole: nothing of it holds before the
// owner signs, nor can the part that tightens be made on its own with the rest in it (D-265).
func TestOneLooserSettingNeedsTheApprovalOfAll(t *testing.T) {
	t.Parallel()
	for name, to := range map[string]func(*testing.T) *fiefs.Settings{
		"a ceiling and a narrower limit": compounding("9000", 15),
		"a wider limit and gains swept":  limitOf(30),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			w.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			if to(t).Gains == fiefs.GainsSweep {
				w.compoundsTo(t, "9000")
			}
			before := w.get(t, "fief-1")
			was := before.Fief.Settings()
			if _, _, err := w.ledger.ChangeSettings(t.Context(), "fief-1", to(t), ""); !errors.Is(err, fiefs.ErrApprovalNeeded) {
				t.Errorf("without an approval: %v, want ErrApprovalNeeded", err)
			}
			id, err := askSettings(to)(t, w)
			noErr(t, "asking", err)
			if now := w.get(t, "fief-1"); now.Version != before.Version {
				t.Errorf("asking changed the settings from %+v to %+v", was, now.Fief.Settings())
			}
			w.wantTaken(t, id)
			w.wantActiveWith(t, to(t))
		})
	}
}

// wantActiveWith fails the test unless fief-1 is active with the settings.
func (w *fiefApprovalWorld) wantActiveWith(t *testing.T, want *fiefs.Settings) {
	t.Helper()
	now := w.get(t, "fief-1")
	if now.Fief.State != fiefs.StateActive {
		t.Errorf("the fief is %s, want it active", now.Fief.State)
	}
	got := now.Fief.Settings()
	if got.Gains != want.Gains || !got.DrawdownLimit.Equal(want.DrawdownLimit) || got.Ceiling.Amount().Cmp(want.Ceiling.Amount()) != 0 {
		t.Errorf("the settings are %+v, want %+v", got, want)
	}
}

// TestSettingsToAskFor checks which settings are never put before the owner: those that loosen
// nothing, a ceiling below the lease, and looser ones of a suspended fief, which gets them only
// as it is made active again (D-270).
func TestSettingsToAskFor(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		before func(*testing.T, *fiefApprovalWorld)
		to     func(*testing.T) *fiefs.Settings
		want   error
	}{
		"those it has":              {openIn(fiefs.ModeAutotrade), limitOf(20), fiefsapp.ErrNoApprovalNeeded},
		"a narrower limit":          {openIn(fiefs.ModeAutotrade), limitOf(10), fiefsapp.ErrNoApprovalNeeded},
		"no limit":                  {openIn(fiefs.ModeAutotrade), compounding("9000", 0), fiefs.ErrInvalidFief},
		"a limit above all of it":   {openIn(fiefs.ModeAutotrade), limitOf(101), fiefs.ErrInvalidFief},
		"a ceiling below the lease": {openIn(fiefs.ModeAutotrade), compounding("4000", 20), fiefs.ErrAboveCeiling},
		"a fief not approved":       {proposed, limitOf(30), fiefs.ErrTransition},
		"a suspended fief":          {suspended, limitOf(30), fiefs.ErrNotActive},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			tt.before(t, w)
			if _, err := askSettings(tt.to)(t, w); !errors.Is(err, tt.want) {
				t.Errorf("asking: %v, want %v", err, tt.want)
			}
			if n := one[int](t, w.ledgerFixture, "SELECT count(*) FROM identity.approvals"); n != 0 {
				t.Errorf("%d requests are stored, want none", n)
			}
		})
	}
}

// TestNarrowerLimitOfAnApprovalSuspends checks that settings the owner approves suspend a fief
// that is past their narrower drawdown limit by then, at once and with the approval used.
func TestNarrowerLimitOfAnApprovalSuspends(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	id, err := askSettings(compounding("9000", 15))(t, w)
	noErr(t, "asking", err)
	w.sources.worth = map[fiefs.ID]kernel.Money{"fief-1": zloty(t, "4100")}
	w.wantTaken(t, id)
	if f := w.get(t, "fief-1").Fief; f.State != fiefs.StateSuspended || !f.SuspendedAtLimit() {
		t.Errorf("the fief is %s for %s, want it suspended at its limit", f.State, f.Suspension)
	}
}

// TestCeilingBelowTheLeaseByThen checks that a lower ceiling the lease has grown past since the
// owner was asked ends the request by the rule of the ceiling.
func TestCeilingBelowTheLeaseByThen(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	w.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	w.compoundsTo(t, "9000")
	id, err := askSettings(compounding("6000", 30))(t, w)
	noErr(t, "asking", err)
	noErr(t, "changing the lease", leaseTo("7000")(t.Context(), t, w.ledgerFixture, "fief-1", newApproval()))
	(&refusedChange{rule: "lease_ceiling"}).want(t, w, id)
}
