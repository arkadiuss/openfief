package connectapi

import (
	"errors"
	"testing"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration/app/agenttools"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
)

// FuzzNewIntentOf: whatever an agent sends as an order, reading it doesn't panic, refuses it with
// agenttools.ErrMalformed, or returns an order with a side, a thesis, and a quantity and a limit
// price above zero, written plainly and no longer than a decimal may be. The values are made up.
func FuzzNewIntentOf(f *testing.F) {
	f.Add("o-1", "PLTEST000010", "10", "100.50", "PLN", int32(agentv1.Side_SIDE_BUY), int32(1), true, int64(1_800_000_000), int32(0))
	f.Add("o-2", "", "0.5", "1", "EUR", int32(agentv1.Side_SIDE_SELL), int32(3), false, int64(0), int32(0))
	f.Add("", "", "1e9", "-1", "ZZ", int32(0), int32(-1), true, int64(1), int32(-1))
	f.Fuzz(func(t *testing.T, id, isin, quantity, amount, currency string, side, thesis int32, ends bool, seconds int64, nanos int32) {
		m := &agentv1.SubmitIntentRequest{
			IntentId: id, Instrument: &agentv1.Instrument{Isin: isin}, Side: agentv1.Side(side), Quantity: quantity,
			LimitPrice: &agentv1.Money{Amount: amount, Currency: currency}, ThesisVersion: thesis,
		}
		if ends {
			m.ExpiresAt = &timestamppb.Timestamp{Seconds: seconds, Nanos: nanos}
		}
		out, err := newIntentOf(m)
		if err != nil {
			if !errors.Is(err, agenttools.ErrMalformed) {
				t.Fatalf("refused with another error: %v", err)
			}
			return
		}
		checkTakenOrder(t, m, out)
	})
}

// checkTakenOrder fails t unless the order read from m is one an agent may send.
func checkTakenOrder(t *testing.T, m *agentv1.SubmitIntentRequest, out *agenttools.NewIntent) {
	t.Helper()
	for _, written := range []string{m.GetQuantity(), m.GetLimitPrice().GetAmount()} {
		if len(written) > kernel.MaxDecimalBytes || !plainDecimal(written) {
			t.Fatal("took a number that is too long or not written plainly")
		}
	}
	if out.Quantity.Sign() <= 0 || out.Limit.Sign() <= 0 {
		t.Fatal("took a quantity or a limit price of nothing or less")
	}
	if out.Side == "" || out.ThesisVersion <= 0 || out.Limit.Currency().IsZero() {
		t.Fatal("took an order without a side, a thesis or a currency")
	}
	if (m.GetExpiresAt() != nil) == out.Expires.IsZero() {
		t.Fatal("when it ends isn't as sent")
	}
}
