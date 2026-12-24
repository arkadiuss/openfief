package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
)

// errRefused rolls a refused reservation back to its savepoint.
var errRefused = errors.New("the reservation's update matched no row")

// reserveFief is the reservation (D-241): one update that takes $3 of the
// lease, $5 of it from the exit-fee reserve the fief already holds, and matches
// no row unless the fief is still the one the rules allowed the intent on
// (version), may reserve, and has room for the $4 that is new. PostgreSQL
// checks the condition again on the row as the last transaction left it when it
// had to wait for one, so no two reservations count the same room.
//
// The room is asked for in SQL as well as by the version, so neither guard alone
// keeps GR-6. A holding's one complete exit takes nothing new and is never
// refused for its fee, whatever the usage (fiefs.Budget.ReserveSale).
const reserveFief = `
	UPDATE fiefs.fief
	SET reserved = reserved + $3::numeric, exit_reserve = exit_reserve - $5::numeric, version = version + 1, changed_at = $6
	WHERE fief_id = $1 AND version = $2
		AND state = 'active' AND mode <> 'draft_only' AND exit_reserve >= $5::numeric
		AND ($4::numeric = 0 OR reserved + cost + exit_reserve + shortfall + $4::numeric <= lease)`

// reserveUnits holds a sale's units in its holding, unless another sale has
// them.
const reserveUnits = `
	UPDATE fiefs.holding
	SET reserved_units = reserved_units + $4::numeric, exit_reserve = exit_reserve - $5::numeric
	WHERE fief_id = $1 AND isin = $2 AND symbol = $3 AND units - reserved_units >= $4::numeric AND exit_reserve >= $5::numeric`

// Reserve stores the reservation id, which c.Next holds and c.Was doesn't, and
// says whether it did: false when the fief changed since c.Was was read, or no
// longer has what the reservation takes. A refused one leaves the transaction as
// it was.
func (s *Store) Reserve(ctx context.Context, c *app.Change, id fiefs.ReservationID) (bool, error) {
	budget := c.Next.Budget.Record()
	r := find(budget.Reservations, id)
	if r == nil {
		return false, fmt.Errorf("reserving: %w", fiefs.ErrNoReservation)
	}
	uses, claim, fresh := r.Uses(), r.Claimed, r.Uses()
	if r.Sale {
		// The exit-fee reserve it claims is in use already.
		fresh = r.Notional
	}
	err := s.InTx(ctx, func(ctx context.Context) error {
		n, err := nums(uses.Amount(), fresh.Amount(), claim.Amount(), r.Units.Decimal())
		if err != nil {
			return err
		}
		err = s.expectOne(ctx, reserveFief, string(c.Next.ID), c.Was.Version, n[0], n[1], n[2], c.At)
		if err != nil {
			return err
		}
		if r.Sale {
			if err := s.expectOne(ctx, reserveUnits, string(c.Next.ID), r.Instrument.ISIN.String(), r.Instrument.Symbol, n[3], n[2]); err != nil {
				return err
			}
		}
		b := &pgx.Batch{}
		if err := queueReservation(b, c, r); err != nil {
			return err
		}
		return s.send(ctx, b)
	})
	if errors.Is(err, errRefused) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("reserving: %w", err)
	}
	return true, nil
}

// expectOne runs an update that must change one row, and fails with errRefused
// when it changes none.
func (s *Store) expectOne(ctx context.Context, sql string, args ...any) error {
	tag, err := s.db.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("updating: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return errRefused
	}
	return nil
}

// find returns the reservation id among rs, or nil.
func find(rs []fiefs.ReservationRecord, id fiefs.ReservationID) *fiefs.ReservationRecord {
	for i := range rs {
		if rs[i].ID == id {
			return &rs[i]
		}
	}
	return nil
}
