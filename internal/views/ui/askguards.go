package ui

import (
	"fmt"
	"net/http"
	"time"

	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

// clientAddress returns the browser's address as the core handed it to the UI
// (openfief.ClientIPHeader), "" when it could not tell. Only the core can reach
// the UI (requireCore), and it drops what a browser sent in that header, so it
// is believed; it is used to count questions and never to decide who may read.
func clientAddress(r *http.Request) string {
	return r.Header.Get(openfief.ClientIPHeader)
}

// humanWait says how long it is until a limit ends, as the Ask box tells a
// person: "less than a minute", "about 5 minutes", "about 3 hours". It rounds
// up to the minute and speaks of hours from two on, so the person never
// returns before it has ended.
func humanWait(d time.Duration) string {
	switch minutes := int((d + time.Minute - 1) / time.Minute); {
	case d <= 0, minutes <= 1:
		return "less than a minute"
	case time.Duration(minutes)*time.Minute < 2*time.Hour:
		return fmt.Sprintf("about %d minutes", minutes)
	default:
		return fmt.Sprintf("about %d hours", int((d+time.Hour-1)/time.Hour))
	}
}

// resetsPhrase is "in about N minutes" for a limit that ends at at, or "later"
// when the core named no time or it has passed.
func resetsPhrase(at, now time.Time) string {
	if at.IsZero() || !at.After(now) {
		return "later"
	}
	return "in " + humanWait(at.Sub(now))
}
