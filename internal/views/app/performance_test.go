package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app"
)

// newPerformanceFixture is a synthetic portfolio that goes live on
// 2026-03-01: acc-1 deposits 1000 PLN and buys 10 ETF1 with it, valued 1000,
// 1100 and 1050 PLN on 03-01 to 03-03; acc-2 deposits 100 USD on 03-02, at
// 4.00 PLN. Both are valued through 03-03, acc-2 with a revaluation pending.
// acc-3 has no transactions and was never valued.
func newPerformanceFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	etf := instrument(t, isinIE, "ETF1")
	header := func(acc ledger.AccountID, id, day string) ledger.TransactionHeader {
		return ledger.TransactionHeader{Key: ledger.TransactionKey{Source: "test", ExternalID: id}, Account: acc, Date: date(t, day)}
	}
	deposit, err := ledger.NewDeposit(header("acc-1", "dep-1", "2026-03-01"), money(t, "1000", "PLN"))
	if err != nil {
		t.Fatalf("NewDeposit: %v", err)
	}
	buy, err := ledger.NewBuy(header("acc-1", "buy-1", "2026-03-01"), etf, kernel.NewQuantity(dec(t, "10")), money(t, "1000", "PLN"), kernel.Money{})
	if err != nil {
		t.Fatalf("NewBuy: %v", err)
	}
	usd, err := ledger.NewDeposit(header("acc-2", "dep-2", "2026-03-02"), money(t, "100", "USD"))
	if err != nil {
		t.Fatalf("NewDeposit: %v", err)
	}
	f.ledger.accounts = append(f.ledger.accounts, ledger.Account{ID: "acc-3", Institution: "broker-c", Name: "Synthetic C"})
	f.ledger.txs = map[ledger.AccountID][]ledger.Transaction{"acc-1": {deposit, buy}, "acc-2": {usd}}
	f.valuations.vals = nil
	for day, pln := range map[string]string{"2026-03-01": "1000", "2026-03-02": "1100", "2026-03-03": "1050"} {
		f.valuations.vals = append(f.valuations.vals, (&valRow{"acc-1", etf, day, "10", pln}).build(t))
	}
	through := date(t, "2026-03-03")
	f.statuses = fakeStatuses{"acc-1": {ValuedThrough: through}, "acc-2": {ValuedThrough: through, Pending: true}}
	return f
}

// performanceDay is what the tests check of a day: value, flow and index.
type performanceDay struct {
	Date               kernel.Date
	Value, Flow, Index kernel.Decimal
}

func performanceDays(days []views.PerformanceDay) []performanceDay {
	out := make([]performanceDay, 0, len(days))
	for i := range days {
		out = append(out, performanceDay{Date: days[i].Date, Value: days[i].Value.Amount(), Flow: days[i].Flow.Amount(), Index: days[i].Index})
	}
	return out
}

func TestPerformance(t *testing.T) {
	t.Parallel()
	threeDays := func(t *testing.T) []performanceDay {
		t.Helper()
		// 03-02: (1100 + 400 - 400) / 1000 = 1.1; 03-03: 1450 / 1500
		// rounds to 0.966666666667, and 1.1 times it to 1.063333333334.
		return []performanceDay{
			{date(t, "2026-03-01"), dec(t, "1000"), dec(t, "1000"), dec(t, "100")},
			{date(t, "2026-03-02"), dec(t, "1500"), dec(t, "400"), dec(t, "110")},
			{date(t, "2026-03-03"), dec(t, "1450"), dec(t, "0"), dec(t, "106.3333333334")},
		}
	}
	tests := []struct {
		name           string
		from, to       string
		change         func(t *testing.T, f *fixture)
		wantFrom, want string
		// start is the charts' default start, "" with no transactions.
		start string
		days  func(t *testing.T) []performanceDay
		gap   views.PerformanceGap
	}{
		{
			name: "from the first day to the valued-through date by default, with no seeded account", wantFrom: "2026-03-01", want: "2026-03-03", start: "2026-03-01", days: threeDays,
		},
		{
			name: "an account seeded from a starting balance later moves the default start to its seeding day",
			change: func(t *testing.T, f *fixture) {
				t.Helper()
				f.ledger.txs["acc-2"] = []ledger.Transaction{openingUSD(t)}
			},
			wantFrom: "2026-03-02", want: "2026-03-03", start: "2026-03-02",
			days: func(t *testing.T) []performanceDay {
				t.Helper()
				return []performanceDay{
					{date(t, "2026-03-02"), dec(t, "1500"), dec(t, "400"), dec(t, "100")},
					{date(t, "2026-03-03"), dec(t, "1450"), dec(t, "0"), dec(t, "96.6666666667")},
				}
			},
		},
		{
			name: "a chosen start before the seeding day is kept, with the default still named",
			change: func(t *testing.T, f *fixture) {
				t.Helper()
				f.ledger.txs["acc-2"] = []ledger.Transaction{openingUSD(t)}
			},
			from: "2026-03-01", wantFrom: "2026-03-01", want: "2026-03-03", start: "2026-03-02", days: threeDays,
		},
		{
			name: "a from before the first day starts on it, a to after the valued-through date stops there",
			from: "2026-01-01", to: "2026-03-05", wantFrom: "2026-03-01", want: "2026-03-05", start: "2026-03-01", days: threeDays, gap: views.GapUnvalued,
		},
		{
			name: "a later from starts the index there", from: "2026-03-02", wantFrom: "2026-03-02", want: "2026-03-03", start: "2026-03-01",
			days: func(t *testing.T) []performanceDay {
				t.Helper()
				return []performanceDay{
					{date(t, "2026-03-02"), dec(t, "1500"), dec(t, "400"), dec(t, "100")},
					{date(t, "2026-03-03"), dec(t, "1450"), dec(t, "0"), dec(t, "96.6666666667")},
				}
			},
		},
		{
			name: "an account with transactions that was never valued stops the series before it starts",
			change: func(_ *testing.T, f *fixture) {
				delete(f.statuses, "acc-2")
			},
			wantFrom: "2026-03-01", want: "2026-03-03", start: "2026-03-01", gap: views.GapUnvalued,
			days: func(t *testing.T) []performanceDay {
				t.Helper()
				return []performanceDay{{date(t, "2026-03-01"), dec(t, "1000"), dec(t, "1000"), dec(t, "100")}}
			},
		},
		{
			name:     "nothing valued after from",
			from:     "2026-03-04",
			wantFrom: "2026-03-04", want: "2026-03-04", start: "2026-03-01", gap: views.GapUnvalued,
			days: func(*testing.T) []performanceDay { return []performanceDay{} },
		},
		{
			name: "no transactions, no days",
			change: func(_ *testing.T, f *fixture) {
				f.ledger.txs = nil
			},
			days: func(*testing.T) []performanceDay { return []performanceDay{} },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newPerformanceFixture(t)
			if tt.change != nil {
				tt.change(t, f)
			}
			got, err := f.views(t).Performance(reader(t), optionalDate(t, tt.from), optionalDate(t, tt.to))
			if err != nil {
				t.Fatalf("Performance() error = %v", err)
			}
			want := app.Performance{
				From: optionalDate(t, tt.wantFrom), To: optionalDate(t, tt.want), Start: optionalDate(t, tt.start),
				Series:  views.PerformanceSeries{Gap: tt.gap},
				Pending: len(f.ledger.txs) > 0 && f.statuses["acc-2"].Pending,
			}
			got.Series.Transfers = nil
			if diff := cmp.Diff(tt.days(t), performanceDays(got.Series.Days)); diff != "" {
				t.Errorf("Performance() days mismatch (-want +got):\n%s", diff)
			}
			got.Series.Days = nil
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("Performance() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAccountPerformance(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name            string
		account         ledger.AccountID
		seedACC2        bool
		from            string
		wantFrom, start string
		pending         bool
		days            func(t *testing.T) []performanceDay
	}{
		{
			name: "an account's default start is its own first day", account: "acc-1",
			wantFrom: "2026-03-01", start: "2026-03-01",
			days: func(t *testing.T) []performanceDay {
				t.Helper()
				return []performanceDay{
					{date(t, "2026-03-01"), dec(t, "1000"), dec(t, "1000"), dec(t, "100")},
					{date(t, "2026-03-02"), dec(t, "1100"), dec(t, "0"), dec(t, "110")},
					{date(t, "2026-03-03"), dec(t, "1050"), dec(t, "0"), dec(t, "105")},
				}
			},
		},
		{
			name: "a later account seeded from a starting balance doesn't move another account's start", account: "acc-1", seedACC2: true,
			wantFrom: "2026-03-01", start: "2026-03-01",
			days: func(t *testing.T) []performanceDay {
				t.Helper()
				return []performanceDay{
					{date(t, "2026-03-01"), dec(t, "1000"), dec(t, "1000"), dec(t, "100")},
					{date(t, "2026-03-02"), dec(t, "1100"), dec(t, "0"), dec(t, "110")},
					{date(t, "2026-03-03"), dec(t, "1050"), dec(t, "0"), dec(t, "105")},
				}
			},
		},
		{
			name: "a chosen start is 100 on it", account: "acc-1", from: "2026-03-02",
			wantFrom: "2026-03-02", start: "2026-03-01",
			days: func(t *testing.T) []performanceDay {
				t.Helper()
				return []performanceDay{
					{date(t, "2026-03-02"), dec(t, "1100"), dec(t, "0"), dec(t, "100")},
					{date(t, "2026-03-03"), dec(t, "1050"), dec(t, "0"), dec(t, "95.4545454545")},
				}
			},
		},
		{
			name: "a seeded account starts on its seeding day, its revaluation pending", account: "acc-2", seedACC2: true,
			wantFrom: "2026-03-02", start: "2026-03-02", pending: true,
			days: func(t *testing.T) []performanceDay {
				t.Helper()
				return []performanceDay{
					{date(t, "2026-03-02"), dec(t, "400"), dec(t, "400"), dec(t, "100")},
					{date(t, "2026-03-03"), dec(t, "400"), dec(t, "0"), dec(t, "100")},
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newPerformanceFixture(t)
			if tt.seedACC2 {
				f.ledger.txs["acc-2"] = []ledger.Transaction{openingUSD(t)}
			}
			got, err := f.views(t).AccountPerformance(reader(t), tt.account, optionalDate(t, tt.from), kernel.Date{})
			if err != nil {
				t.Fatalf("AccountPerformance() error = %v", err)
			}
			if diff := cmp.Diff(tt.days(t), performanceDays(got.Series.Days)); diff != "" {
				t.Errorf("AccountPerformance() days mismatch (-want +got):\n%s", diff)
			}
			want := app.Performance{
				From: date(t, tt.wantFrom), To: date(t, "2026-03-03"), Start: date(t, tt.start), Pending: tt.pending,
			}
			got.Series = views.PerformanceSeries{}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("AccountPerformance() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAccountPerformanceEdges(t *testing.T) {
	t.Parallel()
	t.Run("an unknown account", func(t *testing.T) {
		t.Parallel()
		f := newPerformanceFixture(t)
		if _, err := f.views(t).AccountPerformance(reader(t), "acc-missing", kernel.Date{}, kernel.Date{}); !errors.Is(err, app.ErrUnknownAccount) {
			t.Errorf("AccountPerformance(unknown) error = %v, want %v", err, app.ErrUnknownAccount)
		}
	})
	t.Run("an end before the default start is the first day, unvalued", func(t *testing.T) {
		t.Parallel()
		// acc-1's revaluation restarted before its first day, 2026-03-01,
		// as a booking dated before it makes it: its valued-through date is
		// the day before, which a client asks through.
		f := newPerformanceFixture(t)
		got, err := f.views(t).AccountPerformance(reader(t), "acc-1", kernel.Date{}, date(t, "2026-02-28"))
		if err != nil {
			t.Fatalf("AccountPerformance(through the day before) error = %v", err)
		}
		if !got.From.Equal(date(t, "2026-03-01")) || !got.To.Equal(date(t, "2026-03-01")) {
			t.Errorf("AccountPerformance(through the day before) = %s to %s, want 2026-03-01 to 2026-03-01", got.From, got.To)
		}
	})
	t.Run("a start asked for after its end is refused", func(t *testing.T) {
		t.Parallel()
		f := newPerformanceFixture(t)
		_, err := f.views(t).AccountPerformance(reader(t), "acc-1", date(t, "2026-03-02"), date(t, "2026-03-01"))
		if !errors.Is(err, views.ErrInvalidRange) {
			t.Errorf("AccountPerformance(reversed) error = %v, want %v", err, views.ErrInvalidRange)
		}
	})
	t.Run("an account with no transactions has no days", func(t *testing.T) {
		t.Parallel()
		f := newPerformanceFixture(t)
		got, err := f.views(t).AccountPerformance(reader(t), "acc-3", kernel.Date{}, kernel.Date{})
		if err != nil || len(got.Series.Days) != 0 || !got.Start.IsZero() {
			t.Errorf("AccountPerformance(acc-3) = %+v, %v, want no days and no start", got, err)
		}
	})
}

// openingUSD is acc-2's 100 USD as opening cash on 2026-03-02: the account
// seeded from a starting balance that day (D-23).
func openingUSD(t *testing.T) ledger.Transaction {
	t.Helper()
	day := date(t, "2026-03-02")
	h := ledger.TransactionHeader{
		Key:     ledger.TransactionKey{Source: "test", ExternalID: ledger.OpeningCashID(cur(t, "USD"), day)},
		Account: "acc-2", Date: day,
	}
	opening, err := ledger.NewOpeningCash(h, money(t, "100", "USD"))
	if err != nil {
		t.Fatalf("NewOpeningCash: %v", err)
	}
	return opening
}

// optionalDate parses s, or returns the zero date for "".
func optionalDate(t *testing.T, s string) kernel.Date {
	t.Helper()
	if s == "" {
		return kernel.Date{}
	}
	return date(t, s)
}

func TestPerformanceFailures(t *testing.T) {
	t.Parallel()
	t.Run("a reversed range", func(t *testing.T) {
		t.Parallel()
		f := newPerformanceFixture(t)
		if _, err := f.views(t).Performance(reader(t), date(t, "2026-03-03"), date(t, "2026-03-02")); !errors.Is(err, views.ErrInvalidRange) {
			t.Errorf("Performance(reversed) error = %v, want %v", err, views.ErrInvalidRange)
		}
	})
	t.Run("a failing valuation store", func(t *testing.T) {
		t.Parallel()
		f := newPerformanceFixture(t)
		f.valuations.fail = errStore
		if _, err := f.views(t).Performance(reader(t), kernel.Date{}, kernel.Date{}); !errors.Is(err, errStore) {
			t.Errorf("Performance() error = %v, want %v", err, errStore)
		}
	})
	t.Run("a failing ledger", func(t *testing.T) {
		t.Parallel()
		f := newPerformanceFixture(t)
		f.ledger.fail = errStore
		if _, err := f.views(t).Performance(reader(t), kernel.Date{}, kernel.Date{}); !errors.Is(err, errStore) {
			t.Errorf("Performance() error = %v, want %v", err, errStore)
		}
	})
	t.Run("a failing status store", func(t *testing.T) {
		t.Parallel()
		f := newPerformanceFixture(t)
		v, err := app.New(f.ledger, f.valuations, failingStatuses{}, f.rates, cur(t, "PLN"), cur(t, "PLN"), app.WithPortfolio(f.ledger))
		if err != nil {
			t.Fatalf("app.New: %v", err)
		}
		if _, err := v.Performance(reader(t), kernel.Date{}, kernel.Date{}); !errors.Is(err, errStore) {
			t.Errorf("Performance() error = %v, want %v", err, errStore)
		}
	})
}

// failingStatuses fails every status query.
type failingStatuses struct{}

func (failingStatuses) Status(context.Context, ledger.AccountID) (valuationapp.ValuationStatus, error) {
	return valuationapp.ValuationStatus{}, errStore
}

func (failingStatuses) Statuses(context.Context) ([]valuationapp.ValuationStatus, error) {
	return nil, errStore
}

// valRow is a valued holding valuation of qty units of in, in acc on day,
// worth pln PLN.
type valRow struct {
	acc           ledger.AccountID
	in            ledger.Instrument
	day, qty, pln string
}

func (r *valRow) build(t *testing.T) valuation.HoldingValuation {
	t.Helper()
	return valuation.HoldingValuation{
		Account: r.acc, Instrument: r.in, Date: date(t, r.day), Basis: valuation.Market, Source: "test",
		Quantity: kernel.NewQuantity(dec(t, r.qty)), Value: money(t, r.pln, "PLN"), Reporting: money(t, r.pln, "PLN"),
	}
}
