package execution

import "github.com/arkadiuss/openfief/internal/kernel"

// MarketDay is a day an instrument's market-data source has a close of. Volume is
// nil when it has none, which isn't zero (D-273).
type MarketDay struct {
	Date   kernel.Date
	Close  kernel.Money
	Volume *kernel.Quantity
}

// TurnoverOf returns what an instrument traded on the completed trading days its
// market's calendar names, of which its source has delivered: a trading day the source
// has nothing of, or has no volume of, is left out, and none takes its place, so the
// minimum-liquidity rule finds fewer than 20 and denies. A delivered day that isn't one
// of completed counts for nothing.
func TurnoverOf(completed []kernel.Date, delivered []MarketDay) Turnover {
	volumes := make(map[kernel.Date]TradingDay, len(delivered))
	for _, d := range delivered {
		if d.Volume != nil {
			volumes[d.Date] = TradingDay{Date: d.Date, Volume: *d.Volume, Close: d.Close}
		}
	}
	var out Turnover
	for _, day := range completed {
		if d, ok := volumes[day]; ok {
			out.Days = append(out.Days, d)
		}
	}
	return out
}
