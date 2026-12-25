package postgres

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/ingest"
)

// appendMissingPrices records in tx why b got no new prices of some
// instruments and indices: each kind with its count, none for none.
func appendMissingPrices(ctx context.Context, tx pgx.Tx, b *ingest.Batch) error {
	for _, m := range b.MissingPrices {
		if _, err := tx.Exec(ctx, `INSERT INTO ingest.missing_prices (batch_id, kind, count, secondary) VALUES ($1, $2, $3, $4)`,
			string(b.ID), m.Kind.String(), m.Count, m.Secondary); err != nil {
			return fmt.Errorf("recording missing prices: %w", err)
		}
	}
	return nil
}

// standingMissingPrices returns, by instance, the kinds of missing prices of
// its syncs that ended in the ingest.MissingPricesFor before its latest
// successful one, in the kinds' order: each with the highest count,
// whether all any of them missed were secondary, and the end of the latest
// sync that had it.
func (s *Store) standingMissingPrices(ctx context.Context) (map[string][]ingest.StandingMissingPrices, error) {
	rows, err := s.pool.Query(ctx, `
		WITH last_ok AS (
			SELECT instance, max(ended_at) AS ended_at FROM ingest.sync_attempts
			WHERE error_class IS NULL GROUP BY instance
		)
		SELECT b.instance, m.kind, max(m.count), bool_and(m.secondary = m.count), max(b.finished_at)
		FROM ingest.missing_prices m
		JOIN ingest.import_batches b ON b.id = m.batch_id
		JOIN last_ok o ON o.instance = b.instance
		WHERE b.finished_at > o.ended_at - $1::interval
		GROUP BY b.instance, m.kind`, ingest.MissingPricesFor)
	if err != nil {
		return nil, fmt.Errorf("loading missing prices: %w", err)
	}
	out := map[string][]ingest.StandingMissingPrices{}
	var instance, kind string
	var count int
	var secondaryOnly bool
	var last time.Time
	_, err = pgx.ForEachRow(rows, []any{&instance, &kind, &count, &secondaryOnly, &last}, func() error {
		k, parseErr := ingest.ParseMissingPricesKind(kind)
		if parseErr != nil {
			return fmt.Errorf("missing prices of %s: %w", instance, parseErr)
		}
		out[instance] = append(out[instance], ingest.StandingMissingPrices{Kind: k, Count: count, SecondaryOnly: secondaryOnly, Last: last.UTC()})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("loading missing prices: %w", err)
	}
	for _, of := range out {
		slices.SortFunc(of, func(a, b ingest.StandingMissingPrices) int { return cmp.Compare(a.Kind, b.Kind) })
	}
	return out, nil
}
