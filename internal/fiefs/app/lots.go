package app

import (
	"fmt"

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

// ConsumeLots takes units of the instrument in from lots, oldest first
// (ledger.ConsumeFIFO), and returns the lots left and the cost of those taken
// in c. A sale of more units than the lots hold takes all of them: the rest was
// never the fief's (fiefs.BreachPastHoldings).
func ConsumeLots(lots []ledger.Lot, in ledger.Instrument, units kernel.Quantity, c kernel.Currency) ([]ledger.Lot, kernel.Money, error) {
	var held, others []ledger.Lot
	var have kernel.Quantity
	for i := range lots {
		if lots[i].Instrument != in {
			others = append(others, lots[i])
			continue
		}
		held = append(held, lots[i])
		have = have.Add(lots[i].Quantity)
	}
	if units.Cmp(have) > 0 {
		units = have
	}
	if units.Sign() <= 0 {
		return lots, kernel.NewMoney(kernel.Decimal{}, c), nil
	}
	took, err := ledger.ConsumeFIFO(held, units)
	if err != nil {
		return nil, kernel.Money{}, fmt.Errorf("consuming the fief's lots: %w", err)
	}
	cost, err := fiefs.LotsCost(took.Consumed, c)
	if err != nil {
		return nil, kernel.Money{}, fmt.Errorf("adding up the lots' cost: %w", err)
	}
	return append(others, took.Remaining...), cost, nil
}
