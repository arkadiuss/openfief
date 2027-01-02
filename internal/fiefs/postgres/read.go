package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// readFief reads a fief with all its parts in one statement, so they are all
// of one moment. Numbers are read as text: they are exact, and JSON's aren't.
const readFief = `
	SELECT f.account_id, f.agent_id, f.sleeve_id, f.thesis_id, 
		CASE WHEN f.state = 'proposed' THEN 0 ELSE COALESCE(f.thesis_version, 0) END, CASE WHEN f.state = 'proposed' THEN '' ELSE COALESCE(f.thesis_sha256, '') END,
		f.version, f.state, f.mode, f.suspension, f.voided, f.drawdown_limit::text, f.currency, f.lease::text,
		f.gains, COALESCE(f.ceiling, 0)::text, f.reserved::text, f.cost::text, f.exit_reserve::text, f.shortfall::text,
		f.handed_over_at, COALESCE(f.handed_over_cost, 0)::text, COALESCE(f.handed_over_exit, 0)::text,
		(SELECT COALESCE(json_agg(json_build_object('id', r.reservation_id, 'sale', r.side = 'sell', 'isin', r.isin, 'symbol', r.symbol,
				'units', r.units::text, 'limit', r.limit_price::text, 'notional', r.notional::text, 'exit', r.exit_reserve::text,
				'unsold', r.unsold::text, 'claimed', r.claimed::text, 'claimedUnits', r.claimed_units::text) ORDER BY r.made), '[]')
			FROM fiefs.reservation r WHERE r.fief_id = f.fief_id AND r.released_at IS NULL),
		(SELECT COALESCE(json_agg(json_build_object('isin', h.isin, 'symbol', h.symbol, 'units', h.units::text, 'reserved', h.reserved_units::text,
				'exit', h.exit_reserve::text, 'lacks', h.lacks::text) ORDER BY h.isin, h.symbol), '[]')
			FROM fiefs.holding h WHERE h.fief_id = f.fief_id),
		(SELECT COALESCE(json_agg(json_build_object('fill', l.execution_id, 'isin', l.isin, 'symbol', l.symbol, 'opened', l.opened::text,
				'units', l.units::text, 'cost', l.cost::text, 'at', l.opened_at) ORDER BY l.opened, l.execution_id), '[]')
			FROM fiefs.lot l WHERE l.fief_id = f.fief_id),
		(SELECT COALESCE(json_agg(json_build_object('kind', b.kind, 'fill', b.execution_id) ORDER BY b.seq), '[]')
			FROM fiefs.breach b WHERE b.fief_id = f.fief_id),
		(SELECT COALESCE(json_agg(json_build_object('isin', o.isin, 'symbol', o.symbol, 'units', o.units::text)), '[]')
			FROM fiefs.handed_over o WHERE o.fief_id = f.fief_id),
		(SELECT COALESCE(array_agg(k.execution_id), '{}') FROM fiefs.booking k WHERE k.fief_id = f.fief_id),
		COALESCE((SELECT v.peak_after FROM fiefs.flow_value v JOIN fiefs.cash_flow c USING (flow_id) WHERE c.fief_id = f.fief_id
			ORDER BY c.flow_id DESC LIMIT 1), 0)::text,
		EXISTS (SELECT FROM fiefs.cash_flow c WHERE c.fief_id = f.fief_id AND c.moves_value
			AND NOT EXISTS (SELECT FROM fiefs.flow_value v WHERE v.flow_id = c.flow_id))
	FROM fiefs.fief f WHERE f.fief_id = $1`

// fiefRow is a fief as readFief returns it.
type fiefRow struct {
	account, agent, sleeve, thesis    string
	thesisVersion                     int
	thesisSHA256                      string
	version                           int64
	state, mode, suspension, drawdown string
	voided                            string
	currency, lease, gains, ceiling   string
	reserved, cost, exit, shortfall   string
	handedOverAt                      *time.Time
	handedCost, handedExit            string
	reservations                      []reservationRow
	holdings, handedOver              []holdingRow
	lots                              []lotRow
	breaches                          []breachRow
	booked                            []string
	peak                              string
	unvalued                          bool
}

type reservationRow struct {
	ID           string `json:"id"`
	Sale         bool   `json:"sale"`
	ISIN         string `json:"isin"`
	Symbol       string `json:"symbol"`
	Units        string `json:"units"`
	Limit        string `json:"limit"`
	Notional     string `json:"notional"`
	Exit         string `json:"exit"`
	Unsold       string `json:"unsold"`
	Claimed      string `json:"claimed"`
	ClaimedUnits string `json:"claimedUnits"`
}

type holdingRow struct {
	ISIN     string `json:"isin"`
	Symbol   string `json:"symbol"`
	Units    string `json:"units"`
	Reserved string `json:"reserved"`
	Exit     string `json:"exit"`
	Lacks    string `json:"lacks"`
}

type lotRow struct {
	Fill   string `json:"fill"`
	ISIN   string `json:"isin"`
	Symbol string `json:"symbol"`
	Opened string `json:"opened"`
	Units  string `json:"units"`
	Cost   string `json:"cost"`
	// At is when the broker filled the buy, nil for a row without it.
	At *time.Time `json:"at"`
}

type breachRow struct {
	Kind string `json:"kind"`
	Fill string `json:"fill"`
}

// Read returns the fief id as one statement sees it, app.ErrUnknownFief when
// there is none, or app.ErrCorrupt when its rows don't add up.
func (s *Store) Read(ctx context.Context, id fiefs.ID) (app.Record, error) {
	var r fiefRow
	err := s.db.QueryRow(ctx, readFief, string(id)).Scan(
		&r.account, &r.agent, &r.sleeve, &r.thesis, &r.thesisVersion, &r.thesisSHA256, &r.version, &r.state, &r.mode, &r.suspension, &r.voided, &r.drawdown, &r.currency, &r.lease,
		&r.gains, &r.ceiling, &r.reserved, &r.cost, &r.exit, &r.shortfall, &r.handedOverAt, &r.handedCost, &r.handedExit,
		&r.reservations, &r.holdings, &r.lots, &r.breaches, &r.handedOver, &r.booked, &r.peak, &r.unvalued,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Record{}, app.ErrUnknownFief
	}
	if err != nil {
		return app.Record{}, fmt.Errorf("reading the fief: %w", asCorrupt(err))
	}
	d := &decoder{}
	out := r.record(d, id)
	if d.err == nil {
		d.err = r.adds(d, &out)
	}
	if d.err != nil {
		return app.Record{}, fmt.Errorf("%w: %w", app.ErrCorrupt, d.err)
	}
	return out, nil
}

// record decodes the row of the fief id.
func (r *fiefRow) record(d *decoder, id fiefs.ID) app.Record {
	d.currency = decode(d, r.currency, kernel.ParseCurrency)
	b := &fiefs.BudgetRecord{Lease: d.money(r.lease), Gains: fiefs.Gains(r.gains), Cost: d.money(r.cost), Shortfall: d.money(r.shortfall)}
	if b.Gains == fiefs.GainsCompound {
		b.Ceiling = d.money(r.ceiling)
	}
	for i := range r.reservations {
		b.Reservations = append(b.Reservations, r.reservations[i].record(d))
	}
	for i := range r.holdings {
		h := &r.holdings[i]
		b.Holdings = append(b.Holdings, fiefs.HoldingRecord{Instrument: d.instrument(h.ISIN, h.Symbol), Units: d.units(h.Units), Exit: d.money(h.Exit), Lacks: d.money(h.Lacks)})
	}
	for _, id := range r.booked {
		b.Booked = append(b.Booked, fiefs.FillID(id))
	}
	f := fiefs.Fief{
		ID: id, State: fiefs.State(r.state), Account: ledger.AccountID(r.account), Mode: fiefs.Mode(r.mode), Suspension: fiefs.Suspension(r.suspension), Voided: fiefs.Voiding(r.voided),
		DrawdownLimit: decode(d, r.drawdown, kernel.ParseDecimal), Budget: decode(d, b, fiefs.RestoreBudget),
	}
	for _, x := range r.breaches {
		f.Breaches = append(f.Breaches, fiefs.BreachRecord{Kind: fiefs.Breach(x.Kind), Cause: fiefs.StoredCause(x.Kind), Fill: fiefs.FillID(x.Fill)})
	}
	r.handOver(d, &f)
	out := app.Record{
		Fief: f, Agent: app.AgentID(r.agent), Sleeve: app.SleeveID(r.sleeve), Thesis: r.thesis, Version: r.version, Peak: d.money(r.peak), Unvalued: r.unvalued,
		ThesisVersion: fiefs.ThesisVersion{Number: r.thesisVersion, SHA256: r.thesisSHA256},
	}
	for i := range r.lots {
		l := &r.lots[i]
		out.Lots = append(out.Lots, ledger.Lot{
			Instrument: d.instrument(l.ISIN, l.Symbol), Opened: decode(d, l.Opened, kernel.ParseDate),
			Quantity: d.units(l.Units), Cost: d.money(l.Cost), Origin: app.LotOrigin(fiefs.FillID(l.Fill)),
		})
		if l.At != nil {
			if out.LotTimes == nil {
				out.LotTimes = map[fiefs.FillID]time.Time{}
			}
			out.LotTimes[fiefs.FillID(l.Fill)] = l.At.UTC()
		}
	}
	return out
}

// handOver sets what the fief handed over, if it did.
func (r *fiefRow) handOver(d *decoder, f *fiefs.Fief) {
	if r.handedOverAt == nil {
		return
	}
	f.HandedOverAt = r.handedOverAt.UTC()
	f.HandedOver = fiefs.Holdings{Units: map[ledger.Instrument]kernel.Quantity{}, Cost: d.money(r.handedCost), ExitReserve: d.money(r.handedExit)}
	for i := range r.handedOver {
		h := &r.handedOver[i]
		f.HandedOver.Units[d.instrument(h.ISIN, h.Symbol)] = d.units(h.Units)
	}
}

// record decodes the row of an open reservation.
func (r *reservationRow) record(d *decoder) fiefs.ReservationRecord {
	return fiefs.ReservationRecord{
		Reservation: fiefs.Reservation{
			ID: fiefs.ReservationID(r.ID), Sale: r.Sale, Instrument: d.instrument(r.ISIN, r.Symbol), Units: d.units(r.Units),
			Limit: d.money(r.Limit), Notional: d.money(r.Notional), Exit: d.money(r.Exit), Unsold: d.units(r.Unsold),
		},
		Claimed: d.money(r.Claimed), ClaimedUnits: d.units(r.ClaimedUnits),
	}
}

// Errors of parts that don't add up. They quote no amount (GR-12).
var (
	errTotals = errors.New("the fief's totals differ from its reservations' and holdings'")
	errUnits  = errors.New("a holding's units differ from its lots' or its sales'")
)

// adds checks that the parts of the fief add up: its row's totals to its
// reservations and holdings, which the reservation's update relies on, and its
// lots to its cost and its holdings' units.
func (r *fiefRow) adds(d *decoder, rec *app.Record) error {
	u := rec.Fief.Budget.Usage()
	if !u.Reserved.Equal(d.money(r.reserved)) || !u.ExitReserve.Equal(d.money(r.exit)) {
		return errTotals
	}
	if err := rec.Fief.Budget.CheckLots(rec.Lots); err != nil {
		return fmt.Errorf("the fief's lots: %w", err)
	}
	held := map[ledger.Instrument]kernel.Quantity{}
	seen := map[ledger.Instrument]bool{}
	for i := range rec.Lots {
		held[rec.Lots[i].Instrument] = held[rec.Lots[i].Instrument].Add(rec.Lots[i].Quantity)
	}
	for i := range r.holdings {
		h := &r.holdings[i]
		in, units := d.instrument(h.ISIN, h.Symbol), d.units(h.Units)
		if !held[in].Equal(units) || !rec.Fief.Budget.FreeUnits(in).Equal(units.Sub(d.units(h.Reserved))) {
			return errUnits
		}
		seen[in] = true
	}
	for in := range held {
		if !seen[in] {
			return errUnits
		}
	}
	return d.err
}

// decoder decodes a fief's values and keeps the first error.
type decoder struct {
	currency kernel.Currency
	err      error
}

// decode returns parse of v, and keeps its error.
func decode[V, T any](d *decoder, v V, parse func(V) (T, error)) T { //nolint:ireturn // T is a value of the kernel or the domain, never an interface
	out, err := parse(v)
	if err != nil && d.err == nil {
		d.err = err
	}
	return out
}

// money returns s in the fief's currency.
func (d *decoder) money(s string) kernel.Money {
	return kernel.NewMoney(decode(d, s, kernel.ParseDecimal), d.currency)
}

// units returns the units s.
func (d *decoder) units(s string) kernel.Quantity { return decode(d, s, kernel.ParseQuantity) }

// instrument returns the instrument isin and symbol name.
func (d *decoder) instrument(isin, symbol string) ledger.Instrument {
	return ledger.Instrument{ISIN: decode(d, isin, ledger.ParseISIN), Symbol: symbol}
}
