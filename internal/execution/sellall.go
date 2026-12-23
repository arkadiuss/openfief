package execution

import (
	"errors"
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// The decision every sell-all intent carries: the owner's own confirmation,
// not a policy's, allowed it.
const (
	SellAllRule    RuleID = "owner.sell-all"
	SellAllVersion string = "owner-confirmed"
)

// Connection says whether the account a fief trades in has a trading
// connection, through which the gateway can send an order.
type Connection string

// The connections, a closed set.
const (
	// ConnectionTrading: the gateway sends orders to the broker.
	ConnectionTrading Connection = "trading"
	// ConnectionNone: the owner places orders by hand.
	ConnectionNone Connection = "none"
)

// ErrUnknownConnection reports a sell-all that doesn't say whether the account
// has a trading connection.
var ErrUnknownConnection = errors.New("the account's trading connection is not known")

// SellAll reserves the owner's sell-all of a suspended or revoked fief
// (fiefs.Fief.SellAll, which says when it is refused) and returns a sale
// intent for each exit, by ISIN: a complete exit of one holding, named by its
// reservation, at the price fiefs.SalePrice gives it, allowed by SellAllRule.
//
// It is the owner's action, not an intent of the fief's agent, so the fief's
// mode doesn't apply. The account's trading connection decides the path: with
// one, the owner's confirmation, a passkey approval, routes each order; with
// none, each intent awaits the owner, who places it by hand
// (Intent.PlaceByHand). A connection outside the set fails with
// ErrUnknownConnection (D-245, D-246, D-266, P-76). Nothing calls it but the owner's
// confirmation; a refused sell-all reserves nothing and returns no intent.
func SellAll(f *fiefs.Fief, r *fiefs.SellAllRequest, account Connection, fees fiefs.FeeSchedule) (fiefs.Fief, []Intent, error) {
	if account != ConnectionTrading && account != ConnectionNone {
		return fiefs.Fief{}, nil, ErrUnknownConnection
	}
	next, exits, err := f.SellAll(r, fees)
	if err != nil {
		return fiefs.Fief{}, nil, fmt.Errorf("selling all: %w", err)
	}
	intents := make([]Intent, 0, len(exits))
	for _, e := range exits {
		i, err := exitIntent(f.ID, &e, account)
		if err != nil {
			return fiefs.Fief{}, nil, err
		}
		intents = append(intents, i)
	}
	return next, intents, nil
}

// exitIntent returns the sale intent of one exit e of the fief, taken along the
// intent's machine as far as the owner's confirmation takes it: routed with a
// trading connection, awaiting the owner with none.
func exitIntent(fief fiefs.ID, e *fiefs.Exit, account Connection) (Intent, error) {
	i, err := newIntent(&Request{
		ID: IntentID(e.Reservation), Fief: fief, Instrument: e.Instrument, Side: SideSell,
		Quantity: e.Units, Limit: e.Limit,
	}, OriginSellAll)
	if err != nil {
		return Intent{}, err
	}
	allow, err := NewPolicyDecision(OutcomeAllow, SellAllVersion, SellAllRule)
	if err != nil {
		return Intent{}, err
	}
	d, err := allow.WithReservation(e.Reservation)
	if err != nil {
		return Intent{}, err
	}
	// The path of an order the owner approves, or places by hand.
	path := fiefs.ModeManual
	if account == ConnectionTrading {
		path = fiefs.ModeApproveEach
	}
	if i, err = i.decide(path, EventReserve, &d); err != nil {
		return Intent{}, err
	}
	if i, err = i.move(path, EventAwaitApproval); err != nil || account == ConnectionNone {
		return i, err
	}
	if i, err = i.move(path, EventApprove); err != nil {
		return Intent{}, err
	}
	i.Route = RouteBroker
	return i, nil
}

// Unsold is what one of a sell-all's orders left unsold.
type Unsold struct {
	Instrument ledger.Instrument
	Units      kernel.Quantity
}

// UnsoldOf returns what a sell-all's intents and the orders they became left
// unsold, by intent, in intents' order, with none for what is sold in full. At
// the close the caller raises an attention item with it, for the owner to price
// again in a new sell-all once the orders are confirmed done and their unsold
// units released (D-266). An intent whose order isn't among orders sold
// nothing. Units a cancel confirmed filled count as sold before their fills are
// reported. An intent that is no sell-all's is left out.
func UnsoldOf(intents []Intent, orders []Order) []Unsold {
	var out []Unsold
	for n := range intents {
		i := &intents[n]
		if i.Origin != OriginSellAll {
			continue
		}
		left := i.Quantity
		if at := slices.IndexFunc(orders, func(o Order) bool { return o.Intent == i.ID }); at >= 0 {
			left = orders[at].Remaining().Sub(orders[at].Pending())
		}
		if left.Sign() > 0 {
			out = append(out, Unsold{Instrument: i.Instrument, Units: left})
		}
	}
	return out
}
