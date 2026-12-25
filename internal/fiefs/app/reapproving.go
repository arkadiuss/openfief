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

	// Lease is the fief's lease, which a reactivation doesn't change.
	Lease      kernel.Money
	Suspension SuspensionSeen
	// Was is what the fief was suspended with, and To what it is active again with.
	Was, To Autonomy
	// TopUp is zero for none.
	TopUp   kernel.Money
	Restore bool
	Worth   WorthSeen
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
	fiefs.Valuation

	// Fall is how far the value was below the peak, in percent (Valuation.FallPercent).
	Fall kernel.Decimal
	At   time.Time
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

// Same reports whether r and s say the same but for what the fief was worth when the owner
// was asked, which moves with every price.
func (r *Reapproval) Same(s *Reapproval) bool {
	return r.Leased == s.Leased && r.Suspension == s.Suspension && sameMoney(r.Lease, s.Lease) &&
		r.Was.same(&s.Was) && r.To.same(&s.To) && sameMoney(r.TopUp, s.TopUp) && r.Restore == s.Restore &&
		slices.EqualFunc(r.Orders, s.Orders, func(a, b SettledOrder) bool { return a.same(&b) }) &&
		slices.EqualFunc(r.Fills, s.Fills, func(a, b AnsweredFill) bool { return a.same(&b) })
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
// difference with its broker was confirmed since, and when they settled more by hand. What
// the fief is worth may have moved: the domain compares the limit with what it is now, and
// approve is given what the owner saw.
func (a *Asking) TakeReapproval(ctx context.Context, by fiefs.Approval, signed *Reapproval, approve func(context.Context, *Reapproval) error) error {
	c := a.reapproval(signed.Fief, &ReapprovalTerms{
		Mode: signed.To.Mode, Gains: signed.To.Gains, Ceiling: signed.To.Ceiling, DrawdownLimit: signed.To.DrawdownLimit,
		TopUp: signed.TopUp, Restore: signed.Restore,
	}, &signed.Worth)
	if err := take(ctx, a, by, signed, c, approve); err != nil {
		return fmt.Errorf("taking the approval that makes a fief active again: %w", err)
	}
	return nil
}

// reapproval is making the fief id active again on the terms. seen is what the owner saw
// the fief worth, nil before they were asked.
func (a *Asking) reapproval(id fiefs.ID, terms *ReapprovalTerms, seen *WorthSeen) *asked[Reapproval] {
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
			out := &Reapproval{
				Leased: leased(r), Lease: r.Fief.Budget.Lease().Amount(),
				Suspension: SuspensionSeen{Cause: r.Fief.Suspension, Change: r.Version, Breaches: len(r.Fief.Breaches), Differences: judged.Differences},
				Was:        Autonomy{Mode: r.Fief.Mode, DrawdownLimit: r.Fief.DrawdownLimit},
				TopUp:      terms.TopUp, Restore: terms.Restore, Orders: judged.Orders, Fills: judged.Fills,
			}
			out.Was.Gains, out.Was.Ceiling = gainsOf(r)
			out.To = terms.on(&out.Was)
			if seen != nil {
				out.Worth = *seen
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

// worth returns what the fief of r is worth now.
func (a *Asking) worth(ctx context.Context, r *Record) (WorthSeen, error) {
	now, err := a.fiefs.Valuation(ctx, r)
	if err != nil {
		return WorthSeen{}, err
	}
	fall, err := now.FallPercent()
	if err != nil {
		return WorthSeen{}, fmt.Errorf("measuring the fall: %w", err)
	}
	at, err := a.fiefs.now(ctx)
	if err != nil {
		return WorthSeen{}, err
	}
	return WorthSeen{Valuation: now, Fall: fall, At: at.UTC().Truncate(time.Second)}, nil
}

// reactivation returns r as the domain takes it, on the owner's approval by.
func (r *Reapproval) reactivation(by fiefs.Approval) *fiefs.Reactivation {
	out := &fiefs.Reactivation{
		Approval: by, Mode: r.To.Mode, TopUp: r.TopUp, Restore: r.Restore,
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
