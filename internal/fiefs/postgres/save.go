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
)

// errTooLong reports a number longer than the kernel reads back.
var errTooLong = errors.New("a number too long to store")

// num returns d as the store writes it. One the kernel would refuse to read
// back is refused here, before it makes a fief nobody can read.
func num(d kernel.Decimal) (string, error) {
	s := d.String()
	if len(s) > kernel.MaxDecimalBytes {
		return "", errTooLong
	}
	return s, nil
}

// nums is num for several numbers.
func nums(ds ...kernel.Decimal) ([]string, error) {
	out := make([]string, 0, len(ds))
	for _, d := range ds {
		s, err := num(d)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// columns are a fief's numbers as its row holds them.
type columns struct {
	currency, lease, drawdown, reserved, cost, exit, shortfall string
	// ceiling is nil for a fief whose gains don't compound, and the last two for
	// one that handed nothing over.
	ceiling, handedCost, handedExit *string
}

// fiefColumns returns f's numbers.
func fiefColumns(f *fiefs.Fief) (columns, error) {
	u := f.Budget.Usage()
	lease := f.Budget.Lease().Amount()
	n, err := nums(lease.Amount(), f.DrawdownLimit, u.Reserved.Amount(), u.Cost.Amount(), u.ExitReserve.Amount(), u.Shortfall.Amount())
	if err != nil {
		return columns{}, err
	}
	out := columns{currency: lease.Currency().String(), lease: n[0], drawdown: n[1], reserved: n[2], cost: n[3], exit: n[4], shortfall: n[5]}
	if ceiling, ok := f.Budget.Ceiling(); ok {
		s, err := num(ceiling.Amount())
		if err != nil {
			return columns{}, err
		}
		out.ceiling = &s
	}
	if !f.HandedOverAt.IsZero() {
		h, err := nums(f.HandedOver.Cost.Amount(), f.HandedOver.ExitReserve.Amount())
		if err != nil {
			return columns{}, err
		}
		out.handedCost, out.handedExit = &h[0], &h[1]
	}
	return out, nil
}

// Save stores c, or fails with app.ErrStale when the fief isn't at c.Was's
// version any more, and with app.ErrFillElsewhere when the fill it books is
// already booked to another fief.
func (s *Store) Save(ctx context.Context, c *app.Change) error {
	if err := c.CheckRevocation(); err != nil {
		return err //nolint:wrapcheck // the caller says what failed
	}
	return s.InTx(ctx, func(ctx context.Context) error {
		if err := s.saveFief(ctx, c); err != nil {
			return err
		}
		b := &pgx.Batch{}
		if err := queueReservations(b, c); err != nil {
			return err
		}
		if err := queueHoldings(b, c); err != nil {
			return err
		}
		// The booking goes before the lot of the same fill, so that a fill booked
		// elsewhere fails on the key send knows.
		if err := queueHistory(b, c); err != nil {
			return err
		}
		if err := queueLots(b, c); err != nil {
			return err
		}
		return s.send(ctx, b)
	})
}

// saveFief updates the fief's row.
func (s *Store) saveFief(ctx context.Context, c *app.Change) error {
	f := &c.Next
	n, err := fiefColumns(f)
	if err != nil {
		return err
	}
	var handedOverAt any
	if !f.HandedOverAt.IsZero() {
		handedOverAt = f.HandedOverAt
	}
	var thesis fiefs.ThesisVersion
	if c.Decision != nil {
		thesis = c.Decision.Thesis
	}
	// Only the approval of a new fief sets the thesis's version, and voiding it, which
	// has the fief proposed again, takes it back.
	err = s.expectOne(ctx, `
		UPDATE fiefs.fief SET
			version = version + 1, state = $3, mode = $4, suspension = $5, drawdown_limit = $6, lease = $7, gains = $8, ceiling = $9,
			reserved = $10, cost = $11, exit_reserve = $12, shortfall = $13, handed_over_at = $14, handed_over_cost = $15,
			handed_over_exit = $16, voided = $17, changed_at = $18, account_id = $19,
			thesis_version = CASE WHEN $3 = 'proposed' THEN NULL ELSE COALESCE(NULLIF($20, 0), thesis_version) END,
			thesis_sha256 = CASE WHEN $3 = 'proposed' THEN NULL ELSE COALESCE(NULLIF($21, ''), thesis_sha256) END
		WHERE fief_id = $1 AND version = $2`,
		string(f.ID), c.Was.Version, string(f.State), string(f.Mode), string(f.Suspension), n.drawdown, n.lease, string(f.Budget.Record().Gains), n.ceiling,
		n.reserved, n.cost, n.exit, n.shortfall, handedOverAt, n.handedCost, n.handedExit, string(f.Voided), c.At, string(f.Account),
		thesis.Number, thesis.SHA256)
	switch {
	case errors.Is(err, errRefused):
		return app.ErrStale
	case err != nil:
		return fmt.Errorf("updating the fief: %w", asCorrupt(err))
	}
	return nil
}

// queueReservations queues the reservations c opens or changes, and the
// release of those it no longer holds.
func queueReservations(b *pgx.Batch, c *app.Change) error {
	next := c.Next.Budget.Record()
	for i := range next.Reservations {
		if err := queueReservation(b, c, &next.Reservations[i]); err != nil {
			return err
		}
	}
	was := c.Was.Fief.Budget.Reservations()
	for i := range was {
		if find(next.Reservations, was[i].ID) == nil {
			b.Queue("UPDATE fiefs.reservation SET released_at = $2 WHERE reservation_id = $1", string(was[i].ID), c.At)
		}
	}
	return nil
}

// queueReservation queues r as it is now. One whose ID another fief has, or a
// released reservation has, is refused by the table.
func queueReservation(b *pgx.Batch, c *app.Change, r *fiefs.ReservationRecord) error {
	n, err := nums(r.Units.Decimal(), r.Limit.Amount(), r.Notional.Amount(), r.Exit.Amount(), r.Unsold.Decimal(), r.Claimed.Amount(), r.ClaimedUnits.Decimal())
	if err != nil {
		return err
	}
	if _, open := c.Was.Fief.Budget.Reservation(r.ID); open {
		b.Queue(`
			UPDATE fiefs.reservation SET units = $2, notional = $3, exit_reserve = $4, unsold = $5 WHERE reservation_id = $1`,
			string(r.ID), n[0], n[2], n[3], n[4])
		return nil
	}
	side := "buy"
	if r.Sale {
		side = "sell"
	}
	b.Queue(`
		INSERT INTO fiefs.reservation (reservation_id, fief_id, side, isin, symbol, units, limit_price, notional, exit_reserve, unsold, claimed, claimed_units, made_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		string(r.ID), string(c.Next.ID), side, r.Instrument.ISIN.String(), r.Instrument.Symbol, n[0], n[1], n[2], n[3], n[4], n[5], n[6], c.At)
	return nil
}

// queueHoldings queues the fief's holdings, written anew: there are few, and
// their row is never referred to but by the lots.
func queueHoldings(b *pgx.Batch, c *app.Change) error {
	next := c.Next.Budget.Record()
	b.Queue("DELETE FROM fiefs.holding WHERE fief_id = $1", string(c.Next.ID))
	for i := range next.Holdings {
		h := &next.Holdings[i]
		reserved := h.Units.Sub(c.Next.Budget.FreeUnits(h.Instrument))
		n, err := nums(h.Units.Decimal(), reserved.Decimal(), h.Exit.Amount(), h.Lacks.Amount())
		if err != nil {
			return err
		}
		b.Queue(`
			INSERT INTO fiefs.holding (fief_id, isin, symbol, units, reserved_units, exit_reserve, lacks) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			string(c.Next.ID), h.Instrument.ISIN.String(), h.Instrument.Symbol, n[0], n[1], n[2], n[3])
	}
	return nil
}

// queueLots queues the fief's lots when a fill or a hand-over changed them: those
// that are gone, those left and the one the fill opened, with its time.
func queueLots(b *pgx.Batch, c *app.Change) error {
	if c.Fill == nil && c.Next.HandedOverAt.Equal(c.Was.Fief.HandedOverAt) {
		return nil
	}
	left := make([]string, 0, len(c.Lots))
	for i := range c.Lots {
		left = append(left, c.Lots[i].Origin.ExternalID)
	}
	b.Queue("DELETE FROM fiefs.lot WHERE fief_id = $1 AND execution_id <> ALL($2)", string(c.Next.ID), left)
	for i := range c.Lots {
		l := &c.Lots[i]
		var opened *time.Time
		if c.Fill != nil && string(c.Fill.ID) == l.Origin.ExternalID {
			opened = &c.Fill.At
		}
		n, err := nums(l.Quantity.Decimal(), l.Cost.Amount())
		if err != nil {
			return err
		}
		b.Queue(`
			INSERT INTO fiefs.lot (execution_id, fief_id, isin, symbol, opened, units, cost, opened_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (fief_id, execution_id) DO UPDATE SET units = EXCLUDED.units, cost = EXCLUDED.cost`,
			l.Origin.ExternalID, string(c.Next.ID), l.Instrument.ISIN.String(), l.Instrument.Symbol, l.Opened.String(), n[0], n[1], opened)
	}
	return nil
}

// queueHistory queues what c adds to the fief's history: the fill it books,
// the breaches it raises and the holdings it hands over.
func queueHistory(b *pgx.Batch, c *app.Change) error {
	id := string(c.Next.ID)
	for i := len(c.Was.Fief.Breaches); i < len(c.Next.Breaches); i++ {
		r := &c.Next.Breaches[i]
		b.Queue("INSERT INTO fiefs.breach (fief_id, seq, kind, execution_id, raised_at) VALUES ($1, $2, $3, $4, $5)",
			id, i+1, string(r.Kind), string(r.Fill), c.At)
	}
	if c.Was.Fief.HandedOverAt.IsZero() {
		for in, units := range c.Next.HandedOver.Units {
			n, err := num(units.Decimal())
			if err != nil {
				return err
			}
			b.Queue("INSERT INTO fiefs.handed_over (fief_id, isin, symbol, units) VALUES ($1, $2, $3, $4)", id, in.ISIN.String(), in.Symbol, n)
		}
	}
	queueRevocation(b, c)
	if err := queueFill(b, c); err != nil {
		return err
	}
	if err := queueFlows(b, c); err != nil {
		return err
	}
	if err := queueBook(b, c); err != nil {
		return err
	}
	return queueDecision(b, c)
}

// queueFlows queues the cash flows of c, with the fief's value around the one
// that moves value. Only a fill's may lack it.
func queueFlows(b *pgx.Batch, c *app.Change) error {
	fill := ""
	if c.Fill != nil {
		fill = string(c.Fill.ID)
	}
	for _, f := range c.Flows() {
		n, err := num(f.Amount.Amount())
		if err != nil {
			return err
		}
		b.Queue("INSERT INTO fiefs.cash_flow (fief_id, kind, amount, execution_id, at) VALUES ($1, $2, $3, NULLIF($4, ''), $5)",
			string(c.Next.ID), string(f.Kind), n, fill, c.At)
		if !f.Kind.MovesValue() || (c.Fill != nil && c.Value == nil) {
			continue
		}
		if c.Value == nil {
			return app.ErrFlowUnvalued
		}
		v, err := nums(c.Value.Before.Amount(), c.Value.After.Amount(), c.Value.Peak.Amount())
		if err != nil {
			return err
		}
		b.Queue("INSERT INTO fiefs.flow_value (flow_id, value_before, value_after, peak_after, valued_at) VALUES (lastval(), $1, $2, $3, $4)", v[0], v[1], v[2], c.At)
	}
	return nil
}

// queueDecision queues the decision c is, with what the fief's mode, settings
// and lease are after it.
func queueDecision(b *pgx.Batch, c *app.Change) error {
	if c.Decision == nil {
		return nil
	}
	n, err := fiefColumns(&c.Next)
	if err != nil {
		return err
	}
	var trading *bool
	if c.Decision.Connection != "" {
		on := c.Decision.Connection == fiefs.ConnectionTrading
		trading = &on
	}
	var rest *string
	if !c.Decision.Rest.IsZero() {
		r, err := num(c.Decision.Rest.Amount())
		if err != nil {
			return err
		}
		rest = &r
	}
	b.Queue(`
		INSERT INTO fiefs.decision (
			fief_id, event, approval_ref, trading_connection, mode, gains, ceiling, drawdown_limit, lease, decided_at, asked, top_up_rest, thesis_version, agent_uid)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NULLIF($13, 0), NULLIF($14, ''))`,
		string(c.Next.ID), string(c.Decision.Event), string(c.Decision.Approval), trading, string(c.Next.Mode), string(c.Next.Budget.Record().Gains),
		n.ceiling, n.drawdown, n.lease, c.At, c.Decision.Asked, rest, c.Decision.Thesis.Number, c.Decision.Agent.UID)
	if a := &c.Decision.Agent; a.Image != "" {
		b.Queue(keepAgentImage, string(c.Next.ID), a.UID, a.Image, false, c.At)
	}
	return nil
}

// Decided reads the decision whose approval is by, and whether a later one of its
// fief replaced it.
func (s *Store) Decided(ctx context.Context, by fiefs.Approval) (*app.StoredDecision, error) {
	out := &app.StoredDecision{Decision: app.Decision{Approval: by}}
	var rest, currency string
	// An approval of the fief is replaced by the next one, a lease by the next, and a
	// mode or settings by any decision that left others.
	err := s.db.QueryRow(ctx, `
		SELECT d.fief_id, d.event, d.asked, COALESCE(d.top_up_rest, 0)::text, f.currency,
			EXISTS (SELECT FROM fiefs.decision x WHERE x.fief_id = d.fief_id AND x.decision_id > d.decision_id AND CASE
				WHEN d.event IN ('approve', 'reapprove') THEN x.event IN ('approve', 'reapprove')
				WHEN d.event = 'change_mode' THEN x.mode <> d.mode
				WHEN d.event = 'change_settings' THEN (x.gains, x.ceiling, x.drawdown_limit) IS DISTINCT FROM (d.gains, d.ceiling, d.drawdown_limit)
				ELSE x.event = d.event END)
		FROM fiefs.decision d JOIN fiefs.fief f USING (fief_id)
		WHERE d.approval_ref = $1 AND d.approval_ref <> ''`, string(by)).Scan(&out.Fief, &out.Event, &out.Asked, &rest, &currency, &out.Replaced)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // the port says nil for none
	}
	if err != nil {
		return nil, fmt.Errorf("reading the decision: %w", err)
	}
	d := &decoder{}
	d.currency = decode(d, currency, kernel.ParseCurrency)
	out.Rest = d.money(rest)
	if d.err != nil {
		return nil, fmt.Errorf("%w: %w", app.ErrCorrupt, d.err)
	}
	return out, nil
}

// queueFill queues the booking of the fill c books, if it books one.
func queueFill(b *pgx.Batch, c *app.Change) error {
	if c.Fill == nil {
		return nil
	}
	k := &c.Fill.Booking
	n, err := nums(k.Unattributed.Units.Decimal(), k.Unattributed.Proceeds.Amount())
	if err != nil {
		return err
	}
	b.Queue(`
		INSERT INTO fiefs.booking (account_id, execution_id, fief_id, reservation_id, unattributed_units, unattributed_proceeds, booked_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		string(c.Fill.Account), string(c.Fill.ID), string(c.Next.ID), string(c.Fill.Reservation), n[0], n[1], c.At)
	return nil
}

// The constraints that book a fill once, and open a reservation once.
const (
	bookingKey     = "booking_pkey"
	reservationKey = "reservation_pkey"
)

// send runs the statements of b in the transaction ctx carries.
func (s *Store) send(ctx context.Context, b *pgx.Batch) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		return tx.SendBatch(ctx, b).Close()
	})
	switch {
	case violates(err, bookingKey):
		return app.ErrFillElsewhere
	case violates(err, "decision_approval"):
		return app.ErrApprovalUsed
	case violates(err, reservationKey):
		return fiefs.ErrReservationExists
	case err != nil:
		return fmt.Errorf("writing the budget: %w", asCorrupt(err))
	}
	return nil
}
