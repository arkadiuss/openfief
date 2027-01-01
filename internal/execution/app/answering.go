package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

var (
	// ErrNotKept reports an answer to a fill that isn't kept for the fief.
	ErrNotKept = errors.New("no such fill is kept for the fief")
	// ErrAwaitsRepair reports an answer to a fill that is kept only because rows of the
	// fief can't be read (WhyUnreadable): it is booked once they are repaired
	// (BudgetLedger.BookKept).
	ErrAwaitsRepair = errors.New("the fill waits for damaged rows to be repaired")
)

// KeptAnswer is the owner's answer that a kept fill isn't the fief's.
type KeptAnswer struct {
	Fief    fiefs.ID
	Fill    KeptName
	Session fiefsapp.OwnerSessionID
	At      time.Time
}

// Answered is what the owner's answer to a kept fill did. Repeated says that it was given
// before, so nothing changed. Waits says that the fill may still be of another fief's
// order, so that nothing is booked until it has the answer for that one too. Booked says
// that the fill is booked on its account now, outside any fief; when neither is set, the
// fill can't be booked as it stands, and a comparison shows what it changed.
type Answered struct {
	Repeated, Waits, Booked bool
}

// NotTheFiefs records the owner's answer to a kept fill that may be the fief's
// (Store.Unresolved): it isn't (D-294). That ends the keeping for this fief: its orders
// can be settled and it can be approved again, by an approval that names the fill
// (ByHand), handed over or closed. The fill stays kept as a record, with the answer.
//
// It is booked on the account it names, outside any fief, once every fief it may be of
// has the answer and if it can be as it stands: what the broker said names the instrument
// and the side, it has a time, and no other fill has its execution ID. Nothing is made up
// for one that lacks any of that. A later report of the same fill in order is still
// booked to the order it names, if the fill isn't booked by then.
//
// session is the ID of the owner's session, which the caller authenticated: it fails with
// fiefs.ErrOwnerNeeded without. It fails with ErrNotKept for a fill that isn't kept for the
// fief, and with ErrAwaitsRepair for one that only waits for damaged rows.
func (l *BudgetLedger) NotTheFiefs(ctx context.Context, fief fiefs.ID, fill *KeptName, session fiefsapp.OwnerSessionID) (Answered, error) {
	if _, err := session.Actor(); err != nil {
		return Answered{}, fmt.Errorf("answering for a kept fill: %w", err)
	}
	var out Answered
	err := l.fiefs.InTx(ctx, func(ctx context.Context) error {
		var err error
		out, err = l.answer(ctx, &KeptAnswer{Fief: fief, Fill: *fill, Session: session})
		return err
	})
	if err != nil {
		return Answered{}, fmt.Errorf("answering for a kept fill: %w", err)
	}
	return out, nil
}

// answer is NotTheFiefs in the transaction ctx carries.
func (l *BudgetLedger) answer(ctx context.Context, a *KeptAnswer) (Answered, error) {
	kept, held, err := l.holdConcerned(ctx, a)
	if err != nil {
		return Answered{}, err
	}
	names, err := l.store.Unresolved(ctx, a.Fief)
	if err != nil {
		return Answered{}, fmt.Errorf("reading the kept fills: %w", err)
	}
	if !slices.Contains(names, a.Fill) {
		return l.answeredBefore(ctx, a)
	}
	if !slices.ContainsFunc(kept, func(u UnbookedFill) bool { return u.name() == a.Fill && u.Why != WhyUnreadable }) {
		return Answered{}, ErrAwaitsRepair
	}
	if a.At, err = l.now(ctx); err != nil {
		return Answered{}, err
	}
	if err = l.store.KeepAnswer(ctx, a); err != nil {
		return Answered{}, fmt.Errorf("keeping the answer: %w", err)
	}
	events := []fiefsapp.Event{{
		Kind: fiefsapp.KindKeptFillNotTheFiefs, Fief: a.Fief, Intent: string(a.Fill.Intent), Fill: a.Fill.Fill, Session: a.Session, At: a.At,
	}}
	out, err := l.bookAnswered(ctx, a, kept, held)
	if err != nil {
		return Answered{}, err
	}
	if out.Booked {
		events = append(events, fiefsapp.Event{Kind: fiefsapp.KindKeptFillBookedOutside, Account: a.Fill.Account, Fill: a.Fill.Fill, Session: a.Session, At: a.At})
	}
	return out, l.publish(ctx, events)
}

// answeredBefore is what answer returns for a fill that isn't kept for the fief any more.
func (l *BudgetLedger) answeredBefore(ctx context.Context, a *KeptAnswer) (Answered, error) {
	before, err := l.store.HasAnswer(ctx, a.Fief, &a.Fill)
	if err != nil {
		return Answered{}, fmt.Errorf("reading the answers: %w", err)
	}
	if !before {
		return Answered{}, ErrNotKept
	}
	return Answered{Repeated: true}, nil
}

// holdConcerned locks the answer's fief and every other one that a kept report of the fill
// may be of (hold), and returns the reports and the fiefs. Two answers for one fill never
// miss each other so.
func (l *BudgetLedger) holdConcerned(ctx context.Context, a *KeptAnswer) ([]UnbookedFill, []fiefs.ID, error) {
	kept, err := l.store.KeptReports(ctx, a.Fill.Account, a.Fill.Fill)
	if err != nil {
		return nil, nil, fmt.Errorf("reading the kept fill: %w", err)
	}
	ids := []fiefs.ID{a.Fief}
	for i := range kept {
		owners, failed := l.store.Owners(ctx, &kept[i].Order)
		if failed != nil {
			return nil, nil, fmt.Errorf("finding the order's fief: %w", failed)
		}
		ids = append(ids, owners...)
		if id := kept[i].Intent.Fief; id != "" {
			ids = append(ids, id)
		}
	}
	held, err := l.hold(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	if kept, err = l.store.KeptReports(ctx, a.Fill.Account, a.Fill.Fill); err != nil {
		return nil, nil, fmt.Errorf("reading the kept fill: %w", err)
	}
	return kept, held, nil
}

// bookAnswered books the fill outside any fief once no report of it is kept for one of the
// held fiefs any more, if it can be booked.
func (l *BudgetLedger) bookAnswered(ctx context.Context, a *KeptAnswer, kept []UnbookedFill, held []fiefs.ID) (Answered, error) {
	for _, id := range held {
		names, err := l.store.Unresolved(ctx, id)
		if err != nil {
			return Answered{}, fmt.Errorf("reading the kept fills: %w", err)
		}
		if slices.ContainsFunc(names, func(n KeptName) bool { return n.Fill == a.Fill.Fill && n.Account == a.Fill.Account }) {
			return Answered{Waits: true}, nil
		}
	}
	f, whole := outsideOf(kept)
	if !whole {
		return Answered{}, nil
	}
	booked, err := l.store.BookOutside(ctx, f, a.At)
	if errors.Is(err, fiefsapp.ErrFillElsewhere) {
		return Answered{}, nil
	}
	if err != nil {
		return Answered{}, fmt.Errorf("booking the fill outside any fief: %w", err)
	}
	return Answered{Booked: booked}, nil
}

// outsideOf returns the fill as it is to be booked on its account, kept being every report
// kept of it, and says whether it can be: each report says all that was traded, and
// the same.
func outsideOf(kept []UnbookedFill) (*OutsideFill, bool) {
	var out *OutsideFill
	for i := range kept {
		u := &kept[i]
		f := &OutsideFill{
			Account: u.Order.Account, BrokerID: u.Order.BrokerID, Instrument: u.Order.Instrument, Side: u.Order.Side, Fill: u.Fill, Answered: true,
		}
		if !f.whole() || (out != nil && !f.same(out)) {
			return nil, false
		}
		out = f
	}
	return out, out != nil
}

// same says whether f and o say the same of a fill of one ID and account.
func (f *OutsideFill) same(o *OutsideFill) bool {
	a, b := &f.Fill, &o.Fill
	return f.BrokerID == o.BrokerID && f.Instrument == o.Instrument && f.Side == o.Side &&
		a.Quantity.Equal(b.Quantity) && a.Price.Equal(b.Price) && a.Fee.Equal(b.Fee) && a.At.Equal(b.At)
}
