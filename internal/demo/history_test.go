package demo_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// played is an act of the owner's and the trading day it was on.
type played struct {
	Day int
	Act demo.HistoryAct
}

// playYear plays the owner's steps over a year in which the fief reaches its drawdown limit on the
// day fallsOn, or once the limit is narrowed to atLimit percent, and returns them.
func playYear(t *testing.T, fallsOn int, atLimit int64) ([]played, demo.HistoryProgress) {
	t.Helper()
	const days = 261
	var (
		out []played
		f   demo.HistoryFief
		p   demo.HistoryProgress
	)
	for day := range days {
		if day == fallsOn && f.State == fiefs.StateActive {
			f = demo.HistoryFief{State: fiefs.StateSuspended, Suspension: fiefs.SuspensionDrawdownLimit, SuspendedOn: day}
		}
		s, next, err := p.Next(day, &f)
		if err != nil {
			t.Fatalf("day %d: %v", day, err)
		}
		if p = next; s == nil {
			continue
		}
		out = append(out, played{day, s.Act})
		f = after(f, s, day, atLimit)
	}
	return out, p
}

// after is the fief once the owner's step is done.
func after(f demo.HistoryFief, s *demo.HistoryStep, day int, atLimit int64) demo.HistoryFief {
	switch s.Act {
	case demo.ActOpen, demo.ActReapprove:
		return demo.HistoryFief{State: fiefs.StateActive}
	case demo.ActNarrow:
		if s.DrawdownLimit <= atLimit {
			return demo.HistoryFief{State: fiefs.StateSuspended, Suspension: fiefs.SuspensionDrawdownLimit, SuspendedOn: day}
		}
	case demo.ActKill:
		return demo.HistoryFief{State: fiefs.StateSuspended, Suspension: fiefs.SuspensionKill, SuspendedOn: day}
	case demo.ActTradeDirectly, demo.ActResolveTrade, demo.ActClearKill, demo.ActAutotrade:
	}
	return f
}

// TestTheHistorysSteps plays years that reach the drawdown limit early, late and not before the
// limit is as narrow as it gets: the steps that wait for it move, and what is left of the narrowing
// is skipped.
func TestTheHistorysSteps(t *testing.T) {
	t.Parallel()
	start := []played{{3, demo.ActOpen}, {45, demo.ActTradeDirectly}, {48, demo.ActResolveTrade}}
	end := []played{{175, demo.ActKill}, {177, demo.ActClearKill}, {178, demo.ActReapprove}, {200, demo.ActAutotrade}}
	for name, tt := range map[string]struct {
		fallsOn int
		atLimit int64
		between []played
	}{
		"before the limit is narrowed": {60, 0, []played{{63, demo.ActReapprove}}},
		"between two narrowings":       {80, 0, []played{{70, demo.ActNarrow}, {83, demo.ActReapprove}}},
		"as the limit is narrowed":     {-1, 3, []played{{70, demo.ActNarrow}, {100, demo.ActNarrow}, {103, demo.ActReapprove}}},
		"long after the last one": {160, 0, []played{
			{70, demo.ActNarrow}, {100, demo.ActNarrow}, {125, demo.ActNarrow}, {150, demo.ActNarrow}, {163, demo.ActReapprove},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, p := playYear(t, tt.fallsOn, tt.atLimit)
			if diff := cmp.Diff(slices.Concat(start, tt.between, end), got); diff != "" {
				t.Errorf("the owner's steps (-want +got):\n%s", diff)
			}
			if !p.Done() {
				t.Error("the history isn't done")
			}
		})
	}
}

// TestAHistoryWithoutItsDrawdownIsNotDone checks that a year that never reaches the limit doesn't
// pass for a whole one, and that a step finds a fief that something else suspended.
func TestAHistoryWithoutItsDrawdownIsNotDone(t *testing.T) {
	t.Parallel()
	got, p := playYear(t, -1, 0)
	if last := got[len(got)-1]; last.Act != demo.ActNarrow || p.Done() {
		t.Errorf("the last step is %+v and the history done: %v, want it to wait for the limit", last, p.Done())
	}
	_, opened, err := demo.HistoryProgress{}.Next(3, &demo.HistoryFief{})
	if err != nil {
		t.Fatal(err)
	}
	_, traded, err := opened.Next(45, &demo.HistoryFief{State: fiefs.StateActive})
	if err != nil {
		t.Fatal(err)
	}
	_, resolved, err := traded.Next(48, &demo.HistoryFief{State: fiefs.StateActive})
	if err != nil {
		t.Fatal(err)
	}
	other := &demo.HistoryFief{State: fiefs.StateSuspended, Suspension: fiefs.SuspensionReconciliation, SuspendedOn: 50}
	if _, _, err := resolved.Next(70, other); !errors.Is(err, demo.ErrHistory) {
		t.Errorf("narrowing the limit of a fief that a mismatch suspended: %v, want ErrHistory", err)
	}
}

// must fails the test on err.
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// TestTheHistorysFief checks what the owner opens the fief on: all of the demo's instruments in
// PLN but not the one the agent is refused, for a price no other rule minds, and a thesis about them.
func TestTheHistorysFief(t *testing.T) {
	t.Parallel()
	terms, err := demo.HistoryTerms(date(t, testToday))
	must(t, err)
	spec := terms.Rules.Spec()
	unlisted, limit, err := demo.HistoryUnlisted()
	must(t, err)
	if len(spec.Instruments) != 3 || slices.Contains(spec.Instruments, unlisted) {
		t.Errorf("the fief may buy %v, want three instruments without %v", spec.Instruments, unlisted)
	}
	if limit.Amount().Cmp(spec.MaxNotional.Amount()) > 0 {
		t.Errorf("the refused buy is worth more than %s, which another rule denies too", spec.MaxNotional)
	}
	if got := spec.Expires.Format(time.DateOnly); got != "2028-10-28" {
		t.Errorf("the agent may trade until %s, want two years after today", got)
	}
	draft, err := demo.HistoryThesis()
	must(t, err)
	if len(draft.Instruments) != len(spec.Instruments) {
		t.Errorf("the thesis is about %v, want what the fief may buy", draft.Instruments)
	}
}

// TestTheHistorysDirectTradeLeavesTheFiefWhole checks that the account can pay for the owner's own
// trade from what its fief doesn't lease.
func TestTheHistorysDirectTradeLeavesTheFiefWhole(t *testing.T) {
	t.Parallel()
	trade, err := demo.HistoryDirectTrade()
	must(t, err)
	cash, fee, err := demo.AgentsTerms()
	must(t, err)
	terms, err := demo.HistoryTerms(date(t, testToday))
	must(t, err)
	free := cash.Amount().Sub(terms.Lease.Amount().Amount()).Sub(fee.Amount())
	for _, p := range generate(t, testSeed, testToday).Prices {
		if p.Instrument == trade.Instrument.String() && trade.Units.Decimal().Mul(p.Close.Amount()).Cmp(free) >= 0 {
			t.Fatalf("on %s the trade costs all the account has outside the fief", p.Date)
		}
	}
}
