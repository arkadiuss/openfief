package postgres_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/jurisdiction"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
)

// TestFeeRulesRoundTrip stores fee rules: an account reads as unset with the
// zero rule until one is stored, a rule with a USD minimum, one without a
// minimum and one that charges nothing read back as stored and set, and saving
// one enqueues its revaluations in its own transaction.
func TestFeeRulesRoundTrip(t *testing.T) {
	t.Parallel()
	store, pool := newStore(t)
	ctx := t.Context()
	read := func(what string, account ledger.AccountID, want jurisdiction.FeeRule, wantSet bool) {
		t.Helper()
		rule, set, err := store.FeeRule(ctx, account)
		check(t, what, want, rule, err)
		check(t, what+", set", wantSet, set, nil)
	}
	read("before any", acc1, jurisdiction.FeeRule{}, false)

	want := jurisdiction.FeeRule{Rate: dec(t, "0.0029"), Minimum: money(t, "5", "USD"), ConversionRate: dec(t, "0.005")}
	if saveErr := store.SaveFeeRule(ctx, acc1, &want, []valuation.Revaluation{reval(t, acc1, "2026-03-02")}); saveErr != nil {
		t.Fatalf("SaveFeeRule: %v", saveErr)
	}
	read("a rule", acc1, want, true)
	zeroMinimum := jurisdiction.FeeRule{Rate: dec(t, "0.001"), Minimum: kernel.NewMoney(kernel.Decimal{}, kernel.Currency{})}
	if saveErr := store.SaveFeeRule(ctx, acc2, &zeroMinimum, nil); saveErr != nil {
		t.Fatalf("SaveFeeRule without a minimum: %v", saveErr)
	}
	read("without a minimum", acc2, zeroMinimum, true)
	if saveErr := store.SaveFeeRule(ctx, acc2, &jurisdiction.FeeRule{}, nil); saveErr != nil {
		t.Fatalf("SaveFeeRule that charges nothing: %v", saveErr)
	}
	read("one that charges nothing", acc2, jurisdiction.FeeRule{}, true)
	if diff := cmp.Diff([]string{"acc-1 available"}, liveJobs(t, pool)); diff != "" {
		t.Errorf("jobs (-want +got):\n%s", diff)
	}
}

// TestOwnerSettingsRoundTrip stores the owner's marginal rate and number
// format: unset until stored, then read back as stored; the rate enqueues
// its revaluations, the format none.
func TestOwnerSettingsRoundTrip(t *testing.T) {
	t.Parallel()
	store, pool := newStore(t)
	ctx := t.Context()
	settings, err := store.ValueSettings(ctx)
	check(t, "settings before any", jurisdiction.Settings{}, settings, err)
	_, chosen, err := store.NumberFormat(ctx)
	check(t, "number format chosen before any", false, chosen, err)

	if saveErr := store.SaveMarginalRate(ctx, dec(t, "0.32"), []valuation.Revaluation{reval(t, acc2, "2026-03-03")}); saveErr != nil {
		t.Fatalf("SaveMarginalRate: %v", saveErr)
	}
	settings, err = store.ValueSettings(ctx)
	check(t, "settings", jurisdiction.Settings{MarginalRate: dec(t, "0.32"), HasMarginalRate: true}, settings, err)

	format := jurisdiction.NumberFormat{Group: jurisdiction.SeparatorDot, Decimal: jurisdiction.SeparatorComma}
	if saveErr := store.SaveNumberFormat(ctx, format); saveErr != nil {
		t.Fatalf("SaveNumberFormat: %v", saveErr)
	}
	got, chosen, err := store.NumberFormat(ctx)
	check(t, "number format", format, got, err)
	check(t, "number format chosen", true, chosen, nil)
	if diff := cmp.Diff([]string{"acc-2 available"}, liveJobs(t, pool)); diff != "" {
		t.Errorf("jobs (-want +got):\n%s", diff)
	}
}
