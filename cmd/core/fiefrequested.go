package main

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// pricedForFiefs tells what the market-data connectors are asked for because of the fiefs
// (D-93): what the approved ones may trade, and what a new one would, from the moment the
// owner is asked to approve it until the request is over. So a fief's rules have a price
// before its first order. A thesis's text and a proposed fief nobody asked about give none.
type pricedForFiefs struct {
	approved ingestapp.FiefInstruments
	requests pendingRequests
	now      func() time.Time
	log      *slog.Logger
}

var _ ingestapp.FiefInstruments = (*pricedForFiefs)(nil)

// pendingRequests reads the requests the owner can still do something about: identity's
// approvals.
type pendingRequests interface {
	PendingApprovals(ctx context.Context, at time.Time, after identity.ApprovalCursor, limit int) ([]identity.ApprovalSummary, error)
	Approval(ctx context.Context, id identity.ApprovalID) (identity.Approval, error)
}

// newPricedForFiefs returns it over the core's database.
func newPricedForFiefs(pool *pgxpool.Pool, now func() time.Time, log *slog.Logger) *pricedForFiefs {
	return &pricedForFiefs{approved: fiefspg.New(joined(pool)), requests: identitypg.NewApprovals(joined(pool)), now: now, log: log}
}

// TradableInstruments returns the instruments of the requests and of the approved fiefs,
// one that several list as often. The requests are read first, so that a fief approved
// meanwhile is among the approved ones.
func (p *pricedForFiefs) TradableInstruments(ctx context.Context) ([]ledger.Instrument, error) {
	asked, err := p.requested(ctx)
	if err != nil {
		return nil, err
	}
	approved, err := p.approved.TradableInstruments(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it read
	}
	return append(approved, asked...), nil
}

// requested returns the instruments that the new fiefs before the owner would trade.
func (p *pricedForFiefs) requested(ctx context.Context) ([]ledger.Instrument, error) {
	const page = 100
	var (
		at    = p.now().UTC()
		after identity.ApprovalCursor
		out   []ledger.Instrument
	)
	for {
		pending, err := p.requests.PendingApprovals(ctx, at, after, page)
		if err != nil {
			return nil, fmt.Errorf("listing the requests to approve a fief: %w", err)
		}
		for i := range pending {
			list, err := p.listed(ctx, &pending[i])
			if err != nil {
				return nil, err
			}
			out = slices.Concat(out, list)
		}
		if len(pending) < page {
			return out, nil
		}
		after = pending[len(pending)-1].Cursor()
	}
}

// listed returns the instruments that r asks for, none unless it is about a new fief. An
// unreadable one gives none either: it keeps no other fief from its prices, and nobody can
// approve it. The log says which it is and nothing of what it holds.
func (p *pricedForFiefs) listed(ctx context.Context, r *identity.ApprovalSummary) ([]ledger.Instrument, error) {
	if r.Kind != approvals.KindNewFief {
		return nil, nil
	}
	a, err := p.requests.Approval(ctx, r.ID)
	if err != nil {
		return nil, fmt.Errorf("reading a request to approve a fief: %w", err)
	}
	list, ok := listOf(a.Request.Item.Content.Bytes)
	if !ok {
		p.log.WarnContext(ctx, "a request to approve a fief can't be read; its instruments get no price", "request", string(r.ID))
	}
	return list, nil
}

// listOf returns the instruments in the rule set of the new fief that content says, and false
// when it can't be read.
func listOf(content []byte) ([]ledger.Instrument, bool) {
	f, err := approvals.Decode[approvals.NewFief](content)
	if err != nil {
		return nil, false
	}
	rules, err := ruleSetOf(f.RuleSet)
	if err != nil {
		return nil, false
	}
	return rules.Spec().Instruments, true
}
