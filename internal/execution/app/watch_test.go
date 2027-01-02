package app_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestWhatAWatchSaysOfTheLimits has what a watch saw of one fief: whether it can say yet, which
// fiefs it names unwatched and why, and that it names them after a quarter of an hour of failing
// checks and not before.
func TestWhatAWatchSaysOfTheLimits(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	unknown := app.Drawdown{Outcome: app.Outcome{Fief: fiefs.StateActive}, Unknown: &fiefs.ValueUnknownError{Why: fiefs.UnknownNoPrice}}
	swept := unknown
	swept.Unvalued = &fiefsapp.UnvaluedSweep{}
	failed := func(w app.Watched, ago time.Duration) app.Watched { return w.Failed(now.Add(-ago)) }
	checked := func(d app.Drawdown) app.Watched { return app.Watched{}.Checked(&d) }
	seen := func(w app.Watched) map[fiefs.ID]*app.Watched {
		w.Account = "account-1"
		return map[fiefs.ID]*app.Watched{"fief-1": &w}
	}
	named := []app.UnwatchedFief{{Account: "account-1", Fief: "fief-1"}}
	noPrice := []app.UnwatchedFief{{Account: "account-1", Fief: "fief-1", Why: fiefs.UnknownNoPrice}}
	for name, tt := range map[string]struct {
		seen   map[fiefs.ID]*app.Watched
		want   []app.UnwatchedFief
		notYet *app.NotWatchedError
	}{
		"before a round":           {notYet: &app.NotWatchedError{}},
		"no open fief":             {seen: map[fiefs.ID]*app.Watched{}},
		"never checked":            {seen: seen(app.Watched{}), notYet: &app.NotWatchedError{Fief: "fief-1"}},
		"failing for less":         {seen: seen(failed(app.Watched{}, app.UncheckedAfter-time.Second)), notYet: &app.NotWatchedError{Fief: "fief-1"}},
		"failing for long":         {seen: seen(failed(app.Watched{}, app.UncheckedAfter)), want: named},
		"since the first failure":  {seen: seen(failed(failed(app.Watched{}, app.UncheckedAfter), 0)), want: named},
		"checked":                  {seen: seen(checked(app.Drawdown{Outcome: app.Outcome{Fief: fiefs.StateActive}}))},
		"its value unknown":        {seen: seen(checked(unknown)), want: noPrice},
		"what was found stands":    {seen: seen(failed(checked(unknown), time.Minute)), want: noPrice},
		"failing for long since":   {seen: seen(failed(checked(unknown), app.UncheckedAfter)), want: named},
		"a check ends the failing": {seen: seen(failed(app.Watched{}, app.UncheckedAfter).Checked(&unknown)), want: noPrice},
		"a swept gain waits":       {seen: seen(checked(swept))},
		"unknown but not trading":  {seen: seen(checked(app.Drawdown{Unknown: unknown.Unknown}))},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := app.Unwatched(tt.seen, now)
			notYet, _ := errors.AsType[*app.NotWatchedError](err)
			if diff := cmp.Diff(tt.notYet, notYet); diff != "" {
				t.Errorf("not watched (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("unwatched (-want +got):\n%s", diff)
			}
		})
	}
}

// TestDaysInARowAreOneGap has a fief without a value on days of which some follow each other:
// each run of them is one gap, with why its first day had none.
func TestDaysInARowAreOneGap(t *testing.T) {
	t.Parallel()
	day := func(d int) kernel.Date {
		out, err := kernel.NewDate(2026, time.March, d)
		if err != nil {
			t.Fatalf("a day: %v", err)
		}
		return out
	}
	missed := func(d int, why fiefs.UnknownWhy) fiefsapp.MissedDay {
		return fiefsapp.MissedDay{Day: day(d), Why: &fiefs.ValueUnknownError{Why: why}}
	}
	gap := func(d int, why fiefs.UnknownWhy) app.UnjudgedDays {
		return app.UnjudgedDays{Account: ledger.AccountID("account-1"), Fief: "fief-1", From: day(d), Why: why}
	}
	now := time.Date(2026, time.March, 12, 10, 0, 0, 0, time.UTC)
	found := app.Drawdown{Missed: []fiefsapp.MissedDay{
		missed(2, fiefs.UnknownNoPrice), missed(3, fiefs.UnknownFlowWaits), missed(5, fiefs.UnknownFlowWaits), missed(6, fiefs.UnknownNoPrice),
	}}
	seen := map[fiefs.ID]*app.Watched{
		"fief-1": {Account: "account-1", Found: &found},
		"fief-2": {Failing: now.Add(-app.UncheckedAfter)},
	}
	got, err := app.Unjudged(seen, now)
	if err != nil {
		t.Fatalf("the unjudged days: %v", err)
	}
	want := []app.UnjudgedDays{gap(2, fiefs.UnknownNoPrice), gap(5, fiefs.UnknownFlowWaits)}
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("unjudged (-want +got):\n%s", diff)
	}
	if _, err := app.Unjudged(nil, now); err == nil {
		t.Error("before a round the days are known")
	}
}
