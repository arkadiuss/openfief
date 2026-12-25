package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// RuleLease names the lease in the decision that rejects an intent the rules
// allow and the lease can't reserve (D-249).
const RuleLease execution.RuleID = "lease.reservation"

// maxDigits is the longest number, as text, an intent may carry. Its products
// stay well within what the store reads back (kernel.MaxDecimalBytes), so an
// agent can't make its own fief unreadable, which would keep it from being
// killed.
const maxDigits = 40

// Submission is an intent as an agent sends it: the request, and the fee it
// expects its order to be charged, which only ever raises what is reserved.
type Submission struct {
	Request execution.Request
	MaxFee  kernel.Money
	// ExpiresAt is when the intent is too late to be routed, zero for never.
	ExpiresAt time.Time
}

// Submit takes an agent's intent: the fief's rules decide on it, and if they
// allow it, the lease reserves it, in one transaction with the intent's row and
// the decision (D-241, D-242). It returns the intent as it is then: reserved in
// autotrade mode, awaiting the owner in approve_each and manual, or rejected,
// with the rule that said so in its Decision.
//
// An intent that can't be judged is an error and leaves no trace: one that is
// malformed or whose ID is taken, one for an instrument by a symbol that isn't its own
// (execution.Request.CheckInstrument), one of a fief that isn't active or is in
// draft_only mode, or one whose rules, market data or fees can't be read, or whose
// account wasn't reconciled lately, or while the audit log can take no entry, with
// ErrUnavailable (D-248), as is one whose rules changed or whose market data grew old
// before it was stored. In draft_only mode the answer is fiefs.ErrDraftOnly also while one
// of these is unavailable, since waiting for it wouldn't help. While a kill stands over the fief every intent fails with
// fiefsapp.ErrKilled.
//
// The reservation is tried without the fief's lock first: the intent is judged
// on the fief as it was read, and the update that reserves takes effect only if
// the fief is still that one and has the room (Fiefs.Reserve). When it isn't,
// and for anything but an allow, the intent is judged again under the lock,
// whose answer stands.
func (l *BudgetLedger) Submit(ctx context.Context, s *Submission) (execution.Intent, error) {
	err := s.check()
	if err != nil {
		return execution.Intent{}, fmt.Errorf("submitting an intent: %w", err)
	}
	j, err := l.judge(ctx, s)
	if err != nil {
		err = l.lasting(ctx, s.Request.Fief, err)
		return execution.Intent{}, fmt.Errorf("submitting an intent: %w", err)
	}
	var out execution.Intent
	err = l.fiefs.InTx(ctx, func(ctx context.Context) error {
		kills, bad := l.fiefs.KillsOver(ctx, s.Request.Fief)
		if bad != nil {
			return fmt.Errorf("reading the kills: %w", bad)
		}
		if killed := kills.Check(); killed != nil {
			return killed //nolint:wrapcheck // wrapped below
		}
		r, bad := l.tryReserve(ctx, j)
		if bad == nil && r == nil {
			r, bad = l.submitLocked(ctx, j)
		}
		if errors.Is(bad, fiefs.ErrReservationExists) {
			// Its reservation has its ID, so another intent had it first.
			return fmt.Errorf("%w: %w", ErrIntentExists, bad)
		}
		if bad != nil {
			return bad
		}
		out = r.intent
		return nil
	})
	if err != nil {
		return execution.Intent{}, fmt.Errorf("submitting an intent: %w", err)
	}
	return out, nil
}

// check refuses an intent whose ID or symbol no agent may choose
// (execution.Request.CheckSent), whose numbers are too long, or whose fee is none in the
// currency of its limit price.
func (s *Submission) check() error {
	if err := s.Request.CheckSent(); err != nil {
		return err //nolint:wrapcheck // the caller says what failed
	}
	for _, d := range []kernel.Decimal{s.Request.Quantity.Decimal(), s.Request.Limit.Amount(), s.MaxFee.Amount()} {
		if len(d.String()) > maxDigits {
			return fmt.Errorf("%w: a number of more than %d digits", execution.ErrInvalidIntent, maxDigits)
		}
	}
	if s.MaxFee.Sign() < 0 || !s.MaxFee.Currency().Equal(s.Request.Limit.Currency()) {
		return fmt.Errorf("%w: a fee below zero or in another currency than the limit price", execution.ErrInvalidIntent)
	}
	return nil
}

// maxDataAge is how old the market data may be when it is used: it is read before
// the transaction, which may wait for the fief.
const maxDataAge = 10 * time.Second

// rulebook is what the rules check an intent for an instrument with, read before
// the transaction, at the time at.
type rulebook struct {
	at     time.Time
	policy execution.Policy
	window time.Duration
	in     ledger.Instrument
	market Market
}

// rulebook reads the fief's rules and the instrument's market data, or fails with
// ErrUnavailable, also while the fief's reconciliation is stale or the audit log can
// take no entry.
func (l *BudgetLedger) rulebook(ctx context.Context, fief fiefs.ID, in ledger.Instrument) (*rulebook, error) {
	at, err := l.now(ctx)
	if err != nil {
		return nil, err
	}
	if err = l.sources.Reconciled(ctx, fief); err != nil {
		return nil, fmt.Errorf("%w: the reconciliation: %w", ErrUnavailable, err)
	}
	if err = l.sources.AuditLog(ctx); err != nil {
		return nil, fmt.Errorf("%w: the audit log: %w", ErrUnavailable, err)
	}
	set, err := l.sources.Policy(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("%w: reading the rules: %w", ErrUnavailable, err)
	}
	policy, err := execution.NewPolicy(set.Version, set.Params)
	if err != nil {
		return nil, fmt.Errorf("%w: reading the rules: %w", ErrUnavailable, err)
	}
	window, err := time.ParseDuration(set.Params[execution.RuleRateLimit][execution.ParamWindow])
	if err != nil {
		return nil, fmt.Errorf("%w: reading the rate limit: %w", ErrUnavailable, err)
	}
	market, err := l.sources.Market(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("%w: reading the market data: %w", ErrUnavailable, err)
	}
	return &rulebook{at: at, policy: policy, window: window, in: in, market: market}, nil
}

// stillHolds fails with ErrUnavailable when the fief's rules aren't those of b any
// more, or its market data is too old at the time at. A change of the rules
// that commits after this is asked comes after the decision.
func (l *BudgetLedger) stillHolds(ctx context.Context, b *rulebook, fief fiefs.ID, at time.Time) error {
	version, err := l.sources.PolicyVersion(ctx, fief)
	switch {
	case err != nil:
		return fmt.Errorf("%w: reading the version of the rules: %w", ErrUnavailable, err)
	case version != b.policy.Version:
		return fmt.Errorf("%w: the rules changed meanwhile", ErrUnavailable)
	case at.Sub(b.at) > maxDataAge:
		return fmt.Errorf("%w: the market data is too old by now", ErrUnavailable)
	}
	return nil
}

// state returns what the rules read of the fief rec at the time at.
func (l *BudgetLedger) state(ctx context.Context, b *rulebook, rec *fiefsapp.Record, at time.Time) (*execution.RuleState, error) {
	submitted, err := l.store.SubmittedSince(ctx, rec.Fief.ID, at.Add(-b.window))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errStore, err)
	}
	s := &execution.RuleState{
		Fief: &rec.Fief, Now: at, Activity: &execution.Activity{Submitted: submitted},
		Quotes: map[ledger.Instrument]fiefs.Quote{}, Turnovers: map[ledger.Instrument]execution.Turnover{},
	}
	if b.market.Quote != nil {
		s.Quotes[b.in] = *b.market.Quote
	}
	if b.market.Turnover != nil {
		s.Turnovers[b.in] = *b.market.Turnover
	}
	return s, nil
}

// judge is what an intent submitted is judged with.
type judge struct {
	*rulebook

	submission *Submission
	fees       fiefs.FeeSchedule
	// symbols are those OpenFief knows for the instrument's ISIN.
	symbols []string
}

// judge reads what the intent of s is checked against.
func (l *BudgetLedger) judge(ctx context.Context, s *Submission) (*judge, error) {
	book, err := l.rulebook(ctx, s.Request.Fief, s.Request.Instrument)
	if err != nil {
		return nil, err
	}
	fees, err := l.sources.Fees(ctx, s.Request.Fief)
	if err != nil {
		return nil, fmt.Errorf("%w: reading the fees: %w", ErrUnavailable, err)
	}
	symbols, err := l.sources.Symbols(ctx, s.Request.Instrument.ISIN)
	if err != nil {
		return nil, fmt.Errorf("%w: reading the instrument's symbols: %w", ErrUnavailable, err)
	}
	return &judge{rulebook: book, submission: s, fees: fees, symbols: symbols}, nil
}

// lasting returns fiefs.ErrDraftOnly in place of why the fief's intent can't be judged now
// when the fief takes none anyway, and otherwise why.
func (l *BudgetLedger) lasting(ctx context.Context, fief fiefs.ID, why error) error {
	if rec, err := l.fiefs.Read(ctx, fief); err == nil && rec.Fief.Mode == fiefs.ModeDraftOnly {
		return fiefs.ErrDraftOnly
	}
	return why
}

// ruling is a judged intent, and the fief with its reservation, or as it was
// when the intent is rejected.
type ruling struct {
	intent execution.Intent
	fief   fiefs.Fief
	at     time.Time
}

// tryReserve judges the intent on the fief as it is, without holding it, and
// reserves it if it is allowed and the fief hasn't changed by then. Otherwise
// it returns nil: nothing is stored and the lock decides.
func (l *BudgetLedger) tryReserve(ctx context.Context, j *judge) (*ruling, error) {
	rec, err := l.fiefs.Read(ctx, j.submission.Request.Fief)
	if err != nil {
		return nil, fmt.Errorf("reading the fief: %w", err)
	}
	r, err := l.rule(ctx, j, &rec)
	if errors.Is(err, errStore) {
		return nil, err
	}
	if err != nil || r.intent.State == execution.StateRejected {
		return nil, nil //nolint:nilerr,nilnil // the lock's answer stands, a refusal's too
	}
	done, err := l.reserve(ctx, j, &rec, &r)
	if err != nil || !done {
		return nil, err
	}
	return &r, nil
}

// submitLocked judges the intent on the locked fief and stores the ruling.
func (l *BudgetLedger) submitLocked(ctx context.Context, j *judge) (*ruling, error) {
	rec, err := l.fiefs.Lock(ctx, j.submission.Request.Fief)
	if err != nil {
		return nil, fmt.Errorf("locking the fief: %w", err)
	}
	r, err := l.rule(ctx, j, &rec)
	if err != nil {
		return nil, err
	}
	if r.intent.State == execution.StateRejected {
		// A new version of the fief, though nothing of it changed: the rate limit
		// counts rejected intents too, so one judged meanwhile is judged again.
		if err = l.fiefs.Save(ctx, &fiefsapp.Change{Was: &rec, Next: r.fief, Lots: rec.Lots, At: r.at}); err != nil {
			return nil, fmt.Errorf("storing the fief: %w", err)
		}
		return &r, l.insert(ctx, j, &r)
	}
	done, err := l.reserve(ctx, j, &rec, &r)
	if err == nil && !done {
		err = fiefsapp.ErrStale
	}
	return &r, err
}

// reserve stores an allowed intent with its reservation, if the fief is still
// rec and has the room.
func (l *BudgetLedger) reserve(ctx context.Context, j *judge, rec *fiefsapp.Record, r *ruling) (bool, error) {
	c := &fiefsapp.Change{Was: rec, Next: r.fief, Lots: rec.Lots, At: r.at}
	done, err := l.fiefs.Reserve(ctx, c, r.intent.Decision.Reservation)
	if err != nil || !done {
		return false, err //nolint:wrapcheck // the store says what failed
	}
	return true, l.insert(ctx, j, r)
}

// insert stores the ruling's intent and its event, once the fief is held, if what
// it was judged with still holds.
func (l *BudgetLedger) insert(ctx context.Context, j *judge, r *ruling) error {
	at, err := l.now(ctx)
	if err != nil {
		return err
	}
	if err := l.stillHolds(ctx, j.rulebook, r.intent.Fief, at); err != nil {
		return err
	}
	n := &NewIntent{Intent: r.intent, ExpiresAt: j.submission.ExpiresAt, MaxFee: j.submission.MaxFee}
	if err := l.store.Insert(ctx, n, r.at); err != nil {
		return fmt.Errorf("storing the intent: %w", err)
	}
	e := (&Placed{Intent: r.intent}).event("")
	e.Fief, e.At, e.By = r.intent.Fief, r.at, fiefsapp.PartyAgent
	judged(&e, &r.intent.Decision)
	return l.publish(ctx, []fiefsapp.Event{e})
}

// errStore marks a failure of the store while an intent is judged, which the
// lock would not change.
var errStore = errors.New("reading what the intent is judged on")

// rule judges the intent on the fief rec.
func (l *BudgetLedger) rule(ctx context.Context, j *judge, rec *fiefsapp.Record) (ruling, error) {
	at, err := l.now(ctx)
	if err != nil {
		return ruling{}, fmt.Errorf("%w: %w", errStore, err)
	}
	if e := j.submission.ExpiresAt; !e.IsZero() && !at.Before(e) {
		return ruling{}, fmt.Errorf("%w: it has expired", execution.ErrInvalidIntent)
	}
	state, err := l.state(ctx, j.rulebook, rec, at)
	if err != nil {
		return ruling{}, err
	}
	r, err := j.rule(state)
	r.at = at
	return r, err
}

// rule judges the intent in state: rejected by a rule or by the lease, or
// reserved and, unless the fief trades on its own, awaiting the owner. An error
// is an intent that can't be judged.
func (j *judge) rule(state *execution.RuleState) (ruling, error) {
	i, err := execution.Submit(&j.submission.Request, state.Fief)
	if err != nil {
		return ruling{}, fmt.Errorf("the intent: %w", err)
	}
	if err = j.submission.Request.CheckInstrument(j.symbols, state.Fief); err != nil {
		return ruling{}, fmt.Errorf("the intent: %w", err)
	}
	d, err := j.policy.Evaluate(&i, state)
	if err != nil {
		return ruling{}, fmt.Errorf("evaluating the rules: %w", err)
	}
	if d.Outcome != execution.OutcomeAllow {
		return reject(&i, state.Fief, &d)
	}
	return j.fund(&i, state.Fief, &d)
}

// fund reserves the intent i, which the rules allowed with d, in the fief f, or
// rejects it when the lease has no room or no units for it.
func (j *judge) fund(i *execution.Intent, f *fiefs.Fief, d *execution.PolicyDecision) (ruling, error) {
	next, err := j.hold(i, f)
	if errors.Is(err, fiefs.ErrNotAvailable) || errors.Is(err, fiefs.ErrUnitsNotAvailable) {
		deny, bad := execution.NewPolicyDecision(execution.OutcomeDeny, j.policy.Version, RuleLease)
		if bad != nil {
			return ruling{}, fmt.Errorf("denying the intent: %w", bad)
		}
		deny.BandQuote = d.BandQuote
		return reject(i, f, &deny)
	}
	if err != nil {
		return ruling{}, fmt.Errorf("reserving: %w", err)
	}
	allow, err := d.WithReservation(reservationOf(i))
	if err != nil {
		return ruling{}, fmt.Errorf("the decision: %w", err)
	}
	held, err := i.Reserve(&allow, &next)
	if err != nil {
		return ruling{}, fmt.Errorf("the intent: %w", err)
	}
	if next.Mode == fiefs.ModeApproveEach || next.Mode == fiefs.ModeManual {
		if held, err = held.AwaitApproval(&next); err != nil {
			return ruling{}, fmt.Errorf("the intent: %w", err)
		}
	}
	return ruling{intent: held, fief: next}, nil
}

// reject returns the ruling that d denies i.
func reject(i *execution.Intent, f *fiefs.Fief, d *execution.PolicyDecision) (ruling, error) {
	next, err := i.Reject(d)
	if err != nil {
		return ruling{}, fmt.Errorf("rejecting the intent: %w", err)
	}
	return ruling{intent: next, fief: *f}, nil
}

// reservationOf names the reservation of an intent, by the intent.
func reservationOf(i *execution.Intent) fiefs.ReservationID { return fiefs.ReservationID(i.ID) }

// hold returns the fief with the intent's reservation.
func (j *judge) hold(i *execution.Intent, f *fiefs.Fief) (fiefs.Fief, error) {
	var (
		next fiefs.Fief
		err  error
	)
	if i.Side == execution.SideBuy {
		var r fiefs.BuyReservation
		if r, err = i.ToReserve(j.submission.MaxFee); err == nil {
			next, err = f.Reserve(reservationOf(i), &r, j.fees)
		}
	} else {
		var r fiefs.SaleReservation
		if r, err = i.ToReserveSale(j.submission.MaxFee); err == nil {
			next, err = f.ReserveSale(reservationOf(i), &r, j.fees)
		}
	}
	if err != nil {
		return fiefs.Fief{}, fmt.Errorf("holding the intent's part of the lease: %w", err)
	}
	return next, nil
}
