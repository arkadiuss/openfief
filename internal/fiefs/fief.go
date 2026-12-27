package fiefs

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Errors about a fief as a whole.
var (
	// ErrInvalidFief reports a fief proposed without an ID, or a suspension
	// without one of D-239's causes.
	ErrInvalidFief = errors.New("invalid fief")
	// ErrNotActive reports a reservation asked of a fief that is not active:
	// only an active fief's agent is accepted (D-239).
	ErrNotActive = errors.New("the fief is not active")
	// ErrBudgetClosed reports a release or a top-up booked to a fief whose lease
	// is not open, or to a revoked fief that handed its holdings over, or a fill
	// booked to a fief never activated, which had no order to fill. A fill for a
	// fief that is over is no error (Booking.OutsideFief).
	ErrBudgetClosed = errors.New("the fief's budget is not open")
	// ErrNotSettled reports closing a fief that still holds a reservation or
	// holdings, as D-239 closes a fief only once its holdings are exited and its
	// capital returned, or handing over a revoked fief's holdings or
	// reactivating a suspended fief while one of its orders is not confirmed
	// done, cancelled, filled or reconciled, or a reservation is still open.
	ErrNotSettled = errors.New("the fief still holds reservations or holdings")
)

// BrokerOrder is what HandOver and a reactivation need to know of each of a
// fief's broker orders: whether it is confirmed done, cancelled, filled or
// reconciled. The execution context's orders are such orders.
type BrokerOrder interface {
	Confirmed() bool
}

// ID identifies a fief.
type ID string

// Fief is a revocable capital lease from the offensive sleeve to one agent
// for one thesis (glossary: Fief). It carries its state in the lifecycle of
// D-239 and the budget of its lease (D-236, D-237); the other attributes P-26 lists, such
// as its scope, come with the code that uses them.
type Fief struct {
	ID    ID
	State State
	// Account is the account the fief trades in (D-285): set when it is proposed or
	// approved, and never changed after that, whatever becomes of the approval.
	// Empty only while it is proposed, or for one closed before it was approved.
	Account ledger.AccountID
	// Mode is how far the fief's agent acts on its own, set when the owner
	// approves the fief (Approve) and changed by ChangeMode. Empty until it
	// is approved.
	Mode Mode
	// DrawdownLimit is the percentage below its peak value at which the fief
	// is suspended (CheckDrawdown; D-246), set when it is approved.
	DrawdownLimit kernel.Decimal
	// Suspension is why the fief is suspended, while it is: the headline the
	// owner sees, a reconciliation mismatch whenever one of its breaches calls
	// for one (SuspensionFor).
	Suspension Suspension
	// Voided is why the fief's last approval was voided (VoidApproval), while it
	// is proposed again. Empty for a fief never approved, and once it leaves
	// proposed.
	Voided Voiding
	// Breaches is the fief's history of breaches, every one of them, in the
	// order they were raised: those of one booking together, and those raised
	// after it was suspended, which change its headline only from a lease
	// breach to a reconciliation mismatch. The audit log (D-250), outside this
	// package, records them too.
	Breaches []BreachRecord
	Budget   Budget
	// HandedOverAt is when a revoked fief's holdings passed to the owner, and
	// HandedOver what passed; nothing is booked to it after that. Zero until
	// then.
	HandedOverAt time.Time
	HandedOver   Holdings
}

// Holdings is what a revoked fief hands over to the owner: the units of each
// instrument it held and the cost of their lots, and the exit-fee reserve it
// held for them, which the hand-over releases from its lease.
type Holdings struct {
	Units       map[ledger.Instrument]kernel.Quantity
	Cost        kernel.Money
	ExitReserve kernel.Money
}

// BreachRecord is one breach on a fief's history: its kind, the cause of the
// suspension it calls for, and the execution ID of the fill that raised it,
// none for a breach raised outside a fill (Fief.Raise).
type BreachRecord struct {
	Kind  Breach
	Cause Suspension
	Fill  FillID
}

// Propose returns a new fief in state proposed, with the lease asked for and
// nothing reserved (D-239).
func Propose(id ID, lease Lease) (Fief, error) {
	if id == "" {
		return Fief{}, fmt.Errorf("%w: a fief needs an ID", ErrInvalidFief)
	}
	if lease.Currency().IsZero() {
		return Fief{}, fmt.Errorf("%w: a fief needs a lease", ErrInvalidLease)
	}
	return Fief{ID: id, State: StateProposed, Budget: NewBudget(lease)}, nil
}

// Approve moves a proposed fief to approved, with the owner's passkey
// approval (D-244), which it fails with ErrApprovalNeeded without, and the
// terms the owner set: its account, which fails with ErrAccountNeeded when they name
// none and with ErrAccountFixed when the fief names another already, its mode, which has no default, its gains setting
// (sweep when empty) with the ceiling of a lease whose gains compound, and its
// drawdown limit. A mode the account's trading connection doesn't allow fails
// with ErrModeConnection (Mode.AllowedOn). Terms that are not well formed, one
// without a mode included, fail with ErrInvalidFief, or a
// *kernel.CurrencyMismatchError for a ceiling in another currency than the
// lease's.
func (f *Fief) Approve(t *Terms) (Fief, error) {
	next, err := f.move(EventApprove)
	if err != nil {
		return Fief{}, err
	}
	if t.Approval == "" {
		return Fief{}, fmt.Errorf("%w: a new fief", ErrApprovalNeeded)
	}
	if t.Account == "" {
		return Fief{}, ErrAccountNeeded
	}
	if f.Account != "" && t.Account != f.Account {
		return Fief{}, ErrAccountFixed
	}
	terms, err := t.withDefaults(f.Budget.Lease())
	if err != nil {
		return Fief{}, err
	}
	next.Account, next.Mode, next.DrawdownLimit = terms.Account, terms.Mode, terms.DrawdownLimit
	next.Budget = f.Budget.clone()
	next.Budget.gains, next.Budget.ceiling = terms.Gains, terms.Ceiling
	return next, nil
}

// Reject closes a proposed fief the owner rejected.
func (f *Fief) Reject() (Fief, error) { return f.move(EventReject) }

// Withdraw closes a proposed fief its proposer withdrew.
func (f *Fief) Withdraw() (Fief, error) { return f.move(EventWithdraw) }

// Activate moves an approved fief to active: its scope is set and its lease
// opened.
func (f *Fief) Activate() (Fief, error) { return f.move(EventActivate) }

// Expire closes an approved fief that was not activated in time.
func (f *Fief) Expire() (Fief, error) { return f.move(EventExpire) }

// VoidApproval returns an approved fief that isn't active yet to proposed, for a
// kill in whose scope it is or the removal of the passkey that signed its approval
// (D-239, D-275, D-276), and records why (Voided). What the approval set, the
// mode, the gains setting with its ceiling and the drawdown limit, is gone, and the
// lease asked for stays, as does the account, which never changes once named: the
// fief needs a new approval, with new terms.
//
// The caller finds the fiefs: this package knows neither a kill's scope nor which
// passkey signed. An approval already acted on stands, so an active fief is
// refused with a *TransitionError; a kill suspends it instead (Suspend). A cause
// outside the set fails with ErrInvalidFief.
func (f *Fief) VoidApproval(why Voiding) (Fief, error) {
	if !slices.Contains(Voidings(), why) {
		return Fief{}, fmt.Errorf("%w: unknown cause of a voided approval", ErrInvalidFief)
	}
	next, err := f.move(EventVoidApproval)
	if err != nil {
		return Fief{}, err
	}
	next.Mode, next.DrawdownLimit = "", kernel.Decimal{}
	next.Budget = NewBudget(f.Budget.Lease())
	next.Voided = why
	return next, nil
}

// ChangeLease replaces an active fief's lease with the owner's passkey
// approval by, and fails with ErrApprovalNeeded without one: D-239's own
// edge, apart from a top-up, which never changes the lease. A lease below
// what the fief uses fails with ErrNotAvailable (D-238), and one
// above the ceiling of a fief whose gains compound with ErrAboveCeiling;
// Budget.ChangeLease says the rest.
//
// The difference between the leases moves into the fief, or out of it, so it
// needs the fief's valuation now and returns it scaled (Valuation.Flow, D-272),
// which refuses a larger lease for a fief whose value is zero (ErrNoValue).
func (f *Fief) ChangeLease(l Lease, by Approval, now *Valuation) (Fief, Valuation, error) {
	next, err := f.move(EventChangeLease)
	if err != nil {
		return Fief{}, Valuation{}, err
	}
	if by == "" {
		return Fief{}, Valuation{}, fmt.Errorf("%w: a lease change", ErrApprovalNeeded)
	}
	budget, err := f.Budget.ChangeLease(l)
	if err != nil {
		return Fief{}, Valuation{}, err
	}
	after, err := f.flowIn(now, kernel.NewMoney(l.Amount().Amount().Sub(f.Budget.Lease().Amount().Amount()), l.Currency()))
	if err != nil {
		return Fief{}, Valuation{}, err
	}
	next.Budget = budget
	return next, after, nil
}

// ChangeMode changes an active or suspended fief's mode to to, and returns
// what that does to its agent's intents not yet routed. This package doesn't
// know intents: execution.ChangeMode calls this and applies the effect, and is
// what a caller uses.
//
// Raising the mode, giving the agent more autonomy (Mode.Raises), needs the
// owner's passkey approval by, like a lease change, and fails with
// ErrApprovalNeeded without one; lowering it is free and takes effect at
// once, with no waiting period. A mode outside the set fails with
// ErrInvalidFief. A suspended fief's mode is only lowered here, and it stays
// suspended for the same cause: raising it fails with ErrNotActive, approved
// or not, since only its reactivation may (Reactivation.Mode).
//
// account says whether the fief's account has a trading connection now, which
// decides the modes it can have: one it doesn't allow fails with
// ErrModeConnection (Mode.AllowedOn, D-269). For draft_only, which is allowed on
// either kind, it isn't looked at, so a fief can be lowered to it while the
// connection isn't known.
func (f *Fief) ChangeMode(to Mode, account Connection, by Approval) (Fief, PendingEffect, error) {
	next, err := f.move(EventChangeMode)
	if err != nil {
		return Fief{}, "", err
	}
	if to != ModeDraftOnly {
		if err := to.AllowedOn(account); err != nil {
			return Fief{}, "", err
		}
	}
	raises := f.Mode.Raises(to)
	switch {
	case raises && f.State == StateSuspended:
		return Fief{}, "", fmt.Errorf("%w: a suspended fief's mode is raised only by its reactivation", ErrNotActive)
	case raises && by == "":
		return Fief{}, "", fmt.Errorf("%w: raising the mode", ErrApprovalNeeded)
	}
	next.Mode = to
	return next, f.Mode.EffectOf(to), nil
}

// Suspend suspends an active fief for one of D-239's causes.
func (f *Fief) Suspend(why Suspension) (Fief, error) {
	if !slices.Contains(Suspensions(), why) {
		return Fief{}, fmt.Errorf("%w: unknown cause of a suspension", ErrInvalidFief)
	}
	next, err := f.move(EventSuspend)
	if err != nil {
		return Fief{}, err
	}
	next.Suspension = why
	return next, nil
}

// Reapprove makes a suspended fief active again, on the owner's passkey
// approval by, with nothing else in the step: ReapproveWith with the fief's
// mode and settings kept, no top-up and no restoring, so it fails with
// ErrLimitNotWider while the fief's fall reaches the limit it has, with
// ErrNotSettled while one of orders is not confirmed done or a reservation is
// open, and with ErrExitUncovered while a holding lacks its exit-fee reserve.
func (f *Fief) Reapprove(by Approval, account Connection, now *Valuation, orders []BrokerOrder) (Fief, error) {
	next, _, err := f.ReapproveWith(&Reactivation{Approval: by, Account: account, Now: now}, orders)
	return next, err
}

// Reactivation is what the owner approves with a suspended fief's
// reactivation, its mode and its settings as one approval (D-270), and the
// approval itself (D-236, D-237, D-239, D-241, D-267), with what the step needs
// to know of the fief.
type Reactivation struct {
	// Approval is the owner's passkey approval of the reactivation and of
	// everything in it.
	Approval Approval
	// AgentUID is the install of the agent's plugin that the owner signed for, as in Terms.
	AgentUID string
	// Mode is the mode the fief is active again in, higher or lower than the
	// one it was suspended in, since the approval covers it. Empty keeps it.
	Mode Mode
	// Account says whether the fief's account has a trading connection now.
	// The mode, a kept one too, must be one it allows (Mode.AllowedOn).
	Account Connection
	// Settings are the fief's gains setting, ceiling and drawdown limit once
	// active again, all three as they are to be, tighter or looser. Nil keeps
	// them.
	Settings *Settings
	// Rules are the fief's rule set once active again, looser or tighter, with the
	// version the owner saw. Nil keeps the one it has.
	Rules *RuleChange
	// Now is the fief's peak and value now, which the drawdown limit is
	// compared with. Its FallPercent is what the owner is shown.
	Now *Valuation
	// TopUp is a top-up the owner approved in the same step, booked first:
	// it fills the shortfall (Budget.TopUp), and the exit-fee reserve is
	// then restored from what is available. Zero for none.
	TopUp kernel.Money
	// Restore restores every holding's exit-fee reserve from what is
	// available (Budget.RestoreExitReserve), with or without a top-up.
	Restore bool
	// SettledOrders are the intents whose orders the owner settled by hand since the
	// approval before, all of them: the approval names what rests on their word alone
	// (D-292). The caller compares them with what was settled.
	SettledOrders []string
	// AnsweredFills are the execution IDs of the kept fills that the owner said aren't the
	// fief's since the approval before, all of them, likewise (D-294).
	AnsweredFills []FillID
}

// ToppedUp is what a top-up did, alone or in a reactivation, whose top-up may
// be none.
type ToppedUp struct {
	// Rest is what of the top-up was more than the shortfall, which stays in
	// the offensive sleeve.
	Rest kernel.Money
	// Now is the fief's valuation after the top-up, scaled by what of it moved
	// into the fief (Valuation.Flow).
	Now Valuation
}

// ReapproveWith makes a suspended fief active again, on the owner's passkey
// approval of r, which it fails with ErrApprovalNeeded without, and in r's
// mode if it sets one; a rule set r brings has to be one for the fief's lease, or it
// fails with ErrInvalidRuleSet; no intent of the fief is then left to carry over, since
// it needs every reservation closed. Like HandOver, it fails with ErrNotSettled unless every one of
// orders, the fief's orders, is confirmed done, cancelled, filled or
// reconciled, and while a reservation is still open: a fief is reactivated
// only from settled books, so the exit-fee reserve it checks and restores is
// its holdings' alone, with no sale in flight. It then fails with
// ErrExitUncovered while any holding lacks its exit-fee reserve
// (Budget.ExitShortfalls, which the reactivation screen shows), unless the
// step restores it: r restores it from what is available, or brings a top-up
// the owner approved, booked first, which restores it from what is available
// after it. Restoring more than is available fails with
// ErrNotAvailable. Nothing tops up or restores without the owner's approval
// in the step.
//
// The drawdown limit the fief is active again with, r's or the one it had, must
// be wider than its fall from its peak now, which Valuation.FallPercent shows the
// owner, or the step fails with ErrLimitNotWider (D-267): the peak is never
// reset, so the fief would otherwise be suspended again at once. Nothing else
// limits it: once the fief has recovered, the limit that suspended it will do,
// or a narrower one. That holds whatever suspended the fief, and a top-up changes nothing about it, since it moves the peak with the value
// (D-272). A refused step changes nothing.
func (f *Fief) ReapproveWith(r *Reactivation, orders []BrokerOrder) (Fief, ToppedUp, error) {
	next, err := f.reactivated(r)
	if err != nil {
		return Fief{}, ToppedUp{}, err
	}
	if bad := f.settledOrders(orders); bad != nil {
		return Fief{}, ToppedUp{}, bad
	}
	did := ToppedUp{Rest: f.Budget.zero(), Now: *r.Now}
	if !r.TopUp.IsZero() {
		if next.Budget, did, err = next.topUp(r.TopUp, r.Now); err != nil {
			return Fief{}, ToppedUp{}, err
		}
	}
	if r.Restore || !r.TopUp.IsZero() {
		if next.Budget, _, err = next.Budget.RestoreExitReserve(); err != nil {
			return Fief{}, ToppedUp{}, err
		}
	}
	if len(next.Budget.ExitShortfalls()) > 0 {
		return Fief{}, ToppedUp{}, ErrExitUncovered
	}
	return next, did, nil
}

// Revoke withdraws an active or suspended fief's authority for good. The
// gateway then cancels the working orders of its reservations; a fill is
// still booked, buy or sale, ReleaseUnfilled returns what each cancel
// confirms unfilled, and a fill the cancel confirmed but the broker reports
// later is booked against what stays reserved. A revoked fief's agent
// reserves nothing, so it starts no sale; only the owner's sell-all
// (SellAll) sells from it. Once every order is confirmed done and
// no reservation is left, HandOver passes its holdings to the owner, outside
// any fief. Only the owner revokes, as by, whom the audit entry names (D-250):
// it fails with ErrOwnerNeeded without them. The store keeps a revoke only with
// the owner's passkey signature of it (D-239, app.SignedRevocation).
func (f *Fief) Revoke(by OwnerActor) (Fief, error) {
	if err := by.check(); err != nil {
		return Fief{}, err
	}
	return f.move(EventRevoke)
}

// Close ends an active or suspended fief whose holdings are exited and
// capital returned, and fails with ErrNotSettled while its budget holds a
// reservation or holdings. It never sells: exiting the holdings is the
// owner's or the agent's own sale. Only the owner closes, as by, as for Revoke.
func (f *Fief) Close(by OwnerActor) (Fief, error) {
	if err := by.check(); err != nil {
		return Fief{}, err
	}
	next, err := f.move(EventClose)
	if err != nil {
		return Fief{}, err
	}
	if !f.Budget.Settled() {
		return Fief{}, ErrNotSettled
	}
	return next, nil
}

// HandOver ends a revoked fief's hold on its holdings: they pass to the owner,
// outside any fief (D-239's revoked), at the time at, which the caller passes
// in, and it returns them. It stays an operation in revoked, the last thing
// that happens to a fief: it fails with ErrNotSettled unless every one of
// orders, the fief's orders, is confirmed done, cancelled, filled or
// reconciled, and while a reservation is still open, since a fill the broker
// confirmed may still be reported for it. Afterwards nothing is booked to the
// fief. It is idempotent: once the holdings are handed over, it changes
// nothing and returns the fief and what it handed over, with the first time.
func (f *Fief) HandOver(at time.Time, orders []BrokerOrder) (Fief, Holdings, error) {
	if !f.HandedOverAt.IsZero() && f.State == StateRevoked {
		return *f, f.HandedOver, nil
	}
	if err := f.budgetOpen(StateRevoked); err != nil {
		return Fief{}, Holdings{}, err
	}
	if at.IsZero() {
		return Fief{}, Holdings{}, fmt.Errorf("%w: a hand-over needs its time", ErrInvalidFief)
	}
	if err := f.settledOrders(orders); err != nil {
		return Fief{}, Holdings{}, err
	}
	usage := f.Budget.Usage()
	held := Holdings{Units: f.Budget.Holdings(), Cost: f.Budget.cost, ExitReserve: usage.ExitReserve}
	next := *f
	next.Budget = f.Budget.clone()
	next.Budget.units = nil
	next.Budget.exit = nil
	next.Budget.lack = nil
	next.Budget.cost = f.Budget.zero()
	next.HandedOverAt = at
	next.HandedOver = held
	return next, held, nil
}

// Reserve holds a buy's notional and the exit-fee reserve of its units, as
// fees estimates it. Only an active fief reserves (D-239), and not one in
// draft_only mode, which fails with ErrDraftOnly; Budget.Reserve says the
// rest.
func (f *Fief) Reserve(id ReservationID, r *BuyReservation, fees FeeSchedule) (Fief, error) {
	return f.withReservation(func(b *Budget) (Budget, error) { return b.Reserve(id, r, fees) })
}

// ReserveSale holds a sale's units and its estimated fee. Only an active fief
// reserves, and not one in draft_only mode, so a suspended or revoked fief
// starts no sale of its agent's: only the owner's sell-all (SellAll) sells
// from one; Budget.ReserveSale says the rest.
func (f *Fief) ReserveSale(id ReservationID, s *SaleReservation, fees FeeSchedule) (Fief, error) {
	return f.withReservation(func(b *Budget) (Budget, error) { return b.ReserveSale(id, s, fees) })
}

// Commit books a fill of a buy. It works in every state an order can still
// be at the broker in, active, suspended and revoked until the hand-over,
// since a fill the broker made has to be booked, also once its order is
// committed or its reservation released (D-247). A fief that is over, handed
// over or closed, can't take it: the fill comes back with Booking.OutsideFief,
// for the caller to book to the account outside any fief, and the fief as it
// was. A fill that raises a breach other than BreachFeePastReservation
// suspends an active fief, for a lease breach or a reconciliation mismatch as
// SuspensionFor says (D-239), and every breach it raises joins the fief's
// history (Fief.Breaches), in any state. A fill already booked changes
// nothing, after the hand-over too, and comes back Repeated; Budget.Commit
// says the rest.
func (f *Fief) Commit(id ReservationID, p *Purchase, fees FeeSchedule) (Fief, Booking, error) {
	if f.outside(p.ID) {
		return f.leaveOutside(f.Budget.checkPurchase(p), p.Breaches)
	}
	return f.book(p.ID, func(b *Budget) (Budget, Booking, error) { return b.Commit(id, p, fees) })
}

// Sell books a fill of a sale, in the same states as Commit and with the same
// suspension on a breach: a sale of more units than the fief holds
// (BreachPastHoldings), or whose fee passes the fee schedule
// (BreachPastFeeSchedule), suspends it for a reconciliation mismatch;
// Budget.Sell says the rest.
func (f *Fief) Sell(id ReservationID, s *Sale, fees FeeSchedule) (Fief, Booking, error) {
	if f.outside(s.ID) {
		return f.leaveOutside(f.Budget.checkSale(s), s.Breaches)
	}
	return f.book(s.ID, func(b *Budget) (Budget, Booking, error) { return b.Sell(id, s, fees) })
}

// Release ends a reservation, in the same states as Commit, since a
// cancellation always goes through. It never raises the usage, so it never
// breaches the lease or suspends the fief; Budget.Release says the rest.
func (f *Fief) Release(id ReservationID) (Fief, Released, error) {
	return f.release(func(b *Budget) (Budget, Released, error) { return b.Release(id) })
}

// ReleaseUnfilled releases what a confirmed cancel left unfilled of a
// reservation's order, in the same states as Release, and like it never
// suspends the fief; Budget.ReleaseUnfilled says the rest.
func (f *Fief) ReleaseUnfilled(id ReservationID, u *Unfilled) (Fief, Released, error) {
	return f.release(func(b *Budget) (Budget, Released, error) { return b.ReleaseUnfilled(id, u) })
}

// Raise suspends an active fief for breaches the execution context found
// outside a fill, such as a cancel's confirmation of more units than its order
// had (BreachPastOrder), for the cause SuspensionFor names, and records them on
// its history with no fill. A fief in any other state is only recorded, and
// no breach leaves it as it is, as for a fill. A breach outside the set fails
// with ErrInvalidFief.
func (f *Fief) Raise(breaches []Breach) (Fief, error) {
	if err := checkBreaches(breaches); err != nil {
		return Fief{}, fmt.Errorf("%w: %w", ErrInvalidFief, err)
	}
	return f.withBudget(&f.Budget, breaches, "")
}

// TopUp books a top-up the owner approved for an active or suspended fief:
// it fills the shortfall and never raises the lease; Budget.TopUp says the
// rest. What fills the shortfall moves into the fief, so it needs the fief's
// valuation now and returns it scaled (Valuation.Flow, D-272), which refuses it
// for a fief whose value is zero (ErrNoValue). It never makes a suspended fief
// active.
func (f *Fief) TopUp(amount kernel.Money, now *Valuation) (Fief, ToppedUp, error) {
	if err := f.budgetOpen(StateActive, StateSuspended); err != nil {
		return Fief{}, ToppedUp{}, err
	}
	budget, did, err := f.topUp(amount, now)
	if err != nil {
		return Fief{}, ToppedUp{}, err
	}
	next := *f
	next.Budget = budget
	return next, did, nil
}

// topUp returns the fief's budget after a top-up of amount, what of it was more
// than the shortfall, and the valuation now scaled by the rest of it.
func (f *Fief) topUp(amount kernel.Money, now *Valuation) (Budget, ToppedUp, error) {
	budget, rest, err := f.Budget.TopUp(amount)
	if err != nil {
		return Budget{}, ToppedUp{}, err
	}
	after, err := f.flowIn(now, difference(amount, rest))
	if err != nil {
		return Budget{}, ToppedUp{}, err
	}
	return budget, ToppedUp{Rest: rest, Now: after}, nil
}

// reactivated returns the suspended fief active again in the mode and with the
// settings of r, or its own. It fails without the owner's approval, for a mode
// its account doesn't allow, for settings or rules a new fief couldn't have, and for a
// drawdown limit not wide enough.
func (f *Fief) reactivated(r *Reactivation) (Fief, error) {
	next, err := f.move(EventReapprove)
	if err != nil {
		return Fief{}, err
	}
	if r.Approval == "" {
		return Fief{}, fmt.Errorf("%w: a reactivation", ErrApprovalNeeded)
	}
	if r.Mode != "" {
		next.Mode = r.Mode
	}
	if err := next.Mode.AllowedOn(r.Account); err != nil {
		return Fief{}, err
	}
	if r.Settings != nil {
		if err := r.Settings.check(f.Budget.Lease()); err != nil {
			return Fief{}, err
		}
		next.Budget = f.Budget.clone()
		next.Budget.gains, next.Budget.ceiling, next.DrawdownLimit = r.Settings.Gains, r.Settings.Ceiling, r.Settings.DrawdownLimit
	}
	if r.Rules != nil {
		if err := r.Rules.To.checkFor(f); err != nil {
			return Fief{}, err
		}
	}
	return next, f.limitWidened(next.DrawdownLimit, r.Now)
}

// outside says whether the fief is over, closed or its holdings handed over,
// so that the fill id, not booked to it yet, is outside it.
func (f *Fief) outside(id FillID) bool {
	return (f.State == StateClosed || !f.HandedOverAt.IsZero()) && !f.Budget.repeated(id)
}

// leaveOutside returns the fief as it is and the booking of a fill outside it,
// for which the caller found breaches, or bad, what makes it no fill.
func (f *Fief) leaveOutside(bad error, breaches []Breach) (Fief, Booking, error) {
	if bad != nil {
		return Fief{}, Booking{}, bad
	}
	return *f, Booking{Swept: f.Budget.zero(), Compounded: f.Budget.zero(), Breaches: slices.Clone(breaches), OutsideFief: true}, nil
}

// limitWidened fails with ErrLimitNotWider unless limit is wider than the fief's
// fall now (D-267).
func (f *Fief) limitWidened(limit kernel.Decimal, now *Valuation) error {
	if now == nil {
		return fmt.Errorf("%w: a reactivation needs the fief's peak and value", ErrInvalidAmount)
	}
	if err := now.check(f.Budget.Lease().Currency()); err != nil {
		return err
	}
	if now.fell(limit) {
		return ErrLimitNotWider
	}
	return nil
}

// withReservation applies a reservation to an active fief's budget, unless
// the fief records drafts only.
func (f *Fief) withReservation(op func(*Budget) (Budget, error)) (Fief, error) {
	if f.State != StateActive {
		return Fief{}, fmt.Errorf("%w: %s", ErrNotActive, f.State)
	}
	if f.Mode == ModeDraftOnly {
		return Fief{}, ErrDraftOnly
	}
	budget, err := op(&f.Budget)
	if err != nil {
		return Fief{}, err
	}
	next := *f
	next.Budget = budget
	return next, nil
}

// book applies the fill id to the budget and suspends an active fief whose
// fill breached the lease. A fill already booked changes nothing.
func (f *Fief) book(id FillID, op func(*Budget) (Budget, Booking, error)) (Fief, Booking, error) {
	if f.Budget.repeated(id) {
		return *f, Booking{Swept: f.Budget.zero(), Compounded: f.Budget.zero(), Repeated: true}, nil
	}
	if err := f.budgetOpen(StateActive, StateSuspended, StateRevoked); err != nil {
		return Fief{}, Booking{}, err
	}
	budget, booking, err := op(&f.Budget)
	if err != nil {
		return Fief{}, Booking{}, err
	}
	next, err := f.withBudget(&budget, booking.Breaches, id)
	if err != nil {
		return Fief{}, Booking{}, err
	}
	return next, booking, nil
}

// release applies a release to the budget. A release raises no breach, so it
// never suspends the fief.
func (f *Fief) release(op func(*Budget) (Budget, Released, error)) (Fief, Released, error) {
	if err := f.budgetOpen(StateActive, StateSuspended, StateRevoked); err != nil {
		return Fief{}, Released{}, err
	}
	budget, released, err := op(&f.Budget)
	if err != nil {
		return Fief{}, Released{}, err
	}
	next := *f
	next.Budget = budget
	return next, released, nil
}

// withBudget returns the fief with budget and breaches, raised by the fill
// fill, on its history, suspended for the cause they call for (SuspensionFor)
// if it is active and they call for one. A fief suspended for a lease breach
// whose new breaches call for a reconciliation mismatch takes the mismatch as
// its headline, which takes precedence; any other cause stays.
func (f *Fief) withBudget(budget *Budget, breaches []Breach, fill FillID) (Fief, error) {
	next := *f
	next.Budget = *budget
	next.Breaches = slices.Clone(f.Breaches)
	for _, b := range breaches {
		next.Breaches = append(next.Breaches, BreachRecord{Kind: b, Cause: b.Cause(), Fill: fill})
	}
	why, ok := SuspensionFor(breaches)
	switch {
	case !ok:
		return next, nil
	case f.State == StateActive:
		return next.Suspend(why)
	case f.State == StateSuspended && f.Suspension == SuspensionLeaseBreach && why == SuspensionReconciliation:
		next.Suspension = why
	}
	return next, nil
}

// settledOrders fails with ErrNotSettled unless every one of orders is
// confirmed done and the fief holds no reservation: what a hand-over and a
// reactivation need of the fief's books.
func (f *Fief) settledOrders(orders []BrokerOrder) error {
	for _, o := range orders {
		if !o.Confirmed() {
			return fmt.Errorf("%w: an order is not confirmed done", ErrNotSettled)
		}
	}
	if len(f.Budget.reservations) > 0 {
		return fmt.Errorf("%w: a reservation is still open", ErrNotSettled)
	}
	return nil
}

// move applies event to the fief's state, and clears the cause of a
// suspension once the fief leaves suspended, and that of a voided approval once it
// leaves proposed.
func (f *Fief) move(event Event) (Fief, error) {
	to, err := Transition(f.State, event)
	if err != nil {
		return Fief{}, err
	}
	next := *f
	next.State = to
	if to != StateSuspended {
		next.Suspension = ""
	}
	if to != StateProposed {
		next.Voided = ""
	}
	return next, nil
}

// budgetOpen fails with ErrBudgetClosed unless the fief is in one of states
// and has not handed its holdings over.
func (f *Fief) budgetOpen(states ...State) error {
	if !slices.Contains(states, f.State) || !f.HandedOverAt.IsZero() {
		return fmt.Errorf("%w: %s", ErrBudgetClosed, f.State)
	}
	return nil
}
