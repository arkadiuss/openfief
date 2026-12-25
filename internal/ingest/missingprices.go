package ingest

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// ErrUnknownMissingPricesKind reports a stored kind that is not one of the
// MissingPricesKind names.
var ErrUnknownMissingPricesKind = errors.New("unknown kind of missing prices")

// MissingPricesKind says why a market-data connector got no new prices of
// some instruments or indices. It is a fixed list, so what the owner reads
// about it are the core's words, never a plugin's text.
type MissingPricesKind int

// The kinds. The zero kind is not a kind.
const (
	// MissingOther: any other reason, one the core doesn't know included.
	MissingOther MissingPricesKind = iota + 1
	// MissingQuotaUsedUp: the source's request limit of the day is used up.
	MissingQuotaUsedUp
	// MissingTooManyRequests: the source asked for a pause after too many
	// requests in a short time.
	MissingTooManyRequests
	// MissingNotListed: the source doesn't list them.
	MissingNotListed
	// MissingSeveralListings: the source lists them on several exchanges,
	// and nothing says which one to take.
	MissingSeveralListings
	// MissingCurrency: the source quotes them in a currency the connector
	// can't use.
	MissingCurrency
)

// missingPricesNames are the kinds' names, as stored and as an attention
// item's subject holds them.
func missingPricesNames() []string {
	return []string{
		MissingOther:           "other",
		MissingQuotaUsedUp:     "quota-used-up",
		MissingTooManyRequests: "too-many-requests",
		MissingNotListed:       "not-listed",
		MissingSeveralListings: "several-listings",
		MissingCurrency:        "currency",
	}
}

// String returns the kind's name, such as "quota-used-up", or a placeholder
// for an invalid one.
func (k MissingPricesKind) String() string {
	if names := missingPricesNames(); k >= MissingOther && int(k) < len(names) {
		return names[k]
	}
	return fmt.Sprintf("MissingPricesKind(%d)", int(k))
}

// ParseMissingPricesKind returns the kind named s, or an error wrapping
// ErrUnknownMissingPricesKind.
func ParseMissingPricesKind(s string) (MissingPricesKind, error) {
	if i := slices.Index(missingPricesNames(), s); i >= int(MissingOther) {
		return MissingPricesKind(i), nil
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownMissingPricesKind, s)
}

// MissingPrices is how many instruments and indices a sync got no new
// prices of, for one reason. It names none of them.
type MissingPrices struct {
	Kind  MissingPricesKind
	Count int
}

// Limits of what a delivery says about missing prices. It only informs the
// owner, so what is above them is left out and the delivery still imported.
const (
	// MaxMissingPricesEntries is how many entries of a delivery count.
	MaxMissingPricesEntries = 32
	// MaxMissingPricesCount caps the count of each kind.
	MaxMissingPricesCount = 100_000
)

// SumMissingPrices returns one entry per kind among the first
// MaxMissingPricesEntries of in, in the kinds' order, with the sum of its
// counts, at most MaxMissingPricesCount. A kind that isn't one counts as
// MissingOther; an entry without a positive count is left out.
func SumMissingPrices(in []MissingPrices) []MissingPrices {
	sums := make([]int, len(missingPricesNames()))
	for _, m := range in[:min(len(in), MaxMissingPricesEntries)] {
		if m.Kind < MissingOther || int(m.Kind) >= len(sums) {
			m.Kind = MissingOther
		}
		if m.Count > 0 {
			sums[m.Kind] = min(sums[m.Kind]+min(m.Count, MaxMissingPricesCount), MaxMissingPricesCount)
		}
	}
	var out []MissingPrices
	for kind, n := range sums {
		if n > 0 {
			out = append(out, MissingPrices{Kind: MissingPricesKind(kind), Count: n})
		}
	}
	return out
}

// MissingPricesFor is how long a kind of missing prices stands after the
// last sync that had it. A daily request limit refuses some syncs of a day
// and not others, so the latest sync alone would raise and clear an item
// every day.
const MissingPricesFor = 24 * time.Hour

// StandingMissingPrices is a kind of missing prices an instance has had in
// the MissingPricesFor before its latest successful sync ended.
type StandingMissingPrices struct {
	Kind MissingPricesKind
	// Count is the most instruments and indices one of those syncs missed.
	Count int
	// Last is when the latest sync that had it ended.
	Last time.Time
}
