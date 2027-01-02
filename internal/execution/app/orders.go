package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Approved is what the owner's approval of an intent did, and in Result what came
// of the second check (execution.ApprovalResult).
type Approved struct {
	Outcome

	Result execution.ApprovalResult
	// Repeated says that the approval was taken before, so nothing changed.
	Repeated bool
}

// Approve takes the owner's approval by of an intent that awaits them. The fief's
// rules check it once more, on the market data and the agent's intents as they
// are now (D-277, execution.Intent.Approve), and what comes of that is the domain's
// to say. ApprovalRouted routes it, and sending its order is the gateway's.
// ApprovalDenied is no error: it releases the intent and its reservation, as for an intent
// whose agent is gone or another one by now (execution.RuleAgentReplaced), or runs a version that may only draft (execution.RuleAgentEval).
// ApprovalNotTaken writes nothing: the intent keeps waiting, and Result.Missing says
// what the rules lacked. When the rules or the market data can't be read at all it
// fails with ErrUnavailable, and writes nothing either (D-248). One past its own
// expiry fails with ErrExpired.
//
// An approval is used once, when it is taken (D-276): the same one of the same intent
// again changes nothing and returns what came of it, with the intent as it is now in
// Result, and one of another intent fails with fiefsapp.ErrApprovalUsed.
func (l *BudgetLedger) Approve(ctx context.Context, id execution.IntentID, by fiefs.Approval) (Approved, error) {
	if by == "" {
		return Approved{}, fmt.Errorf("%w: an intent", fiefs.ErrApprovalNeeded)
	}
	// An intent never changes its fief or its instrument.
	was, err := l.store.Intent(ctx, id)
	if err != nil {
		return Approved{}, fmt.Errorf("reading the intent: %w", err)
	}
	if result, done := was.approvedBy(by); done {
		return Approved{Result: result, Repeated: true}, nil
	}
	if err = l.notKilled(ctx, &was); err != nil {
		return Approved{}, fmt.Errorf("approving the intent: %w", err)
	}
	book, err := l.rulebookToRoute(ctx, &was.Intent)
	if err != nil {
		return Approved{}, fmt.Errorf("approving the intent: %w", err)
	}
	return l.approveWith(ctx, id, by, book, func(*step, *Placed) error { return nil })
}

// approveWith is Approve once the rules and the market data are read, as book. hold is told
// the step, with the fief, and the intent as they are held, and stops it when it fails.
func (l *BudgetLedger) approveWith(ctx context.Context, id execution.IntentID, by fiefs.Approval, book *rulebook, hold func(*step, *Placed) error) (Approved, error) {
	var (
		out Approved
		err error
	)
	out.Outcome, err = l.onIntent(ctx, id, l.authorize, func(ctx context.Context, s *step, p *Placed) error {
		if bad := hold(s, p); bad != nil {
			return bad
		}
		if out.Result, out.Repeated = p.approvedBy(by); out.Repeated {
			s.same = true
			return nil
		}
		s.answers = true
		if ended, bad := l.endUnfit(ctx, s, p); bad != nil || ended {
			return s.unfitOn(by, &out.Result, bad)
		}
		state, bad := l.stateToRoute(ctx, book, s, p)
		if bad != nil {
			return bad
		}
		if out.Result, bad = p.Intent.Approve(&book.policy, state); bad != nil {
			return fmt.Errorf("approving the intent: %w", bad)
		}
		s.approval, p.Approval = by, by
		return s.approved(p, &out.Result)
	})
	if err != nil {
		return Approved{}, err
	}
	return out, nil
}

// unfitOn puts in result that the owner's approval by of an intent whose agent may send no order
// (unfit) released it, unless ending it failed with err.
func (s *step) unfitOn(by fiefs.Approval, result *execution.ApprovalResult, err error) error {
	if err != nil {
		return err
	}
	ended := &s.changed[len(s.changed)-1]
	s.approval, ended.Approval = by, by
	*result = execution.ApprovalResult{Outcome: execution.ApprovalDenied, Intent: ended.Intent}
	return nil
}

// notKilled refuses to route an agent's intent while a kill stands over its fief,
// before the fief is waited for: one that is stuck would hold the scopes' locks
// meanwhile, and hold up the next kill. The step asks once more (checkKills).
func (l *BudgetLedger) notKilled(ctx context.Context, p *Placed) error {
	if p.Intent.Origin == execution.OriginSellAll {
		return nil
	}
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		kills, err := l.fiefs.KillsOver(ctx, p.Intent.Fief)
		if err != nil {
			return fmt.Errorf("reading the kills: %w", err)
		}
		return kills.Check()
	})
	return err //nolint:wrapcheck // the caller says what was refused
}

// approvedBy returns what came of the owner's approval by, if it is the one the
// intent's routing decision was made on.
func (p *Placed) approvedBy(by fiefs.Approval) (execution.ApprovalResult, bool) {
	if p.Approval != by {
		return execution.ApprovalResult{}, false
	}
	outcome := execution.ApprovalRouted
	if p.Intent.RoutingDecision.Outcome == execution.OutcomeDeny {
		outcome = execution.ApprovalDenied
	}
	return execution.ApprovalResult{Outcome: outcome, Intent: p.Intent}, true
}

// stateToRoute returns what the rules read of p's intent, which is about to be
// routed, or fails with ErrExpired when it is too late for that.
func (l *BudgetLedger) stateToRoute(ctx context.Context, book *rulebook, s *step, p *Placed) (*execution.RuleState, error) {
	at, err := l.now(ctx)
	if err != nil {
		return nil, err
	}
	if !p.ExpiresAt.IsZero() && !at.Before(p.ExpiresAt) {
		return nil, ErrExpired
	}
	if err := l.stillHolds(ctx, book, s.was.Fief.ID, at); err != nil {
		return nil, err
	}
	return book.state(s.was, at), nil
}

// approved does what came of the second check of p's intent.
func (s *step) approved(p *Placed, r *execution.ApprovalResult) error {
	s.judged = true
	decided := func(*execution.Intent) (execution.Intent, error) { return r.Intent, nil }
	switch r.Outcome {
	case execution.ApprovalRouted:
		return s.move(p, decided)
	case execution.ApprovalDenied:
		return s.release(p, decided)
	case execution.ApprovalNotTaken:
		s.same = true
		return nil
	}
	return fmt.Errorf("%w: an unknown outcome of the approval", execution.ErrInvalidDecision)
}

// Route routes a reserved intent of a fief in autotrade mode
// (execution.Intent.AutoApprove). It may have waited since it was reserved, as when
// the process died before it was routed, so the fief's rules check it once more on
// how things are now, as they check one the owner approves
// (execution.Policy.EvaluateAtRouting), and the decision is kept. One that a rule
// denies is released with its reservation, which is no error (Outcome.Released), and so is one
// whose agent is gone or another one by now (D-307). One
// that can't be checked for want of data, the rules or the market data, fails with
// ErrUnavailable and stays reserved, and one past its own expiry fails with
// ErrExpired.
func (l *BudgetLedger) Route(ctx context.Context, id execution.IntentID) (Outcome, error) {
	was, err := l.store.Intent(ctx, id)
	if err != nil {
		return Outcome{}, fmt.Errorf("reading the intent: %w", err)
	}
	if err = l.notKilled(ctx, &was); err != nil {
		return Outcome{}, fmt.Errorf("routing the intent: %w", err)
	}
	book, err := l.rulebookToRoute(ctx, &was.Intent)
	if err != nil {
		return Outcome{}, fmt.Errorf("routing the intent: %w", err)
	}
	return l.onIntent(ctx, id, l.authorize, func(ctx context.Context, s *step, p *Placed) error {
		routed, err := p.Intent.AutoApprove(&s.was.Fief)
		if err != nil {
			return fmt.Errorf("moving the intent: %w", err)
		}
		if ended, bad := l.endUnfit(ctx, s, p); bad != nil || ended {
			return bad
		}
		d, err := l.judgeToRoute(ctx, book, s, p)
		if err != nil {
			return err
		}
		if d.Outcome == execution.OutcomeDeny {
			// It ends on the edge of one that is too late: only the owner denies.
			return s.release(p, func(i *execution.Intent) (execution.Intent, error) {
				next, err := i.Expire()
				next.RoutingDecision = d
				return next, err //nolint:wrapcheck // the caller says what failed
			})
		}
		routed.RoutingDecision = d
		return s.move(p, func(*execution.Intent) (execution.Intent, error) { return routed, nil })
	})
}

// judgeToRoute returns what the rules make of p's intent as it is about to be routed.
func (l *BudgetLedger) judgeToRoute(ctx context.Context, book *rulebook, s *step, p *Placed) (execution.PolicyDecision, error) {
	state, err := l.stateToRoute(ctx, book, s, p)
	if err != nil {
		return execution.PolicyDecision{}, err
	}
	s.judged = true
	d, missing, err := book.policy.EvaluateAtRouting(&p.Intent, state)
	if err != nil {
		return execution.PolicyDecision{}, fmt.Errorf("evaluating the rules: %w", err)
	}
	if len(missing) > 0 {
		return execution.PolicyDecision{}, fmt.Errorf("%w: rule %s has no data", ErrUnavailable, missing[0].Rule)
	}
	return d, nil
}

// Waiting returns every fief's intents that hold a reservation and are no order yet,
// oldest first. After a restart the caller routes those reserved (Route), and ends those
// past their own expiry or their fief's scope's (Expire): one that awaits the owner would
// otherwise hold its reservation until the owner answers.
func (l *BudgetLedger) Waiting(ctx context.Context) ([]Waiting, error) {
	out, err := l.store.Waiting(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the waiting intents: %w", err)
	}
	ends := map[fiefs.ID]time.Time{}
	for i := range out {
		w := &out[i]
		if w.Origin != execution.OriginAgent {
			continue
		}
		at, known := ends[w.Fief]
		if !known {
			at = l.scopeEnds(ctx, w.Fief)
			ends[w.Fief] = at
		}
		w.ScopeEndsAt = at
	}
	return out, nil
}

// scopeEnds returns when the fief's scope expires, zero when its rules can't be read. That
// ends no intent and keeps no other from being listed: without rules none is routed either.
func (l *BudgetLedger) scopeEnds(ctx context.Context, fief fiefs.ID) time.Time {
	policy, err := l.sources.Policy(ctx, fief)
	if err != nil {
		return time.Time{}
	}
	at, err := execution.ScopeEnds(policy.Params)
	if err != nil {
		return time.Time{}
	}
	return at.UTC()
}

// Deny ends an intent the owner denied and releases its reservation. ownerSession is the
// ID of their session, which the caller authenticated, and it fails with
// fiefs.ErrOwnerNeeded without.
func (l *BudgetLedger) Deny(ctx context.Context, id execution.IntentID, ownerSession fiefsapp.OwnerSessionID) (Outcome, error) {
	if _, err := ownerSession.Actor(); err != nil {
		return Outcome{}, fmt.Errorf("denying an intent: %w", err)
	}
	return l.onIntent(ctx, id, l.change, func(_ context.Context, s *step, p *Placed) error {
		s.session, s.answers = ownerSession, true
		return s.release(p, (*execution.Intent).Deny)
	})
}

// Expire ends an intent that expired before it was routed, by its own expiry or, for an
// agent's, its fief's scope's, and releases its reservation. Both are read again here, with
// the fief held and by the database's time, so one whose end the owner put off meanwhile
// keeps waiting: nothing changes then, and Outcome.Released is empty. A routed one's expiry
// cancels its order (Cancel). While a transaction is held for the intent it fails with
// ErrHeldForOwner: only the owner ends that one.
//
// One that waits for the owner to place it by hand ends only when the next session opens after
// that, so that they have the time to mark an order placed late in the day (D-306). It fails
// with ErrUnavailable, and the intent waits on, while that opening isn't known.
func (l *BudgetLedger) Expire(ctx context.Context, id execution.IntentID) (Outcome, error) {
	grace, err := l.graceOf(ctx, id)
	if err != nil {
		return Outcome{}, err
	}
	if grace.runs {
		return Outcome{}, nil
	}
	return l.onIntent(ctx, id, l.change, func(ctx context.Context, s *step, p *Placed) error {
		if _, err := p.Intent.Expire(); err != nil {
			return fmt.Errorf("ending the intent: %w", err)
		}
		over, err := l.over(ctx, s, p, &grace)
		if err != nil {
			return err
		}
		if !over {
			s.same = true
			return nil
		}
		s.why = string(execution.EventExpire)
		return l.endUnheld(ctx, s, p, (*execution.Intent).Expire)
	})
}

// over says whether the end of the intent p of the step's fief has passed (endOf), and for one
// to be placed by hand also the grace after it, as it was read before the fief was held. With
// another end by now it isn't: the grace after that one is for the next try to read.
func (l *BudgetLedger) over(ctx context.Context, s *step, p *Placed, g *grace) (bool, error) {
	end, passed, err := l.endOf(ctx, p)
	if err != nil || !passed {
		return false, err
	}
	return !waitsByHand(&s.was.Fief, &p.Intent) || (g.after.Equal(end) && !g.runs), nil
}

// endOf returns when the intent p ends, by its own expiry or, for an agent's, its fief's
// scope's, whichever is first, and whether that has passed. An end that is zero never does.
func (l *BudgetLedger) endOf(ctx context.Context, p *Placed) (time.Time, bool, error) {
	at, err := l.now(ctx)
	if err != nil {
		return time.Time{}, false, err
	}
	end := p.ExpiresAt
	if p.Intent.Origin == execution.OriginAgent {
		if scope := l.scopeEnds(ctx, p.Intent.Fief); end.IsZero() || (!scope.IsZero() && scope.Before(end)) {
			end = scope
		}
	}
	return end, over(end, at), nil
}

// grace is the time that the owner has, after the end of an intent they place by hand, to mark
// it as placed: until the next session opens. It is zero for one whose end hasn't passed or
// that isn't placed by hand.
type grace struct {
	after time.Time
	runs  bool
}

// graceOf reads the grace of the intent id. It asks the calendar, so no fief is held for it.
func (l *BudgetLedger) graceOf(ctx context.Context, id execution.IntentID) (grace, error) {
	p, err := l.store.Intent(ctx, id)
	if err != nil {
		return grace{}, fmt.Errorf("reading the intent: %w", err)
	}
	if p.Intent.State != execution.StateAwaitingApproval {
		return grace{}, nil
	}
	rec, err := l.fiefs.Read(ctx, p.Intent.Fief)
	if err != nil {
		return grace{}, fmt.Errorf("reading the fief: %w", err)
	}
	end, passed, err := l.endOf(ctx, &p)
	if err != nil || !passed || !waitsByHand(&rec.Fief, &p.Intent) {
		return grace{}, err
	}
	opens, err := l.sources.SessionOpens(ctx, p.Intent.Instrument, end)
	if err != nil {
		return grace{}, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	at, err := l.now(ctx)
	if err != nil {
		return grace{}, err
	}
	return grace{after: end, runs: at.Before(opens)}, nil
}

// waitsByHand says whether the intent i of the fief f waits for the owner to place it by hand:
// an agent's in manual mode, or a sale of the owner's on an account without a trading
// connection, which is routed at once on any other.
func waitsByHand(f *fiefs.Fief, i *execution.Intent) bool {
	return i.State == execution.StateAwaitingApproval && (f.Mode == fiefs.ModeManual || i.Origin == execution.OriginSellAll)
}

// Withdraw ends an intent its agent withdrew before it was routed and releases its
// reservation. A routed one's withdrawal cancels its order (Gateway.Cancel). While a
// transaction is held for the intent it fails with ErrHeldForOwner, as Expire does.
func (l *BudgetLedger) Withdraw(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.onIntent(ctx, id, l.change, func(ctx context.Context, s *step, p *Placed) error {
		s.by = fiefsapp.PartyAgent
		return l.endUnheld(ctx, s, p, (*execution.Intent).Withdraw)
	})
}

// endUnheld ends the intent p as end says and releases its reservation, unless a transaction
// is held for it.
func (l *BudgetLedger) endUnheld(ctx context.Context, s *step, p *Placed, end func(*execution.Intent) (execution.Intent, error)) error {
	held, err := l.store.HeldByHand(ctx, p.Intent.ID)
	if err != nil {
		return fmt.Errorf("asking whether a transaction is held: %w", err)
	}
	if held {
		return ErrHeldForOwner
	}
	return s.release(p, end)
}

// BrokerReject ends a routed intent whose order the broker refused and releases
// its reservation. It is refused once the broker has accepted the order.
func (l *BudgetLedger) BrokerReject(ctx context.Context, id execution.IntentID) (Outcome, error) {
	return l.endRejected(ctx, id, fiefsapp.PartyBroker)
}

// endRejected is BrokerReject for an order that by refused: the broker, or the core when
// it can't place it.
func (l *BudgetLedger) endRejected(ctx context.Context, id execution.IntentID, by fiefsapp.Party) (Outcome, error) {
	return l.onIntent(ctx, id, l.change, func(_ context.Context, s *step, p *Placed) error {
		s.by = by
		if p.Order != nil {
			return &execution.OrderTransitionError{From: p.Order.State, Event: execution.EventBrokerReject}
		}
		return s.release(p, (*execution.Intent).BrokerReject)
	})
}

// Accept records the working order the broker accepted for a routed intent. The
// acceptance of an order that a fill started already (Fill), or a repeated one,
// changes nothing: the intent keeps the order it has.
func (l *BudgetLedger) Accept(ctx context.Context, id execution.IntentID, o *execution.Order) (Outcome, error) {
	return l.onIntent(ctx, id, l.change, func(_ context.Context, s *step, p *Placed) error {
		s.by = fiefsapp.PartyBroker
		if o.Account == "" {
			return fmt.Errorf("%w: it names no account", execution.ErrInvalidOrder)
		}
		if p.Order != nil && p.Order.BrokerID == o.BrokerID && p.Order.Account == o.Account {
			s.same = true
			return nil
		}
		if p.Order != nil {
			return &execution.OrderTransitionError{From: p.Order.State, Event: execution.EventBrokerAccept}
		}
		order, err := p.Intent.Accept(o)
		if err != nil {
			return fmt.Errorf("accepting the order: %w", err)
		}
		if err := s.checkAccount(o); err != nil {
			return err
		}
		s.changed = append(s.changed, p.with(&order))
		return nil
	})
}

// Booked is what booking a fill did. Repeated says the fill was booked before,
// so nothing changed.
type Booked struct {
	Outcome

	Booking  fiefs.Booking
	Repeated bool
}

// Fill books a fill of the intent's order (D-247): against the order, the
// fief's budget and its lots at once. A fill is the broker's fact, so it is
// booked whatever became of the fief, the intent and the order by then, also
// with the fee schedule unreadable, and one that breaches suspends the fief
// (Outcome). o is the broker's order the fill names, with its account, as Accept
// takes it: an intent with no order yet gets that one (execution.Intent.Fill).
//
// One that no fief can take, whatever the reason (Why), is kept apart, as the
// broker may never report it again (UnbookedFill, Outcome.Unbooked), and suspends
// an active fief whose books miss it then, that of the order it names by the broker's ID
// and account as well as that of the intent. One kept because rows can't be read or
// take no fill is booked once they are repaired (BookKept). A fee that is a rebate
// or in another currency is such a reason (WhyFee), as is a missing time.
//
// One whose execution ID is booked to this order already changes nothing, unless
// it says other figures than the booked one, which is kept (WhyOtherFigures), and one
// another order of the account has is kept (WhyTaken): it may be another fill. Only a
// report that is no fill fails, one with no execution ID, units or price, with
// execution.ErrInvalidFill, and one the database can't store. A fief that another
// change holds for long fails it with fiefsapp.ErrBusy, and the caller reports it again.
//
// What the fill swept moves the fief's peak (D-272), but a fill never waits for a
// valuation: the sweep is given its value once the fill is stored, and
// Outcome.Unvalued says when it couldn't be, again for a repeated report. When the
// process dies in between, only fiefsapp.Fiefs.UnvaluedFlows tells, which the caller
// asks at its start.
func (l *BudgetLedger) Fill(ctx context.Context, id execution.IntentID, o *execution.Order, f *execution.Fill) (Booked, error) {
	if err := checkIsFill(f); err != nil {
		return Booked{}, fmt.Errorf("booking a fill: %w", err)
	}
	fief, err := l.store.Fief(ctx, id)
	if errors.Is(err, ErrUnknownIntent) {
		return l.keep(ctx, WhyUnknownIntent, "", id, o, f)
	}
	if err != nil {
		return Booked{}, fmt.Errorf("booking a fill: %w", err)
	}
	booked, err := l.bookOrRefuse(ctx, fief, id, o, f)
	if err == nil || !unreadable(err) {
		return booked, err
	}
	return l.keepAfter(ctx, err, WhyUnreadable, fief, id, o, f)
}

// bookOrRefuse books a fill as Fill does, or keeps it when it is no fill of the
// intent's order, but fails when the rows it needs can't be read (unreadable).
func (l *BudgetLedger) bookOrRefuse(ctx context.Context, fief fiefs.ID, id execution.IntentID, o *execution.Order, f *execution.Fill) (Booked, error) {
	if !named(o, f) {
		return l.keep(ctx, WhyInvalidOrder, fief, id, o, f)
	}
	if why := unbookable(f); why != "" {
		// A booked fill's repeat with such a fee or no time would be taken for the
		// booked one and dropped.
		p, err := l.store.Intent(ctx, id)
		if err != nil {
			return Booked{}, fmt.Errorf("reading the intent: %w", err)
		}
		if p.Order != nil && p.Order.Contradicts(f) {
			why = WhyOtherFigures
		}
		return l.keep(ctx, why, fief, id, o, f)
	}
	booked, err := l.bookFill(ctx, fief, id, o, f)
	if why := refusal(err); why != "" {
		return l.keepAfter(ctx, err, why, fief, id, o, f)
	}
	return booked, err
}

// bookFill books a fill as Fill does, but fails when it is no fill of the
// intent's order (refusal) or the rows it needs can't be read (unreadable).
func (l *BudgetLedger) bookFill(ctx context.Context, fief fiefs.ID, id execution.IntentID, o *execution.Order, f *execution.Fill) (Booked, error) {
	var (
		booked   Booked
		unbooked *UnbookedFill
		err      error
	)
	fees, err := l.feesOrNone(ctx, fief)
	if err != nil {
		return Booked{}, err
	}
	booked.Outcome, err = l.change(ctx, fief, func(ctx context.Context, s *step) error {
		s.by = fiefsapp.PartyBroker
		if failed := l.bookIntent(ctx, s, id, o, f, fees, &booked); failed != nil {
			return failed
		}
		unbooked = s.unbooked
		// Only a new fill of an order of the fief's has to be on its account.
		if len(s.changed) > 0 {
			if failed := s.checkAccount(o); failed != nil {
				return failed
			}
		}
		return l.keepUnbooked(ctx, s, &booked)
	})
	if err != nil {
		return Booked{}, fmt.Errorf("booking a fill: %w", err)
	}
	if unbooked != nil && !booked.Repeated {
		booked.Unbooked = unbooked.Why
	}
	if booked.Booking.Swept.Sign() > 0 || booked.Repeated {
		booked.Unvalued = l.money.ValueFlows(ctx, fief) != nil
	}
	return booked, nil
}

// bookIntent reads the intent id and books the fill to it (bookOrder).
func (l *BudgetLedger) bookIntent(
	ctx context.Context, s *step, id execution.IntentID, o *execution.Order, f *execution.Fill, fees fiefs.FeeSchedule, booked *Booked,
) error {
	p, err := l.store.Intent(ctx, id)
	if err != nil {
		return fmt.Errorf("reading the intent: %w", err)
	}
	if err := s.bookOrder(&p, o, f, fees, booked); err != nil {
		return asDamage(err)
	}
	return nil
}

// keepUnbooked stores the fill the step left unbooked, if it did, unless another fief
// has to be held for it too (errOthersOrder).
func (l *BudgetLedger) keepUnbooked(ctx context.Context, s *step, booked *Booked) error {
	if s.unbooked == nil {
		return nil
	}
	if s.unbooked.Why == WhyUnexplained {
		if err := l.checkOwner(ctx, s.was.Fief.ID, &s.unbooked.Order); err != nil {
			return err
		}
	}
	at, err := l.now(ctx)
	if err != nil {
		return err
	}
	kept, err := l.store.KeepUnbooked(ctx, s.unbooked, at)
	if err != nil {
		return fmt.Errorf("keeping a fill no fief takes: %w", err)
	}
	s.same, booked.Repeated = !kept, !kept
	return nil
}

// checkAccount checks that the broker's order o is on the account the fief names, the
// only one it trades on (D-285): within it a fill is known by its execution ID alone.
func (s *step) checkAccount(o *execution.Order) error {
	if o.Account != s.was.Fief.Account {
		return ErrOtherAccount
	}
	return nil
}

// named says whether the report names an order: its account and broker ID, which
// key the fill, and a quantity and limit price that are none or amounts in the
// fill's currency.
func named(o *execution.Order, f *execution.Fill) bool {
	return o.Account != "" && o.BrokerID != "" && o.Quantity.Sign() >= 0 && o.Limit.Sign() >= 0 &&
		(o.Limit.IsZero() || o.Limit.Currency().Equal(f.Price.Currency()))
}

// bookOrder books the fill f of the broker's order o to p's order and to the
// fief, unless the order has it already, and says in booked what it did. One no
// fief can take is left in s.unbooked.
func (s *step) bookOrder(p *Placed, o *execution.Order, f *execution.Fill, fees fiefs.FeeSchedule, booked *Booked) error {
	order, found, err := p.fill(o, f)
	if err != nil {
		return fmt.Errorf("filling the order: %w", err)
	}
	switch {
	case found.Repeated:
		s.same, booked.Repeated = true, true
		return nil
	case found.OtherFigures:
		return s.keepApart(p, o, f, WhyOtherFigures)
	case found.Unexplained:
		return s.keepApart(p, o, f, WhyUnexplained)
	}
	if booked.Booking, err = s.book(&p.Intent, &order, f, found.Breaches, fees); err != nil {
		return err
	}
	if s.fill != nil {
		s.fill.Account = o.Account
	}
	if booked.Booking.OutsideFief {
		s.unbooked = &UnbookedFill{Why: WhyOutsideFief, Intent: p.Intent, Order: *o, Fill: *f}
	}
	s.changed = append(s.changed, p.with(&order))
	return nil
}

// keepApart leaves the fill f of p's order unbooked for why, and suspends an
// active fief, whose books miss what the broker reported.
func (s *step) keepApart(p *Placed, o *execution.Order, f *execution.Fill, why Why) error {
	s.unbooked = &UnbookedFill{Why: why, Intent: p.Intent, Order: *o, Fill: *f}
	if s.was.Fief.State == fiefs.StateActive {
		return s.suspend(fiefs.SuspensionReconciliation)
	}
	return nil
}

// fill books the fill f of the broker's order o to p's order, or starts the
// order with it (execution.Intent.Fill).
//
// A report that says it traded another instrument, or on the other side, is of another
// order, whatever it names.
func (p *Placed) fill(o *execution.Order, f *execution.Fill) (execution.Order, execution.FillBooking, error) {
	if (o.Side != "" && o.Side != p.Intent.Side) || (o.Instrument != (ledger.Instrument{}) && o.Instrument != p.Intent.Instrument) {
		return execution.Order{}, execution.FillBooking{}, fmt.Errorf("%w: the fill is of another instrument or side than the intent's", execution.ErrInvalidOrder)
	}
	if p.Order == nil {
		return p.Intent.Fill(p.filledIn(o), f) //nolint:wrapcheck // the caller says what failed
	}
	order, ours := p.known(o)
	if !ours {
		return execution.Order{}, execution.FillBooking{}, fmt.Errorf("%w: the fill is of another order than the intent's", execution.ErrInvalidOrder)
	}
	return order.Fill(f) //nolint:wrapcheck // the caller says what failed
}

// known returns p's order with its name at the broker, and says whether it is the broker's
// order o. One cancelled before the broker accepted it learns here which one it was, by its
// quantity and limit price, as an acceptance does (execution.Intent.Accept).
func (p *Placed) known(o *execution.Order) (execution.Order, bool) {
	order := *p.Order
	if order.BrokerID == "" {
		order.BrokerID, order.Account = o.BrokerID, o.Account
		whole := p.filledIn(o)
		return order, whole.Quantity.Equal(order.Quantity) && whole.Limit.Equal(order.Limit)
	}
	return order, order.BrokerID == o.BrokerID && order.Account == o.Account
}

// filledIn returns the order o that a report names with what it leaves out, its
// limit or its quantity, taken from the intent: the report may be the first the
// ledger hears of the order. What it trades is the intent's to say.
func (p *Placed) filledIn(o *execution.Order) *execution.Order {
	out := *o
	out.Side, out.Instrument = "", ledger.Instrument{}
	if out.Limit.Currency().IsZero() && out.Limit.IsZero() {
		out.Limit = p.Intent.Limit
	}
	if out.Quantity.IsZero() {
		out.Quantity = p.Intent.Quantity
	}
	return &out
}

// book books the fill f of i's order, with the breaches the order found, to the fief's
// budget and lots.
func (s *step) book(i *execution.Intent, o *execution.Order, f *execution.Fill, breaches []fiefs.Breach, fees fiefs.FeeSchedule) (fiefs.Booking, error) {
	var (
		booking fiefs.Booking
		err     error
	)
	if i.Side == execution.SideBuy {
		p := &fiefs.Purchase{ID: f.ID, Instrument: i.Instrument, Units: f.Quantity, Price: f.Price, Cost: f.Cost(), Fee: f.Fee, Order: feesOf(o, f), Breaches: breaches}
		day, bad := dayOf(f.At)
		if bad != nil {
			return fiefs.Booking{}, bad
		}
		s.next, booking, err = s.was.Fief.Commit(i.Decision.Reservation, p, fees)
		s.lots = fiefsapp.OpenLot(s.was.Lots, p, day)
	} else {
		lots, cost, bad := fiefsapp.ConsumeLots(s.was.Lots, s.was.LotTimes, i.Instrument, f.Quantity, f.Price.Currency())
		if bad != nil {
			return fiefs.Booking{}, fmt.Errorf("selling the lots: %w", bad)
		}
		s.next, booking, err = s.was.Fief.Sell(i.Decision.Reservation, &fiefs.Sale{
			ID: f.ID, Instrument: i.Instrument, Units: f.Quantity, Price: f.Price, LotsCost: cost, Proceeds: f.Cost(), Fee: f.Fee, Order: feesOf(o, f), Breaches: breaches,
		}, fees)
		s.lots = lots
	}
	switch {
	case err != nil:
		return fiefs.Booking{}, fmt.Errorf("booking to the fief: %w", err)
	case booking.Repeated:
		// The order doesn't have it, so another of the fief's orders does.
		return fiefs.Booking{}, fiefsapp.ErrFillElsewhere
	case booking.OutsideFief:
		s.lots = s.was.Lots
		return booking, nil
	}
	s.fill = &fiefsapp.Fill{ID: f.ID, Reservation: i.Decision.Reservation, Booking: booking, At: f.At}
	return booking, nil
}

// feesOf returns what the fee of the fill f of the order o is judged by: the order, and its
// fills but f.
func feesOf(o *execution.Order, f *execution.Fill) fiefs.OrderFees {
	out := fiefs.OrderFees{Units: o.Quantity, Limit: o.Limit}
	for i := range o.Fills {
		if e := &o.Fills[i]; e.ID != f.ID {
			out.Earlier = append(out.Earlier, fiefs.Filled{ID: e.ID, Units: e.Quantity, Price: e.Price, Fee: e.Fee})
		}
	}
	return out
}

// settleFees has the fief judge the fees of p's order once more, now that it is over
// (fiefs.Fief.SettleFees).
func (s *step) settleFees(p *Placed, fees fiefs.FeeSchedule) error {
	of := feesOf(p.Order, &execution.Fill{})
	next, err := s.next.SettleFees(&of, p.Intent.Side == execution.SideSell, fees)
	if err != nil {
		return fmt.Errorf("judging the order's fees: %w", err)
	}
	s.next = next
	return nil
}

// dayOf returns the day, in UTC, of a fill, which its lot is dated.
func dayOf(at time.Time) (kernel.Date, error) {
	at = at.UTC()
	d, err := kernel.NewDate(at.Year(), at.Month(), at.Day())
	if err != nil {
		return kernel.Date{}, fmt.Errorf("%w: the day it was made: %w", execution.ErrInvalidFill, err)
	}
	return d, nil
}

// feesOrNone returns the fief's fee schedule, or one that fails whenever it is
// asked: a fill that needs it is then booked with its fee unchecked
// (fiefs.BreachFeeNotChecked). It fails with ErrFiefUnread, for the caller to try again: a fee
// that nobody can say is by the owner's rule or not must not suspend the fief (D-291). A fief whose
// rows are gone or corrupt fails with that as well, so Fill keeps the fill and the owner is told of it.
func (l *BudgetLedger) feesOrNone(ctx context.Context, fief fiefs.ID) (fiefs.FeeSchedule, error) { //nolint:ireturn // the port's own type
	fees, err := l.sources.Fees(ctx, fief)
	if errors.Is(err, ErrFiefUnread) {
		return nil, err //nolint:wrapcheck // it says what failed
	}
	if err != nil {
		return noFees{err: err, owners: errors.Is(err, ErrOwnersFees)}, nil
	}
	return fees, nil
}

// feesOfIntent is feesOrNone for the fief of the intent id, before it is locked. It fails when
// the fief can't be read, which says nothing of its broker's fees.
func (l *BudgetLedger) feesOfIntent(ctx context.Context, id execution.IntentID) (fiefs.FeeSchedule, error) { //nolint:ireturn // the port's own type
	fief, err := l.store.Fief(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("finding the intent: %w", err)
	}
	return l.feesOrNone(ctx, fief)
}

// noFees is the schedule of a broker whose fees can't be read. owners says that the owner's own
// rule tells them, so that what it can't explain suspends nothing (fiefs.OwnersRule).
type noFees struct {
	err    error
	owners bool
}

// SetByOwner says whether the owner's own rule tells the fees.
func (n noFees) SetByOwner() bool { return n.owners }

// Fee fails.
func (n noFees) Fee(kernel.Quantity, kernel.Money) (kernel.Money, error) {
	return kernel.Money{}, fmt.Errorf("%w: reading the fees: %w", ErrUnavailable, n.err)
}

// onIntent runs a use case on one intent, under its fief's lock, by change or
// authorize.
func (l *BudgetLedger) onIntent(ctx context.Context, id execution.IntentID, by func(context.Context, fiefs.ID, stepFunc) (Outcome, error), do func(context.Context, *step, *Placed) error) (Outcome, error) {
	fief, err := l.store.Fief(ctx, id)
	if err != nil {
		return Outcome{}, fmt.Errorf("finding the intent: %w", err)
	}
	return by(ctx, fief, func(ctx context.Context, s *step) error {
		p, err := l.store.Intent(ctx, id)
		if err != nil {
			return fmt.Errorf("reading the intent: %w", err)
		}
		return do(ctx, s, &p)
	})
}

// move moves p's intent, and leaves its reservation as it is.
func (s *step) move(p *Placed, to func(*execution.Intent) (execution.Intent, error)) error {
	next, err := to(&p.Intent)
	if err != nil {
		return fmt.Errorf("moving the intent: %w", err)
	}
	s.changed = append(s.changed, p.as(&next))
	return nil
}

// intentsOf returns the intents of ps.
func intentsOf(ps []Placed) []execution.Intent {
	out := make([]execution.Intent, 0, len(ps))
	for i := range ps {
		out = append(out, ps[i].Intent)
	}
	return out
}

// ordersOf returns the orders of ps.
func ordersOf(ps []Placed) []fiefs.BrokerOrder {
	out := make([]fiefs.BrokerOrder, 0, len(ps))
	for i := range ps {
		if ps[i].Order != nil {
			out = append(out, ps[i].Order)
		}
	}
	return slices.Clip(out)
}
