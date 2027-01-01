// Command pl-treasury-bonds is OpenFief's first-party Polish retail treasury
// bond connector plugin (D-9, D-49). The core calls its ImportBondLots with
// the lots the owner enters by hand in the built-in UI, and it maps each to
// ledger transactions and the series' terms: neither the registry nor the
// bank that sells the bonds offers an API (R-5). The core calls its Sync on
// its schedule for the period index readings that set the bonds' rates
// after the first interest period: year-on-year CPI from GUS's public SDP
// API (api-sdp.stat.gov.pl) and the NBP reference rate from NBP's published
// archive (static.nbp.pl), both reached anonymously through the egress
// proxy (D-32), or at the base URLs the owner configured. A lot entered
// without its series' first-period rate and margin takes them from the
// Ministry of Finance's published retail bond spreadsheet, whose link it
// finds on the ministry's gov.pl page (www.gov.pl) or, when that fails, in
// the same dataset's resource list on dane.gov.pl (api.dane.gov.pl), and a
// lot without its early-redemption fee takes it from the reviewed fee
// table (D-97); it never reads obligacjeskarbowe.pl (D-8). The mapping and
// the index sync are internal/ingest/treasurybonds, which also reads the
// ministry's data (MinistryClient), the adapters internal/valuation/gus and
// internal/valuation/nbp; this binary only wires them to the SDK.
//
// The core hands each lot with the account the owner entered it on, so one
// instance serves every bond account bound to it and its config names none
// (D-118). Each sync carries what those accounts hold, and the connector
// books each coupon that fell due as interest (D-101, D-117). Config
// (OPENFIEF_CONFIG, checked against the manifest's schema) holds start,
// optional: the first month the first sync delivers index readings for;
// without it, January 13 years before today's year. gusBaseUrl,
// nbpBaseUrl, govPlBaseUrl and daneGovPlBaseUrl, optional too, are GUS's
// SDP API, NBP's archive, gov.pl and dane.gov.pl's API, or mirrors of them:
// https URLs whose hosts the install shows and the grant approves (D-75).
// The clients trust the system's roots plus the PEM certificates of the
// instance's optional Secret <instance>--ca-bundle (file ca.crt), mounted at
// /etc/openfief/ca-bundle:
//
//	{"start": "2014-01-01", "gusBaseUrl": "https://api-sdp.stat.gov.pl",
//	 "nbpBaseUrl": "https://static.nbp.pl", "govPlBaseUrl": "https://www.gov.pl",
//	 "daneGovPlBaseUrl": "https://api.dane.gov.pl"}
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the distroless image has no zoneinfo

	"github.com/arkadiuss/openfief/internal/ingest/treasurybonds"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation/gus"

	"github.com/arkadiuss/openfief/internal/valuation/nbp"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

// warsaw is the time zone the bonds are sold in, which dates "today".
const warsaw = "Europe/Warsaw"

// requestTimeout bounds one request to GUS, NBP, gov.pl or dane.gov.pl.
const requestTimeout = time.Minute

// errStartTooEarly reports a configured start before the holiday calendar
// the reference rate's day needs.
var errStartTooEarly = errors.New("start is before the Polish holiday calendar")

// config is the plugin's configuration.
type config struct {
	Start        string `json:"start"`
	GUSBaseURL   string `json:"gusBaseUrl"`
	NBPBaseURL   string `json:"nbpBaseUrl"`
	GovPLBaseURL string `json:"govPlBaseUrl"`
	DaneBaseURL  string `json:"daneGovPlBaseUrl"`
}

func main() {
	os.Exit(serve())
}

// serve runs the plugin until SIGTERM or an interrupt and returns its exit
// code.
func serve() int {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := run(ctx, log); err != nil {
		log.Error("pl-treasury-bonds stopped", "error", openfief.LogSafe(err))
		return 1
	}
	return 0
}

// run serves the connector until ctx is done.
func run(ctx context.Context, log *slog.Logger) error {
	var cfg config
	if err := openfief.LoadConfig(&cfg); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	loc, err := time.LoadLocation(warsaw)
	if err != nil {
		return fmt.Errorf("time zone: %w", err)
	}
	today := func() kernel.Date { return dateIn(time.Now(), loc) }
	start, err := cfg.startDate(today())
	if err != nil {
		return err
	}
	gusHC, gusURL, err := endpointClient(cfg.GUSBaseURL, gus.DefaultBaseURL)
	if err != nil {
		return fmt.Errorf("config gusBaseUrl: %w", err)
	}
	nbpHC, nbpURL, err := endpointClient(cfg.NBPBaseURL, nbp.DefaultArchiveURL)
	if err != nil {
		return fmt.Errorf("config nbpBaseUrl: %w", err)
	}
	govHC, govURL, err := endpointClient(cfg.GovPLBaseURL, treasurybonds.DefaultGovPLBaseURL)
	if err != nil {
		return fmt.Errorf("config govPlBaseUrl: %w", err)
	}
	daneHC, daneURL, err := endpointClient(cfg.DaneBaseURL, treasurybonds.DefaultDaneBaseURL)
	if err != nil {
		return fmt.Errorf("config daneGovPlBaseUrl: %w", err)
	}
	published := treasurybonds.NewMinistryClient(treasurybonds.MinistryConfig{
		GovPL: govHC, GovPLBaseURL: govURL, Dane: daneHC, DaneBaseURL: daneURL, Now: time.Now,
	})
	c := newConnector(gus.New(gusHC, gusURL), nbp.NewArchive(nbpHC, nbpURL), published, start, today)
	log.Info("pl-treasury-bonds serving", "first_sync_from", start.String())
	if err := openfief.ServeConnector(ctx, c); err != nil {
		return fmt.Errorf("pl-treasury-bonds: %w", err)
	}
	return nil
}

// endpointClient is the egress client for the base URL configured, or def,
// with the instance's extra CA bundle, and that base URL.
func endpointClient(configured, def string) (*http.Client, string, error) {
	ep, err := openfief.LoadEndpoint(configured, def)
	if err != nil {
		return nil, "", fmt.Errorf("endpoint: %w", err)
	}
	hc, err := ep.NewClient()
	if err != nil {
		return nil, "", fmt.Errorf("egress: %w", err)
	}
	hc.Timeout = requestTimeout
	return hc, ep.BaseURL, nil
}

// newConnector is the connector, reading CPI from cpi and the reference
// rate from rates from start on, and series rates from published.
func newConnector(cpi *gus.Client, rates *nbp.Archive, published *treasurybonds.MinistryClient, start kernel.Date, today func() kernel.Date) *connector {
	return &connector{
		indices:   &treasurybonds.IndexSync{CPI: cpi, Rates: rates, Start: start},
		coupons:   &treasurybonds.CouponSync{CPI: cpi, Rates: rates},
		published: published,
		today:     today,
	}
}

// startDate is the configured start, or treasurybonds.DefaultIndexStart.
// It must be in a year after pl.FirstCalendarYear, so that every month's
// reference-rate day is in the holiday calendar.
func (c *config) startDate(today kernel.Date) (kernel.Date, error) {
	if c.Start == "" {
		return treasurybonds.DefaultIndexStart(today), nil
	}
	d, err := kernel.ParseDate(c.Start)
	if err != nil {
		return kernel.Date{}, fmt.Errorf("config start: %w", err)
	}
	if d.Year() <= pl.FirstCalendarYear {
		return kernel.Date{}, fmt.Errorf("config start %s: %w", d, errStartTooEarly)
	}
	return d, nil
}

// dateIn is the calendar date of t in loc.
func dateIn(t time.Time, loc *time.Location) kernel.Date {
	y, m, d := t.In(loc).Date()
	day, err := kernel.NewDate(y, m, d)
	if err != nil { // a calendar date of the clock is always valid
		return kernel.Date{}
	}
	return day
}
