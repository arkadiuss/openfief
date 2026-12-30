package answer

import (
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// The words for market data that is still loading, wherever a view shows
// it. The sentence under an item's title is the item's detail, which the core
// writes: valuation.SeriesGap.Detail.
const (
	loadingTitle = "Market data is still loading"
	loadedTitle  = "Market data was still loading"
	loadingWord  = "Loading"
)

// loadingItemTitle titles an item that is only about data still loading.
func loadingItemTitle(it *viewsv1.AttentionItem) string {
	if it.GetState() == viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_RESOLVED {
		return loadedTitle
	}
	return loadingTitle
}

// LoadingAccount says that an account is valued through the day through, in
// words, because the CPI, the reference rate or both are still loading, and
// then what it waits for (LoadingReading, or what each holding lacks).
func LoadingAccount(cpi, rate bool, through, waitsFor string) string {
	what := "Inflation data is"
	switch {
	case cpi && rate:
		what = "Inflation data and NBP reference rates are"
	case rate:
		what = "NBP reference rate data is"
	}
	return what + " still loading, so this account is valued through " + through + " for now. " + waitsFor + "."
}

// LoadingReading says that an account waits for the reading of month, in
// words.
func LoadingReading(month string) string { return "It has no reading for " + month + " yet" }
