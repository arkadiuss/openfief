package agenttest_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"connectrpc.com/connect"

	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
	"github.com/arkadiuss/openfief/sdk/go/openfief/agenttest"
)

func intent(change func(in *openfief.NewIntent)) *openfief.NewIntent {
	in := &openfief.NewIntent{
		ID: "a-1", Instrument: &agentv1.Instrument{Isin: "XX0000000001", Symbol: "SYN"}, Side: agentv1.Side_SIDE_BUY,
		Quantity: "2", LimitPrice: &agentv1.Money{Amount: "10.50", Currency: "PLN"}, ThesisVersion: 1,
	}
	change(in)
	return in
}

// run wakes an agent that does wake, once, and fails the test when it fails.
func run(t *testing.T, setup agenttest.Setup, wake openfief.WakeFunc) *agenttest.Core {
	t.Helper()
	core := agenttest.NewCore(t, setup, wake)
	if err := core.Run(t.Context(), nil); err != nil {
		t.Fatalf("Run: %v", err)
	}
	return core
}

// TestCoreRefusesWhatTheContractDoesNotAllow sends one intent for each part of
// one that may be wrong.
func TestCoreRefusesWhatTheContractDoesNotAllow(t *testing.T) {
	t.Parallel()
	tests := map[string]func(in *openfief.NewIntent){
		"no ID":                 func(in *openfief.NewIntent) { in.ID = "" },
		"an upper-case ID":      func(in *openfief.NewIntent) { in.ID = "A-1" },
		"an ID that starts bad": func(in *openfief.NewIntent) { in.ID = "-a" },
		"an ID of 65":           func(in *openfief.NewIntent) { in.ID = fmt.Sprintf("%065d", 1) },
		"no symbol":             func(in *openfief.NewIntent) { in.Instrument.Symbol = "" },
		"no side":               func(in *openfief.NewIntent) { in.Side = agentv1.Side_SIDE_UNSPECIFIED },
		"nothing to trade":      func(in *openfief.NewIntent) { in.Quantity = "0.00" },
		"a negative quantity":   func(in *openfief.NewIntent) { in.Quantity = "-1" },
		"an exponent":           func(in *openfief.NewIntent) { in.LimitPrice.Amount = "1e3" },
		"no limit price":        func(in *openfief.NewIntent) { in.LimitPrice = nil },
		"no thesis version":     func(in *openfief.NewIntent) { in.ThesisVersion = 0 },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			core := run(t, agenttest.Setup{}, func(ctx context.Context, w *openfief.Wake) error {
				_, err := w.Submit(ctx, intent(change))
				if refused, ok := errors.AsType[*openfief.IntentRefusedError](err); !ok || refused.Refusal != agentv1.IntentRefusal_INTENT_REFUSAL_INVALID {
					t.Errorf("Submit = %v, want it refused as invalid", err)
				}
				return nil
			})
			if len(core.Intents()) != 0 || len(core.Sent()) != 1 {
				t.Errorf("Core took %v of %v", core.Intents(), core.Sent())
			}
		})
	}
}

// TestCorePages: an agent sees every open intent, the latest first, however many
// pages they take, and none that ended.
func TestCorePages(t *testing.T) {
	t.Parallel()
	const n = 205
	core := agenttest.NewCore(t, agenttest.Setup{}, func(ctx context.Context, w *openfief.Wake) error {
		if w.Details().GetId() == "wake-1" {
			return submitMany(ctx, w, n)
		}
		open, err := w.OpenIntents(ctx)
		if err != nil || len(open) != n-1 || open[0].GetId() != "a-203" || open[n-2].GetId() != "a-0" {
			t.Errorf("%d open intents, %v; want %d from a-203 to a-0", len(open), err, n-1)
		}
		return nil
	})
	if err := core.Run(t.Context(), nil); err != nil {
		t.Fatalf("the first wake: %v", err)
	}
	filled := core.Intents()[n-1]
	filled.Status = agentv1.IntentStatus_INTENT_STATUS_FILLED
	core.SetIntent(filled)
	if err := core.Run(t.Context(), nil); err != nil {
		t.Fatalf("the second wake: %v", err)
	}
}

// submitMany sends the intents a-0 to a-(n-1).
func submitMany(ctx context.Context, w *openfief.Wake, n int) error {
	for i := range n {
		if _, err := w.Submit(ctx, intent(func(in *openfief.NewIntent) { in.ID = fmt.Sprintf("a-%d", i) })); err != nil {
			return fmt.Errorf("intent %d: %w", i, err)
		}
	}
	return nil
}

// TestCoreHidesOtherInstruments: a price of an instrument the fief neither lists
// nor holds is refused, whether or not Core has it.
func TestCoreHidesOtherInstruments(t *testing.T) {
	t.Parallel()
	held := &agentv1.Instrument{Isin: "XX0000000002", Symbol: "HLD"}
	setup := agenttest.Setup{
		Fief:   &agentv1.Fief{Holdings: []*agentv1.Holding{{Instrument: held, Quantity: "1"}}},
		Prices: map[string][]*agentv1.DailyPrice{"XX0000000001": {{Date: "2026-01-05"}}, "XX0000000002": {{Date: "2026-01-05"}}},
	}
	run(t, setup, func(ctx context.Context, w *openfief.Wake) error {
		if got, err := w.Prices(ctx, held, "2026-01-01", "2026-01-31"); err != nil || len(got) != 1 {
			t.Errorf("prices of what it holds = %v, %v; want one", got, err)
		}
		for _, isin := range []string{"XX0000000001", "XX0000000009"} {
			other := &agentv1.Instrument{Isin: isin, Symbol: "SYN"}
			if _, err := w.Prices(ctx, other, "2026-01-01", "2026-01-31"); connect.CodeOf(err) != connect.CodePermissionDenied {
				t.Errorf("prices of %s = %v, want PERMISSION_DENIED", isin, err)
			}
		}
		return nil
	})
}

// TestCoreChecksTheDaysOfPrices: a request the contract doesn't allow is malformed.
func TestCoreChecksTheDaysOfPrices(t *testing.T) {
	t.Parallel()
	in := &agentv1.Instrument{Isin: "XX0000000001", Symbol: "SYN"}
	setup := agenttest.Setup{Fief: &agentv1.Fief{Instruments: []*agentv1.Instrument{in}}}
	run(t, setup, func(ctx context.Context, w *openfief.Wake) error {
		for _, days := range []struct {
			from, to string
			code     connect.Code
		}{
			{"2026-01-05", "2026-01-05", 0},
			{"2025-01-01", "2026-02-05", 0}, // 400 days
			{"2025-01-01", "2026-02-06", connect.CodeInvalidArgument},
			{"2026-01-06", "2026-01-05", connect.CodeInvalidArgument},
			{"2026-1-5", "2026-01-05", connect.CodeInvalidArgument},
			{"2026-01-05", "", connect.CodeInvalidArgument},
			{"2026-01-05", "2026-02-30", connect.CodeInvalidArgument},
		} {
			_, err := w.Prices(ctx, in, days.from, days.to)
			if (err == nil) != (days.code == 0) || (err != nil && connect.CodeOf(err) != days.code) {
				t.Errorf("prices from %q to %q = %v, want code %v", days.from, days.to, err, days.code)
			}
		}
		return nil
	})
}

// TestCoreTakesTheLeasesCurrencyAlone: a limit price in another is invalid.
func TestCoreTakesTheLeasesCurrencyAlone(t *testing.T) {
	t.Parallel()
	setup := agenttest.Setup{Fief: &agentv1.Fief{Lease: &agentv1.Money{Amount: "5000", Currency: "EUR"}}}
	core := run(t, setup, func(ctx context.Context, w *openfief.Wake) error {
		if _, err := w.Submit(ctx, intent(func(*openfief.NewIntent) {})); err == nil {
			t.Error("an intent in PLN was taken for a lease in EUR")
		}
		if _, err := w.Submit(ctx, intent(func(in *openfief.NewIntent) { in.LimitPrice.Currency = "EUR" })); err != nil {
			t.Errorf("an intent in the lease's currency = %v, want it taken", err)
		}
		return nil
	})
	if len(core.Intents()) != 1 {
		t.Errorf("Core took %v, want the one in EUR", core.Intents())
	}
}

// TestCoreRefusesAWakeThatIsOver: what an agent leaves running after its wake can
// do nothing, and is told that the wake is over.
func TestCoreRefusesAWakeThatIsOver(t *testing.T) {
	t.Parallel()
	var left *openfief.Wake
	run(t, agenttest.Setup{}, func(_ context.Context, w *openfief.Wake) error {
		left = w
		return nil
	})
	_, err := left.Submit(t.Context(), intent(func(*openfief.NewIntent) {}))
	if reason, ok := openfief.CallRefusal(err); !ok || reason != agentv1.CallRefusalReason_CALL_REFUSAL_REASON_WAKE_OVER {
		t.Errorf("Submit after the wake = %v, want it refused since the wake is over", err)
	}
}

// TestAWakeHasOneReview writes the review of a wake, the same one again and another one, and
// hands the next wake the one that was kept.
func TestAWakeHasOneReview(t *testing.T) {
	t.Parallel()
	review := &agentv1.Review{NearestInvalidation: "one"}
	var last []string
	core := agenttest.NewCore(t, agenttest.Setup{Thesis: &agentv1.Thesis{Version: 4}}, func(ctx context.Context, w *openfief.Wake) error {
		last = append(last, w.LastReview().GetReview().GetNearestInvalidation())
		if err := w.WriteReview(ctx, review); err != nil {
			return err //nolint:wrapcheck // the wake fails, which the test sees
		}
		if err := w.WriteReview(ctx, review); err != nil {
			return err //nolint:wrapcheck // as above
		}
		if err := w.WriteReview(ctx, &agentv1.Review{NearestInvalidation: "two"}); connect.CodeOf(err) != connect.CodeAlreadyExists {
			t.Errorf("another review of the wake: %v", err)
		}
		return nil
	})
	for range 2 {
		if err := core.Run(t.Context(), &agentv1.Wake{Cause: agentv1.WakeCause_WAKE_CAUSE_SCHEDULE}); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(last, []string{"", "one"}) || len(core.Reviews()) != 2 {
		t.Errorf("the wakes were handed %q, and %d reviews are kept", last, len(core.Reviews()))
	}
}
