package answer

import (
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// MissingPricesNotes says, a sentence or more for each, why prices of the
// instance st is of were missing in the last day and what the owner can do;
// none when none were.
func MissingPricesNotes(st *viewsv1.SyncStatus) []string {
	out := make([]string, 0, len(st.GetMissingPrices()))
	for _, m := range st.GetMissingPrices() {
		note := missingPricesNote(st.GetConnectorInstance(), m.GetKind(), int(m.GetCount()))
		if m.GetSecondaryOnly() {
			note += " You hold and target none of these: a fief may trade them, or only the plugin's configuration lists them."
		}
		out = append(out, note)
	}
	return out
}

// missingPricesNote says why n instruments and indices of instance got no new
// prices.
func missingPricesNote(instance string, kind viewsv1.MissingPricesKind, n int) string {
	what := Plural(n, "instrument or index", "instruments and indices")
	switch kind {
	case viewsv1.MissingPricesKind_MISSING_PRICES_KIND_QUOTA_USED_UP:
		return instance + " used up its request limit for the day: " + what +
			" got no new prices in a sync. OpenFief asks for them first in the next sync, what you hold before the rest. A larger plan with the provider raises the limit."
	case viewsv1.MissingPricesKind_MISSING_PRICES_KIND_TOO_MANY_REQUESTS:
		return instance + " made too many requests in a short time: " + what +
			" got no new prices in a sync. OpenFief asks for them first in the next sync, what you hold before the rest."
	case viewsv1.MissingPricesKind_MISSING_PRICES_KIND_NOT_LISTED:
		return instance + " finds no listing for " + what + ", so it has no prices of them."
	case viewsv1.MissingPricesKind_MISSING_PRICES_KIND_SEVERAL_LISTINGS:
		return instance + " finds " + what + " on several exchanges and takes no price until its configuration names one exchange for each."
	case viewsv1.MissingPricesKind_MISSING_PRICES_KIND_CURRENCY:
		return instance + " finds " + what + " quoted in a currency it can't use."
	case viewsv1.MissingPricesKind_MISSING_PRICES_KIND_OTHER, viewsv1.MissingPricesKind_MISSING_PRICES_KIND_UNSPECIFIED:
	}
	return instance + " got no new prices of " + what + " in a sync. Its log may say why."
}

// NoPricesNote says that the latest sync of the instance st is of went through
// and brought no price, and when the last one that did ended; "" when it
// brought some, or none was due.
func NoPricesNote(st *viewsv1.SyncStatus) string {
	if !st.GetBroughtNoPrices() {
		return ""
	}
	out := "The last sync, at " + st.GetLastSuccessAt() + ", brought no prices."
	if at := st.GetLastPricesAt(); at != "" {
		return out + " The last one that did was at " + at + "."
	}
	return out + " No sync that did is on record."
}
