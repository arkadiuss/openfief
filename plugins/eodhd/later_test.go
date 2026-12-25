package main

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
)

// endOf is a time late on the day today, after which no other sync comes that day.
func endOf(today kernel.Date) time.Time {
	t, err := time.Parse(time.DateOnly, today.String())
	if err != nil {
		return time.Time{}
	}
	return t.Add(23 * time.Hour)
}

// Usage of the fakes that count requests themselves can't be read, so a sync late in the
// day asks for everything until it is refused.
func (*meteredEODHD) Usage(context.Context, kernel.Date) (eodhd.Usage, error) {
	return eodhd.Usage{}, eodhd.ErrNoUsage
}

// Usage of fakeEODHD can't be read either.
func (*fakeEODHD) Usage(context.Context, kernel.Date) (eodhd.Usage, error) {
	return eodhd.Usage{}, eodhd.ErrNoUsage
}

// plan is an EODHD with a daily quota that starts anew at midnight GMT. It lists every
// ISIN on Warsaw but those of unlisted, and fails for those of broken.
type plan struct {
	marketData

	limit            int
	unlisted, broken []string
	// usage changes what it says of its usage, nil for the truth.
	usage func(u eodhd.Usage) (eodhd.Usage, error)
	// others is what another program uses right after the usage was read.
	others int
	// slow makes every request for broken wait for the context's end.
	slow bool

	day  kernel.Date
	used int
}

func (p *plan) Listings(ctx context.Context, isin ledger.ISIN) ([]eodhd.Listing, error) {
	if err := p.take(); err != nil {
		return nil, err
	}
	switch {
	case slices.Contains(p.unlisted, isin.String()):
		return nil, nil
	case slices.Contains(p.broken, isin.String()):
		if p.slow {
			<-ctx.Done()
		}
		return nil, fmt.Errorf("%w: 500", eodhd.ErrUnexpectedStatus)
	}
	return []eodhd.Listing{{ISIN: isin, Code: isin.String(), Exchange: "WAR", Currency: "PLN"}}, nil
}

func (p *plan) Closes(_ context.Context, _ string, _, to kernel.Date) ([]eodhd.Close, error) {
	if err := p.take(); err != nil {
		return nil, err
	}
	return []eodhd.Close{{Date: to, Close: kernel.NewDecimal(42, 0)}}, nil
}

func (p *plan) Usage(context.Context, kernel.Date) (eodhd.Usage, error) {
	u := eodhd.Usage{Requests: p.used, DailyLimit: p.limit}
	p.used += p.others
	if p.usage != nil {
		return p.usage(u)
	}
	return u, nil
}

func (p *plan) take() error {
	if p.used >= p.limit {
		return eodhd.ErrQuotaUsedUp
	}
	p.used++
	return nil
}

// unreadable is a usage that can't be read.
func unreadable(eodhd.Usage) (eodhd.Usage, error) { return eodhd.Usage{}, eodhd.ErrNoUsage }

// syncer syncs one connector as the core does: each sync gets the watermark that the last
// one returned.
type syncer struct {
	src         *plan
	held, fiefs []string
	watermark   string
	log         *slog.Logger
}

// outcome is what a sync priced of the held ones and the fiefs', and what it counted.
type outcome struct {
	held, fiefs int
	missing     string
}

// at syncs at the time at, such as "2025-01-02 06:10".
func (s *syncer) at(ctx context.Context, t *testing.T, at string) (outcome, error) {
	t.Helper()
	now, err := time.Parse("2006-01-02 15:04", at)
	if err != nil {
		t.Fatalf("parse %q: %v", at, err)
	}
	if on := dateOf(now); on != s.src.day {
		s.src.day, s.src.used = on, 0
	}
	c := &connector{
		secrets: secretsDir(t, fakeKey), now: func() time.Time { return now },
		source: func(string) marketData { return s.src }, log: s.log,
	}
	req := &connectorv1.SyncRequest{BatchId: "b-1", Watermark: s.watermark, FiefIsins: s.fiefs}
	for _, isin := range slices.Concat(s.fiefs, s.held) {
		req.Instruments = append(req.Instruments, &connectorv1.Instrument{Isin: isin, Symbol: "S"})
	}
	resp, err := c.Sync(ctx, connect.NewRequest(req))
	if err != nil {
		return outcome{}, err
	}
	s.watermark = resp.Msg.GetWatermark()
	out := outcome{missing: missingText(resp.Msg.GetDelivery().GetMissingPrices())}
	for _, p := range resp.Msg.GetDelivery().GetPrices() {
		if slices.Contains(s.held, p.GetInstrument().GetIsin()) {
			out.held++
		} else {
			out.fiefs++
		}
	}
	return out, nil
}

// TestHoldingsComeFirstAllDay has the quota run short over the syncs of days: every sync
// prices every holding, whatever the fiefs would take, however far apart the syncs are and
// also with one by hand in between, and also when EODHD's usage can't be read. The first
// day has room for the searches of the holdings' listings.
func TestHoldingsComeFirstAllDay(t *testing.T) {
	t.Parallel()
	every := func(step time.Duration, extra ...string) []string {
		out := slices.Clone(extra)
		first := time.Date(2025, 1, 2, 0, 10, 0, 0, time.UTC)
		for at := first; at.Before(first.AddDate(0, 0, 4)); at = at.Add(step) {
			out = append(out, at.Format("2006-01-02 15:04"))
		}
		slices.Sort(out)
		return out
	}
	for _, tt := range []struct {
		name  string
		limit int
		times []string
		usage func(eodhd.Usage) (eodhd.Usage, error)
		// fiefs says whether they get prices beside the holdings.
		fiefs bool
	}{
		{name: "just enough for the holdings", limit: 25, times: every(6 * time.Hour)},
		{name: "with room for some", limit: 40, times: every(6 * time.Hour), fiefs: true},
		{name: "every four hours", limit: 36, times: every(4 * time.Hour)},
		{name: "every two hours", limit: 85, times: every(2 * time.Hour), fiefs: true},
		{name: "every twelve hours", limit: 30, times: every(12 * time.Hour), fiefs: true},
		{name: "once a day", limit: 30, times: every(24 * time.Hour), fiefs: true},
		{name: "with syncs by hand", limit: 50, times: every(6*time.Hour, "2025-01-02 06:20", "2025-01-03 00:15", "2025-01-04 12:12"), fiefs: true},
		{name: "usage can't be read", limit: 40, times: every(6 * time.Hour), usage: unreadable, fiefs: true},
		{name: "usage can't be read, every four hours", limit: 45, times: every(4 * time.Hour), usage: unreadable, fiefs: true},
		{name: "usage can't be read, once a day", limit: 30, times: every(24 * time.Hour), usage: unreadable, fiefs: true},
		{
			name: "usage behind the truth", limit: 40, times: every(6 * time.Hour), fiefs: true,
			usage: func(u eodhd.Usage) (eodhd.Usage, error) { u.Requests = max(u.Requests-2, 0); return u, nil },
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			isins := syntheticISINs(t, 15)
			s := &syncer{src: &plan{limit: tt.limit, usage: tt.usage}, held: isins[:5], fiefs: isins[5:]}
			fiefs := 0
			for _, at := range tt.times {
				got, err := s.at(t.Context(), t, at)
				if err != nil || got.held != 5 {
					t.Errorf("%s: %d of 5 holdings priced, %v", at, got.held, err)
				}
				fiefs += got.fiefs
			}
			if (fiefs > 0) != tt.fiefs {
				t.Errorf("%d prices of what fiefs may trade, want some: %t", fiefs, tt.fiefs)
			}
		})
	}
}

// TestABigPlanAsksForAllEachTime checks that a plan with plenty of quota prices what fiefs
// may trade in every sync, as it does the holdings.
func TestABigPlanAsksForAllEachTime(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 15)
	s := &syncer{src: &plan{limit: 100_000}, held: isins[:5], fiefs: isins[5:]}
	for _, at := range []string{"2025-01-02 00:10", "2025-01-02 00:12", "2025-01-02 06:20", "2025-01-02 12:30", "2025-01-02 18:40"} {
		if got, err := s.at(t.Context(), t, at); err != nil || got != (outcome{held: 5, fiefs: 10}) {
			t.Errorf("%s: %+v, %v, want all fifteen priced", at, got, err)
		}
	}
}

// TestTheRoomGoesRound checks that what fiefs may trade takes turns in the room there is,
// and that one EODHD answered already that day isn't counted as missing later.
func TestTheRoomGoesRound(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 5)
	s := &syncer{src: &plan{limit: 13}, held: isins[:1], fiefs: isins[1:]}
	for _, tt := range []struct {
		at   string
		want outcome
	}{
		// 13 less 2 used and 4 times 2 kept back: one listing and its closes.
		{at: "2025-01-02 00:10", want: outcome{held: 1, fiefs: 1, missing: "quota-used-up 3"}},
		// 13 less 5 used and 3 times 1 kept back: two more, and one that waits.
		{at: "2025-01-02 06:20", want: outcome{held: 1, fiefs: 2, missing: "quota-used-up 1"}},
		// 13 less 10 used and twice 1 kept back is too little for a listing and its closes.
		{at: "2025-01-02 12:30", want: outcome{held: 1, missing: "quota-used-up 1"}},
		{at: "2025-01-03 00:10", want: outcome{held: 1, fiefs: 4}},
		{at: "2025-01-03 06:20", want: outcome{held: 1, fiefs: 3}},
	} {
		if got, err := s.at(t.Context(), t, tt.at); err != nil || got != tt.want {
			t.Errorf("%s: %+v, %v, want %+v", tt.at, got, err, tt.want)
		}
	}
}

// TestAnUnreadableUsageWaitsForTheEvening checks that without a usage what fiefs may trade
// is asked for only in the day's last sync, once, and counted in the others.
func TestAnUnreadableUsageWaitsForTheEvening(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 3)
	var log strings.Builder
	s := &syncer{src: &plan{limit: 100, usage: unreadable}, held: isins[:1], fiefs: isins[1:], log: slog.New(slog.NewTextHandler(&log, nil))}
	for _, tt := range []struct {
		at   string
		want outcome
	}{
		{at: "2025-01-02 11:59", want: outcome{held: 1, missing: "other 2"}},
		{at: "2025-01-02 18:05", want: outcome{held: 1, fiefs: 2}},
		{at: "2025-01-03 00:10", want: outcome{held: 1, missing: "other 2"}},
	} {
		if got, err := s.at(t.Context(), t, tt.at); err != nil || got != tt.want {
			t.Errorf("%s: %+v, %v, want %+v", tt.at, got, err, tt.want)
		}
	}
	if got := log.String(); !strings.Contains(got, "usage_unknown=true") || strings.Contains(got, "QTA") || strings.Contains(got, fakeKey) {
		t.Errorf("the log is %q, want that the usage is unknown, no instrument and no key", got)
	}
}

// TestAnotherProgramUsesTheKey checks that a refusal the usage didn't foresee still
// delivers the holdings.
func TestAnotherProgramUsesTheKey(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 6)
	s := &syncer{src: &plan{limit: 60, others: 51}, held: isins[:2], fiefs: isins[2:]}
	got, err := s.at(t.Context(), t, "2025-01-02 06:10")
	if want := (outcome{held: 2, fiefs: 2, missing: "quota-used-up 2"}); err != nil || got != want {
		t.Errorf("%+v, %v, want %+v", got, err, want)
	}
}

// TestRoomIn checks what is left beside what the holdings need for the rest of the day.
func TestRoomIn(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name              string
		usage             eodhd.Usage
		asked, cost, left int
		want              int
	}{
		{name: "kept back for each sync left and one more", usage: eodhd.Usage{Requests: 7, DailyLimit: 40}, asked: 7, cost: 7, left: 3, want: 5},
		{name: "the last sync of the day", usage: eodhd.Usage{Requests: 20, DailyLimit: 40}, asked: 5, cost: 5, want: 15},
		{name: "less left than the holdings need", usage: eodhd.Usage{Requests: 35, DailyLimit: 40}, asked: 5, cost: 5, left: 1},
		{name: "a use below what the sync asked itself", usage: eodhd.Usage{Requests: 1, DailyLimit: 40}, asked: 10, cost: 10, want: 20},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := roomIn(tt.usage, tt.asked, tt.cost, tt.left); got.requests != tt.want {
				t.Errorf("room for %d requests, want %d", got.requests, tt.want)
			}
		})
	}
}

// TestSyncsLeft checks how many syncs a day still has, from what the watermark shows.
func TestSyncsLeft(t *testing.T) {
	t.Parallel()
	at := func(clock string) time.Time {
		got, err := time.Parse("2006-01-02 15:04", clock)
		if err != nil {
			t.Fatalf("parse %q: %v", clock, err)
		}
		return got
	}
	for _, tt := range []struct {
		name  string
		marks *laterMarks
		now   string
		want  int
	}{
		{name: "nothing known", now: "2025-01-02 00:10", want: 3},
		{name: "one long wait", marks: &laterMarks{At: at("2025-01-01 00:10")}, now: "2025-01-02 00:10", want: 3},
		{name: "two long waits", marks: &laterMarks{At: at("2025-01-01 09:00"), Before: at("2024-12-31 09:00")}, now: "2025-01-02 09:00", want: 0},
		{name: "a long wait after a usual one", marks: &laterMarks{At: at("2025-01-01 09:00"), Before: at("2025-01-01 03:00")}, now: "2025-01-02 09:00", want: 2},
		{name: "every four hours", marks: &laterMarks{At: at("2025-01-02 04:00"), Before: at("2025-01-02 00:00")}, now: "2025-01-02 08:00", want: 4},
		{name: "by hand a minute ago", marks: &laterMarks{At: at("2025-01-02 11:59"), Before: at("2025-01-02 06:00")}, now: "2025-01-02 12:00", want: 12},
		{name: "the clock went back", marks: &laterMarks{At: at("2025-01-03 12:00")}, now: "2025-01-02 12:00", want: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			now := at(tt.now)
			if got := syncsLeft(now, tt.marks.step(now)); got != tt.want {
				t.Errorf("%d syncs left, want %d", got, tt.want)
			}
		})
	}
}

// TestAFiefsTickerDoesNotFailTheSync checks that an answer EODHD fails for one of the
// later classes costs only its own price, that after three in a row the rest waits for
// the next sync and comes first there.
func TestAFiefsTickerDoesNotFailTheSync(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 6)
	held, fiefs := isins[:1], isins[1:]
	for _, tt := range []struct {
		name        string
		held, fiefs []string
		broken      []string
		want        []outcome
	}{
		{name: "one of them", held: held, fiefs: fiefs, broken: fiefs[1:2], want: []outcome{{held: 1, fiefs: 4, missing: "other 1"}}},
		{
			name: "three in a row", held: held, fiefs: fiefs, broken: fiefs[:3],
			want: []outcome{{held: 1, missing: "other 5"}, {held: 1, fiefs: 2, missing: "other 3"}},
		},
		{name: "nothing held and one of them", fiefs: fiefs, broken: fiefs[:1], want: []outcome{{fiefs: 4, missing: "other 1"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := &syncer{src: &plan{limit: 1000, broken: tt.broken}, held: tt.held, fiefs: tt.fiefs}
			for i, want := range tt.want {
				if got, err := s.at(t.Context(), t, fmt.Sprintf("2025-01-02 %02d:10", 6*i)); err != nil || got != want {
					t.Errorf("sync %d: %+v, %v, want %+v", i+1, got, err, want)
				}
			}
		})
	}
}

// TestAFailureThatIsTheSyncs checks that a failure for a holding, and one for all there is
// to ask for, still fail the sync, so the core retries it.
func TestAFailureThatIsTheSyncs(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 4)
	for name, s := range map[string]*syncer{
		"a holding's":               {src: &plan{limit: 1000, broken: isins[:1]}, held: isins[:1], fiefs: isins[1:]},
		"nothing held, all of them": {src: &plan{limit: 1000, broken: isins}, fiefs: isins},
	} {
		if _, err := s.at(t.Context(), t, "2025-01-02 06:10"); connect.CodeOf(err) != connect.CodeUnavailable {
			t.Errorf("%s: %v, want Unavailable", name, err)
		}
	}
}

// TestASlowAnswerKeepsTheHoldings checks that answers for what fiefs may trade that never
// come end within the sync's time, and that a sync the core gave up on fails.
func TestASlowAnswerKeepsTheHoldings(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 3)
	s := &syncer{src: &plan{limit: 1000, broken: isins[1:], slow: true}, held: isins[:1], fiefs: isins[1:]}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if got, err := s.at(ctx, t, "2025-01-02 06:10"); err != nil || got != (outcome{held: 1, missing: "other 2"}) {
		t.Errorf("%+v, %v, want the holding priced", got, err)
	}
	gone, stop := context.WithCancel(t.Context())
	stop()
	if _, err := s.at(gone, t, "2025-01-02 12:10"); err == nil {
		t.Error("a sync whose caller is gone succeeded")
	}
}

// TestAnUnlistedFiefsInstrumentIsCountedEachTime checks that what EODHD doesn't list is
// reported by every sync, also after the day's other ones have their prices (D-51).
func TestAnUnlistedFiefsInstrumentIsCountedEachTime(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 3)
	s := &syncer{src: &plan{limit: 1000, unlisted: isins[2:]}, held: isins[:1], fiefs: isins[1:]}
	for _, at := range []string{"2025-01-02 00:10", "2025-01-02 06:10"} {
		if got, err := s.at(t.Context(), t, at); err != nil || got != (outcome{held: 1, fiefs: 1, missing: "not-listed 1"}) {
			t.Errorf("%s: %+v, %v", at, got, err)
		}
	}
}

// TestAShorterRequestForgetsNothing checks that a sync that names no instrument of a fief,
// as when the core couldn't read them, keeps their marks and listings.
func TestAShorterRequestForgetsNothing(t *testing.T) {
	t.Parallel()
	isins := syntheticISINs(t, 3)
	s := &syncer{src: &plan{limit: 1000}, held: isins[:1], fiefs: isins[1:]}
	fiefs := s.fiefs
	marks := func(at string) watermark {
		if _, err := s.at(t.Context(), t, at); err != nil {
			t.Fatalf("%s: %v", at, err)
		}
		w, err := parseWatermark(s.watermark)
		if err != nil {
			t.Fatalf("parse the watermark: %v", err)
		}
		return w
	}
	before := marks("2025-01-02 00:10")
	s.fiefs = nil
	after := marks("2025-01-02 06:10")
	if diff := cmp.Diff(before, after); diff != "" {
		t.Errorf("marks after a request without fiefs (-before +after):\n%s", diff)
	}
	s.fiefs = fiefs
	if used := s.src.used; marks("2025-01-02 12:10").Prices[fiefs[0]] == "" || s.src.used != used+3 {
		t.Errorf("%d requests for three known listings, want 3", s.src.used-used)
	}
}
