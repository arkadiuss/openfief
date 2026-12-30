package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	ingestpg "github.com/arkadiuss/openfief/internal/ingest/postgres"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// revaluationClient returns the River client of the revaluation workers
// (D-36), raising the attention items they find, such as a gap in a
// series' market data (D-94), through attn, and the jobs of other contexts
// that share its River client, such as the maintainer's (D-204).
func revaluationClient(pool *pgxpool.Pool, vstore *valuationpg.Store, cfg *serveConfig, attn valuationapp.AttentionRaiser,
	now func() time.Time, log *slog.Logger, jobs ...valuationpg.Job,
) (*river.Client[pgx.Tx], error) {
	client, err := valuationpg.NewClient(pool, vstore, ledgerpg.New(pool), &valuationpg.Config{
		Concurrency: cfg.Workers,
		EndOfDay:    cfg.EndOfDay,
		Pack:        jurisdictionPack(),
		Today:       valuationpg.TodayIn(cfg.EndOfDay.Location, now),
		Logger:      log,
		Attention:   attn,
		CatchUps:    catchUps{store: ingestpg.New(pool), now: now},
		Plugins:     jobTracing(),
		Jobs:        jobs,
	})
	if err != nil {
		return nil, fmt.Errorf("revaluation workers: %w", err)
	}
	return client, nil
}

// catchUps answers valuation's CatchUps from the connectors' sync state: a
// source is a connector instance (D-94).
type catchUps struct {
	store *ingestpg.Store
	now   func() time.Time
}

// CatchingUp reports whether the connector instance source is still
// delivering what its source already holds.
func (c catchUps) CatchingUp(ctx context.Context, source string) (bool, error) {
	catching, err := c.store.CatchingUp(ctx, source, c.now())
	if err != nil {
		return false, fmt.Errorf("catching up: %w", err)
	}
	return catching, nil
}

// attentionItems is the attention context's port for a check that raises
// and clears one condition at a time (D-130); *attentionapp.Items
// implements it.
type attentionItems interface {
	Raise(ctx context.Context, cond attentiondomain.Condition) error
	Clear(ctx context.Context, kind attentiondomain.Kind, subject string) error
	Standing(ctx context.Context, kind attentiondomain.Kind) ([]attentiondomain.Item, error)
}

// valuationAttention adapts the attention items to valuation's
// AttentionRaiser, so the items a revaluation raises and clears, such as a
// gap in a series' market data (D-94), land in the attention store;
// ingest's port, ingest/app.AttentionRaiser, has the same shape, so it
// serves ingest's undeclared cross-check prices (D-141) and bond terms and
// index levels (D-179) too. The
// valuation context declares its port with plain strings and the
// attention context its own condition, so neither imports the other.
type valuationAttention struct {
	items attentionItems
}

// Raise raises the item of kind and subject with detail, or opens it
// again when its detail changed.
func (a valuationAttention) Raise(ctx context.Context, kind, subject, detail string) error {
	return a.raise(ctx, attentiondomain.Condition{Kind: attentiondomain.Kind(kind), Subject: subject, Detail: detail})
}

// RaiseLoading is Raise for data that is still loading.
func (a valuationAttention) RaiseLoading(ctx context.Context, kind, subject, detail string) error {
	return a.raise(ctx, attentiondomain.Condition{Kind: attentiondomain.Kind(kind), Subject: subject, Detail: detail, Loading: true})
}

// Clear resolves the open or acknowledged item of kind and subject.
func (a valuationAttention) Clear(ctx context.Context, kind, subject string) error {
	if err := a.items.Clear(ctx, attentiondomain.Kind(kind), subject); err != nil {
		return fmt.Errorf("clearing a valuation attention item: %w", err)
	}
	return nil
}

// Standing implements valuation's AttentionRaiser.
func (a valuationAttention) Standing(ctx context.Context, kind string) ([]valuationapp.StandingItem, error) {
	items, err := a.items.Standing(ctx, attentiondomain.Kind(kind))
	if err != nil {
		return nil, fmt.Errorf("the standing valuation attention items: %w", err)
	}
	out := make([]valuationapp.StandingItem, 0, len(items))
	for i := range items {
		out = append(out, valuationapp.StandingItem{Subject: items[i].Subject, Loading: items[i].Current().Loading})
	}
	return out, nil
}

// raise raises cond's item.
func (a valuationAttention) raise(ctx context.Context, cond attentiondomain.Condition) error {
	if err := a.items.Raise(ctx, cond); err != nil {
		return fmt.Errorf("raising a valuation attention item: %w", err)
	}
	return nil
}
