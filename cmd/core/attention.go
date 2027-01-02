package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	attentionconnect "github.com/arkadiuss/openfief/internal/attention/connectapi"
	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	ingestpg "github.com/arkadiuss/openfief/internal/ingest/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
	viewsapp "github.com/arkadiuss/openfief/internal/views/app"
)

// attentionEvery is how often the core runs the checks that raise
// attention items and publishes the outbox's events (D-130).
const attentionEvery = time.Minute

// newPasskeys announces the owner's new passkeys from the identity context's
// records, and asks it which session may put a notice away (D-183).
type newPasskeys struct{ auth *identityapp.Auth }

// NewPasskeys implements attentionapp.NewPasskeySource.
func (n newPasskeys) NewPasskeys(ctx context.Context) ([]attentionapp.NewPasskey, error) {
	added, err := n.auth.AddedPasskeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the records of added passkeys: %w", err)
	}
	out := make([]attentionapp.NewPasskey, 0, len(added))
	for i := range added {
		a := &added[i]
		out = append(out, attentionapp.NewPasskey{ID: a.ID, Name: a.Name, Host: a.Host, How: passkeyWayText(a.Way), AddedAt: a.AddedAt})
	}
	return out, nil
}

// MayDismissNewPasskey implements attentionapp.NewPasskeyNotices.
func (n newPasskeys) MayDismissNewPasskey(ctx context.Context, origin, sessionToken, id string) (bool, error) {
	ok, err := n.auth.MayDismissAddedPasskey(ctx, origin, sessionToken, id)
	if err != nil {
		return false, fmt.Errorf("asking who may dismiss an added passkey: %w", err)
	}
	return ok, nil
}

// passkeyWayText says how a passkey was added, for its notice.
func passkeyWayText(w identity.PasskeyWay) string {
	switch w {
	case identity.WaySession:
		return "in a signed-in session, confirmed with another passkey"
	case identity.WayOwnerLink:
		return "with a link made in a signed-in session"
	case identity.WayCommandLine:
		return "with a link from the command line"
	case identity.WayLink:
	}
	return "with an enrollment link"
}

// attention is the wired attention context: the items with every check
// that needs the owner, and the relay that publishes the outbox's events.
type attention struct {
	items *attentionapp.Items
	relay *attentionapp.Relay
	// loading ends the items about data that no longer loads (D-94).
	loading *valuationapp.LoadingGaps
	// waits says that no check runs now, while a demo's past is played: the run that plays it has its
	// own, by the time it plays. Nil never waits.
	waits func(ctx context.Context) (bool, error)
}

// attentionOwners is ownerSessions answering with the attention context's
// errors.
func attentionOwners(auth *identityapp.Auth, origins identity.Origins) *ownerSessions {
	return &ownerSessions{auth: auth, origins: origins, noSession: attentionapp.ErrNoSession, notOwner: attentionapp.ErrNotOwner}
}

// newAttention wires the attention items over pool (D-130, D-131) with the
// core's checks: flagged balance assertions and price checks, import
// problems, unmapped broker accounts, unconfirmed tickers, the missing
// marginal rate, broken and suggested transfers, mismatched cash checkpoints (D-158), instruments to classify for a
// yearly tax (D-148), held bonds whose early-redemption fee is assumed
// (D-97) and held bond series still without their ISIN or terms after a
// week (D-214), the owner's new passkeys (D-183), the extra checks other contexts bring, such as the model
// routes in use (D-196) and the connectors' syncs (syncChecks), and hands the items to l, which raises a mismatched
// cash checkpoint's at once. Its events go to a log publisher.
func newAttention(pool *pgxpool.Pool, l *ledgerapp.Ledger, vstore *valuationpg.Store, checks *valuationapp.CrossChecks,
	auth *identityapp.Auth, owners *ownerSessions, zone *time.Location, now func() time.Time, log *slog.Logger, extra ...attentionapp.Check,
) *attention {
	store := attentionpg.New(joined(pool))
	imports := ingestpg.New(joined(pool))
	all := []attentionapp.Check{
		attentionapp.FlaggedAssertions(l),
		attentionapp.FlaggedPriceChecks(checks),
		attentionapp.ImportProblems(imports),
		attentionapp.UnmappedBrokerAccounts(imports),
		attentionapp.UnconfirmedTickers(imports),
		attentionapp.MissingSettings(l, vstore, jurisdictionPack()),
		attentionapp.BrokenTransfers(l),
		attentionapp.SuggestedTransfers(transferSuggestions{ledger: l}),
		attentionapp.AuditLogBehind(auditBacklog{jobs: vstore}),
		attentionapp.CashCheckpoints(l),
		attentionapp.UnclassifiedInstruments(l, vstore, vstore, jurisdictionPack()),
		attentionapp.AssumedBondFees(l, vstore, vstore),
		attentionapp.NewPasskeys(newPasskeys{auth: auth}),
		// Seven days are counted in UTC: a day either way changes nothing
		// that matters to a wait of a week (D-214).
		attentionapp.IncompleteBondSeries(l, vstore, valuationpg.TodayIn(time.UTC, now)),
	}
	checked := awaitingPlugins(slices.Concat(all, extra), now)
	items := attentionapp.New(store, owners, now, checked...).WithAudit(owners).WithNewPasskeyNotices(newPasskeys{auth: auth}).WithAccounts(l)
	l.WithAttention(ledgerAttention{items: items})
	loading := valuationapp.NewLoadingGaps(valuationAttention{items: items}, vstore, catchUps{store: imports, now: now}, valuationpg.TodayIn(zone, now))
	return &attention{items: items, loading: loading, relay: &attentionapp.Relay{Outbox: store, Publisher: attentionapp.LogPublisher{Log: log}, Now: now}}
}

// errPluginsUnawaited leaves a check undecided that a core which has just started can't run yet,
// since it doesn't know the installed plugins.
var errPluginsUnawaited = fmt.Errorf("%w: the installed plugins weren't read yet", attentionapp.ErrUndecided)

// awaitingPlugins returns checks that are undecided, and no failure, while they can't tell for
// want of the installed plugins and less than attentionapp.PluginsWithin has passed since this call, the
// core's start.
func awaitingPlugins(checks []attentionapp.Check, now func() time.Time) []attentionapp.Check {
	started := now()
	unread := func(err error) error {
		if (errors.Is(err, viewsapp.ErrPluginsUnknown) || errors.Is(err, modelsapp.ErrPluginsNotFound)) && now().Sub(started) < attentionapp.PluginsWithin {
			return errPluginsUnawaited
		}
		return err
	}
	out := slices.Clone(checks)
	for i := range out {
		find, among := out[i].Find, out[i].Among
		out[i].Find = func(ctx context.Context) ([]attentiondomain.Condition, error) {
			found, err := find(ctx)
			return found, unread(err)
		}
		if among != nil {
			out[i].Among = func(ctx context.Context, items []attentiondomain.Item) ([]attentiondomain.Condition, error) {
				found, err := among(ctx, items)
				return found, unread(err)
			}
		}
	}
	return out
}

// waitingWhile returns a that runs no check while waits says so.
func (a *attention) waitingWhile(waits func(ctx context.Context) (bool, error)) *attention {
	out := *a
	out.waits = waits
	return &out
}

// tick runs every check once, ends the items about data that no longer
// loads, and publishes what the outbox holds; a
// failure is logged by its kind only, never its text, which may name an
// ISIN or an amount (GR-12), and the next tick tries again.
func (a *attention) tick(ctx context.Context, log *slog.Logger) {
	if a.waits != nil {
		if waits, err := a.waits(ctx); err != nil {
			log.Warn("whether the attention checks wait couldn't be read", "error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded))
			return
		} else if waits {
			return
		}
	}
	if err := a.items.Sweep(ctx); err != nil {
		log.Warn("an attention check failed", "error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded,
			viewsapp.ErrPluginsUnknown, modelsapp.ErrPluginsNotFound, fiefsapp.ErrAgentUnknown))
	}
	if err := a.loading.Check(ctx); err != nil {
		log.Warn("checking the items about data still loading failed", "error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded))
	}
	if _, err := a.relay.Publish(ctx); err != nil {
		log.Warn("publishing attention events failed", "error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded))
	}
}

// run ticks at once and then every every, until ctx ends.
func (a *attention) run(ctx context.Context, every time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		a.tick(ctx, log)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// withAttentionService returns h with the AttentionService mounted next to
// it (D-130, D-79): its calls go to the attention items, admitted like the
// AuthService's, view plugins only, every other path to h. Nothing may
// store its responses.
func withAttentionService(h http.Handler, items *attentionapp.Items, callers identityconnect.Callers, log *slog.Logger) http.Handler {
	path, handler := attentionconnect.NewAttention(items, identityconnect.NewCallerInterceptor(callers, log), log)
	mux := http.NewServeMux()
	mux.Handle(path, noStore(handler))
	mux.Handle("/", h)
	return mux
}
