package answer

import (
	"strings"
	"testing"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// TestMissingPricesNotes checks that every kind of missing prices has a
// sentence of its own with its count and its instance, that only a refusal
// says the next sync asks first, and that only a used-up limit speaks of a
// larger plan.
func TestMissingPricesNotes(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for number, name := range viewsv1.MissingPricesKind_name {
		kind := viewsv1.MissingPricesKind(number)
		notes := MissingPricesNotes(&viewsv1.SyncStatus{ConnectorInstance: "eodhd", MissingPrices: []*viewsv1.MissingPrices{{Kind: kind, Count: 3}}})
		if len(notes) != 1 || !strings.Contains(notes[0], "eodhd") || !strings.Contains(notes[0], "3 instruments and indices") {
			t.Fatalf("%s: notes %q, want one about eodhd's 3", name, notes)
		}
		quota := kind == viewsv1.MissingPricesKind_MISSING_PRICES_KIND_QUOTA_USED_UP
		refused := quota || kind == viewsv1.MissingPricesKind_MISSING_PRICES_KIND_TOO_MANY_REQUESTS
		if strings.Contains(notes[0], "first in the next sync") != refused || strings.Contains(notes[0], "larger plan") != quota {
			t.Errorf("%s: %q", name, notes[0])
		}
		seen[notes[0]] = true
	}
	// The unspecified kind reads as another reason, so two share a sentence.
	if len(seen) != len(viewsv1.MissingPricesKind_name)-1 {
		t.Errorf("%d different sentences for %d kinds", len(seen), len(viewsv1.MissingPricesKind_name)-1)
	}
}

// TestMissingPricesNotesOfNothingHeld checks that a reason about nothing the owner holds or
// targets says so.
func TestMissingPricesNotesOfNothingHeld(t *testing.T) {
	t.Parallel()
	const quota = viewsv1.MissingPricesKind_MISSING_PRICES_KIND_QUOTA_USED_UP
	for _, only := range []bool{true, false} {
		notes := MissingPricesNotes(&viewsv1.SyncStatus{ConnectorInstance: "eodhd", MissingPrices: []*viewsv1.MissingPrices{{Kind: quota, Count: 3, SecondaryOnly: only}}})
		if len(notes) != 1 || strings.Contains(notes[0], "You hold and target none of these") != only {
			t.Errorf("notes %q, want them to say that nothing held is missing: %v", notes, only)
		}
	}
}

func TestNoPricesNote(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name   string
		status *viewsv1.SyncStatus
		want   string
	}{
		{name: "no status"},
		{name: "it brought some", status: &viewsv1.SyncStatus{LastSuccessAt: "2026-03-31T06:00:00Z", LastPricesAt: "2026-03-31T06:00:00Z"}},
		{
			name: "it brought none, an earlier one did", status: &viewsv1.SyncStatus{LastSuccessAt: "2026-03-31T06:00:00Z", LastPricesAt: "2026-03-30T06:00:00Z", BroughtNoPrices: true},
			want: "The last sync, at 2026-03-31T06:00:00Z, brought no prices. The last one that did was at 2026-03-30T06:00:00Z.",
		},
		{
			name: "none ever did", status: &viewsv1.SyncStatus{LastSuccessAt: "2026-03-31T06:00:00Z", BroughtNoPrices: true},
			want: "The last sync, at 2026-03-31T06:00:00Z, brought no prices. No sync that did is on record.",
		},
	} {
		if got := NoPricesNote(tt.status); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestMissingPricesTitles(t *testing.T) {
	t.Parallel()
	for reason, want := range map[string]string{
		"quota-used-up":     "The request limit of eodhd for the day was used up",
		"too-many-requests": "A sync of eodhd made too many requests at once",
		"not-listed":        "Prices eodhd doesn't have",
		"several-listings":  "Listed on several exchanges at eodhd",
		"currency":          "Quoted by eodhd in a currency OpenFief can't use",
		"other":             "Prices eodhd didn't get",

		"quota-used-up/secondary":    "Nothing you hold is affected: the request limit of eodhd for the day was used up",
		"several-listings/secondary": "Nothing you hold is affected: listed on several exchanges at eodhd",
	} {
		it := &viewsv1.AttentionItem{Kind: KindPricesMissing, Subject: "eodhd/" + reason, ConnectorInstance: "eodhd"}
		if got := ItemTitle(it); got != want {
			t.Errorf("%s: title %q, want %q", reason, got, want)
		}
	}
}
