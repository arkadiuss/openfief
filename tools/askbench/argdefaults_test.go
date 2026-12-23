package main

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
)

// TestArgDefaultsSayWhatLeavingAnArgumentOutMeans checks the defaults a
// harness reads (argDefaults): a call that gives an argument its default
// asks the same command as the call without it, and the value tool's default is
// the latest valued day, which the caller names.
func TestArgDefaultsSayWhatLeavingAnArgumentOutMeans(t *testing.T) {
	t.Parallel()
	today := argsDay(t)
	for _, tool := range answer.Tools() {
		defaults := argDefaults(tool.Name, today)
		if (tool.Defaults == nil) != (defaults == nil) {
			t.Errorf("%s: defaults %v with a table of %v", tool.Name, defaults, tool.Defaults == nil)
		}
		// The market price tool needs a query to ask anything, so its default is checked with one (answer's tests).
		if len(defaults) == 0 || tool.Name == "value" || tool.Name == "market_price" {
			continue
		}
		given, err := json.Marshal(defaults)
		if err != nil {
			t.Fatal(err)
		}
		withDefault, errWith := tool.Query(string(given), today)
		without, errWithout := tool.Query(`{}`, today)
		if errWith != nil || errWithout != nil {
			t.Fatalf("%s: %v, %v", tool.Name, errWith, errWithout)
		}
		if diff := cmp.Diff(without, withDefault); diff != "" {
			t.Errorf("%s: the default %s asks something else than leaving it out (-without +with):\n%s", tool.Name, given, diff)
		}
	}
}

func TestArgDefaultsAreTheDocumentedOnes(t *testing.T) {
	t.Parallel()
	today := argsDay(t)
	tests := []struct {
		tool   string
		latest kernel.Date
		want   map[string]any
	}{
		{tool: "value", latest: today, want: map[string]any{"date": "2026-03-31"}},
		{tool: "value", latest: today.AddDays(-1), want: map[string]any{"date": "2026-03-30"}},
		{tool: "value", latest: kernel.Date{}},
		{tool: "allocation", latest: today, want: map[string]any{"by": "asset_class"}},
		{tool: "performance", latest: today, want: map[string]any{"period": "this_year"}},
		{tool: "market_price", latest: today, want: map[string]any{"period": "month"}},
		{tool: "show", latest: today},
		{tool: "sync_status", latest: today},
		{tool: "what_needs_me", latest: today},
		{tool: "calc", latest: today},
		{tool: "no_such_tool", latest: today},
	}
	for _, tt := range tests {
		if diff := cmp.Diff(tt.want, argDefaults(tt.tool, tt.latest)); diff != "" {
			t.Errorf("%s defaults (-want +got):\n%s", tt.tool, diff)
		}
	}
}

// argsDay is the day these tests ask on.
func argsDay(t *testing.T) kernel.Date {
	t.Helper()
	d, err := kernel.ParseDate("2026-03-31")
	if err != nil {
		t.Fatal(err)
	}
	return d
}
