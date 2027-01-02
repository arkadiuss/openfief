package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/thesis"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefchange"
	"github.com/arkadiuss/openfief/internal/views/connectapi"
)

// fiefChanges does what the owner decides about their fiefs (D-239, D-250, D-265): what gives an
// agent more is only asked for, and what gives it less holds at once.
type fiefChanges struct {
	signer interface {
		BeginRevocation(ctx context.Context, origin, token, fief string) (identityapp.Started, error)
		FinishRevocation(ctx context.Context, origin, token, ceremonyID string, credential []byte) (identityapp.SignedRevocation, error)
	}
	// asking puts changes before the owner, and trading makes the others. Both are nil on a
	// core that takes none.
	asking  *fiefsapp.Asking
	trading *trading
	choices *fiefChoices
	theses  *thesispg.Store
	log     *slog.Logger
}

var _ fiefchange.Core = (*fiefChanges)(nil)

// errNoKills reports a core put together so that the owner could start an agent and not stop it.
var errNoKills = errors.New("fiefs can be proposed, and nothing serves the kills")

// withFiefsOwner mounts what the owner does about their fiefs on c's plugin port: the kills and
// the owner's own sales first, and then the changes.
func withFiefsOwner(c *core, pool *pgxpool.Pool, cfg *serveConfig, auth *identityapp.Auth, browser identityconnect.Callers, now func() time.Time, log *slog.Logger) (*core, error) {
	c, err := withKillsAndSales(c, pool, cfg, auth, browser, now, log)
	if err != nil {
		return nil, err
	}
	return withFiefChanges(c, cfg, auth, browser, log)
}

// withFiefChanges mounts the FiefChangeService on c's plugin port next to the others, as withKills
// does the KillService. Without trading, and without approvals that give an agent authority, it
// says that it takes no change. A core that would let the owner propose a fief, and couldn't kill it,
// doesn't start.
func withFiefChanges(c *core, cfg *serveConfig, auth *identityapp.Auth, browser identityconnect.Callers, log *slog.Logger) (*core, error) {
	served := c.trading != nil && c.trading.asking != nil
	if served && c.kills == nil {
		return nil, errNoKills
	}
	owners := &ownerSessions{auth: auth, origins: cfg.Auth.Origins, noSession: fiefchange.ErrNoSession, notOwner: fiefchange.ErrNotOwner}
	changes := &fiefChanges{signer: auth, theses: thesispg.New(joined(c.deps.pool)), log: log}
	if served {
		changes.asking, changes.trading = c.trading.asking, c.trading
		changes.choices = newFiefChoices(c.deps, c.trading, c.access.fiefs)
	}
	path, handler := connectapi.NewFiefChanges(fiefchange.New(owners, changes), identityconnect.NewCallerInterceptor(browser, log), log)
	mux := http.NewServeMux()
	mux.Handle(path, noStore(handler))
	mux.Handle("/", c.pluginPort)
	c.pluginPort = mux
	return c, nil
}

// Served says whether the core takes any change.
func (f *fiefChanges) Served() bool { return f.asking != nil && f.trading != nil }

// ServesManual says whether a fief can get manual mode here.
func (f *fiefChanges) ServesManual() bool {
	return f.Served() && f.trading.fiefs.ServesMode(fiefs.ModeManual) == nil
}

// Choices returns what a new fief can be made of.
func (f *fiefChanges) Choices(ctx context.Context) (views.FiefChoices, error) {
	return f.choices.read(ctx)
}

// Propose proposes the fief and asks for its approval, on the thesis as it reads now: the owner
// reads that text again where they sign.
func (f *fiefChanges) Propose(ctx context.Context, session string, p *views.FiefProposal) (string, error) {
	lease, err := fiefs.NewLease(p.Lease)
	if err != nil {
		return "", changeRefused(err)
	}
	terms, err := f.terms(ctx, p.Thesis, p.Lease.Currency(), &p.Conditions)
	if err != nil {
		return "", err
	}
	id, err := f.asking.ProposeNew(ctx, fiefsapp.OwnerSessionID(session), &fiefsapp.Proposal{
		ID: fiefs.ID(p.ID), Agent: fiefsapp.AgentID(p.Agent), Sleeve: fiefsapp.SleeveID(p.Sleeve), Thesis: p.Thesis, Account: terms.Account, Lease: lease,
	}, terms)
	return string(id), changeRefused(err)
}

// AskApproval asks for the approval of a fief that is proposed already.
func (f *fiefChanges) AskApproval(ctx context.Context, session, fief string, on *views.FiefConditions) (string, error) {
	r, err := f.trading.fiefs.Get(ctx, fiefs.ID(fief))
	if err != nil {
		return "", changeRefused(err)
	}
	terms, err := f.terms(ctx, r.Thesis, r.Fief.Budget.Lease().Amount().Currency(), on)
	if err != nil {
		return "", err
	}
	id, err := f.asking.AskNewFief(ctx, fiefsapp.OwnerSessionID(session), r.Fief.ID, terms)
	return string(id), changeRefused(err)
}

// Reject closes a fief that is only proposed.
func (f *fiefChanges) Reject(ctx context.Context, session, fief string) error {
	return changeRefused(f.asking.Reject(ctx, fiefsapp.OwnerSessionID(session), fiefs.ID(fief)))
}

// TakeBack takes the approval of a fief back that isn't active yet.
func (f *fiefChanges) TakeBack(ctx context.Context, session, fief string) error {
	return changeRefused(f.trading.fiefs.TakeBack(ctx, fiefs.ID(fief), fiefsapp.OwnerSessionID(session)))
}

// ChangeLease asks for the approval of another lease, a lower one too (D-244).
func (f *fiefChanges) ChangeLease(ctx context.Context, session, fief string, to kernel.Money) (string, error) {
	lease, err := fiefs.NewLease(to)
	if err != nil {
		return "", changeRefused(err)
	}
	id, err := f.asking.AskLeaseChange(ctx, fiefsapp.OwnerSessionID(session), fiefs.ID(fief), lease)
	return string(id), changeRefused(err)
}

// ChangeMode sets a less autonomous mode, or asks for the approval of a more autonomous one. The mode
// the fief has changes nothing.
func (f *fiefChanges) ChangeMode(ctx context.Context, session, fief, to string) (views.FiefChanged, error) {
	id, by, mode := fiefs.ID(fief), fiefsapp.OwnerSessionID(session), fiefs.Mode(to)
	r, err := f.trading.fiefs.Get(ctx, id)
	if err != nil {
		return views.FiefChanged{}, changeRefused(err)
	}
	if r.Fief.Mode == mode {
		return views.FiefChanged{}, nil
	}
	return f.orAsk(&r, func() (executionapp.Outcome, error) {
		return f.trading.ledger.LowerMode(ctx, id, mode, by)
	}, func() (fiefsapp.RequestID, error) {
		return f.asking.AskModeChange(ctx, by, id, mode)
	})
}

// ChangeRules tightens the rules of the version seen, or asks for the approval of looser ones.
func (f *fiefChanges) ChangeRules(ctx context.Context, session, fief string, seen int, to *views.FiefRules) (views.FiefChanged, error) {
	id, by := fiefs.ID(fief), fiefsapp.OwnerSessionID(session)
	r, err := f.trading.fiefs.Get(ctx, id)
	if err != nil {
		return views.FiefChanged{}, changeRefused(err)
	}
	rules, err := rulesAsked(to, r.Fief.Budget.Lease().Currency())
	if err != nil {
		return views.FiefChanged{}, changeRefused(err)
	}
	change := &fiefs.RuleChange{Seen: seen, To: rules}
	return f.orAsk(&r, func() (executionapp.Outcome, error) {
		return executionapp.Outcome{}, f.trading.fiefs.TightenRules(ctx, id, change, by)
	}, func() (fiefsapp.RequestID, error) {
		return f.asking.AskRuleChange(ctx, by, id, change)
	})
}

// ChangeSettings tightens the settings seen, or asks for the approval of looser ones, whole. The ones
// the fief has change nothing.
func (f *fiefChanges) ChangeSettings(ctx context.Context, session, fief string, seen, to *views.FiefSettings) (views.FiefChanged, error) {
	id, by := fiefs.ID(fief), fiefsapp.OwnerSessionID(session)
	r, err := f.trading.fiefs.Get(ctx, id)
	if err != nil {
		return views.FiefChanged{}, changeRefused(err)
	}
	next, was := settingsOf(to), r.Fief.Settings()
	if was.Same(next) {
		return views.FiefChanged{}, nil
	}
	return f.orAsk(&r, func() (executionapp.Outcome, error) {
		out, _, tightened := f.trading.ledger.TightenSettings(ctx, id, settingsOf(seen), next, by)
		return out, tightened //nolint:wrapcheck // orAsk maps it
	}, func() (fiefsapp.RequestID, error) {
		return f.asking.AskSettingsChange(ctx, by, id, next)
	})
}

// AskReapproval asks for the approval that lets a suspended fief go on, and to restore it, for a
// top-up of just what losses and fees took from its lease. What its exit-fee reserves lack is
// restored whatever the owner chose, since the fief can't go on without it: their approval says so.
func (f *fiefChanges) AskReapproval(ctx context.Context, session, fief string, on *views.FiefReapproval) (string, error) {
	id := fiefs.ID(fief)
	terms := &fiefsapp.ReapprovalTerms{Mode: fiefs.Mode(on.Mode), DrawdownLimit: on.DrawdownLimit}
	r, err := f.trading.fiefs.Get(ctx, id)
	if err != nil {
		return "", changeRefused(err)
	}
	terms.Restore = len(r.Fief.Budget.ExitShortfalls()) > 0
	if lost := r.Fief.Budget.Usage().Shortfall; on.Restore && lost.Sign() > 0 {
		terms.TopUp, terms.Restore = lost, true
	}
	request, err := f.asking.AskReapproval(ctx, fiefsapp.OwnerSessionID(session), id, terms)
	return string(request), changeRefused(err)
}

// BeginRevocation asks for the owner's signature of revoking the fief.
func (f *fiefChanges) BeginRevocation(ctx context.Context, by fiefchange.Caller, fief string) (fiefchange.Ceremony, error) {
	r, err := f.trading.fiefs.Get(ctx, fiefs.ID(fief))
	if err != nil {
		return fiefchange.Ceremony{}, changeRefused(err)
	}
	if r.Fief.State != fiefs.StateActive && r.Fief.State != fiefs.StateSuspended {
		return fiefchange.Ceremony{}, changeRefused(&fiefs.TransitionError{From: r.Fief.State, Event: fiefs.EventRevoke})
	}
	got, err := f.signer.BeginRevocation(ctx, by.Origin, by.SessionToken, fief)
	if err != nil {
		return fiefchange.Ceremony{}, changeRefused(err)
	}
	return fiefchange.Ceremony{ID: got.CeremonyID, Options: got.Options, ExpiresAt: got.ExpiresAt}, nil
}

// revokeWithin is how long revoking a fief and cancelling its orders may take before the owner is
// answered. The gateway goes on with the cancels of a fief that is revoked by then, and nobody can say
// of another whether it is.
const revokeWithin = 20 * time.Second

// Revoke verifies the owner's signature and revokes the fief it is of, in one call. Once the fief
// is revoked the call has worked, whatever became of its orders: the gateway goes on with those.
func (f *fiefChanges) Revoke(ctx context.Context, by fiefchange.Caller, ceremony string, credential []byte) (string, error) {
	vctx, cancel := context.WithTimeout(ctx, verifyWithin)
	signed, err := f.signer.FinishRevocation(vctx, by.Origin, by.SessionToken, ceremony, credential)
	cancel()
	if err != nil {
		return "", changeRefused(err)
	}
	rctx, cancel := context.WithTimeout(ctx, revokeWithin)
	defer cancel()
	out, err := f.trading.gateway.Revoke(rctx, signedRevocationOf(&signed))
	if out.Fief != fiefs.StateRevoked {
		return "", changeRefused(err)
	}
	if err != nil {
		f.log.LogAttrs(ctx, slog.LevelError, "a fief is revoked, and the cancels of its orders are tried again",
			slog.String("error", kernel.LogSafe(err, executionapp.ErrUnavailable, context.DeadlineExceeded)))
	}
	return signed.Order.Fief, nil
}

// WakeSettings returns what wakes the fief's agent.
func (f *fiefChanges) WakeSettings(ctx context.Context, fief string) (views.FiefWakeSettings, error) {
	got, err := f.trading.wakes.Settings(ctx, fiefs.ID(fief))
	if err != nil {
		return views.FiefWakeSettings{}, wakeRefused(err)
	}
	return views.FiefWakeSettings{
		Schedule: scheduleView(got.Schedule), OwnerSet: got.OwnerSet, Default: scheduleView(got.Default),
		EventWakes: got.EventWakes, DefaultEventWakes: orchestration.DefaultEventWakes,
		PriceMovePercent: got.PriceMove, SuggestedPriceMovePercent: orchestration.SuggestedPriceMovePercent,
	}, nil
}

// SetWakeSettings sets what on has of the fief's wake settings.
func (f *fiefChanges) SetWakeSettings(ctx context.Context, session, fief string, on *views.FiefWakeChange) error {
	change := orchestrationapp.SettingsChange{EventWakes: on.EventWakes}
	if s := on.Schedule; s != nil {
		change.Schedule = &orchestration.Schedule{Cadence: orchestration.Cadence(s.Cadence), Weekday: s.Weekday}
	}
	if p := on.PriceMove; p != nil {
		change.PriceMove = &orchestrationapp.PriceMoveSetting{Percent: p.Percent}
	}
	return wakeRefused(f.trading.wakes.SetSettings(ctx, fiefsapp.OwnerSessionID(session), fiefs.ID(fief), change))
}

func scheduleView(s orchestration.Schedule) views.FiefWakeSchedule {
	return views.FiefWakeSchedule{Cadence: string(s.Cadence), Weekday: s.Weekday}
}

// wakeRefused is changeRefused for an error of orchestration's.
func wakeRefused(err error) error {
	for _, r := range []struct {
		of, is error
		says   kernel.PublicText
	}{
		{orchestration.ErrInvalidSchedule, fiefchange.ErrInvalid, "Pick a weekly schedule with its day, or every trading day. Nothing was changed."},
		{orchestration.ErrInvalidCap, fiefchange.ErrInvalid, "The cap on event wakes is zero or more, so nothing was changed. Enter a number such as 3."},
		{orchestration.ErrInvalidPriceMove, fiefchange.ErrInvalid, kernel.PublicTextOf(orchestration.ErrInvalidPriceMove)},
		{orchestrationapp.ErrNoCalendar, fiefchange.ErrNoCalendar, kernel.PublicTextOf(fiefchange.ErrNoCalendar)},
	} {
		if errors.Is(err, r.of) {
			return fmt.Errorf("%w: %w", r.is, kernel.Refuse(err, r.says))
		}
	}
	return changeRefused(err)
}

// Close closes a fief that holds nothing and has no order open.
func (f *fiefChanges) Close(ctx context.Context, session, fief string) error {
	err := f.asking.Close(ctx, fiefsapp.OwnerSessionID(session), fiefs.ID(fief))
	if errors.Is(err, fiefs.ErrNotSettled) {
		return fmt.Errorf("%w: %w", fiefchange.ErrNotEmpty, err)
	}
	return changeRefused(err)
}

// orAsk makes a change of the fief of was that gives the agent less, or asks for the approval when it
// would give it more. A suspended fief gets more only by being approved again (D-270).
func (f *fiefChanges) orAsk(was *fiefsapp.Record, less func() (executionapp.Outcome, error), ask func() (fiefsapp.RequestID, error)) (views.FiefChanged, error) {
	out, err := less()
	suspended := was.Fief.State == fiefs.StateSuspended
	switch {
	case err == nil:
		return views.FiefChanged{EndedOrders: len(out.Released), Suspended: !suspended && out.Fief == fiefs.StateSuspended}, nil
	case suspended && (errors.Is(err, fiefs.ErrApprovalNeeded) || errors.Is(err, fiefs.ErrNotActive)):
		return views.FiefChanged{}, fmt.Errorf("%w: %w", fiefchange.ErrLooserWhileSuspended, err)
	case !errors.Is(err, fiefs.ErrApprovalNeeded):
		return views.FiefChanged{}, changeRefused(err)
	}
	request, err := ask()
	return views.FiefChanged{Approval: string(request)}, changeRefused(err)
}

// terms returns the owner's terms for the fief on the thesis, whose lease is in c.
func (f *fiefChanges) terms(ctx context.Context, about string, c kernel.Currency, on *views.FiefConditions) (*fiefsapp.FiefTerms, error) {
	rules, err := rulesAsked(&on.Rules, c)
	if err != nil {
		return nil, changeRefused(err)
	}
	version, err := f.theses.LatestVersion(ctx, about)
	if err != nil {
		return nil, changeRefused(err)
	}
	set := settingsOf(&on.Settings)
	return &fiefsapp.FiefTerms{
		ThesisVersion: version, Account: on.Account, Mode: fiefs.Mode(on.Mode),
		Gains: set.Gains, Ceiling: set.Ceiling, DrawdownLimit: set.DrawdownLimit, Rules: rules,
	}, nil
}

// signedRevocationOf returns the revocation identity verified, for the contexts that carry it out.
func signedRevocationOf(s *identityapp.SignedRevocation) *fiefsapp.SignedRevocation {
	return &fiefsapp.SignedRevocation{Fief: fiefs.ID(s.Order.Fief), Signature: ownerSignature(s.Order.Session, s.Order.ExpiresAt, &s.Signature)}
}

// settingsOf returns s as the fiefs context has it.
func settingsOf(s *views.FiefSettings) *fiefs.Settings {
	return &fiefs.Settings{Gains: fiefs.Gains(s.Gains), Ceiling: s.Ceiling, DrawdownLimit: s.DrawdownLimit}
}

// rulesAsked returns r as a rule set of a fief whose lease is in c, or fails with
// fiefs.ErrInvalidRuleSet.
func rulesAsked(r *views.FiefRules, c kernel.Currency) (fiefs.RuleSet, error) {
	spec := &fiefs.RuleSpec{
		Instruments: r.Instruments, MaxNotional: r.LargestBuy, Expires: r.Expires, BandPercent: r.BandPercent,
		MaxIntents: r.MaxOrders, Window: r.Window, MinTurnover: r.MinTurnover,
	}
	if r.MayBuy {
		spec.Sides = append(spec.Sides, fiefs.SideBuy)
	}
	if r.MaySell {
		spec.Sides = append(spec.Sides, fiefs.SideSell)
	}
	return fiefs.NewRuleSet(spec, c) //nolint:wrapcheck // it names the parameter
}

// rulesView returns r as the views have it.
func rulesView(r *fiefs.RuleSet) *views.FiefRules {
	spec := r.Spec()
	out := &views.FiefRules{
		Instruments: spec.Instruments, LargestBuy: spec.MaxNotional, BandPercent: spec.BandPercent,
		MaxOrders: spec.MaxIntents, Window: spec.Window, MinTurnover: spec.MinTurnover, Expires: spec.Expires,
	}
	for _, side := range spec.Sides {
		out.MayBuy = out.MayBuy || side == fiefs.SideBuy
		out.MaySell = out.MaySell || side == fiefs.SideSell
	}
	return out
}

// changeRefused maps an error of the fiefs', execution's or identity's to one of the use cases',
// nil for none. One it doesn't know stays as it is, which is a failure and no refusal.
func changeRefused(err error) error {
	if err == nil {
		return nil
	}
	for _, r := range []struct{ of, is error }{
		{identityapp.ErrInvalidSession, fiefchange.ErrNoSession},
		{identityapp.ErrForbidden, fiefchange.ErrNotOwner},
		{identityapp.ErrNoPasskeyHere, fiefchange.ErrNoPasskey},
		{identityapp.ErrRevocationNotSigned, fiefchange.ErrNotSigned},
		{fiefsapp.ErrRevocationUnsigned, fiefchange.ErrNotSigned},
		{identityapp.ErrCeremony, fiefchange.ErrCeremonyOver},
		{identityapp.ErrInvalidRequest, fiefchange.ErrUnknownFief},
		// The first is one of the second.
		{identityapp.ErrAskedTooOften, fiefchange.ErrAskedTooOften},
		{identityapp.ErrTooManyApprovals, fiefchange.ErrTooManyWait},
		{fiefsapp.ErrUnknownFief, fiefchange.ErrUnknownFief},
		{fiefsapp.ErrFiefExists, fiefchange.ErrExists},
		{fiefs.ErrInvalidRuleSet, fiefchange.ErrInvalid},
		{fiefs.ErrInvalidLease, fiefchange.ErrInvalid},
		{fiefsapp.ErrInvalidProposal, fiefchange.ErrInvalid},
		{thesis.ErrNotFound, fiefchange.ErrInvalid},
	} {
		if errors.Is(err, r.of) {
			return fmt.Errorf("%w: %w", r.is, err)
		}
	}
	if errors.Is(err, execution.ErrIntentWaits) {
		err = fmt.Errorf("%w: %w", fiefsapp.ErrIntentsWait, err)
	}
	if by, ok := fiefsapp.RefusalOf(err); ok {
		return fmt.Errorf("%w: %w", &fiefchange.RefusedError{Rule: by.Rule, Later: by.Reason}, err)
	}
	var other *kernel.CurrencyMismatchError
	if errors.Is(err, fiefs.ErrInvalidFief) || errors.As(err, &other) {
		return fmt.Errorf("%w: %w", fiefchange.ErrInvalid, err)
	}
	return err
}
