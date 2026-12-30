package main

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// TestTighteningNamesTheOwnersSession lowers a fief's mode and tightens its settings and its rules without
// an approval: the audit entry of each names the owner's session (D-250). None of it is done in nobody's
// session, and none of it gives more.
func TestTighteningNamesTheOwnersSession(t *testing.T) {
	t.Parallel()
	f, ctx := newLedgerFixture(t), t.Context()
	f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	tighter := &fiefs.RuleChange{Seen: 1, To: *f.rules(t, func(s *fiefs.RuleSpec) { s.MaxIntents = 5 })}
	changes := map[string]func(by fiefsapp.OwnerSessionID) error{
		"change_mode": func(by fiefsapp.OwnerSessionID) error {
			return errOf(f.ledger.LowerMode(ctx, "fief-1", fiefs.ModeDraftOnly, by))
		},
		"change_settings": func(by fiefsapp.OwnerSessionID) error {
			_, _, err := f.ledger.TightenSettings(ctx, "fief-1", limitOf(20)(t), limitOf(15)(t), by)
			return err //nolint:wrapcheck // the test reads the ledger's own error
		},
		"change_rules": func(by fiefsapp.OwnerSessionID) error { return f.fiefs.TightenRules(ctx, "fief-1", tighter, by) },
	}
	const entries = `SELECT count(*) FROM river.river_job WHERE queue = 'audit' AND args::text LIKE '%' || $1 || '%' AND args::text LIKE '%' || $2 || '%'`
	for change, do := range changes {
		if err := do(""); !errors.Is(err, fiefs.ErrOwnerNeeded) {
			t.Errorf("%s in nobody's session: %v, want %v", change, err, fiefs.ErrOwnerNeeded)
		}
		noErr(t, change, do(ownerSessionID))
		if n := one[int](t, f, entries, change, string(ownerSessionID)); n != 1 {
			t.Errorf("%d audit entries of %s name the owner's session, want 1", n, change)
		}
	}
	if _, err := f.ledger.LowerMode(ctx, "fief-1", fiefs.ModeAutotrade, ownerSessionID); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("a more autonomous mode: %v, want %v", err, fiefs.ErrApprovalNeeded)
	}
	if _, _, err := f.ledger.TightenSettings(ctx, "fief-1", limitOf(15)(t), limitOf(30)(t), ownerSessionID); !errors.Is(err, fiefs.ErrApprovalNeeded) {
		t.Errorf("a wider limit: %v, want %v", err, fiefs.ErrApprovalNeeded)
	}
	if _, _, err := f.ledger.TightenSettings(ctx, "fief-1", limitOf(20)(t), limitOf(10)(t), ownerSessionID); !errors.Is(err, fiefsapp.ErrSettingsChanged) {
		t.Errorf("settings the owner didn't see: %v, want %v", err, fiefsapp.ErrSettingsChanged)
	}
}
