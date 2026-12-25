package ingest

import (
	"cmp"
	"slices"

	"github.com/arkadiuss/openfief/internal/ledger"
)

// MarketDataScope is what a sync asks a market-data connector to price
// (D-93): the instruments the owner holds and the model portfolio's
// instrument targets, as the ledger writes them, and the model portfolio's
// market indices, by the name the owner gave each (D-96). A connector adds
// the instruments its own config lists to watch.
type MarketDataScope struct {
	Instruments []ledger.Instrument
	Indices     []string
	// FiefOnly are the ISINs among Instruments that the owner neither holds
	// nor targets, in order: a fief may trade them (D-240). They come after
	// the others where the source's request limit runs short.
	FiefOnly []ledger.ISIN
}

// NewMarketDataScope returns the scope of the instruments the owner holds or
// targets, of indices, and of the instruments fiefs may trade: each once,
// instruments in ISIN then venue symbol order, indices by name. An instrument
// of a fief whose ISIN is among the first is one of those, whatever its
// symbol, since a price is found by ISIN alone (D-51). An empty index name is
// left out.
func NewMarketDataScope(instruments []ledger.Instrument, indices []string, fiefs []ledger.Instrument) MarketDataScope {
	var out MarketDataScope
	if all := slices.Concat(instruments, fiefs); len(all) > 0 {
		slices.SortFunc(all, func(a, b ledger.Instrument) int {
			return cmp.Or(cmp.Compare(a.ISIN.String(), b.ISIN.String()), cmp.Compare(a.Symbol, b.Symbol))
		})
		out.Instruments = slices.Compact(all)
	}
	for i := range out.Instruments {
		isin := out.Instruments[i].ISIN
		if !slices.ContainsFunc(instruments, func(in ledger.Instrument) bool { return in.ISIN == isin }) {
			out.FiefOnly = append(out.FiefOnly, isin)
		}
	}
	out.FiefOnly = slices.Compact(out.FiefOnly)
	for _, ix := range indices {
		if ix != "" {
			out.Indices = append(out.Indices, ix)
		}
	}
	slices.Sort(out.Indices)
	out.Indices = slices.Compact(out.Indices)
	return out
}
