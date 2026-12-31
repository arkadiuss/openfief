package app

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// ChangeMode changes a fief's mode, on the owner's approval by when it is
// raised, and moves or releases the intents not yet routed in the same
// transaction (execution.ChangeMode, D-268). Whether the fief's account has
// a trading connection now decides the modes it can have (D-269); one it doesn't allow
// fails with fiefs.ErrModeConnection, and any other one fails while that can't be read.
// Only for draft_only it isn't asked for, since every account allows that: lowering a
// fief to it waits for no account.
// A more autonomous mode is only for the agent the fief is leased to
// (fiefsapp.Fiefs.SameAgent). A core that doesn't serve manual refuses it with
// fiefsapp.ErrManualNotServed.
// In manual the owner places by hand what waits, so the requests to approve those orders end.
// Moving out of manual fails with execution.ErrIntentWaits while an intent
// awaits the owner; the fief's lock keeps one from being reserved meanwhile.
//
// An approval is used once (D-276), here and in ChangeSettings and Reapprove: the
// same change on it again changes nothing, whatever became of the fief since, and
// fails with fiefsapp.ErrApprovalSpent when it no longer holds. Another one fails with
// fiefsapp.ErrApprovalUsed.
func (l *BudgetLedger) ChangeMode(ctx context.Context, fief fiefs.ID, to fiefs.Mode, by fiefs.Approval) (Outcome, error) {
	return l.changeMode(ctx, fief, to, by, "")
}

// LowerMode is ChangeMode to a mode that is less autonomous, by the owner in their session
// ownerSession, which the audit entry names (D-250). It needs no approval, and a mode that is
// more autonomous fails with fiefs.ErrApprovalNeeded.
func (l *BudgetLedger) LowerMode(ctx context.Context, fief fiefs.ID, to fiefs.Mode, ownerSession fiefsapp.OwnerSessionID) (Outcome, error) {
	if _, err := ownerSession.Actor(); err != nil {
		return Outcome{}, fmt.Errorf("lowering a fief's mode: %w", err)
	}
	return l.changeMode(ctx, fief, to, "", ownerSession)
}

// changeMode changes the mode on the approval by, or in the owner's session.
func (l *BudgetLedger) changeMode(ctx context.Context, fief fiefs.ID, to fiefs.Mode, by fiefs.Approval, session fiefsapp.OwnerSessionID) (Outcome, error) {
	d := &fiefsapp.Decision{Event: fiefs.EventChangeMode, Approval: by, Asked: fiefsapp.Asked(string(to))}
	return l.change(ctx, fief, func(ctx context.Context, s *step) error {
		if done, err := l.decided(ctx, s, d); done != nil || err != nil {
			return err
		}
		open, err := l.store.Open(ctx, fief)
		if err != nil {
			return fmt.Errorf("reading the fief's open intents: %w", err)
		}
		if d.Connection, err = l.connectionFor(ctx, s.was, to); err != nil {
			return err
		}
		if bad := l.serves(s.was, to); bad != nil {
			return bad
		}
		next, moved, err := execution.ChangeMode(&s.was.Fief, to, d.Connection, by, intentsOf(open))
		if err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		if err := l.trusts(ctx, s.was, to); err != nil {
			return err
		}
		s.next, s.session = next, session
		s.decide(d)
		for i := range moved {
			// Only an intent not yet routed moves, so it has no order.
			s.changed = append(s.changed, Placed{Intent: moved[i]})
		}
		s.placed = placedByHand(to, open)
		return nil
	})
}

// connectionFor returns whether the account of was has a trading connection, empty for
// draft_only, which every account allows.
func (l *BudgetLedger) connectionFor(ctx context.Context, was *fiefsapp.Record, to fiefs.Mode) (fiefs.Connection, error) {
	if to == fiefs.ModeDraftOnly {
		return "", nil
	}
	c, err := l.money.Connection(ctx, was)
	if err != nil {
		return "", fmt.Errorf("asking for the account's connection: %w", err)
	}
	return c, nil
}

// serves fails when to is another mode than the fief of was has, and one this core doesn't serve.
func (l *BudgetLedger) serves(was *fiefsapp.Record, to fiefs.Mode) error {
	if was.Fief.Mode == to {
		return nil
	}
	return l.money.ServesMode(to) //nolint:wrapcheck // the fiefs say why
}

// trusts fails when to is more autonomous than the mode of the fief of was and its agent isn't
// the one the fief is leased to, or runs a version that may not trade in it (D-256).
func (l *BudgetLedger) trusts(ctx context.Context, was *fiefsapp.Record, to fiefs.Mode) error {
	if !was.Fief.Mode.Raises(to) {
		return nil
	}
	if err := l.money.SameAgent(ctx, was); err != nil {
		return fmt.Errorf("a more autonomous mode: %w", err)
	}
	if err := l.money.MayTrade(ctx, was, to); err != nil {
		return fmt.Errorf("a more autonomous mode: %w", err)
	}
	return nil
}

// placedByHand returns the intents of open that wait and that the owner places by hand once
// the fief is in mode to: none but in manual.
func placedByHand(to fiefs.Mode, open []Placed) []execution.IntentID {
	if to != fiefs.ModeManual {
		return nil
	}
	return awaiting(open)
}

// awaiting returns those of the intents that wait for the owner's approval, the agent's alone,
// in their order.
func awaiting(open []Placed) []execution.IntentID {
	var out []execution.IntentID
	for i := range open {
		if in := &open[i].Intent; in.State == execution.StateAwaitingApproval && in.Origin == execution.OriginAgent {
			out = append(out, in.ID)
		}
	}
	return out
}

// ChangeSettings changes a fief's gains setting, ceiling and drawdown limit, on
// the owner's approval by when it loosens one (fiefs.Fief.ChangeSettings,
// D-265). A narrowed drawdown limit needs the fief's peak and value, which are
// read here (fiefsapp.ErrFlowUnvalued while they can't be): a fief already past it is
// suspended at once, and the check says to raise an attention item. A repeated change has no check.
func (l *BudgetLedger) ChangeSettings(ctx context.Context, fief fiefs.ID, to *fiefs.Settings, by fiefs.Approval) (Outcome, fiefs.DrawdownCheck, error) {
	return l.changeSettings(ctx, fief, nil, to, by, "")
}

// TightenSettings is ChangeSettings by the owner in their session ownerSession, which the audit
// entry names (D-250), for a change that loosens nothing: any other fails with
// fiefs.ErrApprovalNeeded. seen are the settings the owner decided on: other ones that hold by
// now fail with fiefsapp.ErrSettingsChanged, so an old page undoes nothing decided since.
func (l *BudgetLedger) TightenSettings(ctx context.Context, fief fiefs.ID, seen, to *fiefs.Settings, ownerSession fiefsapp.OwnerSessionID) (Outcome, fiefs.DrawdownCheck, error) {
	if _, err := ownerSession.Actor(); err != nil {
		return Outcome{}, fiefs.DrawdownCheck{}, fmt.Errorf("tightening a fief's settings: %w", err)
	}
	return l.changeSettings(ctx, fief, seen, to, "", ownerSession)
}

// changeSettings changes the settings on the approval by, or in the owner's session. seen is nil on
// an approval, which names the ones it was given over.
func (l *BudgetLedger) changeSettings(ctx context.Context, fief fiefs.ID, seen, to *fiefs.Settings, by fiefs.Approval, session fiefsapp.OwnerSessionID) (Outcome, fiefs.DrawdownCheck, error) {
	var check fiefs.DrawdownCheck
	d := &fiefsapp.Decision{Event: fiefs.EventChangeSettings, Approval: by, Asked: askedSettings(to)}
	out, err := l.change(ctx, fief, func(ctx context.Context, s *step) error {
		if done, err := l.decided(ctx, s, d); done != nil || err != nil {
			return err
		}
		if was := s.was.Fief.Settings(); seen != nil && !was.Same(seen) {
			return fiefsapp.ErrSettingsChanged
		}
		// Without them the domain still takes every change that doesn't need them.
		var now *fiefs.Valuation
		v, unvalued := l.money.Valuation(ctx, s.was)
		if unvalued == nil {
			now = &v
		}
		next, found, err := s.was.Fief.ChangeSettings(to, by, now)
		if errors.Is(err, fiefs.ErrInvalidAmount) && unvalued != nil {
			// Nothing is wrong with the settings: the value they need is missing.
			err = unvalued
		}
		if err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		check = found
		s.next, s.session = next, session
		s.decide(d)
		return nil
	})
	if err != nil {
		return Outcome{}, fiefs.DrawdownCheck{}, err
	}
	return out, check, nil
}

// Suspend suspends an active fief for the cause why, as the drawdown limit and
// reconciliation will ask. A fief that isn't active keeps its state and its
// cause; one stopped already has what is left of its agent's intents released.
// Rows that can't be read keep no fief from being suspended (stop).
func (l *BudgetLedger) Suspend(ctx context.Context, fief fiefs.ID, why fiefs.Suspension) (Outcome, error) {
	return l.stop(ctx, fief, why, func(_ context.Context, s *step) error { return s.suspend(why) })
}

// stop runs do, which takes the fief's authority for the cause why. When the fief's
// rows can't be read, or take no change, the fief is stopped by its state alone
// (Fiefs.Stop): its intents and reservations stay as they are, and are released
// when it is stopped again after a repair. It gives the orders to cancel either way.
func (l *BudgetLedger) stop(ctx context.Context, fief fiefs.ID, why fiefs.Suspension, do stepFunc) (Outcome, error) {
	out, err := l.change(ctx, fief, do)
	if err == nil || !unreadable(err) || errors.Is(err, fiefsapp.ErrUnknownFief) {
		return out, err
	}
	state, err := l.stopUnread(ctx, fief, why)
	if err != nil {
		return Outcome{}, fmt.Errorf("stopping a fief that can't be read: %w", err)
	}
	return Outcome{Fief: state, OpenOrders: l.openOrders(ctx, fief)}, nil
}

// stopUnread stops the fief by its state alone, with its event, and returns the
// state it is in then.
func (l *BudgetLedger) stopUnread(ctx context.Context, fief fiefs.ID, why fiefs.Suspension) (fiefs.State, error) {
	var state fiefs.State
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		at, err := l.now(ctx)
		if err != nil {
			return err
		}
		var changed bool
		if state, changed, err = l.fiefs.Stop(ctx, fief, why, at); err != nil || !changed {
			return err //nolint:wrapcheck // the caller says what failed
		}
		e := fiefsapp.Event{Kind: "fief." + string(fiefs.EventSuspend), Fief: fief, Cause: string(why), At: at}
		if state == fiefs.StateProposed {
			e.Kind, e.Voiding = "fief."+string(fiefs.EventVoidApproval), fiefs.VoidingKill
			e.Cause = ""
		}
		return l.publish(ctx, []fiefsapp.Event{e})
	})
	return state, err //nolint:wrapcheck // the caller says what failed
}

// openOrders returns the orders of a fief whose authority is taken, or one with no
// intent when they can't be read (OpenOrders.NotListed): that keeps no fief from
// being stopped. It is a savepoint in a transaction, so it undoes nothing either.
func (l *BudgetLedger) openOrders(ctx context.Context, fief fiefs.ID) OpenOrders {
	var open OpenOrders
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		var err error
		open, err = l.store.OpenOrders(ctx, fief)
		return err //nolint:wrapcheck // it is told by what is listed
	})
	if err != nil {
		return OpenOrders{NotListed: []OpenOrder{{}}}
	}
	return open
}

// suspend suspends the fief if it is active, and changes nothing otherwise but
// what halt still releases.
func (s *step) suspend(why fiefs.Suspension) error {
	s.sweeps = true
	if s.was.Fief.State != fiefs.StateActive {
		s.same = true
		return nil
	}
	next, err := s.was.Fief.Suspend(why)
	if err != nil {
		return fmt.Errorf("the fief: %w", err)
	}
	s.next, s.event = next, string(fiefs.EventSuspend)
	return nil
}

// Revoke withdraws a fief's authority for good (fiefs.Fief.Revoke). Its
// holdings pass to the owner once its orders are done and settled (HandOver).
// Only the owner revokes one, with their passkey (D-239): signed names the fief, and it
// fails with fiefsapp.ErrRevocationUnsigned without a whole signature, which is kept
// with the fief. What waits for the owner about the fief is ended with it.
func (l *BudgetLedger) Revoke(ctx context.Context, signed *fiefsapp.SignedRevocation) (Outcome, error) {
	if err := signed.Check(); err != nil {
		return Outcome{}, fmt.Errorf("revoking a fief: %w", err)
	}
	by, err := signed.Signature.Session.Actor()
	if err != nil {
		return Outcome{}, fmt.Errorf("revoking a fief: %w", err)
	}
	return l.change(ctx, signed.Fief, func(ctx context.Context, s *step) error {
		next, err := s.was.Fief.Revoke(by)
		if err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		if err := l.requests.VoidRequests(ctx, signed.Fief); err != nil {
			return fmt.Errorf("ending what waits about the fief: %w", err)
		}
		s.next, s.event, s.session, s.revocation = next, string(fiefs.EventRevoke), signed.Signature.Session, signed
		return nil
	})
}

// HandOver passes a revoked fief's holdings to the owner and returns them
// (fiefs.Fief.HandOver). It fails with fiefs.ErrNotSettled while an order isn't
// confirmed done or a reservation is open, and with ErrFillKept while a fill of its
// orders is kept, since its holdings lack it. Handing over again returns the same.
func (l *BudgetLedger) HandOver(ctx context.Context, fief fiefs.ID) (fiefs.Holdings, error) {
	var held fiefs.Holdings
	_, err := l.change(ctx, fief, func(ctx context.Context, s *step) error {
		open, err := l.store.Open(ctx, fief)
		if err != nil {
			return fmt.Errorf("reading the fief's open intents: %w", err)
		}
		s.same = !s.was.Fief.HandedOverAt.IsZero()
		at, err := l.now(ctx)
		if err != nil {
			return err
		}
		if s.next, held, err = s.was.Fief.HandOver(at, ordersOf(open)); err != nil {
			return fmt.Errorf("the fief: %w", err)
		}
		s.lots, s.event = nil, "hand_over"
		if s.same {
			return nil
		}
		return l.noneKept(ctx, fief, anyKept)
	})
	if err != nil {
		return fiefs.Holdings{}, err
	}
	return held, nil
}

// Reapprove makes a suspended fief active again on the owner's approval of r
// (fiefs.Fief.ReapproveWith), once its orders are done and settled. It returns
// what of a top-up stays in the sleeve, and fails with fiefsapp.ErrSleeveCash
// for one while the sleeve's leases are more than its cash (D-238). With a top-up or
// without, it fails with fiefs.ErrAccountCash while the account's cash doesn't cover what
// its fiefs have left to spend, this one's included (D-285). It takes the locks of an
// approval in their order: the sleeve, the account, the kills, the fief. The mode and
// settings r carries are kept with its approval as one decision (D-267, D-270). The fief's peak and value are
// read here, and so is whether its account has a trading connection (D-269), so r.Now and
// r.Account are ignored, and a drawdown limit the domain doesn't find
// wide enough for them fails with fiefs.ErrLimitNotWider.
//
// A fief without a rule set in force that can be read fails with fiefsapp.ErrNoRuleSet,
// since nothing its agent sends could be checked, unless r brings one. That fails with
// fiefsapp.ErrRulesChanged when the owner saw another version than the one that holds, and
// with fiefsapp.ErrRuleSetExpired when its expiry has come.
//
// No intent waits then: what suspended the fief released its agent's, and a
// sell-all's still open fails it with fiefs.ErrNotSettled. While a fill of its orders
// is kept that isn't in its books it fails with ErrFillKept, unless r names what the owner
// settled by hand (ByHand) with ErrByHandNotNamed, and while a kill stands
// over the fief with fiefsapp.ErrKilled (D-275).
func (l *BudgetLedger) Reapprove(ctx context.Context, fief fiefs.ID, r *fiefs.Reactivation) (kernel.Money, error) {
	var rest kernel.Money
	d := &fiefsapp.Decision{Event: fiefs.EventReapprove, Approval: r.Approval, Asked: askedReactivation(r)}
	over := func(ctx context.Context, fief fiefs.ID) (fiefsapp.Standing, error) {
		if err := l.money.LockCash(ctx, fief); err != nil {
			return fiefsapp.Standing{}, fmt.Errorf("holding the cash: %w", err)
		}
		return l.fiefs.KillsOver(ctx, fief)
	}
	_, err := l.changeUnder(ctx, fief, over, func(ctx context.Context, s *step) error {
		done, err := l.decided(ctx, s, d)
		if err != nil {
			return err
		}
		if done == nil {
			err = l.reactivate(ctx, s, r, d)
			done = &fiefsapp.StoredDecision{Decision: *d}
		}
		rest = done.Rest
		return err
	})
	if err != nil {
		return kernel.Money{}, err
	}
	return rest, nil
}

// reactivate makes the step the reactivation r, as the decision d, whose Rest it
// sets.
func (l *BudgetLedger) reactivate(ctx context.Context, s *step, r *fiefs.Reactivation, d *fiefsapp.Decision) error {
	rules, err := l.rulesFor(ctx, s.was.Fief.ID, r)
	if err != nil {
		return err
	}
	open, err := l.store.Open(ctx, s.was.Fief.ID)
	if err != nil {
		return fmt.Errorf("reading the fief's open intents: %w", err)
	}
	now, err := l.money.Valuation(ctx, s.was)
	if err != nil {
		return fmt.Errorf("valuing the fief: %w", err)
	}
	if bad := l.leaseTo(ctx, s.was, r.AgentUID, d); bad != nil {
		return bad
	}
	asked := *r
	asked.Now, asked.Account = &now, d.Connection
	next, did, err := s.was.Fief.ReapproveWith(&asked, ordersOf(open))
	if err != nil {
		return fmt.Errorf("the fief: %w", err)
	}
	if kept := l.noneKept(ctx, s.was.Fief.ID, anyKept); kept != nil {
		return kept
	}
	if bad := l.nameByHand(ctx, s.was.Fief.ID, r); bad != nil {
		return bad
	}
	if err = l.money.CheckReapproval(ctx, s.was, &next, r.TopUp.Sign() > 0); err != nil {
		return fmt.Errorf("comparing with the cash: %w", err)
	}
	if bad := l.bringRules(ctx, next.ID, rules); bad != nil {
		return bad
	}
	s.next, s.value, s.rules = next, fiefsapp.ValueAround(&now, &did.Now), rules != nil
	d.Rest = did.Rest
	s.decide(d)
	return nil
}

// leaseTo keeps with the decision d the trading connection of the fief's account and the
// install of its agent, as they are now. signed is the UID of the one the owner signed for.
func (l *BudgetLedger) leaseTo(ctx context.Context, was *fiefsapp.Record, signed string, d *fiefsapp.Decision) error {
	var err error
	if d.Connection, err = l.money.Connection(ctx, was); err != nil {
		return fmt.Errorf("asking for the account's connection: %w", err)
	}
	agent, err := l.money.AgentInstall(ctx, was, signed)
	if err != nil {
		return fmt.Errorf("naming the agent: %w", err)
	}
	d.Agent = agent
	return nil
}

// rulesFor returns the rule set to store with the reactivation r of the fief, nil when r
// brings none. It then fails with fiefsapp.ErrNoRuleSet unless the fief has one in force
// that can be read. An expired one will do: it allows nothing until the owner gives the
// fief another.
func (l *BudgetLedger) rulesFor(ctx context.Context, fief fiefs.ID, r *fiefs.Reactivation) (*fiefsapp.StoredRuleSet, error) {
	now, err := fiefsapp.RulesNow(ctx, l.fiefs, fief)
	if err != nil {
		return nil, fmt.Errorf("the fief's rules: %w", err)
	}
	if r.Rules == nil {
		if now.Rules.IsZero() {
			return nil, fiefsapp.ErrNoRuleSet
		}
		return nil, nil //nolint:nilnil // the function says nil for none
	}
	if r.Rules.Seen != now.Version {
		return nil, fiefsapp.ErrRulesChanged
	}
	at, err := l.now(ctx)
	if err != nil {
		return nil, err
	}
	if spec := r.Rules.To.Spec(); !at.Before(spec.Expires) && !r.Rules.To.IsZero() {
		return nil, fiefsapp.ErrRuleSetExpired
	}
	return &fiefsapp.StoredRuleSet{Rules: r.Rules.To, Version: now.Version + 1, Approval: r.Approval, SetAt: at}, nil
}

// bringRules stores the rule set a reactivation brings the fief, nil for none.
func (l *BudgetLedger) bringRules(ctx context.Context, fief fiefs.ID, rules *fiefsapp.StoredRuleSet) error {
	if rules == nil {
		return nil
	}
	if err := l.fiefs.AddRuleSet(ctx, fief, rules); err != nil {
		return fmt.Errorf("storing the rule set: %w", err)
	}
	return nil
}

// decided returns the decision stored on d's approval when it is d itself, and
// makes the step change nothing then, or nil when the approval is still unused.
func (l *BudgetLedger) decided(ctx context.Context, s *step, d *fiefsapp.Decision) (*fiefsapp.StoredDecision, error) {
	if d.Approval == "" {
		return nil, nil //nolint:nilnil // the function says nil for none
	}
	stored, err := l.fiefs.Decided(ctx, d.Approval)
	if err != nil {
		return nil, fmt.Errorf("reading what the approval decided: %w", err)
	}
	if done, err := d.Repeats(&s.was.Fief, stored); !done || err != nil {
		return nil, err //nolint:wrapcheck // it says what is wrong with the approval
	}
	s.same = true
	return stored, nil
}

// askedSettings returns to as a decision keeps what was asked for.
func askedSettings(to *fiefs.Settings) string {
	return fiefsapp.Asked(string(to.Gains), fiefsapp.AskedMoney(to.Ceiling), to.DrawdownLimit.String())
}

// askedReactivation is askedSettings for all r sets.
func askedReactivation(r *fiefs.Reactivation) string {
	settings := "kept"
	if r.Settings != nil {
		settings = askedSettings(r.Settings)
	}
	asked := fiefsapp.Asked(string(r.Mode), settings, fiefsapp.AskedMoney(r.TopUp), strconv.FormatBool(r.Restore))
	for _, id := range sortedNames(r.SettledOrders) {
		// Quoted, since an intent's ID may be any text.
		asked = fiefsapp.Asked(asked, strconv.Quote(id))
	}
	for _, id := range sortedNames(namesOf(r.AnsweredFills)) {
		asked = fiefsapp.Asked(asked, "fill:"+strconv.Quote(id))
	}
	if r.AgentUID != "" {
		asked = fiefsapp.Asked(asked, "agent:"+r.AgentUID)
	}
	if r.Rules != nil {
		// Left out otherwise, as in the decisions stored before a reactivation could bring rules.
		asked = fiefsapp.Asked(asked, fiefsapp.AskedRules(r.Rules))
	}
	return asked
}
