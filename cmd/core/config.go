package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // the distroless image has no zoneinfo

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// inClusterEnv is set in every pod; its presence turns connectors on by
// default.
const inClusterEnv = "KUBERNETES_SERVICE_HOST"

// dsnEnv names the environment variable with the database's connection
// string. In the cluster it comes from CloudNativePG's app secret (D-29).
const dsnEnv = "OPENFIEF_DSN"

// authOriginsEnv names the environment variable with the origins the
// owner's browser may use (D-60), separated by commas: the core's one
// setting of them, which serve and enroll-link both read (D-126), so the
// core itself refuses an enrollment link for an origin it doesn't accept.
// Unset, it is defaultAuthOrigin alone.
const authOriginsEnv = "OPENFIEF_AUTH_ORIGINS"

// The commands.
const (
	cmdServe       = "serve"
	cmdMigrate     = "migrate"
	cmdTokenIssue  = "token issue"
	cmdTokenList   = "token list"
	cmdTokenRevoke = "token revoke"
	cmdBind        = "connector bind"
	cmdSync        = "connector sync"
	cmdEnrollLink  = "enroll-link"
	cmdCheck       = "check balances"
	cmdCheckLedger = "check ledger"
	cmdAuditVerify = "audit verify"
	// cmdInitCredentials creates the platform's credentials (D-216). It
	// needs no database, so it reads no DSN.
	cmdInitCredentials = "init-credentials"
)

// Defaults of the serve flags.
const (
	defaultListen          = ":8080"
	defaultPluginListen    = ":8081"
	defaultTimeZone        = "Europe/Warsaw"
	defaultEndOfDay        = "23:30"
	defaultWorkers         = 2
	defaultShutdownTimeout = 25 * time.Second
	defaultTokenTTL        = 720 * time.Hour
	defaultSpiceDBWait     = time.Minute
	defaultSyncEvery       = 6 * time.Hour
	defaultSyncJitter      = 30 * time.Minute
	defaultSyncTimeout     = 5 * time.Minute
	defaultSyncWorkers     = 1
	defaultRetryFirst      = 5 * time.Minute
	defaultRetryMax        = time.Hour
	defaultServiceAccount  = "openfief-core"
	defaultAuthOrigin      = "http://localhost:8080"
	defaultEnrollHost      = "localhost:8080"
)

var (
	// errUsage reports a command line the core does not understand.
	errUsage = errors.New("usage: core [serve|migrate|token issue|token list|token revoke ID|connector bind|connector sync|enroll-link|check balances|check ledger|audit verify|init-credentials] [flags]")
	// errNoDSN reports a missing connection string.
	errNoDSN = errors.New(dsnEnv + " is not set")
	// errSyncWorkers reports --sync-workers below one.
	errSyncWorkers = errors.New("--sync-workers must be at least 1")
	// errDeliveryTimeout reports a --sync-delivery-timeout of zero or less.
	errDeliveryTimeout = errors.New("--sync-delivery-timeout must be positive")
	// errNoInstance reports a connector command without --instance.
	errNoInstance = errors.New("--instance is required")
	// errNoAccount reports connector bind without --account.
	errNoAccount = errors.New("--account is required")
	// errBadMode reports a --mode that is not an ingest mode.
	errBadMode = errors.New("--mode must be opening or transactions")
	// errBadSpiceDBWait reports a --spicedb-wait below zero.
	errBadSpiceDBWait = errors.New("--spicedb-wait must not be negative")
	// errBadEndOfDay reports an end-of-day time that is not HH:MM.
	errBadEndOfDay = errors.New("end of day must be HH:MM, 00:00 to 23:59")
)

// command is one parsed command line.
type command struct {
	// Name is one of the cmd* constants.
	Name string
	DSN  string
	// Serve is what serve needs.
	Serve serveConfig
	// TokenName, TTL and GrantHousehold are token issue's; TokenID is token
	// revoke's.
	TokenName      string
	TTL            time.Duration
	GrantHousehold bool
	// SpiceDBWait is how long token issue waits for SpiceDB to answer before
	// it issues a token whose grant it must write there.
	SpiceDBWait time.Duration
	TokenID     string
	// Authz is how token issue and token revoke reach SpiceDB, to pass on a
	// grant they make or end (D-209); with the policy, which is the default,
	// they change the database alone.
	Authz authzConfig
	// Connector is what connector bind and connector sync need.
	Connector connectorArgs
	// Enroll is what enroll-link needs.
	Enroll enrollArgs
	// AllChecks is check balances' --all: every balance assertion, not
	// only the latest of each position and cash balance.
	AllChecks bool
	// LedgerAccount is check ledger's --account: the account whose stored
	// versions the report lists; empty lists none.
	LedgerAccount ledger.AccountID
	// KeptHead is audit verify's --expect-head: the head of the audit log the
	// owner kept; nil without one.
	KeptHead *identity.AuditHead
}

// enrollArgs are enroll-link's flags: the origin the passkey is for, and
// how long the link lasts; and the origins the core accepts, from
// authOriginsEnv.
type enrollArgs struct {
	Origin  identity.Origin
	TTL     time.Duration
	Origins identity.Origins
}

// connectorArgs are the connector commands' flags.
type connectorArgs struct {
	Instance string
	// Account is connector bind's account.
	Account ledger.AccountID
	// Mode is connector sync's ingest mode; zero lets the instance's state
	// decide.
	Mode ingest.Mode
}

// serveConfig is what D-36 and D-62 make configurable, and where to listen.
type serveConfig struct {
	// Listen is the browser port's address; PluginListen the plugin
	// port's (D-115).
	Listen       string
	PluginListen string
	// Reporting is the reporting currency (D-62).
	Reporting kernel.Currency
	// EndOfDay is when the end-of-day revaluation runs; its Location is also
	// the time zone of "today".
	EndOfDay valuationpg.DailyAt
	Workers  int
	// EnsureDefaults stores the built-in sleeve kinds and sleeves at start.
	EnsureDefaults  bool
	ShutdownTimeout time.Duration
	// Connectors runs the connector scheduler (D-49); it needs the cluster.
	Connectors bool
	Sync       syncConfig
	// Auth is the AuthService's configuration.
	Auth authConfig
	// Authz is who answers authorization (D-163, D-164).
	Authz authzConfig
	// Guards are D-208's limits on the model router and the Ask box, and how the
	// front door reads the browser's address; all off by default.
	Guards guardConfig
	// Trading is which broker the core trades at; off by default.
	Trading tradingConfig
}

// tradingConfig is which broker the core trades at.
type tradingConfig struct {
	Mode tradingMode
	// Scripted are the digests of the images of OpenFief's scripted agent, none by default.
	Scripted digestList
	// Pools are the own connections of the trading and of the kills, which serve sets.
	Pools *tradingPools
	// Approvals are what the owner is asked to sign of it, which serve sets likewise.
	Approvals *tradingApprovals
	// Runner wakes the agents, which serve sets in a cluster; nil wakes none.
	Runner orchestrationapp.Runner
}

// syncConfig is the connector scheduler's configuration.
type syncConfig struct {
	Policy ingest.SyncPolicy
	// Timeout bounds one sync attempt.
	Timeout time.Duration
	// DeliveryTimeout bounds each statement of the transaction that writes a
	// sync's delivery (D-18, D-211): past it the delivery fails whole and
	// the attempt is recorded as failed, never split.
	DeliveryTimeout time.Duration
	// Workers is how many syncs run at once (D-189).
	Workers int
	// ServiceAccount is the core's own ServiceAccount, whose tokens it
	// presents to plugins (D-59).
	ServiceAccount string
}

// validate reports a sync configuration the scheduler can't run: a policy that
// breaks its rules, fewer than one worker or a delivery timeout of zero or less.
func (c *syncConfig) validate() error {
	if err := c.Policy.Validate(); err != nil {
		return fmt.Errorf("policy: %w", err)
	}
	if c.Workers < 1 {
		return errSyncWorkers
	}
	if c.DeliveryTimeout <= 0 {
		return errDeliveryTimeout
	}
	return nil
}

// parseArgs reads the command line args and the environment through
// getenv. With no command, or only flags, it is serve.
func parseArgs(args []string, getenv func(string) string) (command, error) {
	cl := splitCommand(args)
	cmd, err := parseCommand(cl.name, cl.args, getenv)
	if err != nil {
		return command{}, err
	}
	if cmd.Name == cmdInitCredentials {
		return cmd, nil
	}
	if cmd.DSN = getenv(dsnEnv); cmd.DSN == "" {
		return command{}, errNoDSN
	}
	return cmd, nil
}

// parseCommand parses the arguments rest of the command name, reading the
// environment through getenv.
func parseCommand(name string, rest []string, getenv func(string) string) (command, error) {
	cmd := command{Name: name}
	var err error
	switch name {
	case cmdServe:
		cmd.Serve, err = parseServe(rest, getenv)
	case cmdMigrate, cmdTokenList, cmdInitCredentials:
		err = parseNone(name, rest)
	case cmdTokenIssue:
		var issue issueArgs
		issue, err = parseIssue(rest, getenv)
		cmd.TokenName, cmd.TTL, cmd.GrantHousehold, cmd.Authz, cmd.SpiceDBWait = issue.Name, issue.TTL, issue.Household, issue.Authz, issue.Wait
	case cmdTokenRevoke:
		cmd.TokenID, cmd.Authz, err = parseRevoke(rest, getenv)
	case cmdBind, cmdSync:
		cmd.Connector, err = parseConnector(name, rest)
	case cmdEnrollLink:
		cmd.Enroll, err = parseEnrollLink(rest, getenv)
	case cmdCheck, cmdCheckLedger, cmdAuditVerify:
		err = parseChecks(&cmd, rest)
	default:
		err = fmt.Errorf("%w: unknown command %q", errUsage, name)
	}
	if err != nil {
		return command{}, err
	}
	return cmd, nil
}

// commandLine is a command's name and its own arguments.
type commandLine struct {
	name string
	args []string
}

// splitCommand splits args into the command's name and its own arguments.
func splitCommand(args []string) commandLine {
	switch {
	case len(args) == 0 || strings.HasPrefix(args[0], "-"):
		return commandLine{name: cmdServe, args: args}
	case (args[0] == "token" || args[0] == "connector" || args[0] == "check" || args[0] == "audit") && len(args) > 1:
		return commandLine{name: args[0] + " " + args[1], args: args[2:]}
	}
	return commandLine{name: args[0], args: args[1:]}
}

// newFlags returns an empty flag set for the command name that reports
// errors only through its return values.
func newFlags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet("core "+name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

// parseServe parses serve's flags, reading the environment through getenv:
// in a cluster --connectors is on by default.
func parseServe(args []string, getenv func(string) string) (serveConfig, error) {
	inCluster := getenv(inClusterEnv) != ""
	fs := newFlags(cmdServe)
	c := serveConfig{}
	fs.StringVar(&c.Listen, "listen", defaultListen, "address of the browser port: the front door, the read API and the health endpoints (D-115)")
	fs.StringVar(&c.PluginListen, "plugin-listen", defaultPluginListen, "address of the plugin port: the read API, the AuthService and the owner services, for plugins only (D-115)")
	reporting := fs.String("reporting-currency", jurisdictionPack().ReportingCurrency().String(), "the reporting currency (D-62); the jurisdiction pack's by default")
	zone := fs.String("time-zone", defaultTimeZone, "time zone of today and of the end of day")
	eod := fs.String("end-of-day", defaultEndOfDay, "when the end-of-day revaluation runs, HH:MM")
	fs.IntVar(&c.Workers, "workers", defaultWorkers, "revaluations that run at once (D-36)")
	fs.BoolVar(&c.EnsureDefaults, "ensure-defaults", true, "store the built-in sleeve kinds and sleeves that are missing")
	fs.DurationVar(&c.ShutdownTimeout, "shutdown-timeout", defaultShutdownTimeout, "how long requests and revaluations may drain on shutdown")
	fs.BoolVar(&c.Connectors, "connectors", inCluster, "sync the cluster's connector instances (D-49); on by default in a cluster")
	fs.StringVar((*string)(&c.Trading.Mode), "trading", string(tradingOff), "the broker that agents' fiefs trade at: off, or simulated, which works on a database with the demo marker alone")
	fs.Var(&c.Trading.Scripted, "scripted-agent-digests", "digests (sha256:...), comma-separated, of the images of OpenFief's scripted agent, which trades at the simulated broker without having passed the agent eval (D-256); none by default")
	syncFlags(fs, &c.Sync)
	authFlags(fs, &c.Auth)
	authzFlags(fs, &c.Authz)
	guardFlags(fs, &c.Guards)
	if err := fs.Parse(args); err != nil {
		return serveConfig{}, fmt.Errorf("serve: %w", err)
	}
	if err := errors.Join(c.Guards.validate(), c.Trading.validate()); err != nil {
		return serveConfig{}, err
	}
	if err := parseAuth(&c.Auth, getenv); err != nil {
		return serveConfig{}, err
	}
	if err := parseAuthz(&c.Authz, getenv); err != nil {
		return serveConfig{}, err
	}
	if fs.NArg() > 0 {
		return serveConfig{}, fmt.Errorf("%w: unexpected %q", errUsage, fs.Arg(0))
	}
	if err := c.Sync.validate(); err != nil {
		return serveConfig{}, fmt.Errorf("sync flags: %w", err)
	}
	var err error
	if c.Reporting, err = kernel.ParseCurrency(*reporting); err != nil {
		return serveConfig{}, fmt.Errorf("--reporting-currency: %w", err)
	}
	loc, err := time.LoadLocation(*zone)
	if err != nil {
		return serveConfig{}, fmt.Errorf("--time-zone: %w", err)
	}
	if c.EndOfDay, err = parseEndOfDay(*eod, loc); err != nil {
		return serveConfig{}, fmt.Errorf("--end-of-day: %w", err)
	}
	return c, nil
}

// syncFlags defines serve's connector sync flags on fs, into c.
func syncFlags(fs *flag.FlagSet, c *syncConfig) {
	fs.DurationVar(&c.Policy.Interval, "sync-every", defaultSyncEvery, "how often each connector instance syncs")
	fs.DurationVar(&c.Policy.Jitter, "sync-jitter", defaultSyncJitter, "up to how much later than --sync-every a sync may start")
	fs.DurationVar(&c.Policy.RetryFirst, "sync-retry-first", defaultRetryFirst, "the first retry delay after a failed sync; it doubles per failure")
	fs.DurationVar(&c.Policy.RetryMax, "sync-retry-max", defaultRetryMax, "the longest retry delay")
	fs.DurationVar(&c.Timeout, "sync-timeout", defaultSyncTimeout, "how long one sync, call and import, may take")
	fs.DurationVar(&c.DeliveryTimeout, "sync-delivery-timeout", defaultDeliveryTimeout, "how long each statement of the transaction that writes a sync's delivery may run; past it the delivery fails whole and nothing of it is written")
	fs.IntVar(&c.Workers, "sync-workers", defaultSyncWorkers, "connector syncs that run at once (D-189); raise it only together with the core's memory limit")
	fs.StringVar(&c.ServiceAccount, "service-account", defaultServiceAccount, "the core's own ServiceAccount, whose tokens it presents to plugins (D-59)")
}

// authFlags defines serve's authentication flags on fs, into a. The
// origins the owner's browser may use are not a flag: they are
// authOriginsEnv, which enroll-link reads too (D-126).
func authFlags(fs *flag.FlagSet, a *authConfig) {
	fs.DurationVar(&a.Sessions.Idle, "session-idle", identity.DefaultSessionIdle, "how long a session lasts unused")
	fs.DurationVar(&a.Sessions.Max, "session-max", identity.DefaultSessionMax, "how long a session lasts at most")
	fs.BoolVar(&a.DemoSessions, "demo-sessions", false, "issue read-only sessions without credentials on a database with the demo marker")
}

// parseAuth checks the session lifetimes and reads the allowed origins
// into a from getenv.
func parseAuth(a *authConfig, getenv func(string) string) error {
	if err := a.Sessions.Validate(); err != nil {
		return fmt.Errorf("--session-idle, --session-max: %w", err)
	}
	var err error
	a.Origins, err = authOrigins(getenv)
	return err
}

// authOrigins reads the origins the core accepts from authOriginsEnv
// through getenv, defaulting to defaultAuthOrigin (D-126).
func authOrigins(getenv func(string) string) (identity.Origins, error) {
	o, err := identity.ParseOriginList(getenv(authOriginsEnv), defaultAuthOrigin)
	if err != nil {
		return identity.Origins{}, fmt.Errorf("%s: %w", authOriginsEnv, err)
	}
	return o, nil
}

// parseEnrollLink parses enroll-link's flags, and reads the origins the
// core accepts through getenv.
func parseEnrollLink(args []string, getenv func(string) string) (enrollArgs, error) {
	fs := newFlags(cmdEnrollLink)
	host := fs.String("host", defaultEnrollHost, "the host[:port] (or origin) the owner opens the link on: http for localhost, https otherwise")
	var e enrollArgs
	fs.DurationVar(&e.TTL, "ttl", identity.DefaultEnrollmentTTL, "how long the link works, at most 24h")
	if err := fs.Parse(args); err != nil {
		return enrollArgs{}, fmt.Errorf("enroll-link: %w", err)
	}
	if fs.NArg() > 0 {
		return enrollArgs{}, fmt.Errorf("%w: unexpected %q", errUsage, fs.Arg(0))
	}
	var err error
	if e.Origin, err = originForHost(*host); err != nil {
		return enrollArgs{}, err
	}
	if e.Origins, err = authOrigins(getenv); err != nil {
		return enrollArgs{}, err
	}
	return e, nil
}

// parseEndOfDay parses HH:MM in loc.
func parseEndOfDay(s string, loc *time.Location) (valuationpg.DailyAt, error) {
	hh, mm, ok := strings.Cut(s, ":")
	h, hErr := strconv.Atoi(hh)
	m, mErr := strconv.Atoi(mm)
	if !ok || len(hh) != 2 || len(mm) != 2 || hErr != nil || mErr != nil || h > 23 || m > 59 || h < 0 || m < 0 {
		return valuationpg.DailyAt{}, fmt.Errorf("%w: %q", errBadEndOfDay, s)
	}
	return valuationpg.DailyAt{Hour: h, Minute: m, Location: loc}, nil
}

// issueArgs are token issue's flags.
type issueArgs struct {
	Name      string
	TTL       time.Duration
	Household bool
	Wait      time.Duration
	Authz     authzConfig
}

// parseIssue parses token issue's flags, reading SpiceDB's endpoint and key
// through getenv when --authz asks for it.
func parseIssue(args []string, getenv func(string) string) (issueArgs, error) {
	fs := newFlags(cmdTokenIssue)
	var a issueArgs
	fs.StringVar(&a.Name, "name", "", "the token's name, such as the script that uses it")
	fs.DurationVar(&a.TTL, "ttl", defaultTokenTTL, "how long the token is valid, at most 8760h")
	fs.BoolVar(&a.Household, "grant-household", false, "also give the token the household grant, so it views every account, present and future; without it a token views nothing until the owner grants it, under either --authz mode (D-209)")
	fs.DurationVar(&a.Wait, "spicedb-wait", defaultSpiceDBWait, "how long to wait for SpiceDB to answer before issuing a token with --grant-household under --authz=spicedb; if it doesn't, nothing is issued")
	authzFlags(fs, &a.Authz)
	if err := fs.Parse(args); err != nil {
		return issueArgs{}, fmt.Errorf("token issue: %w", err)
	}
	if a.Wait < 0 {
		return issueArgs{}, errBadSpiceDBWait
	}
	if err := parseAuthz(&a.Authz, getenv); err != nil {
		return issueArgs{}, err
	}
	if err := a.Authz.requireKey(); err != nil {
		return issueArgs{}, err
	}
	if fs.NArg() > 0 {
		return issueArgs{}, fmt.Errorf("%w: unexpected %q", errUsage, fs.Arg(0))
	}
	return a, nil
}

// parseRevoke parses token revoke's one argument, the token ID, and its
// authorization flags.
func parseRevoke(args []string, getenv func(string) string) (string, authzConfig, error) {
	fs := newFlags(cmdTokenRevoke)
	var authz authzConfig
	authzFlags(fs, &authz)
	if err := fs.Parse(args); err != nil {
		return "", authzConfig{}, fmt.Errorf("token revoke: %w", err)
	}
	if err := parseAuthz(&authz, getenv); err != nil {
		return "", authzConfig{}, err
	}
	if err := authz.requireKey(); err != nil {
		return "", authzConfig{}, err
	}
	if fs.NArg() != 1 {
		return "", authzConfig{}, fmt.Errorf("%w: token revoke takes one token ID", errUsage)
	}
	return fs.Arg(0), authz, nil
}

// parseConnector parses connector bind's and connector sync's flags.
func parseConnector(name string, args []string) (connectorArgs, error) {
	fs := newFlags(name)
	var c connectorArgs
	fs.StringVar(&c.Instance, "instance", "", "the connector instance, a Plugin's name")
	account := fs.String("account", "", "the ledger account ID to bind the instance to")
	mode := fs.String("mode", "", "opening or transactions; by default the instance's state decides")
	if err := fs.Parse(args); err != nil {
		return connectorArgs{}, fmt.Errorf("%s: %w", name, err)
	}
	switch {
	case fs.NArg() > 0:
		return connectorArgs{}, fmt.Errorf("%w: unexpected %q", errUsage, fs.Arg(0))
	case c.Instance == "":
		return connectorArgs{}, errNoInstance
	case name == cmdBind && *account == "":
		return connectorArgs{}, errNoAccount
	case name == cmdBind && *mode != "", name == cmdSync && *account != "":
		return connectorArgs{}, fmt.Errorf("%w: --account is bind's, --mode is sync's", errUsage)
	}
	c.Account = ledger.AccountID(*account)
	var err error
	c.Mode, err = parseMode(*mode)
	return c, err
}

// parseMode parses --mode: empty, opening or transactions.
func parseMode(s string) (ingest.Mode, error) {
	for _, m := range []ingest.Mode{ingest.ModeOpening, ingest.ModeTransactions} {
		if s == m.String() {
			return m, nil
		}
	}
	if s != "" {
		return 0, fmt.Errorf("%w: %q", errBadMode, s)
	}
	return 0, nil
}

// parseNone checks that the command name has no arguments.
func parseNone(name string, args []string) error {
	fs := newFlags(name)
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("%w: unexpected %q", errUsage, fs.Arg(0))
	}
	return nil
}

// parseChecks parses the flags of the check command cmd names, a check of
// balances, the ledger or the audit log, into cmd.
func parseChecks(cmd *command, args []string) error {
	var err error
	switch cmd.Name {
	case cmdCheckLedger:
		cmd.LedgerAccount, err = parseCheckLedger(args)
	case cmdAuditVerify:
		cmd.KeptHead, err = parseAuditVerify(args)
	default:
		cmd.AllChecks, err = parseCheck(args)
	}
	return err
}

// parseAuditVerify parses audit verify's flags: --expect-head.
func parseAuditVerify(args []string) (*identity.AuditHead, error) {
	fs := newFlags(cmdAuditVerify)
	kept := fs.String("expect-head", "", "a head an earlier run printed, ID:HASH, which the log must still hold")
	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("%s: %w", cmdAuditVerify, err)
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("%w: unexpected %q", errUsage, fs.Arg(0))
	}
	given := false
	fs.Visit(func(*flag.Flag) { given = true })
	if !given {
		return nil, nil //nolint:nilnil // no head was given, which is no error
	}
	h, err := identity.ParseAuditHead(*kept)
	if err != nil {
		return nil, fmt.Errorf("--expect-head: %w", err)
	}
	return &h, nil
}

// parseCheckLedger parses check ledger's flags: --account.
func parseCheckLedger(args []string) (ledger.AccountID, error) {
	fs := newFlags(cmdCheckLedger)
	account := fs.String("account", "", "the ledger account ID whose stored versions to list")
	if err := fs.Parse(args); err != nil {
		return "", fmt.Errorf("%s: %w", cmdCheckLedger, err)
	}
	if fs.NArg() > 0 {
		return "", fmt.Errorf("%w: unexpected %q", errUsage, fs.Arg(0))
	}
	return ledger.AccountID(*account), nil
}

// parseCheck parses check balances' flags: --all.
func parseCheck(args []string) (bool, error) {
	fs := newFlags(cmdCheck)
	all := fs.Bool("all", false, "every balance assertion, not only the latest of each position and cash balance")
	if err := fs.Parse(args); err != nil {
		return false, fmt.Errorf("%s: %w", cmdCheck, err)
	}
	if fs.NArg() > 0 {
		return false, fmt.Errorf("%w: unexpected %q", errUsage, fs.Arg(0))
	}
	return *all, nil
}
