package main

import (
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/arkadiuss/openfief/internal/ledger"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
)

// indexTickerSuffix ends the EODHD ticker of every market index.
const indexTickerSuffix = ".INDX"

// indexName is a name that can stand for its own EODHD index ticker, such
// as "WIG20", the manifest's pattern without the suffix.
var indexName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// errBadRequest reports a sync request naming an instrument this connector
// can't read.
var errBadRequest = errors.New("invalid sync request")

// class is how early a sync asks for an instrument or index: what the owner holds or
// targets before the rest, so a quota that runs short leaves out the rest first (D-93).
type class int

const (
	// held: the core asks for it because the owner holds it or the model portfolio
	// targets it, as it also does when the request doesn't say why.
	held class = iota
	// ofFief: the core asks for it only because a fief may trade it.
	ofFief
	// watched: only the config lists it.
	watched
)

// targets is what one sync prices: instruments, each by ISIN once, and
// market indices, each by name once, and how many requested indices it
// can't fetch.
type targets struct {
	instruments []instrument
	indices     []index
	// withoutTicker counts the requested indices whose name can't be a ticker
	// and that the config gives none.
	withoutTicker int
}

// targetsFor returns what a sync of req prices (D-93): the config's
// instruments to watch, then each instrument the core asked for that the
// config doesn't list, with the ledger's symbol it asked for added to the
// symbols an ISIN's closes are delivered under; and the config's indices,
// then each index the core asked for by name, fetched as the ticker of the
// same name (D-96), such as WIG20.INDX. A requested index whose name can't
// be a ticker is only counted. Whatever the request names is held, or ofFief
// when the request marks it so, also when the config lists it too. An
// instrument that isn't a valid ISIN and symbol is errBadRequest.
func (c *config) targetsFor(req *connectorv1.SyncRequest) (targets, error) {
	out := targets{instruments: slices.Clone(c.instruments), indices: slices.Clone(c.indices)}
	if err := out.addInstruments(req.GetInstruments(), req.GetFiefIsins()); err != nil {
		return targets{}, err
	}
	out.addIndices(req.GetIndices())
	return out, nil
}

// addInstruments adds the instruments the core asked for, those of fiefs marked so.
func (t *targets) addInstruments(asked []*connectorv1.Instrument, fiefs []string) error {
	byISIN := make(map[ledger.ISIN]int, len(t.instruments))
	for i := range t.instruments {
		byISIN[t.instruments[i].isin] = i
	}
	for _, pb := range asked {
		isin, err := ledger.ParseISIN(pb.GetIsin())
		if err != nil || pb.GetSymbol() == "" {
			return fmt.Errorf("%w: instrument %q/%q", errBadRequest, pb.GetIsin(), pb.GetSymbol())
		}
		i, ok := byISIN[isin]
		if !ok {
			i = len(t.instruments)
			byISIN[isin] = i
			t.instruments = append(t.instruments, instrument{isin: isin})
		}
		in := &t.instruments[i]
		in.class = held
		if slices.Contains(fiefs, pb.GetIsin()) {
			in.class = ofFief
		}
		if !slices.Contains(in.symbols, pb.GetSymbol()) {
			in.symbols = append(slices.Clone(in.symbols), pb.GetSymbol())
		}
	}
	return nil
}

// addIndices adds the indices the core asked for by name.
func (t *targets) addIndices(asked []string) {
	for _, name := range asked {
		if i := slices.IndexFunc(t.indices, func(ix index) bool { return ix.name == name }); i >= 0 {
			t.indices[i].class = held
			continue
		}
		if !indexName.MatchString(name) {
			t.withoutTicker++
			continue
		}
		t.indices = append(t.indices, index{class: held, name: name, ticker: name + indexTickerSuffix})
	}
}
