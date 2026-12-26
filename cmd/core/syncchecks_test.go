package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/views"
	viewsapp "github.com/arkadiuss/openfief/internal/views/app"
)

// syncsOnRecord are fixed sync statuses.
type syncsOnRecord []ingest.SyncStatus

func (s syncsOnRecord) SyncStatuses(context.Context) ([]ingest.SyncStatus, error) { return s, nil }

// troubled are the syncs of kept and gone, both failing for an hour and both
// short of prices before.
func troubled() syncsOnRecord {
	since := time.Date(2026, time.November, 3, 6, 0, 0, 0, time.UTC)
	out := make(syncsOnRecord, 0, 2)
	for _, name := range []string{"gone", "kept"} {
		out = append(out, ingest.SyncStatus{
			Instance: name, Failures: 5, FailingSince: since, LastAttempt: since.Add(time.Hour), LastClass: ingest.SyncErrorTimeout,
			MissingPrices: []ingest.StandingMissingPrices{{Kind: ingest.MissingQuotaUsedUp, Count: 5, Held: 5}},
		})
	}
	return out
}

// subjectsOf returns the subjects of what checks find.
func subjectsOf(t *testing.T, checks []attentionapp.Check) []string {
	t.Helper()
	var out []string
	for _, c := range checks {
		conds, err := c.Find(t.Context())
		if err != nil {
			t.Fatalf("%s: %v", c.Kind, err)
		}
		for i := range conds {
			out = append(out, conds[i].Subject)
		}
	}
	return out
}

// TestSyncChecksOfInstalledPlugins checks that an uninstalled plugin's syncs
// need nothing from the owner, that one installed but not ready still does,
// and that a core outside a cluster goes by every instance on record.
func TestSyncChecksOfInstalledPlugins(t *testing.T) {
	t.Parallel()
	installed := syncsOf(troubled(), &fakePlugins{records: []views.PluginRecord{{Instance: "kept"}, {Instance: "other"}}})
	in := []attentionapp.Check{attentionapp.FailingSyncs(installed), attentionapp.MissingPrices(installed)}
	if got, want := subjectsOf(t, in), []string{"kept", "kept/quota-used-up"}; !slices.Equal(got, want) {
		t.Errorf("in a cluster: %v, want %v", got, want)
	}
	if got, want := subjectsOf(t, syncChecks(troubled(), nil)), []string{"gone", "kept", "gone/quota-used-up", "kept/quota-used-up"}; !slices.Equal(got, want) {
		t.Errorf("outside a cluster: %v, want %v", got, want)
	}
}

// TestSyncChecksNeverGuess checks that both checks fail while the installed
// plugins aren't known, which leaves every item as it is, instead of finding
// nothing, which would clear them.
func TestSyncChecksNeverGuess(t *testing.T) {
	t.Parallel()
	syncs := syncsOf(troubled(), &fakePlugins{unsynced: true})
	for _, c := range []attentionapp.Check{attentionapp.FailingSyncs(syncs), attentionapp.MissingPrices(syncs)} {
		if _, err := c.Find(t.Context()); !errors.Is(err, viewsapp.ErrPluginsUnknown) {
			t.Errorf("%s before the plugins are known: %v, want ErrPluginsUnknown", c.Kind, err)
		}
	}
}
