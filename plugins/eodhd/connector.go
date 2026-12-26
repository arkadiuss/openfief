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
	"time"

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

// marketData is what the connector needs from EODHD: an ISIN's or a code's listings, a
// ticker's closes, and how much of the day's quota is used.
type marketData interface {
	Listings(ctx context.Context, isin ledger.ISIN) ([]eodhd.Listing, error)
	Search(ctx context.Context, code, exchange string) ([]eodhd.Listing, error)
	Find(ctx context.Context, query string) ([]eodhd.Listing, error)
	Closes(ctx context.Context, ticker string, from, to kernel.Date) ([]eodhd.Close, error)
	Usage(ctx context.Context, today kernel.Date) (eodhd.Usage, error)
}

// countedData is a sync's marketData, which counts the requests that cost some of the
// day's quota. Reading the usage costs none.
type countedData struct {
	marketData

	asked int
}

// Listings asks for them and counts the request.
func (c *countedData) Listings(ctx context.Context, isin ledger.ISIN) ([]eodhd.Listing, error) {
	c.asked++
	return c.marketData.Listings(ctx, isin) //nolint:wrapcheck // it only counts
}

// Closes asks for them and counts the request.
func (c *countedData) Closes(ctx context.Context, ticker string, from, to kernel.Date) ([]eodhd.Close, error) {
	c.asked++
	return c.marketData.Closes(ctx, ticker, from, to) //nolint:wrapcheck // it only counts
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
	// now is the current time; its date in GMT is the day a sync asks up to.
	now func() time.Time
	// log is told when EODHD refuses a sync's requests; nil logs nothing.
	log *slog.Logger
}

// Sync returns the closes of each instrument and the levels of each index
// the request or the config names (config.targetsFor) since the watermark.
// An instrument EODHD doesn't list on a supported exchange, or lists
// ambiguously, and an index ticker it doesn't know are counted among the
// delivery's missing prices, again on every sync, and the rest is still
// delivered. When EODHD refuses further requests, what was fetched until then is
// delivered, the rest is counted too and comes first in the next sync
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
	now := c.now()
	s := syncRun{
		src: &countedData{marketData: c.source(token)}, marks: marks, start: c.cfg.start, now: now, today: dateOf(now), missing: missing{},
		clock: c.now, stop: stopOf(ctx),
	}
	for range t.withoutTicker {
		s.missing.add(connectorv1.MissingPricesKind_MISSING_PRICES_KIND_NOT_LISTED, held)
	}
	err = s.fetch(ctx, s.turns(&t))
	c.logRefusal(cmp.Or(s.refused, refusalOf(err)), len(s.marks.Waiting))
	c.logLater(&s)
	if err != nil {
		return nil, status(connect.CodeUnavailable, fmt.Errorf("eodhd: %w", err))
	}
	out, err := delivery.FromMapping(req.Msg.GetBatchId(), institution, &ingest.Mapping{})
	if err != nil {
		return nil, status(connect.CodeInternal, fmt.Errorf("eodhd: %w", err))
	}
	out.Prices, out.IndexLevels, out.MissingPrices = s.prices, s.levels, s.missing.entries()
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

// logLater logs how many instruments and indices the owner neither holds nor targets got
// an answer that can't be used, and that EODHD's usage couldn't be read: counts, no text
// of EODHD's.
func (c *connector) logLater(s *syncRun) {
	if c.log == nil || (s.failed == 0 && !s.usageUnknown) {
		return
	}
	c.log.Warn("EODHD's answers beside the holdings were incomplete", "failed", s.failed, "usage_unknown", s.usageUnknown)
}

// status is the Connect error with code for err.
func status(code connect.Code, err error) *connect.Error { return connect.NewError(code, err) }

// syncRun collects one sync's delivery and moves its watermark.
type syncRun struct {
	src   *countedData
	marks watermark
	start kernel.Date
	// now is when the sync began, clock tells the time since, and stop is when its later
	// classes end (stopOf).
	now     time.Time
	clock   func() time.Time
	stop    time.Time
	today   kernel.Date
	prices  []*connectorv1.Price
	levels  []*connectorv1.IndexLevel
	missing missing
	// refused is why EODHD answered no further request (refusalOf), nil when it did.
	refused error
	// failed is how many turns of the later classes failed, and usageUnknown says that
	// EODHD's usage couldn't be read.
	failed       int
	usageUnknown bool
}

// instrument adds in's closes from the day from: it finds in's listing (syncRun.listing),
// fetches its closes and quotes them (instrument.prices). A kept listing that EODHD
// doesn't know any more is looked for once more.
func (s *syncRun) instrument(ctx context.Context, in *instrument, from kernel.Date) error {
	key := in.isin.String()
	listing, kept, err := s.listing(ctx, in)
	if errors.Is(err, eodhd.ErrNotListed) || errors.Is(err, eodhd.ErrAmbiguous) {
		s.missing.add(missingKindOf(err), in.class)
		return nil
	}
	if err != nil {
		return err
	}
	closes, err := s.src.Closes(ctx, listing.Ticker(), from, s.today)
	if errors.Is(err, eodhd.ErrNotFound) {
		delete(s.marks.Listings, key)
		if kept {
			return s.instrument(ctx, in, from)
		}
		s.missing.add(connectorv1.MissingPricesKind_MISSING_PRICES_KIND_NOT_LISTED, in.class)
		return nil
	}
	if err != nil {
		return fmt.Errorf("closes: %w", err)
	}
	if len(closes) == 0 {
		return nil
	}
	prices, err := in.prices(&listing, closes)
	if err != nil {
		s.missing.add(missingKindOf(err), in.class)
		return nil
	}
	s.prices = append(s.prices, prices...)
	s.marks.Prices[key] = closes[len(closes)-1].Date.String()
	return nil
}

// listing returns in's listing: the one the watermark keeps, or else the one EODHD's
// search finds, which it keeps from now on, so that an instrument costs one request of
// the quota a sync and not two; and whether it was kept.
func (s *syncRun) listing(ctx context.Context, in *instrument) (eodhd.Listing, bool, error) {
	if l, ok := s.marks.listing(in, s.today); ok {
		return l, true, nil
	}
	delete(s.marks.Listings, in.isin.String())
	listings, err := s.src.Listings(ctx, in.isin)
	if err != nil {
		return eodhd.Listing{}, false, fmt.Errorf("listings: %w", err)
	}
	l, err := eodhd.Pick(listings, in.isin, in.exchange)
	if err != nil {
		return eodhd.Listing{}, false, err //nolint:wrapcheck // it names the instrument
	}
	s.marks.keep(&l, s.today)
	return l, false, nil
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

// index adds ix's levels from the day from. A ticker EODHD doesn't know counts as missing
// prices.
func (s *syncRun) index(ctx context.Context, ix index, from kernel.Date) error {
	closes, err := s.src.Closes(ctx, ix.ticker, from, s.today)
	if errors.Is(err, eodhd.ErrNotFound) {
		s.missing.add(connectorv1.MissingPricesKind_MISSING_PRICES_KIND_NOT_LISTED, ix.class)
		return nil
	}
	if err != nil {
		return fmt.Errorf("closes: %w", err)
	}
	if len(closes) == 0 {
		return nil
	}
	for _, cl := range closes {
		s.levels = append(s.levels, delivery.IndexLevel(ix.name, cl.Date, cl.Close))
	}
	s.marks.Indices[ix.name] = closes[len(closes)-1].Date.String()
	return nil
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
