package app

import (
	"context"
	"fmt"
	"strconv"

	"github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/ingest"
)

// MissingPrices is the check of the prices the market-data connectors didn't
// get (D-130, D-196): each reason an instance had in the day before its latest
// successful sync (ingest.SyncStatus.MissingPrices) is a condition, its subject
// the instance and the reason, its detail and count how many instruments and
// indices the worst of those syncs missed. So a sync that repeats a reason
// updates its item, another reason has its own, and an acknowledged item opens
// again only when more are missing. It clears after a day of syncs without the
// reason. A reason that kept no price of anything the owner holds or targets
// from any of those syncs has a subject of its own, "<instance>/<reason>/secondary",
// so that an acknowledged item about such instruments never hides that a price
// of a holding goes missing: then this item clears and the other is news. The detail is the core's own words and names no instrument.
func MissingPrices(s Syncs) Check {
	return Check{Kind: attention.KindPricesMissing, Find: func(ctx context.Context) ([]attention.Condition, error) {
		statuses, err := s.SyncStatuses(ctx)
		if err != nil {
			return nil, fmt.Errorf("loading sync statuses: %w", err)
		}
		var out []attention.Condition
		for i := range statuses {
			for _, m := range statuses[i].MissingPrices {
				out = append(out, attention.Condition{
					Kind: attention.KindPricesMissing, Subject: missingPricesSubject(statuses[i].Instance, &m),
					Detail: missingPricesDetail(&m), Count: m.Count,
				})
			}
		}
		return out, nil
	}}
}

// missingPricesSubject names the item of m, one of instance's reasons.
func missingPricesSubject(instance string, m *ingest.StandingMissingPrices) string {
	subject := instance + "/" + m.Kind.String()
	if m.SecondaryOnly {
		return subject + "/" + attention.SecondaryPrices
	}
	return subject
}

// missingPricesDetail words the instruments and indices m counts.
func missingPricesDetail(m *ingest.StandingMissingPrices) string {
	what, them := strconv.Itoa(m.Count)+" instruments and indices got no new prices in a sync.", "them"
	if m.Count == 1 {
		what, them = "1 instrument or index got no new price in a sync.", "it"
	}
	if m.SecondaryOnly {
		what += " You neither hold nor target " + them + ": a fief may trade " + them + ", or only the connector's configuration lists " + them + "."
	}
	switch m.Kind {
	case ingest.MissingQuotaUsedUp, ingest.MissingTooManyRequests:
		if m.SecondaryOnly {
			return what + " OpenFief asks for what you hold first."
		}
		return what + " OpenFief asks for " + them + " first in the next sync, what you hold before the rest."
	case ingest.MissingNotListed, ingest.MissingSeveralListings, ingest.MissingCurrency, ingest.MissingOther:
	}
	return what
}
