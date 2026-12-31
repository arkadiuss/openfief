package ui

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"

	"github.com/arkadiuss/openfief/design"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/attention/v1/attentionv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1/identityv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1/ingestv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/ledger/v1/ledgerv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1/modelsv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/portfolio/v1/portfoliov1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1/thesisv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/valuation/v1/valuationv1connect"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1/viewsv1connect"
)

// contentSecurityPolicy lets the page load scripts, styles, fonts, images,
// fetches and the web app manifest from the UI itself only (the service
// worker is a script, so script-src covers it), nothing inline and nothing from
// another host; no page may frame it, and forms post only to it.
const contentSecurityPolicy = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; " +
	"connect-src 'self'; manifest-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

// contentSecurityPolicyWithTurnstile is contentSecurityPolicy for an installation
// that shows Cloudflare Turnstile on the Ask box (D-208): scripts and frames also
// from Turnstile's origin, the only third-party script and frame the UI allows,
// and nothing else changed. The core's own policy is widened the same way
// (--allow-turnstile): a browser enforces both.
const contentSecurityPolicyWithTurnstile = "default-src 'none'; script-src 'self' " + turnstileOrigin + "; frame-src " + turnstileOrigin +
	"; style-src 'self'; font-src 'self'; img-src 'self'; " +
	"connect-src 'self'; manifest-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

// staticCacheControl lets browsers keep the static files for an hour: they
// change only with the image.
const staticCacheControl = "public, max-age=3600"

// hstsValue is the Strict-Transport-Security header on HTTPS origins.
const hstsValue = "max-age=31536000"

// ErrMissingDependency reports a Config without one of its clients.
var ErrMissingDependency = errors.New("ui: config needs AuthService, ModelPortfolioService, BondLotService, StatementService, SleeveService, AccountService, MarketDataService, PriceCheckService, SettingsService, TransferService, CashCheckpointService, TickerService, AttentionService, SyncService, InstrumentService and ReadService clients")

// Config is what the UI needs.
type Config struct {
	// Auth calls the core's AuthService with the plugin's own token in
	// every request's Authorization header (D-27).
	Auth identityv1connect.AuthServiceClient
	// Model calls the core's ModelPortfolioService (D-52) like Auth: with
	// the plugin's own token, the owner's session in each request.
	Model portfoliov1connect.ModelPortfolioServiceClient
	// BondLots calls the core's BondLotService (D-9, D-49) like Auth: with
	// the plugin's own token, the owner's session in each request.
	BondLots ingestv1connect.BondLotServiceClient
	// Statements streams the owner's statement uploads to the core's
	// StatementService (D-7, D-49) like Auth: with the plugin's own token,
	// the owner's session in each upload's header. Its HTTP client should
	// give an upload of 64 MiB more time than other calls.
	Statements ingestv1connect.StatementServiceClient
	// Tickers calls the core's TickerService (D-116, D-79) like Auth: the
	// owner's confirmations of the ISINs of tickers without one.
	Tickers ingestv1connect.TickerServiceClient
	// Sleeves calls the core's SleeveService (D-71, D-79) like Auth: with
	// the plugin's own token, the owner's session in each request.
	Sleeves portfoliov1connect.SleeveServiceClient
	// Accounts calls the core's AccountService (D-72, D-79) like Auth.
	Accounts ingestv1connect.AccountServiceClient
	// MarketData calls the core's MarketDataService (D-94, D-79) like
	// Auth: the owner's ranking of market-data sources.
	MarketData valuationv1connect.MarketDataServiceClient
	// PriceChecks calls the core's PriceCheckService (D-110, D-112, D-79)
	// like Auth: the owner's thresholds and acknowledgements.
	PriceChecks valuationv1connect.PriceCheckServiceClient
	// Settings calls the core's SettingsService (D-78, D-113, D-79) like
	// Auth: the owner's number format and marginal PIT rate.
	Settings valuationv1connect.SettingsServiceClient
	// Transfers calls the core's TransferService (D-105, D-79) like Auth:
	// the owner's decisions on suggested transfers.
	Transfers ledgerv1connect.TransferServiceClient
	// CashCheckpoints calls the core's CashCheckpointService (D-158, D-79)
	// like Auth: the cash the owner saw at an institution, and the
	// differences the owner books from it.
	CashCheckpoints ledgerv1connect.CashCheckpointServiceClient
	// Attention calls the core's AttentionService (D-130, D-79) like Auth:
	// the owner's acknowledgements and resolutions of attention items.
	Attention attentionv1connect.AttentionServiceClient
	// Syncs calls the core's SyncService (D-196, D-79) like Auth: the
	// owner's "Retry now" on a failing sync.
	Syncs ingestv1connect.SyncServiceClient
	// Instruments calls the core's InstrumentService (D-197, D-79) like
	// Auth: the owner's display names of instruments.
	Instruments ledgerv1connect.InstrumentServiceClient
	// AskModel calls the core's AskModelService (D-203) like Auth: with the
	// plugin's own token, the asking person's session in each request. It is
	// optional: without it the Ask box answers its commands alone.
	AskModel modelsv1connect.AskModelServiceClient
	// Turnstile, when set, puts Cloudflare Turnstile in front of the Ask box's
	// model (D-208): the page shows the widget, a question that goes to a model
	// passes only with a token Cloudflare accepts, and the page's content
	// security policy admits Turnstile's script and frame and nothing else from
	// outside. It needs AskModel. Nil is how every installation but the demo runs.
	Turnstile *TurnstileConfig
	// AskEvalURL is the page a model's answer links to, which reports how
	// models did in the Ask box's eval (D-222); empty takes the docs site's.
	AskEvalURL string
	// Maintainer calls the core's MaintainerService (D-204) like Auth: with
	// the plugin's own token, the person's session in each request. It is
	// optional: without it the model portfolio's page shows no note and the
	// Inbox no proposals.
	Maintainer portfoliov1connect.MaintainerServiceClient
	// ModelSettings calls the core's ModelSettingsService (D-212) like Auth: with
	// the plugin's own token, the owner's session in each request. It is
	// optional: without it the Models page answers 404.
	ModelSettings modelsv1connect.ModelSettingsServiceClient
	// Theses calls the core's ThesisService (D-229) like Auth: with the
	// plugin's own token, the owner's session in each request. It is optional:
	// without it the Theses page answers 404 and the Ask box's thesis card
	// offers no save.
	Theses thesisv1connect.ThesisServiceClient
	// Approvals calls the core's ApprovalService (D-244) like Auth: with the
	// plugin's own token, the owner's session in each request. It is optional:
	// without it, and with a core that asks for no approval, no page links to
	// the approvals and their pages answer 404.
	Approvals identityv1connect.ApprovalServiceClient
	// Fiefs calls the core's FiefService (D-239) like Auth: with the plugin's own
	// token, the owner's session in the body. Without it, or with a core that
	// serves none, nothing links to the fiefs and their pages answer 404.
	Fiefs viewsv1connect.FiefServiceClient
	// Kills calls the core's KillService (D-245, D-275) like Fiefs. Without it, or with
	// a core that serves none, no page offers a kill.
	Kills viewsv1connect.KillServiceClient
	// FiefChanges calls the core's FiefChangeService (D-239, D-265) like Fiefs. Without it, or
	// with a core that takes no change, no page offers one.
	FiefChanges viewsv1connect.FiefChangeServiceClient
	// Sales calls the core's SaleService (D-271) like Fiefs. Without it, or with a core that
	// serves none, no page sells what a fief holds.
	Sales viewsv1connect.SaleServiceClient
	// ApprovalViews put the requests of each kind of approval in words. A request
	// that none of them reads can be denied and not approved.
	ApprovalViews []ApprovalView
	// approvalsTime is how long reading a page of approvals may take, for a test; zero
	// is approvalsReadTime.
	approvalsTime time.Duration
	// DisableClientEvents turns off the reports the pages make about themselves
	// (D-227) for the install, whatever the owner chose in Settings: the page then
	// loads no reporting script and the endpoint discards what it is sent. The
	// zero value leaves it to the owner's setting in the core, which is on until
	// they turn it off, as D-227 decides.
	DisableClientEvents bool
	// Meter counts the client events; nil is the process's own meter, which
	// exports only where OpenTelemetry is set (D-172).
	Meter metric.Meter
	// Read calls the core's public read API (D-6). It must not set
	// Authorization itself: every call carries the session token.
	Read viewsv1connect.ReadServiceClient
	// Today returns today's date; nil is the UTC date of the clock.
	Today func() kernel.Date
	// Now is the clock of what runs on time here: the Turnstile pass's windows
	// (D-208) and how long the setting of the client events is kept (D-227). Nil is
	// time.Now; tests set it.
	Now func() time.Time
	// Log gets one line per failed call to the core, with no token or
	// amount in it; nil discards.
	Log *slog.Logger
}

// missingClient reports whether cfg lacks any of the clients the UI calls
// the core with.
func (cfg *Config) missingClient() bool {
	clients := []any{
		cfg.Auth, cfg.Model, cfg.BondLots, cfg.Statements, cfg.Read, cfg.Sleeves, cfg.Accounts, cfg.MarketData,
		cfg.PriceChecks, cfg.Settings, cfg.Transfers, cfg.Tickers, cfg.Attention, cfg.Syncs, cfg.Instruments,
		cfg.CashCheckpoints,
	}
	return slices.Contains(clients, nil)
}

// server holds the UI's handlers.
type server struct {
	auth       identityv1connect.AuthServiceClient
	model      portfoliov1connect.ModelPortfolioServiceClient
	bondLots   ingestv1connect.BondLotServiceClient
	statements ingestv1connect.StatementServiceClient
	tickers    ingestv1connect.TickerServiceClient
	sleeves    portfoliov1connect.SleeveServiceClient
	accounts   ingestv1connect.AccountServiceClient
	marketData valuationv1connect.MarketDataServiceClient
	// priceChecks takes the owner's price check thresholds and
	// acknowledgements.
	priceChecks valuationv1connect.PriceCheckServiceClient
	read        viewsv1connect.ReadServiceClient
	pages       *pages
	pwa         *pwa
	today       func() kernel.Date
	now         func() time.Time
	killProofs  killProofs
	log         *slog.Logger
	settings    valuationv1connect.SettingsServiceClient
	transfers   ledgerv1connect.TransferServiceClient
	checkpoints ledgerv1connect.CashCheckpointServiceClient
	attention   attentionv1connect.AttentionServiceClient
	syncs       ingestv1connect.SyncServiceClient
	// instruments takes the owner's display names of instruments (D-197).
	instruments ledgerv1connect.InstrumentServiceClient
	// ask answers the Ask box's questions (D-194, D-203): the commands, and
	// with a model configured, the model for anything else.
	ask answerer
	// askModel is the core's side of the Ask box's model; nil without
	// Config.AskModel.
	askModel modelsv1connect.AskModelServiceClient
	// turnstile is the check in front of the Ask box's model; nil without
	// Config.Turnstile.
	turnstile *turnstileCheck
	// maintainer is the core's model-portfolio maintainer (D-204); nil
	// without Config.Maintainer.
	maintainer portfoliov1connect.MaintainerServiceClient
	// modelSettings is the core's agents-and-models settings (D-212); nil
	// without Config.ModelSettings.
	modelSettings modelsv1connect.ModelSettingsServiceClient
	// theses is the core's draft theses (D-229); nil without Config.Theses.
	theses thesisv1connect.ThesisServiceClient
	// fiefs is the owner's fiefs (D-239); nil without Config.Fiefs.
	fiefs viewsv1connect.FiefServiceClient
	// kills is the owner's kills (D-275); nil without Config.Kills.
	kills viewsv1connect.KillServiceClient
	// fiefChanges is what the owner changes of their fiefs; nil without Config.FiefChanges.
	fiefChanges viewsv1connect.FiefChangeServiceClient
	// sales is the owner's own sales (D-271); nil without Config.Sales.
	sales viewsv1connect.SaleServiceClient
	// approvals is what waits for the owner's approval (D-244); nil without
	// Config.Approvals. approvalViews put it in words.
	approvals     identityv1connect.ApprovalServiceClient
	approvalViews map[approvalFormat]ApprovalView
	approvalsTime time.Duration
	// clientEvents takes the pages' reports about themselves (D-227), and events
	// is whether it keeps them: the owner's setting in the core.
	clientEvents *clientEvents
	events       *clientEventsSwitch
}

// New returns the UI's HTTP handler: its pages, their static files, the
// security headers on every response and the same-origin check on every
// state-changing request.
func New(cfg *Config) (http.Handler, error) {
	if cfg.missingClient() {
		return nil, ErrMissingDependency
	}
	p, err := parsePages()
	if err != nil {
		return nil, err
	}
	static, err := fs.Sub(webFS, "web/static")
	if err != nil {
		return nil, fmt.Errorf("ui: static files: %w", err)
	}
	app, err := buildPWA(p, static)
	if err != nil {
		return nil, err
	}
	s := &server{
		auth: cfg.Auth, model: cfg.Model, bondLots: cfg.BondLots, statements: cfg.Statements, read: cfg.Read,
		sleeves: cfg.Sleeves, accounts: cfg.Accounts, marketData: cfg.MarketData, priceChecks: cfg.PriceChecks,
		settings: cfg.Settings, transfers: cfg.Transfers, tickers: cfg.Tickers, attention: cfg.Attention, syncs: cfg.Syncs,
		instruments: cfg.Instruments, checkpoints: cfg.CashCheckpoints,
		pages: p, pwa: app, today: cfg.Today, now: cfg.Now, log: cfg.Log, maintainer: cfg.Maintainer, modelSettings: cfg.ModelSettings,
		theses: cfg.Theses, approvals: cfg.Approvals, fiefs: cfg.Fiefs, kills: cfg.Kills, fiefChanges: cfg.FiefChanges, sales: cfg.Sales, approvalsTime: cmp.Or(cfg.approvalsTime, approvalsReadTime),
	}
	if s.approvalViews, err = approvalViewsOf(cfg.ApprovalViews); err != nil {
		return nil, err
	}
	s.fillDefaults()
	err = s.setUpClientEvents(cfg)
	if err != nil {
		return nil, err
	}
	s.ask = commandAnswerer{s: s}
	csp, err := s.withTurnstile(cfg)
	if err != nil {
		return nil, err
	}
	if cfg.AskModel != nil {
		s.askModel = cfg.AskModel
		s.ask = routedAnswerer{
			commands: commandAnswerer{s: s}, model: s.askModel, today: s.today, now: s.now, log: s.log, turnstile: s.turnstile,
		}
	}
	if err := s.noteModelAnswers(cfg.AskEvalURL); err != nil {
		return nil, err
	}
	return securityHeaders(csp, sameOrigin(s.routes(static))), nil
}

// fillDefaults gives the server today's UTC date and a log that discards, where
// the config named none.
func (s *server) fillDefaults() {
	if s.today == nil {
		s.today = utcToday
	}
	if s.log == nil {
		s.log = slog.New(slog.DiscardHandler)
	}
	if s.now == nil {
		s.now = time.Now
	}
}

// setUpClientEvents sets up the receiver of the pages' reports about themselves
// (D-227) and whether the pages send them, which the owner's setting in the core
// says, and the install's config can only turn off.
func (s *server) setUpClientEvents(cfg *Config) error {
	meter := cfg.Meter
	if meter == nil {
		meter = otel.Meter("openfief-ui")
	}
	events, err := newClientEvents(s.log, meter, time.Now)
	if err != nil {
		return err
	}
	s.clientEvents = events
	s.events = &clientEventsSwitch{settings: cfg.Settings, now: s.now, log: s.log, operatorOff: cfg.DisableClientEvents}
	return nil
}

// withTurnstile sets up the check in front of the Ask box's model when cfg asks
// for it, and returns the content security policy the UI serves: the strict one,
// or with Turnstile's origin added. A config that is incomplete, or has no model
// to protect, is an error.
func (s *server) withTurnstile(cfg *Config) (string, error) {
	if cfg.Turnstile == nil {
		return contentSecurityPolicy, nil
	}
	if cfg.AskModel == nil {
		return "", fmt.Errorf("%w: Turnstile guards the Ask box's model and there is none", ErrBadTurnstile)
	}
	if err := cfg.Turnstile.validate(); err != nil {
		return "", err
	}
	s.turnstile = &turnstileCheck{cfg: *cfg.Turnstile, log: s.log, now: s.now}
	return contentSecurityPolicyWithTurnstile, nil
}

// noteModelAnswers has every answer a model wrote carry its note (D-222).
func (s *server) noteModelAnswers(evalURL string) error {
	evaluated, err := evaluatedModels(evalResultFiles)
	if err != nil {
		return err
	}
	opinions, err := evaluatedOpinionModels(evalResultFiles)
	if err != nil {
		return err
	}
	if evalURL == "" {
		evalURL = defaultAskEvalURL
	}
	s.ask = noteAnswerer{next: s.ask, evaluated: evaluated, evaluatedOpinions: opinions, evalURL: evalURL}
	return nil
}

// routes maps every path to its handler.
func (s *server) routes(static fs.FS) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", staticFiles("/static/", static))
	mux.Handle("GET /static/design/", staticFiles("/static/design/", design.Files))
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("POST "+clientEventsPath, s.clientEvents.handler(s.events.enabled))
	s.pwa.routes(mux)
	mux.HandleFunc("GET /login", s.loginPage)
	mux.HandleFunc("GET "+openPath, s.openAgain)
	mux.HandleFunc("POST /login/passkey/begin", s.loginBegin)
	mux.HandleFunc("POST /login/passkey/finish", s.loginFinish)
	mux.HandleFunc("POST /login/demo", s.demoLogin)
	mux.HandleFunc("GET /enroll", s.enrollPage)
	mux.HandleFunc("POST /enroll/begin", s.registerBegin)
	mux.HandleFunc("POST /enroll/finish", s.registerFinish)
	mux.HandleFunc("POST /logout", s.logout)
	// The address of the page that lists the invitations left, without a script.
	// Opening it signs nobody out.
	mux.Handle("GET /logout", http.RedirectHandler("/login", http.StatusSeeOther))
	mux.HandleFunc("POST /passkey-check/begin", s.passkeyCheckBegin)
	mux.HandleFunc("POST /passkey-check/finish", s.passkeyCheckFinish)
	mux.HandleFunc("GET /{$}", s.withSession(s.overview))
	mux.HandleFunc("GET /allocation", s.withSession(s.allocationFragment))
	mux.HandleFunc("GET /value-chart", s.withSession(s.valueChartFragment))
	mux.HandleFunc("GET /over-time", s.withSession(s.overTimeFragment))
	mux.HandleFunc("GET /ask", s.withSession(s.askFragment))
	mux.HandleFunc("POST /ask", s.withSession(s.askFragment))
	mux.HandleFunc("POST /chart-start", s.withOwner(s.setChartStart))
	s.recordRoutes(mux)
	s.checkpointRoutes(mux)
	s.inboxRoutes(mux)
	s.maintainerRoutes(mux)
	mux.HandleFunc("GET /plugins", s.withSession(s.pluginsPage))
	s.settingsRoutes(mux)
	s.modelsRoutes(mux)
	s.thesesRoutes(mux)
	s.approvalRoutes(mux)
	s.fiefRoutes(mux)
	s.accessRoutes(mux)
	s.auditRoutes(mux)
	s.onboardingRoutes(mux)
	s.statementRoutes(mux)
	return mux
}

// recordRoutes maps the pages of an account and of an instrument (D-195),
// their tabs and next pages, and the owner's forms on them.
func (s *server) recordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /accounts/{id}", s.withSession(s.accountPage))
	mux.HandleFunc("GET /accounts/{id}/transactions", s.withSession(s.transactionsFragment))
	mux.HandleFunc("GET /accounts/{id}/tab", s.withSession(s.accountTabFragment))
	mux.HandleFunc("GET /holdings", s.withSession(s.holdingsPage))
	mux.HandleFunc("GET /instruments/{isin}", s.withSession(s.instrumentPage))
	mux.HandleFunc("GET /instruments/{isin}/transactions", s.withSession(s.instrumentTransactionsFragment))
	mux.HandleFunc("POST /instruments/{isin}/name", s.withOwner(s.renameInstrument))
	mux.HandleFunc("POST /instruments/{isin}/fee", s.withOwner(s.setBondFee))
	mux.HandleFunc("POST /accounts/{id}/bond-lots", s.withOwner(s.addBondLot))
	mux.HandleFunc("POST /accounts/{id}/bond-lots/many", s.withOwner(s.addManyBondLots))
	mux.HandleFunc("POST /accounts/{id}/sync", s.withOwner(s.syncAccount))
	mux.HandleFunc("POST /accounts/{id}/bond-lots/delete", s.withOwner(s.deleteBondLot))
}

// settingsRoutes maps the settings page and its forms, every one the
// owner's.
func (s *server) settingsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /settings", s.withOwner(s.settingsPage))
	mux.HandleFunc("POST /settings/passkeys/{id}/remove", s.withOwner(s.removePasskey))
	s.passkeyEnrollmentRoutes(mux)
	mux.HandleFunc("POST /settings/enrollment-links", s.withOwner(s.createEnrollmentLink))
	mux.HandleFunc("POST "+issueLinkPath, s.withOwner(s.issueEnrollmentLink))
	mux.HandleFunc("POST /settings/enrollment-links/{id}/cancel", s.withOwner(s.cancelEnrollmentLink))
	mux.HandleFunc("POST /settings/model", s.withOwner(s.saveModel))
	mux.HandleFunc("POST /settings/market-data", s.withOwner(s.rankSources))
	mux.HandleFunc("POST /settings/market-data/gap", s.withOwner(s.setGapThreshold))
	mux.HandleFunc("POST /settings/market-data/series", s.withOwner(s.setSeriesSource))
	mux.HandleFunc("POST /settings/number-format", s.withOwner(s.setNumberFormat))
	mux.HandleFunc("POST /settings/client-events", s.withOwner(s.setClientEvents))
	mux.HandleFunc("POST /settings/marginal-rate", s.withOwner(s.setMarginalRate))
	mux.HandleFunc("POST /settings/exemption-class", s.withOwner(s.setExemptionClass))
}

// staticFiles serves embedded files under prefix: the UI's scripts and
// stylesheet, and the design system's tokens, fonts, marks and Kasztan.
// They change only with the image, so browsers may keep them for an hour.
func staticFiles(prefix string, static fs.FS) http.Handler {
	files := http.StripPrefix(prefix, http.FileServerFS(static))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", staticCacheControl)
		files.ServeHTTP(w, r)
	})
}

// healthz answers 200 without a session or a call to the core, for probes.
func healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := w.Write([]byte("ok\n")); err != nil {
		return // the prober went away
	}
}

// securityHeaders sets the security headers of every response: the strict
// CSP, no sniffing, no framing, no Referer, an isolated browsing context,
// passkeys only for the UI itself, HSTS on HTTPS, and no caching of pages,
// which show the owner's record.
func securityHeaders(csp string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "publickey-credentials-get=(self), publickey-credentials-create=(self), "+
			"camera=(), microphone=(), geolocation=()")
		if strings.HasPrefix(requestOrigin(r), schemeHTTPS+"://") {
			h.Set("Strict-Transport-Security", hstsValue)
		}
		if !strings.HasPrefix(r.URL.Path, "/static/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// sameOrigin refuses, with 403, every state-changing request a browser did
// not send from the UI's own origin (CSRF). Sec-Fetch-Site decides when the
// browser sent it; otherwise Origin must equal the UI's origin. A request
// with neither is refused too: every browser that can log in sends one.
// SameSite=Strict on the session cookie is the second line of defense.
func sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !safeMethod(r.Method) && !fromOwnOrigin(r) {
			http.Error(w, "cross-origin request refused", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// safeMethod reports whether a method never changes state.
func safeMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

// fromOwnOrigin reports whether a browser sent r from the UI's own origin.
func fromOwnOrigin(r *http.Request) bool {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" {
		return site == "same-origin"
	}
	origin := r.Header.Get("Origin")
	return origin != "" && origin == requestOrigin(r)
}
