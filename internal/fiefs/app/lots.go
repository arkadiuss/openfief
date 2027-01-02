package app

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// lotSource is the source of a fief's lots: the fills of its buys, each named
// by its execution ID.
const lotSource = "fill"

// OpenLot returns lots with the one the buy p opened on the day day.
func OpenLot(lots []ledger.Lot, p *fiefs.Purchase, day kernel.Date) []ledger.Lot {
	out := make([]ledger.Lot, 0, len(lots)+1)
	out = append(out, lots...)
	return append(out, ledger.Lot{
		Instrument: p.Instrument, Opened: day, Quantity: p.Units, Cost: p.Cost, Origin: LotOrigin(p.ID),
	})
}

// LotOrigin returns the key of the lot the fill id opened.
func LotOrigin(id fiefs.FillID) ledger.TransactionKey {
	return ledger.TransactionKey{Source: lotSource, ExternalID: string(id)}
}

// ConsumeLots takes units of the instrument in from lots, oldest first, and
// returns the lots left and the cost of those taken in c. Lots of one day go by
// when the broker filled their buys, which filled says, and lots of one instant
// by their keys. That differs from the account's ledger, which has no time and
// goes by the keys alone (ledger.ConsumeFIFO): as text, the key of order 10
// comes before that of order 9. A lot with no time stored goes before the others
// of its day. A sale of more units than the lots hold takes all of them: the
// rest was never the fief's (fiefs.BreachPastHoldings).
func ConsumeLots(
	lots []ledger.Lot, filled map[fiefs.FillID]time.Time, in ledger.Instrument, units kernel.Quantity, c kernel.Currency,
) ([]ledger.Lot, kernel.Money, error) {
	var held, left []ledger.Lot
	for i := range lots {
		if lots[i].Instrument != in {
			left = append(left, lots[i])
			continue
		}
		held = append(held, lots[i])
	}
	if units.Sign() <= 0 || len(held) == 0 {
		return lots, kernel.NewMoney(kernel.Decimal{}, c), nil
	}
	slices.SortFunc(held, func(a, b ledger.Lot) int {
		return cmp.Or(
			a.Opened.Compare(b.Opened),
			filled[fiefs.FillID(a.Origin.ExternalID)].Compare(filled[fiefs.FillID(b.Origin.ExternalID)]),
			strings.Compare(a.Origin.ExternalID, b.Origin.ExternalID),
		)
	})
	var taken []ledger.Lot
	for i := range held {
		n := held[i].Quantity
		if units.Cmp(n) < 0 {
			n = units
		}
		if n.Sign() <= 0 {
			left = append(left, held[i])
			continue
		}
		// One lot at a time, so that the order stays this one and the ledger splits the cost.
		took, err := ledger.ConsumeFIFO(held[i:i+1], n)
		if err != nil {
			return nil, kernel.Money{}, fmt.Errorf("consuming the fief's lots: %w", err)
		}
		taken, left = append(taken, took.Consumed...), append(left, took.Remaining...)
		units = units.Sub(n)
	}
	cost, err := fiefs.LotsCost(taken, c)
	if err != nil {
		return nil, kernel.Money{}, fmt.Errorf("adding up the lots' cost: %w", err)
	}
	return left, cost, nil
}
