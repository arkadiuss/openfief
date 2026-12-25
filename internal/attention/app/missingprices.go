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
// reason. The detail is the core's own words and names no instrument.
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
					Kind: attention.KindPricesMissing, Subject: statuses[i].Instance + "/" + m.Kind.String(),
					Detail: missingPricesDetail(m.Kind, m.Count), Count: m.Count,
				})
			}
		}
		return out, nil
	}}
}

// missingPricesDetail words n instruments and indices without new prices
// because of kind.
func missingPricesDetail(kind ingest.MissingPricesKind, n int) string {
	what, them := strconv.Itoa(n)+" instruments and indices got no new prices in a sync.", "them"
	if n == 1 {
		what, them = "1 instrument or index got no new price in a sync.", "it"
	}
	switch kind {
	case ingest.MissingQuotaUsedUp, ingest.MissingTooManyRequests:
		return what + " OpenFief asks for " + them + " first in the next sync."
	case ingest.MissingNotListed, ingest.MissingSeveralListings, ingest.MissingCurrency, ingest.MissingOther:
	}
	return what
}
