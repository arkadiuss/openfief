package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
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
//
// FromAgent makes one, and nothing else in the core does.
type Submission struct {
	Request execution.Request
	// Install is the UID of the install of the agent that sends it: another one is another
	// agent, whose orders don't go out (D-307).
	Install string
	// Wake is the number of the wake the agent sends it in, 0 for none, so that the reason of an
	// order is the review of that wake (D-298). The same intent sent again keeps the first one.
	Wake   int64
	MaxFee kernel.Money
	// ExpiresAt is when the intent is too late to be routed, or to be sent once it is. Zero
	// is the close of the trading session it is meant for. The expiry of the fief's scope is a rule's (execution.RuleScopeExpiry), which
	// is checked when the intent is sent and when it is routed, and not after that.
	ExpiresAt time.Time
}

// FromAgent returns the submission of an intent that the install of the fief's agent sends as r,
// whose ID is the agent's own. The intent gets the one execution.NewIntentID makes of it.
func FromAgent(install string, r *execution.Request, maxFee kernel.Money, expiresAt time.Time) (*Submission, error) {
	id, err := execution.NewIntentID(r.Fief, install, string(r.ID))
	if err != nil {
		return nil, fmt.Errorf("an agent's intent: %w", err)
	}
	sent := *r
	sent.ID = id
	return &Submission{Request: sent, Install: install, MaxFee: maxFee, ExpiresAt: expiresAt}, nil
}

// Submit takes an agent's intent: the fief's rules decide on it, and if they
// allow it, the lease reserves it, in one transaction with the intent's row and
// the decision (D-241, D-242). It returns the intent as it is then: reserved in
// autotrade mode, awaiting the owner in approve_each and manual, or rejected,
// with the rule that said so in its Decision.
//
// The rules that need no market data come first (execution.Policy.BeforeMarket): an
// intent they deny is rejected by them alone, and the market-data provider isn't asked.
//
// An agent that keeps sending over its rate limit is stopped before it takes the fief's
// lock, with ErrRateLimited, and leaves nothing (Attempts.Attempt). An intent sent again
// under an ID that is taken still fails with ErrIntentExists then, as it does in a fief that
// takes no intent any more: the answer to one that was lost has to say that it was kept.
//
// An intent that can't be judged is an error and leaves nothing but the attempt, which
// the rate limit counts from then on, unless the rules can't be read: one that is
// malformed or whose ID is taken, one for an instrument by a symbol that the market data
// doesn't have (execution.Request.CheckInstrument), one of a fief that isn't active or is in
// draft_only mode, one from another install of the agent than the fief's (fiefsapp.ErrAgentReplaced)
// or from a version that may only draft, which is told fiefs.ErrDraftOnly too (D-256), or one whose rules, market data or fees can't be read, or whose
// account wasn't reconciled lately, or while the audit log can take no entry, with
// ErrUnavailable (D-248), as is one whose rules changed or whose market data grew old
// before it was stored. In draft_only mode the answer is fiefs.ErrDraftOnly also while one
// of these is unavailable, since waiting for it wouldn't help. While a kill stands over the fief every intent fails with
// fiefsapp.ErrKilled, and while agents are off, or nobody can tell, with fiefsapp.ErrAgentsOff
// (D-212). One that names a version of the thesis that the fief never followed fails with
// execution.ErrThesisVersion.
//
// The reservation is tried without the fief's lock first: the intent is judged
// on the fief as it was read, and the update that reserves takes effect only if
// the fief is still that one and has the room (Fiefs.Reserve). When it isn't,
// and for anything but an allow, the intent is judged again under the lock,
// whose answer stands.
func (l *BudgetLedger) Submit(ctx context.Context, s *Submission) (execution.Intent, error) {
	j := &judge{submission: s}
	out, err := l.submit(ctx, j)
	if err != nil {
		return execution.Intent{}, fmt.Errorf("submitting an intent: %w", errors.Join(err, l.giveBack(ctx, j)))
	}
	return out, nil
}

// submit judges the intent of j and stores it with the decision. One whose ID is taken fails with
// ErrIntentExists, whatever the fief would say to a new one.
func (l *BudgetLedger) submit(ctx context.Context, j *judge) (execution.Intent, error) {
	if err := j.submission.check(); err != nil {
		return execution.Intent{}, err
	}
	out, err := l.decide(ctx, j)
	if err != nil {
		return execution.Intent{}, l.unlessTaken(ctx, &j.submission.Request, err)
	}
	return out, nil
}

// unlessTaken returns why, which refused the intent r, or ErrIntentExists when the fief has an
// intent of its ID: that one was taken before, and why is about a new one alone, such as a kill
// since. An agent told why would think that nothing is kept (ForAgent). It fails with
// ErrUnavailable while nobody can tell. The other errors promise nothing, so they stay.
func (l *BudgetLedger) unlessTaken(ctx context.Context, r *execution.Request, why error) error {
	switch agentCode(why) { //nolint:exhaustive // the codes that say nothing is kept
	case AgentKilled, AgentDraftOnly, AgentNotActive, AgentInvalid:
	default:
		return why
	}
	fief, err := l.store.Fief(ctx, r.ID)
	switch {
	case errors.Is(err, ErrUnknownIntent):
		return why
	case err != nil:
		return fmt.Errorf("%w: looking for the intent's ID: %w", ErrUnavailable, err)
	case fief != r.Fief:
		return why
	}
	return ErrIntentExists
}

// decide is submit for an intent that is well-formed.
func (l *BudgetLedger) decide(ctx context.Context, j *judge) (execution.Intent, error) {
	if err := l.prepare(ctx, j); err != nil {
		return execution.Intent{}, err
	}
	var out execution.Intent
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		if bad := l.holdAttempt(ctx, j); bad != nil {
			return bad
		}
		if bad := l.stopped(ctx, j.submission.Request.Fief); bad != nil {
			return bad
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
	return out, err //nolint:wrapcheck // Submit wraps it
}

// stopped fails while a kill stands over the fief or agents are off. It is asked in the transaction
// that stores the intent, so that none is stored once the owner has stopped its agent.
func (l *BudgetLedger) stopped(ctx context.Context, fief fiefs.ID) error {
	kills, err := l.fiefs.KillsOver(ctx, fief)
	if err != nil {
		return fmt.Errorf("reading the kills: %w", err)
	}
	if killed := kills.Check(); killed != nil {
		return killed //nolint:wrapcheck // Submit wraps it
	}
	return l.money.AgentsOn(ctx) //nolint:wrapcheck // Submit wraps it
}

// holdAttempt keeps j's attempt, if it is over the limit, from being given back before the
// transaction that ctx carries has ended.
func (l *BudgetLedger) holdAttempt(ctx context.Context, j *judge) error {
	if !j.over {
		return nil
	}
	if err := l.store.Hold(ctx, j.attempt); err != nil {
		return fmt.Errorf("%w: holding the attempt: %w", ErrUnavailable, err)
	}
	return nil
}

// giveBackWithin is how long an attempt's place may take to be given back.
const giveBackWithin = 5 * time.Second

// giveBack gives back the place that j's attempt has among those over the limit, since no
// intent came of it (Attempts.GiveBack), also when whoever sent it is gone. If it can't be
// known in time whether one did, the attempt stays and counts.
func (l *BudgetLedger) giveBack(ctx context.Context, j *judge) error {
	if !j.over {
		return nil
	}
	ctx, done := context.WithTimeout(context.WithoutCancel(ctx), giveBackWithin)
	defer done()
	if err := l.store.GiveBack(ctx, j.attempt); err != nil {
		return fmt.Errorf("giving back the attempt: %w", err)
	}
	return nil
}

// check refuses an intent whose ID or symbol no agent may choose
// (execution.Request.CheckSent), that no install of an agent sent, whose numbers are too long, or whose fee is none in the
// currency of its limit price.
func (s *Submission) check() error {
	if err := s.Request.CheckSent(); err != nil {
		return err //nolint:wrapcheck // the caller says what failed
	}
	if s.Install == "" {
		return fmt.Errorf("%w: nobody knows which install of the agent sent it", execution.ErrInvalidIntent)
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
	// most is how many intents the agent may send in window.
	most   int
	window time.Duration
	in     ledger.Instrument
	// market is what the market data has, once it was asked for.
	market Market
	asked  bool
	// activity is what the agent sent before the intent, empty for one about to be routed,
	// whose rate limit isn't judged again.
	activity execution.Activity
}

// rulebook reads the fief's rules (readRules), or fails with ErrUnavailable, also while the
// gateway takes no intent of the fief (available). It asks for no market data (askMarket).
func (l *BudgetLedger) rulebook(ctx context.Context, fief fiefs.ID, in ledger.Instrument) (*rulebook, error) {
	b, err := l.readRules(ctx, fief, in)
	if err != nil {
		return nil, err
	}
	return b, l.available(ctx, fief)
}

// available fails with ErrUnavailable while the fief's reconciliation is stale or the
// audit log can take no entry.
func (l *BudgetLedger) available(ctx context.Context, fief fiefs.ID) error {
	if err := l.sources.Reconciled(ctx, fief); err != nil {
		return fmt.Errorf("%w: the reconciliation: %w", ErrUnavailable, err)
	}
	if err := l.sources.AuditLog(ctx); err != nil {
		return fmt.Errorf("%w: the audit log: %w", ErrUnavailable, err)
	}
	return nil
}

// readRules reads the fief's rules, or fails with ErrUnavailable.
func (l *BudgetLedger) readRules(ctx context.Context, fief fiefs.ID, in ledger.Instrument) (*rulebook, error) {
	at, err := l.now(ctx)
	if err != nil {
		return nil, err
	}
	set, err := l.sources.Policy(ctx, fief)
	if err != nil {
		return nil, fmt.Errorf("%w: reading the rules: %w", ErrUnavailable, err)
	}
	b := &rulebook{at: at, in: in}
	if b.policy, err = execution.NewFiefPolicy(set.Version, set.Params); err != nil {
		return nil, fmt.Errorf("%w: reading the rules: %w", ErrUnavailable, err)
	}
	rate := set.Params[execution.RuleRateLimit]
	if b.window, err = time.ParseDuration(rate[execution.ParamWindow]); err != nil {
		return nil, fmt.Errorf("%w: reading the rate limit: %w", ErrUnavailable, err)
	}
	if b.most, err = strconv.Atoi(rate[execution.ParamMaxIntents]); err != nil {
		return nil, fmt.Errorf("%w: reading the rate limit: %w", ErrUnavailable, err)
	}
	return b, nil
}

// askMarket reads the instrument's market data into b, or fails with ErrUnavailable.
func (l *BudgetLedger) askMarket(ctx context.Context, b *rulebook) error {
	market, err := l.sources.Market(ctx, b.in)
	if err != nil {
		return fmt.Errorf("%w: reading the market data: %w", ErrUnavailable, err)
	}
	b.market, b.asked = market, true
	return nil
}

// rulebookToRoute reads what the intent i, about to be routed, is checked with once more.
// The market data is asked for only when the rules that need none let i through: the owner
// may have tightened them since. Without it nothing is routed, since those rules deny i
// again. What a sale may sell isn't among them: i holds its units already.
func (l *BudgetLedger) rulebookToRoute(ctx context.Context, i *execution.Intent) (*rulebook, error) {
	b, err := l.rulebook(ctx, i.Fief, i.Instrument)
	if err != nil {
		return nil, err
	}
	first := b.policy.BeforeMarket(execution.RuleRateLimit, execution.RuleNoLeverage)
	d, err := first.Evaluate(i, &execution.RuleState{Now: b.at})
	if err != nil {
		return nil, fmt.Errorf("evaluating the rules: %w", err)
	}
	if d.Outcome == execution.OutcomeDeny {
		return b, nil
	}
	return b, l.askMarket(ctx, b)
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
func (b *rulebook) state(rec *fiefsapp.Record, at time.Time) *execution.RuleState {
	s := &execution.RuleState{
		Fief: &rec.Fief, Now: at, Activity: &b.activity,
		Quotes: map[ledger.Instrument]fiefs.Quote{}, Turnovers: map[ledger.Instrument]execution.Turnover{},
	}
	if b.market.Quote != nil {
		s.Quotes[b.in] = *b.market.Quote
	}
	if b.market.Turnover != nil {
		s.Turnovers[b.in] = *b.market.Turnover
	}
	return s
}

// judge is what an intent submitted is judged with.
type judge struct {
	// rulebook is nil for an intent that its fief took none of when it was read, or that
	// is malformed, so nothing was asked about it.
	*rulebook

	submission *Submission
	fees       fiefs.FeeSchedule
	// attempt is the number of the attempt that sends it, once it is recorded, and over says
	// that it was over the rate limit.
	attempt int64
	over    bool
	// symbols are those the market data has for the instrument's ISIN, once symbolsAsked.
	symbols      []string
	symbolsAsked bool
}

// prepare records the attempt to send j's intent and reads what the intent is checked
// against: the market data and the fees last, and only for one that the rules which need
// neither let through.
func (l *BudgetLedger) prepare(ctx context.Context, j *judge) error {
	rec, err := l.fiefs.Read(ctx, j.submission.Request.Fief)
	if err != nil {
		return fmt.Errorf("reading the fief: %w", err)
	}
	i, refused := execution.Submit(&j.submission.Request, &rec.Fief)
	if refused != nil {
		return nil //nolint:nilerr // tryReserve refuses it again, for good
	}
	if bad := l.maySend(ctx, &rec, j.submission.Install); bad != nil {
		return bad
	}
	if bad := l.thesisVersion(ctx, &i); bad != nil {
		return bad
	}
	at, err := l.now(ctx)
	if err != nil {
		return err
	}
	if late := j.submission.expired(at); late != nil {
		return late
	}
	b, err := l.readRules(ctx, i.Fief, i.Instrument)
	if err != nil {
		return err
	}
	if bad := l.record(ctx, j, b, &Attempt{Fief: i.Fief, Intent: i.ID, At: at, Most: b.most, Window: b.window}); bad != nil {
		return bad
	}
	j.rulebook = b
	return l.consult(ctx, j, &i, &rec)
}

// thesisVersion fails with execution.ErrThesisVersion for an intent written under a version of the
// thesis that its fief never followed, and with ErrUnavailable while they can't be read.
func (l *BudgetLedger) thesisVersion(ctx context.Context, i *execution.Intent) error {
	followed, err := l.sources.ThesisVersions(ctx, i.Fief)
	if err != nil {
		return fmt.Errorf("%w: the versions of the thesis: %w", ErrUnavailable, err)
	}
	if !slices.Contains(followed, i.ThesisVersion) {
		return fmt.Errorf("%w: %w", execution.ErrInvalidIntent, execution.ErrThesisVersion)
	}
	return nil
}

// record records the attempt a to send j's intent, and tells b what the agent sent before.
// It fails with ErrRateLimited or ErrIntentExists for one too many (Attempts), and while the
// gateway takes no intent of the fief (available). That is asked after the attempt is
// recorded, which counts whatever comes of it, but before it for one over the limit.
func (l *BudgetLedger) record(ctx context.Context, j *judge, b *rulebook, a *Attempt) error {
	did, err := l.store.Attempt(ctx, a)
	if errors.Is(err, ErrOverLimit) {
		if bad := l.available(ctx, a.Fief); bad != nil {
			return bad
		}
		a.Open = true
		did, err = l.store.Attempt(ctx, a)
	}
	if errors.Is(err, ErrRateLimited) || errors.Is(err, ErrIntentExists) {
		return err //nolint:wrapcheck // Submit wraps it
	}
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	j.attempt, j.over = did.Number, did.Over
	b.activity = execution.Activity{Repeats: did.Before}
	if a.Open {
		return nil
	}
	return l.available(ctx, a.Fief)
}

// consult asks for the market data and the fees that the intent i is judged with, unless
// the rules that need neither deny it already.
func (l *BudgetLedger) consult(ctx context.Context, j *judge, i *execution.Intent, rec *fiefsapp.Record) error {
	d, err := j.beforeMarket(i, j.state(rec, j.at))
	if err != nil || d.Outcome == execution.OutcomeDeny {
		return err
	}
	if j.symbols, err = l.sources.Symbols(ctx, i.Instrument.ISIN); err != nil {
		return fmt.Errorf("%w: reading the instrument's symbols: %w", ErrUnavailable, err)
	}
	j.symbolsAsked = true
	if j.submission.Request.CheckInstrument(j.symbols, &rec.Fief) != nil {
		return nil //nolint:nilerr // judge.rule refuses it for that
	}
	if bad := l.askMarket(ctx, j.rulebook); bad != nil {
		return bad
	}
	if j.fees, err = l.sources.Fees(ctx, i.Fief); err != nil {
		return fmt.Errorf("%w: reading the fees: %w", ErrUnavailable, err)
	}
	return nil
}

// nameOf returns the instrument under which the intent i is judged and kept: under its ISIN
// in the symbol's place when the fief's allow-list doesn't have it and the fief doesn't hold
// it. Nobody but the agent vouches for its symbol then, which the owner would read, and the
// market data isn't asked about it: the allow-list denies a buy of it, and RuleNoLeverage a
// sale.
func (j *judge) nameOf(i *execution.Intent, f *fiefs.Fief) ledger.Instrument {
	if j.policy.Lists(i.Instrument) || f.Budget.Units(i.Instrument).Sign() > 0 {
		return i.Instrument
	}
	return ledger.Instrument{ISIN: i.Instrument.ISIN, Symbol: i.Instrument.ISIN.String()}
}

// beforeMarket returns what the rules that need no market data make of i.
func (b *rulebook) beforeMarket(i *execution.Intent, state *execution.RuleState) (execution.PolicyDecision, error) {
	first := b.policy.BeforeMarket()
	d, err := first.Evaluate(i, state)
	if err != nil {
		return execution.PolicyDecision{}, fmt.Errorf("evaluating the rules: %w", err)
	}
	return d, nil
}

// expired fails with execution.ErrInvalidIntent once the intent's own expiry has come.
func (s *Submission) expired(at time.Time) error {
	if e := s.ExpiresAt; !e.IsZero() && !at.Before(e) {
		return fmt.Errorf("%w: it has expired", execution.ErrInvalidIntent)
	}
	return nil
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
// it returns nil: nothing is stored and the lock decides. An intent its fief takes none of
// (prepare) is refused here, since that stores nothing and needs no lock.
func (l *BudgetLedger) tryReserve(ctx context.Context, j *judge) (*ruling, error) {
	rec, err := l.fiefs.Read(ctx, j.submission.Request.Fief)
	if err != nil {
		return nil, fmt.Errorf("reading the fief: %w", err)
	}
	r, err := l.rule(ctx, j, &rec)
	if err != nil && (j.rulebook == nil || errors.Is(err, errStore)) {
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
		// A new version of the fief, though nothing of it changed.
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
	err = l.stillHolds(ctx, j.rulebook, r.intent.Fief, at)
	if err != nil {
		return err
	}
	ends, err := j.ends(r, at)
	if err != nil {
		return err
	}
	n := &NewIntent{Intent: r.intent, ExpiresAt: ends, MaxFee: j.submission.MaxFee, Install: j.submission.Install, Wake: j.submission.Wake}
	if err = l.store.Insert(ctx, n, r.at); err != nil {
		return fmt.Errorf("storing the intent: %w", err)
	}
	e := (&Placed{Intent: r.intent}).event("")
	e.Fief, e.At, e.By = r.intent.Fief, r.at, fiefsapp.PartyAgent
	judged(&e, &r.intent.Decision)
	return l.publish(ctx, []fiefsapp.Event{e})
}

// ends returns when the intent of r is too late: its own expiry, or without one the close of
// the trading session it is meant for, so that no order goes out at an old limit after an
// outage. One that was rejected waits for nothing. It fails with ErrUnavailable when the close isn't known, or has
// come since it was read: sent again, the intent is meant for the next session.
func (j *judge) ends(r *ruling, at time.Time) (time.Time, error) {
	if e := j.submission.ExpiresAt; !e.IsZero() || r.intent.State == execution.StateRejected {
		return e, nil
	}
	if c := j.market.Closes; at.Before(c) {
		return c, nil
	}
	return time.Time{}, fmt.Errorf("%w: the end of the trading session isn't known", ErrUnavailable)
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
	if late := j.submission.expired(at); late != nil {
		return ruling{}, late
	}
	if j.rulebook == nil {
		if _, refused := execution.Submit(&j.submission.Request, &rec.Fief); refused != nil {
			return ruling{}, fmt.Errorf("the intent: %w", refused)
		}
		return ruling{}, fmt.Errorf("%w: the fief changed meanwhile", ErrUnavailable)
	}
	r, err := j.rule(j.state(rec, at))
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
	i.Instrument = j.nameOf(&i, state.Fief)
	d, err := j.beforeMarket(&i, state)
	if err != nil {
		return ruling{}, err
	}
	if d.Outcome != execution.OutcomeAllow {
		return reject(&i, state.Fief, &d)
	}
	if j.symbolsAsked {
		if err = j.submission.Request.CheckInstrument(j.symbols, state.Fief); err != nil {
			return ruling{}, fmt.Errorf("the intent: %w", err)
		}
	}
	if !j.asked {
		// What denied it before the market was asked no longer does.
		return ruling{}, fmt.Errorf("%w: the market data wasn't asked for", ErrUnavailable)
	}
	if d, err = j.policy.Evaluate(&i, state); err != nil {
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
