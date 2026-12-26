package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Reapproval is making a suspended fief active again as the owner is asked to approve it:
// in one approval its mode and its settings (D-270), a top-up and the restoring of its
// exit-fee reserve if they ask for them (D-236, D-241), and what rests on their word alone
// (D-292, D-294).
type Reapproval struct {
	Leased

	// Install is the install of the agent's plugin that the fief is leased to from then on.
	Install AgentInstall

	// Lease is the fief's lease, which a reactivation doesn't change.
	Lease      kernel.Money
	Suspension SuspensionSeen
	// Was is what the fief was suspended with, and To what it is active again with.
	Was, To Autonomy
	// TopUp is zero for none.
	TopUp   kernel.Money
	Restore bool
	// Rules is the rule set in force, zero for none. RuleChange is what the fief gets in its
	// place, looser or tighter, nil when it keeps the one it has.
	Rules      fiefs.RuleSet
	RuleChange *fiefs.RuleChange
	Worth      WorthSeen
	// Orders and Fills are what the owner settled by hand since the approval before.
	Orders []SettledOrder
	Fills  []AnsweredFill
}

// SuspensionSeen says which suspension of the fief the owner judged. A second one, for the
// same cause too, is another: the fief has changed at least twice by then, once to be
// active again and once to be suspended.
type SuspensionSeen struct {
	Cause fiefs.Suspension
	// Change is the number of the fief's last change (Record.Version). Whatever the fief
	// keeps, a breach or a fill booked while it is suspended included, is another by the
	// next.
	Change int64
	// Breaches is how many breaches the fief's history has.
	Breaches int
	// Differences is how many differences between the fief's books and its broker were ever
	// confirmed. A suspended fief keeps none itself, so they are counted apart.
	Differences int
	// Compared is when the latest complete comparison of the books with the broker began,
	// zero when there never was one: how much what stands, or that nothing does, is worth.
	// The next one is no reason to ask again, so it is for the owner to read.
	Compared time.Time
	// Standing are those that this comparison still found, in a fixed order. None of them
	// keeps the owner from approving.
	Standing []StandingDifference
	// Kills is how many kills ever reached the fief's agent, its sleeve or everything. One
	// that came and was cleared while the fief was suspended changes nothing else.
	Kills int
}

// StandingDifference is a confirmed difference between the books and the broker that is
// still there.
type StandingDifference struct {
	// Kind is one of the execution context's.
	Kind string
	// Intent is the ID of the intent whose order it is about, and Order the broker's ID of an
	// order that isn't ours: any text, and empty for what the account holds.
	Intent, Order string
	Instrument    ledger.Instrument
	// Currency is set when it is about cash, and otherwise it is about units.
	Currency kernel.Currency
	// Short is how much less the broker has than the books, below zero when it has more. What
	// each of them has isn't said: it moves with every trade of the account's other fiefs. It
	// is zero when no amount says what differs.
	Short kernel.Decimal
	// Units and Limit are those of the order as it was sent, when the order itself is what
	// differs, and none otherwise.
	Units kernel.Quantity
	Limit kernel.Money
}

// Autonomy is a fief's mode with its settings.
type Autonomy struct {
	Mode  fiefs.Mode
	Gains fiefs.Gains
	// Ceiling is zero for a fief whose gains don't compound.
	Ceiling       kernel.Money
	DrawdownLimit kernel.Decimal
}

// WorthSeen is what the fief was worth when the owner was asked. It is for them to read:
// the limit is compared with what the fief is worth when the approval is taken (D-267).
type WorthSeen struct {
	Valued

	// Fall is how far the value was below the peak, in percent (Valuation.FallPercent).
	Fall kernel.Decimal
}

// SettledOrder is an order that the owner settled at what was booked of it.
type SettledOrder struct {
	// Intent is the ID of its intent, which the agent chose: any text.
	Intent     string
	Instrument ledger.Instrument
	// Sale says that it sells.
	Sale          bool
	Units, Filled kernel.Quantity
	Limit         kernel.Money
}

// AnsweredFill is a fill that the owner said isn't the fief's, as a broker's report of it
// says.
type AnsweredFill struct {
	// ID is its execution ID and Order the broker's ID of its order: any text, as is the
	// account it names.
	ID      fiefs.FillID
	Order   string
	Account ledger.AccountID
	// Side is buy or sell, and Instrument one, unless the report named none.
	Side       string
	Instrument ledger.Instrument
	Units      kernel.Quantity
	Price      kernel.Money
}

// Same reports whether r and s say the same but for what moves by itself: what the fief was
// worth when the owner was asked, and when its books were last compared with the broker.
func (r *Reapproval) Same(s *Reapproval) bool {
	return r.Leased == s.Leased && r.Install.same(&s.Install) && r.Suspension.same(&s.Suspension) && r.sameTerms(s) &&
		slices.EqualFunc(r.Orders, s.Orders, func(a, b SettledOrder) bool { return a.same(&b) }) &&
		slices.EqualFunc(r.Fills, s.Fills, func(a, b AnsweredFill) bool { return a.same(&b) })
}

// sameTerms reports whether r and s leave the fief with the same.
func (r *Reapproval) sameTerms(s *Reapproval) bool {
	return sameMoney(r.Lease, s.Lease) && r.Was.same(&s.Was) && r.To.same(&s.To) && sameMoney(r.TopUp, s.TopUp) && r.Restore == s.Restore &&
		r.Rules.Equal(&s.Rules) && sameRuleChange(r.RuleChange, s.RuleChange)
}

// same leaves out when the books were compared last.
func (n *SuspensionSeen) same(m *SuspensionSeen) bool {
	return n.Cause == m.Cause && n.Change == m.Change && n.Breaches == m.Breaches && n.Differences == m.Differences && n.Kills == m.Kills &&
		slices.EqualFunc(n.Standing, m.Standing, func(a, b StandingDifference) bool { return a.same(&b) })
}

func (d *StandingDifference) same(e *StandingDifference) bool {
	return d.Kind == e.Kind && d.Intent == e.Intent && d.Order == e.Order && d.Instrument == e.Instrument &&
		d.Currency.Equal(e.Currency) && d.Short.Equal(e.Short) && d.Units.Equal(e.Units) && sameMoney(d.Limit, e.Limit)
}

func (a *Autonomy) same(b *Autonomy) bool {
	return a.Mode == b.Mode && a.Gains == b.Gains && sameMoney(a.Ceiling, b.Ceiling) && a.DrawdownLimit.Equal(b.DrawdownLimit)
}

func (o *SettledOrder) same(p *SettledOrder) bool {
	return o.Intent == p.Intent && o.Instrument == p.Instrument && o.Sale == p.Sale &&
		o.Units.Equal(p.Units) && o.Filled.Equal(p.Filled) && sameMoney(o.Limit, p.Limit)
}

func (f *AnsweredFill) same(g *AnsweredFill) bool {
	return f.ID == g.ID && f.Order == g.Order && f.Account == g.Account && f.Side == g.Side && f.Instrument == g.Instrument &&
		f.Units.Equal(g.Units) && sameMoney(f.Price, g.Price)
}

// Judged is what the budget ledger keeps of a fief that the owner judges when they approve
// it again, beside the fief itself.
type Judged struct {
	Orders      []SettledOrder
	Fills       []AnsweredFill
	Differences int
	// Compared is when the latest complete comparison began, and Standing what it found.
	Compared time.Time
	Standing []StandingDifference
}

// Reactivator makes a suspended fief active again, which the execution context does, in the
// transaction ctx carries.
type Reactivator interface {
	// Judged returns what the owner has to judge of the fief: every order and every fill
	// they settled by hand since the approval before, in a fixed order.
	Judged(ctx context.Context, id fiefs.ID) (Judged, error)
	// Reactivate makes the fief active again as r says, or fails with ErrAskedOtherwise
	// when r names anything else than what the owner settled by hand.
	Reactivate(ctx context.Context, id fiefs.ID, r *fiefs.Reactivation) error
}

// ReapprovalTerms are the owner's terms for making a suspended fief active again. A setting
// left empty stays as it is.
type ReapprovalTerms struct {
	Mode          fiefs.Mode
	Gains         fiefs.Gains
	Ceiling       kernel.Money
	DrawdownLimit kernel.Decimal
	// TopUp is zero for none.
	TopUp   kernel.Money
	Restore bool
	// Rules is another rule set, nil for the one it has. A fief with none in force needs it.
	Rules *fiefs.RuleChange
}

// on returns what a fief that was w is with the terms.
func (t *ReapprovalTerms) on(w *Autonomy) Autonomy {
	out := Autonomy{Mode: cmp.Or(t.Mode, w.Mode), Gains: cmp.Or(t.Gains, w.Gains), Ceiling: t.Ceiling, DrawdownLimit: t.DrawdownLimit}
	if out.Ceiling.IsZero() && out.Gains == fiefs.GainsCompound {
		out.Ceiling = w.Ceiling
	}
	if out.DrawdownLimit.IsZero() {
		out.DrawdownLimit = w.DrawdownLimit
	}
	return out
}

// AskReapproval asks for the approval of making the suspended fief id active again on the
// terms. What the owner settled by hand since the approval before is put before them with
// it.
func (a *Asking) AskReapproval(ctx context.Context, owner OwnerSessionID, id fiefs.ID, terms *ReapprovalTerms) (RequestID, error) {
	out, err := ask(ctx, a, owner, a.reapproval(id, terms, nil), a.requests.RequestReapproval)
	if err != nil {
		return "", fmt.Errorf("asking to make a fief active again: %w", err)
	}
	return out, nil
}

// TakeReapproval is TakeNewFief for making a fief active again. It fails with
// ErrAskedOtherwise when anything of the fief changed since the owner was asked, when a
// difference with its broker was confirmed, grew, shrank or went away since, when a kill
// reached it since, though it was cleared, and when they settled more by hand. What
// the fief is worth may have moved: the domain compares the limit with what it is now, and
// approve is given what the owner saw.
func (a *Asking) TakeReapproval(ctx context.Context, by fiefs.Approval, signed *Reapproval, approve func(context.Context, *Reapproval) error) error {
	c := a.reapproval(signed.Fief, &ReapprovalTerms{
		Mode: signed.To.Mode, Gains: signed.To.Gains, Ceiling: signed.To.Ceiling, DrawdownLimit: signed.To.DrawdownLimit,
		TopUp: signed.TopUp, Restore: signed.Restore, Rules: signed.RuleChange,
	}, signed)
	if err := take(ctx, a, by, signed, c, approve); err != nil {
		return fmt.Errorf("taking the approval that makes a fief active again: %w", err)
	}
	return nil
}

// reapproval is making the fief id active again on the terms. seen is what the owner was
// shown, nil before they were asked: what of it moves by itself stays as they saw it.
func (a *Asking) reapproval(id fiefs.ID, terms *ReapprovalTerms, seen *Reapproval) *asked[Reapproval] {
	return &asked[Reapproval]{
		hold: func(ctx context.Context) (Record, error) {
			r, err := a.fiefs.Get(ctx, id)
			if err != nil {
				return Record{}, err
			}
			return a.hold(ctx, id, r.Sleeve, r.Fief.Account, fiefs.EventReapprove)
		},
		content: func(ctx context.Context, r *Record) (*Reapproval, error) {
			judged, err := a.ledger.Judged(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("reading what was settled by hand: %w", err)
			}
			kills, err := a.killsSeen(ctx, id)
			if err != nil {
				return nil, err
			}
			rules, err := RulesNow(ctx, a.fiefs.store, id)
			if err != nil {
				return nil, err
			}
			signed := ""
			if seen != nil {
				signed = seen.Install.UID
			}
			agent, err := a.fiefs.AgentInstall(ctx, r, signed)
			if err != nil {
				return nil, err
			}
			out := &Reapproval{
				Leased: leased(r), Install: agent.AgentInstall, Lease: r.Fief.Budget.Lease().Amount(),
				Suspension: SuspensionSeen{
					Cause: r.Fief.Suspension, Change: r.Version, Breaches: len(r.Fief.Breaches), Differences: judged.Differences,
					Compared: judged.Compared, Standing: judged.Standing, Kills: kills,
				},
				Was:   Autonomy{Mode: r.Fief.Mode, DrawdownLimit: r.Fief.DrawdownLimit},
				TopUp: terms.TopUp, Restore: terms.Restore, Rules: rules.Rules, RuleChange: terms.Rules, Orders: judged.Orders, Fills: judged.Fills,
			}
			out.Was.Gains, out.Was.Ceiling = gainsOf(r)
			out.To = terms.on(&out.Was)
			if seen != nil {
				out.Worth, out.Suspension.Compared = seen.Worth, seen.Suspension.Compared
				return out, nil
			}
			out.Worth, err = a.worth(ctx, r)
			return out, err
		},
		apply: func(ctx context.Context, c *Reapproval, by fiefs.Approval) error {
			return a.ledger.Reactivate(ctx, id, c.reactivation(by))
		},
		same: (*Reapproval).Same,
	}
}

// killsSeen returns how many kills ever reached the fief id, or fails with ErrKilled while
// one stands: the owner is told of that one, and not that something changed.
func (a *Asking) killsSeen(ctx context.Context, id fiefs.ID) (int, error) {
	standing, err := a.fiefs.store.KillsOver(ctx, id)
	if err != nil {
		return 0, fmt.Errorf("reading the kills: %w", err)
	}
	if stands := standing.Check(); stands != nil {
		return 0, stands
	}
	n, err := a.fiefs.store.CountKills(ctx, id)
	if err != nil {
		return 0, fmt.Errorf("counting the kills: %w", err)
	}
	return n, nil
}

// worth returns what the fief of r is worth now.
func (a *Asking) worth(ctx context.Context, r *Record) (WorthSeen, error) {
	now, err := a.fiefs.Valued(ctx, r)
	if err != nil {
		return WorthSeen{}, err
	}
	fall, err := now.FallPercent()
	if err != nil {
		return WorthSeen{}, fmt.Errorf("measuring the fall: %w", err)
	}
	return WorthSeen{Valued: now, Fall: fall}, nil
}

// reactivation returns r as the domain takes it, on the owner's approval by.
func (r *Reapproval) reactivation(by fiefs.Approval) *fiefs.Reactivation {
	out := &fiefs.Reactivation{
		Approval: by, AgentUID: r.Install.UID, Mode: r.To.Mode, TopUp: r.TopUp, Restore: r.Restore, Rules: r.RuleChange,
		Settings: &fiefs.Settings{Gains: r.To.Gains, Ceiling: r.To.Ceiling, DrawdownLimit: r.To.DrawdownLimit},
	}
	for i := range r.Orders {
		out.SettledOrders = append(out.SettledOrders, r.Orders[i].Intent)
	}
	for i := range r.Fills {
		// Several reports of one fill are one fill.
		if id := r.Fills[i].ID; !slices.Contains(out.AnsweredFills, id) {
			out.AnsweredFills = append(out.AnsweredFills, id)
		}
	}
	return out
}
