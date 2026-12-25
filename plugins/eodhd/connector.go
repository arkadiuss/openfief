package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/delivery"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation/eodhd"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1/connectorv1connect"
)

// institution names EODHD on every delivery.
const institution = "eodhd"

// The API key's file in the instance's api-token Secret (<instance>--api-token, D-89), as the manifest
// mounts it at keyMount.
const (
	keyMount     = "/etc/openfief/eodhd"
	apiTokenFile = "api-token"
)

// errNoAPIKey reports an API key file that is missing or empty.
var errNoAPIKey = errors.New("no EODHD API key")

// marketData is what the connector needs from EODHD: an ISIN's or a code's listings and a
// ticker's closes.
type marketData interface {
	Listings(ctx context.Context, isin ledger.ISIN) ([]eodhd.Listing, error)
	Search(ctx context.Context, code, exchange string) ([]eodhd.Listing, error)
	Find(ctx context.Context, query string) ([]eodhd.Listing, error)
	Closes(ctx context.Context, ticker string, from, to kernel.Date) ([]eodhd.Close, error)
}

// connector serves EODHD end-of-day closes and index levels (D-22, D-51)
// through the connector contract, for the instruments and indices each
// sync request names, which the owner holds or targets (D-93), and those
// its config lists to watch. Its watermark holds the date of the latest
// close it delivered for each instrument and index, so each sync asks only
// for that day again, which may not have been over then, and the days after it, up to
// today, and an instrument first asked for or added to the config later starts from the
// configured start.
type connector struct {
	connectorv1connect.UnimplementedConnectorServiceHandler

	cfg     config
	secrets string
	source  func(token string) marketData
	today   func() kernel.Date
	// log is told when EODHD refuses a sync's requests, since the core keeps only
	// the count of a delivery's problems; nil logs nothing.
	log *slog.Logger
}

// Sync returns the closes of each instrument and the levels of each index
// the request or the config names (config.targetsFor) since the watermark.
// An instrument EODHD doesn't list on a supported exchange, or lists
// ambiguously, and an index ticker it doesn't know are ingest problems in
// the delivery, reported again on every sync, and the rest is still
// delivered. When EODHD refuses further requests, what was fetched until then is
// delivered with one problem more, and the rest comes first in the next sync
// (syncRun.fetch). A request naming an invalid instrument or watermark is
// InvalidArgument; a missing API key is FailedPrecondition; EODHD failing
// otherwise is Unavailable, so the core retries the batch.
func (c *connector) Sync(ctx context.Context, req *connect.Request[connectorv1.SyncRequest]) (*connect.Response[connectorv1.SyncResponse], error) {
	marks, err := parseWatermark(req.Msg.GetWatermark())
	if err != nil {
		return nil, status(connect.CodeInvalidArgument, err)
	}
	t, err := c.cfg.targetsFor(req.Msg)
	if err != nil {
		return nil, status(connect.CodeInvalidArgument, err)
	}
	token, err := readSecretFile(c.secrets, apiTokenFile)
	if err != nil {
		return nil, status(connect.CodeFailedPrecondition, err)
	}
	s := syncRun{src: c.source(token), marks: marks, start: c.cfg.start, today: c.today(), problems: t.problems}
	err = s.fetch(ctx, s.turns(&t))
	c.logRefusal(cmp.Or(s.refused, refusalOf(err)), len(s.marks.Waiting))
	if err != nil {
		return nil, status(connect.CodeUnavailable, fmt.Errorf("eodhd: %w", err))
	}
	out, err := delivery.FromMapping(req.Msg.GetBatchId(), institution, &ingest.Mapping{Problems: s.problems})
	if err != nil {
		return nil, status(connect.CodeInternal, fmt.Errorf("eodhd: %w", err))
	}
	out.Prices, out.IndexLevels = s.prices, s.levels
	return connect.NewResponse(&connectorv1.SyncResponse{Delivery: out, Watermark: s.marks.String()}), nil
}

// logRefusal logs that EODHD refused a sync's request, why, and how many instruments and
// indices wait for the next sync: none when the sync failed.
func (c *connector) logRefusal(reason error, waiting int) {
	if c.log == nil || reason == nil {
		return
	}
	c.log.Warn("EODHD refused a sync's request", "quota_used_up", errors.Is(reason, eodhd.ErrQuotaUsedUp), "waiting", waiting)
}

// status is the Connect error with code for err.
func status(code connect.Code, err error) *connect.Error { return connect.NewError(code, err) }

// syncRun collects one sync's delivery and moves its watermark.
type syncRun struct {
	src      marketData
	marks    watermark
	start    kernel.Date
	today    kernel.Date
	prices   []*connectorv1.Price
	levels   []*connectorv1.IndexLevel
	problems []ingest.Problem
	// refused is why EODHD answered no further request (refusalOf), nil when it did.
	refused error
}

// instrument adds in's closes from the day from: it finds the listing by ISIN,
// fetches its closes and quotes them (instrument.prices).
func (s *syncRun) instrument(ctx context.Context, in *instrument, from kernel.Date) error {
	key := in.isin.String()
	listings, err := s.src.Listings(ctx, in.isin)
	if err != nil {
		return fmt.Errorf("listings: %w", err)
	}
	listing, err := eodhd.Pick(listings, in.isin, in.exchange)
	if err != nil {
		s.problems = append(s.problems, ingest.Unsupported(key, err.Error()))
		return nil
	}
	closes, err := s.closes(ctx, key, listing.Ticker(), from)
	if err != nil || len(closes) == 0 {
		return err
	}
	prices, err := in.prices(&listing, closes)
	if err != nil {
		s.problems = append(s.problems, ingest.Unsupported(key, err.Error()))
		return nil
	}
	s.prices = append(s.prices, prices...)
	s.marks.Prices[key] = closes[len(closes)-1].Date.String()
	return nil
}

// prices returns closes in the listing's currency, one price per close and symbol, with
// the day's volume under the listing's own symbol alone.
func (in *instrument) prices(listing *eodhd.Listing, closes []eodhd.Close) ([]*connectorv1.Price, error) {
	symbols, own := in.symbols, in.own
	if len(symbols) == 0 {
		symbols = []string{listing.Code}
	}
	if own == "" {
		own = listing.Code
	}
	out := make([]*connectorv1.Price, 0, len(closes)*len(symbols))
	for _, cl := range closes {
		m, err := listing.Quote(cl.Close)
		if err != nil {
			return nil, err //nolint:wrapcheck // the caller reports its text
		}
		for _, symbol := range symbols {
			volume := cl.Volume
			if symbol != own {
				volume = nil
			}
			out = append(out, delivery.Price(ledger.Instrument{ISIN: in.isin, Symbol: symbol}, cl.Date, m, volume))
		}
	}
	return out, nil
}

// index adds ix's levels from the day from.
func (s *syncRun) index(ctx context.Context, ix index, from kernel.Date) error {
	closes, err := s.closes(ctx, ix.name, ix.ticker, from)
	if err != nil || len(closes) == 0 {
		return err
	}
	for _, cl := range closes {
		s.levels = append(s.levels, delivery.IndexLevel(ix.name, cl.Date, cl.Close))
	}
	s.marks.Indices[ix.name] = closes[len(closes)-1].Date.String()
	return nil
}

// closes fetches ticker's closes from the date from to today, in date
// order. A ticker EODHD doesn't know is an ingest problem of ref and no
// closes.
func (s *syncRun) closes(ctx context.Context, ref, ticker string, from kernel.Date) ([]eodhd.Close, error) {
	closes, err := s.src.Closes(ctx, ticker, from, s.today)
	if errors.Is(err, eodhd.ErrNotFound) {
		s.problems = append(s.problems, ingest.Unsupported(ref, "EODHD has no ticker "+ticker))
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("closes: %w", err)
	}
	return closes, nil
}

// readSecretFile reads one file of the Secret in dir, through an os.Root so
// the read can't leave dir. An error names the file, never its content.
func readSecretFile(dir, name string) (string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", fmt.Errorf("%w: %s", errNoAPIKey, dir)
	}
	b, readErr := root.ReadFile(name)
	closeErr := root.Close()
	v := strings.TrimSpace(string(b))
	if readErr != nil || closeErr != nil || v == "" {
		return "", fmt.Errorf("%w: %s", errNoAPIKey, filepath.Join(dir, name))
	}
	return v, nil
}
