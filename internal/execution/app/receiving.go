package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// eventNotSent is the gateway's own kind of event: it never placed the order.
const eventNotSent BrokerEventKind = "not_sent"

// eventDone is another of its own: the broker's list shows that it is done with
// the order, though no event has said so, or the owner says it is.
const eventDone BrokerEventKind = "done"

// maxText is how long a name in an event may be to be stored. An index takes no
// longer ones than a few kilobytes.
const maxText = 256

// maxSaid is how long the text of an event that can't be read may be.
const maxSaid = 4096

// ReceiveEvents stores what the broker reported since, and books it. An event is
// stored, with the cursor that says it was read, before it is booked, and the
// ledger knows one it has, so a crash anywhere neither loses one nor books it
// twice. Each account's are read by themselves.
func (g *Gateway) ReceiveEvents(ctx context.Context) error {
	var (
		mu     sync.Mutex
		direct []ledger.AccountID
	)
	received := all(g.accounts.Trading(), func(account ledger.AccountID) error {
		traded, err := g.receive(ctx, account)
		if err != nil {
			return fmt.Errorf("receiving the events of an account: %w", err)
		}
		if traded {
			mu.Lock()
			defer mu.Unlock()
			direct = append(direct, account)
		}
		return nil
	})
	booked := g.book(ctx)
	return errors.Join(received, booked, all(direct, func(account ledger.AccountID) error {
		if _, err := g.ReconcileAccount(ctx, account); err != nil {
			return fmt.Errorf("reconciling an account traded on directly: %w", err)
		}
		return nil
	}))
}

// receive stores the account's events since the last. One of an order of ours that says
// nothing that can be booked is kept as unreadable, and announced: the broker may
// never report it again.
//
// A fill of any other order is a direct trade, since the account is kept for agents
// (D-280, D-281). It is booked on the account at once, outside any fief, and announced,
// and receive says whether there was one: the account is then compared before anything is
// sent. What else is reported of such an order moves nothing in the account and isn't kept.
func (g *Gateway) receive(ctx context.Context, account ledger.AccountID) (bool, error) {
	began := g.now().UTC()
	at, err := g.store.Reached(ctx, account)
	if err != nil {
		return false, fmt.Errorf("reading the cursor: %w", err)
	}
	call, cancel := context.WithTimeout(ctx, g.params.CallTimeout)
	defer cancel()
	events, next, err := g.broker.Events(call, account, at.Cursor)
	if err != nil {
		return false, fmt.Errorf("asking the broker: %w", err)
	}
	came, traded := sorted(account, events), false
	err = g.inTx(ctx, func(ctx context.Context) error {
		traded = false
		for i := range came.odd {
			if bad := g.keepUnreadable(ctx, account, &came.odd[i]); bad != nil {
				return bad
			}
		}
		for i := range came.direct {
			booked, bad := g.bookDirect(ctx, account, &came.direct[i])
			if bad != nil {
				return bad
			}
			traded = traded || booked
		}
		return g.store.Receive(ctx, account, &Reading{Events: came.ours, After: at.Cursor, Next: next, Began: began}, g.now().UTC())
	})
	if err != nil {
		return false, fmt.Errorf("storing the events: %w", err)
	}
	return traded, nil
}

// arrivals are the events of one reading by what becomes of them: ours are to be stored
// and booked, odd can only be kept, and direct are the fills of direct trades to book.
type arrivals struct{ ours, odd, direct []BrokerEvent }

// sorted sorts the events of the account. What is of an order that isn't ours and no fill is left out.
func sorted(account ledger.AccountID, events []BrokerEvent) arrivals {
	var out arrivals
	for i := range events {
		switch e, ours := events[i], events[i].Ref.Ours(); {
		case !ours && e.Kind != EventFill:
		case !ours && e.wellFormed() && e.outside(account).whole():
			out.direct = append(out.direct, e)
		case !ours || !e.wellFormed():
			out.odd = append(out.odd, e)
		default:
			e.Attempt = 0
			out.ours = append(out.ours, e)
		}
	}
	return out
}

// outside returns the fill e as it is to be booked on the account without an order of ours.
func (e *BrokerEvent) outside(account ledger.AccountID) *OutsideFill {
	return &OutsideFill{Account: account, BrokerID: e.BrokerID, Instrument: e.Instrument, Side: e.Side, Fill: e.Fill}
}

// bookDirect books the fill e of an order that isn't ours on the account, outside any
// fief, and announces it once. One whose execution ID another order has, or that names an
// order of ours though it lacks the reference, is kept as unreadable instead: whose it is
// can't be told.
func (g *Gateway) bookDirect(ctx context.Context, account ledger.AccountID, e *BrokerEvent) (bool, error) {
	at := g.now().UTC()
	booked, err := g.store.BookOutside(ctx, e.outside(account), at)
	if errors.Is(err, fiefsapp.ErrFillElsewhere) {
		return false, g.keepUnreadable(ctx, account, e)
	}
	if err != nil {
		return false, fmt.Errorf("booking a direct trade: %w", err)
	}
	if !booked {
		return false, nil
	}
	return true, g.publish(ctx, &fiefsapp.Event{Kind: fiefsapp.KindDirectTradeBooked, Account: account, Fill: e.Fill.ID, By: fiefsapp.PartyBroker, At: at})
}

// keepUnreadable stores an event that can't be booked, and announces it once.
func (g *Gateway) keepUnreadable(ctx context.Context, account ledger.AccountID, e *BrokerEvent) error {
	u, at := e.unreadable(), g.now().UTC()
	first, err := g.store.KeepUnreadable(ctx, account, u, at)
	if err != nil {
		return fmt.Errorf("keeping an event that can't be read: %w", err)
	}
	if !first {
		return nil
	}
	out := &fiefsapp.Event{Kind: fiefsapp.KindBrokerEventUnreadable, Account: account, By: fiefsapp.PartyBroker, At: at}
	p, err := g.store.PlacementOf(ctx, execution.ClientRef(u.Ref))
	if err != nil && !errors.Is(err, ErrNoPlacement) {
		return fmt.Errorf("reading the placement: %w", err)
	}
	out.Fief, out.Intent = p.Fief, string(p.Intent)
	return g.publish(ctx, out)
}

// unreadable returns e as it is kept when it can't be booked.
func (e *BrokerEvent) unreadable() *Unreadable {
	says := fmt.Sprintf("order %q for %s at %s, %s %q, fill %q of %s at %s fee %s on %s, filled %s, reference %q at %s",
		e.BrokerID, e.Quantity, e.Limit, e.Side, e.Instrument.String(), e.Fill.ID, e.Fill.Quantity, e.Fill.Price, e.Fill.Fee, e.Fill.At, e.Filled, e.Reference, e.At)
	hash := sha256.Sum256([]byte(string(e.Ref) + "\x00" + string(e.Kind) + "\x00" + says))
	return &Unreadable{
		Hash: hex.EncodeToString(hash[:]), Ref: storedText(string(e.Ref), maxText), Kind: storedText(string(e.Kind), maxText), Says: storedText(says, maxSaid),
	}
}

// storedText returns s as the database takes it, and at most limit bytes of it.
func storedText(s string, limit int) string {
	s = strings.ReplaceAll(s[:min(len(s), limit)], "\x00", "")
	return strings.ToValidUTF8(s, "")
}

// maxSaidDigits is how long the text of a number the broker says may be: with room for what
// it is added to, so that a sum is one the store reads back too.
const maxSaidDigits = kernel.MaxDecimalBytes / 2

// numbersFit says whether the numbers, which the broker said, can be stored.
func numbersFit(said ...kernel.Decimal) bool {
	return !slices.ContainsFunc(said, func(d kernel.Decimal) bool { return len(d.String()) > maxSaidDigits })
}

// storable says whether the database takes the event's names and numbers. A time it
// doesn't take is left out when it is stored.
func (e *BrokerEvent) storable() bool {
	if !numbersFit(e.Quantity.Decimal(), e.Limit.Amount(), e.Filled.Decimal(), e.Fill.Quantity.Decimal(), e.Fill.Price.Amount(), e.Fill.Fee.Amount()) {
		return false
	}
	return !slices.ContainsFunc([]string{string(e.Ref), string(e.BrokerID), string(e.Fill.ID), e.Reference, e.Instrument.Symbol}, func(s string) bool { return !storableText(s) })
}

// storableText says whether the database takes the text as it is, and an index too.
func storableText(s string) bool {
	return len(s) <= maxText && utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

// wellFormed says whether e can be stored and booked. The order it names, or that
// it has none, is the ledger's to judge.
func (e *BrokerEvent) wellFormed() bool {
	return e.Quantity.Sign() >= 0 && e.Limit.Sign() >= 0 && e.storable() && e.whole()
}

// whole says whether e says what makes it an event of its kind: only a fill can do
// without the order's limit price, since the ledger has it. What else a fill lacks is
// the ledger's to judge too, which keeps it.
func (e *BrokerEvent) whole() bool {
	switch e.Kind {
	case EventAccepted:
		return e.BrokerID != "" && !e.Limit.Currency().IsZero()
	case EventRejected:
		return true
	case EventFill:
		return checkIsFill(&e.Fill) == nil
	case EventCancelled:
		return e.BrokerID != "" && !e.Limit.Currency().IsZero() && e.Reference != "" && e.Filled.Sign() >= 0
	case eventNotSent, eventDone:
	}
	return false
}

// Key returns what makes e the event it is among those of its order: the broker
// may report it again. A fill's is all the ledger books of it, so that a report the
// broker repeats changed gets there: the ledger, which books each execution ID once,
// may have kept the first.
func (e *BrokerEvent) Key() string {
	switch e.Kind {
	case EventFill:
		f := &e.Fill
		return fmt.Sprintf("fill %q %s %s %s %s %q %s %s %q %q",
			f.ID, f.Quantity, f.Price, f.Fee, f.At.UTC().Format(time.RFC3339Nano), e.BrokerID, e.Quantity, e.Limit, e.Side, e.Instrument.String())
	case EventCancelled, eventDone:
		at := ""
		if !e.At.IsZero() {
			at = e.At.UTC().Format("2006-01-02T15:04:05.000000")
		}
		return strings.Join([]string{string(e.Kind), e.Filled.String(), at, e.Reference, string(e.BrokerID)}, " ")
	case EventAccepted:
		return "accepted " + string(e.BrokerID)
	case EventRejected:
		if e.Attempt > 0 {
			return "rejected " + strconv.Itoa(e.Attempt)
		}
	case eventNotSent:
	}
	return string(e.Kind)
}

// book books every event that waits. One that can't be booked now, as while the
// database fails, waits on and keeps none of the others, but for those of the same
// fief when another change holds that (fiefsapp.ErrBusy): each would wait as long.
// The next run books them.
func (g *Gateway) book(ctx context.Context) error {
	left := g.bookOf(ctx, func(*Received) bool { return true })
	return errors.Join(left.unbooked, left.uncancelled)
}

// leftToDo is what booking events left to the next run: unbooked is what kept events
// from being booked, and uncancelled what kept the orders of the fiefs they halted from
// being cancelled.
type leftToDo struct {
	unbooked, uncancelled error
}

// bookOf is book for the events that wanted picks.
func (g *Gateway) bookOf(ctx context.Context, wanted func(*Received) bool) leftToDo {
	waiting, err := g.store.ToBook(ctx)
	if err != nil {
		return leftToDo{unbooked: fmt.Errorf("listing the events to book: %w", err)}
	}
	waiting = slices.DeleteFunc(waiting, func(r Received) bool { return !wanted(&r) })
	var (
		failed        []error
		touched, busy []fiefs.ID
	)
	for i := range waiting {
		r := &waiting[i]
		fief, halts, err := g.bookUnless(ctx, r, busy)
		if err != nil {
			failed = append(failed, fmt.Errorf("booking an event of intent %q: %w", r.Intent, err))
		}
		if halts {
			// It may have stopped another fief than its own: look at them all.
			touched = append(touched, "")
		}
		switch {
		case fief == "":
		case errors.Is(err, fiefsapp.ErrBusy):
			busy = append(busy, fief)
		case err == nil && r.Kind != eventNotSent && !slices.Contains(touched, fief):
			touched = append(touched, fief)
		}
	}
	return leftToDo{unbooked: errors.Join(failed...), uncancelled: g.haltedBy(ctx, touched)}
}

// bookUnless books the event unless its fief is one of the busy, and returns the
// fief, or none when it left the event alone or it has none, and whether any fief may be
// halted by it.
func (g *Gateway) bookUnless(ctx context.Context, r *Received, busy []fiefs.ID) (fiefs.ID, bool, error) {
	fief, err := g.fiefOf(ctx, r)
	if err != nil || slices.Contains(busy, fief) {
		return "", false, err
	}
	rebooked, err := g.bookKept(ctx, r)
	if err != nil {
		return fief, rebooked, err
	}
	outcome, err := g.bookOne(ctx, r)
	return fief, rebooked || outcome == OutcomeKept, err
}

// bookOne books one event, records what became of it, and does what follows: the
// order is settled once it can be. Each step finds what is done already, so all of
// it can be repeated.
//
// A fill is never refused: receive lets none through that is no fill, and the ledger
// keeps what it can't book. So whatever error a fill meets, it isn't stored yet, also
// when the error says too why it wasn't booked.
func (g *Gateway) bookOne(ctx context.Context, r *Received) (EventOutcome, error) {
	outcome, err := g.toLedger(ctx, r)
	switch {
	case errors.Is(err, execution.ErrStaleConfirmation):
		outcome = OutcomeStale
	case r.Kind != EventFill && refused(err):
		outcome = OutcomeRefused
	case err != nil:
		return "", err
	}
	if bad := g.follow(ctx, r, outcome); bad != nil {
		return outcome, bad
	}
	return outcome, g.finish(ctx, r, outcome)
}

// fiefOf returns the fief of the event's intent, empty when it has none.
func (g *Gateway) fiefOf(ctx context.Context, r *Received) (fiefs.ID, error) {
	if r.Intent == "" {
		return "", nil
	}
	fief, err := g.intents.Fief(ctx, r.Intent)
	if err != nil {
		return "", fmt.Errorf("finding the intent: %w", err)
	}
	return fief, nil
}

// follow settles the event's order once it can be, and has one cancelled that the
// broker has just begun and the ledger is done with.
func (g *Gateway) follow(ctx context.Context, r *Received, outcome EventOutcome) error {
	var failed error
	if r.Intent != "" {
		failed = g.settle(ctx, r.Intent)
	}
	if outcome == OutcomeRefused && r.Kind == EventAccepted {
		failed = errors.Join(failed, g.stopAll(ctx, []OrderKey{{Account: r.Account, Ref: r.Ref}}, stopped()))
	}
	return failed
}

// finish records the event's outcome, and announces a refused one.
func (g *Gateway) finish(ctx context.Context, r *Received, outcome EventOutcome) error {
	at := g.now().UTC()
	err := g.inTx(ctx, func(ctx context.Context) error {
		first, err := g.store.Booked(ctx, r, outcome, at)
		if err != nil || !first || outcome != OutcomeRefused {
			return err //nolint:wrapcheck // wrapped below
		}
		e := &fiefsapp.Event{Kind: fiefsapp.KindBrokerEventRefused, Intent: string(r.Intent), Account: r.Account, By: fiefsapp.PartyBroker, At: at}
		if r.Intent != "" {
			if e.Fief, err = g.intents.Fief(ctx, r.Intent); err != nil {
				return fmt.Errorf("finding the intent: %w", err)
			}
		}
		return g.publish(ctx, e)
	})
	if err != nil {
		return fmt.Errorf("recording the event's outcome: %w", err)
	}
	return nil
}

// haltedBy has the orders cancelled of those of the fiefs that are halted, as a
// fill that breaches leaves its fief. An empty ID stands for every fief.
func (g *Gateway) haltedBy(ctx context.Context, touched []fiefs.ID) error {
	var (
		failed []error
		halted []fiefs.ID
	)
	for _, fief := range touched {
		found, err := g.fiefs.Halted(ctx, fief)
		if err != nil {
			failed = append(failed, fmt.Errorf("looking for a halt: %w", err))
		}
		for i := range found {
			if id := found[i].Fief; !slices.Contains(halted, id) {
				halted = append(halted, id)
			}
		}
	}
	return errors.Join(append(failed, g.stopFiefs(ctx, halted))...)
}

// refused says whether err means that the event can't be true of the order as the
// ledger has it, and never will be, rather than that something failed.
func refused(err error) bool {
	if errors.Is(err, fiefsapp.ErrBusy) {
		return false
	}
	for _, is := range []error{
		execution.ErrTransition, execution.ErrInvalidOrder, execution.ErrInvalidFill, execution.ErrInvalidConfirmation,
		execution.ErrCorrectionBounds, execution.ErrNoConfirmation, fiefs.ErrInvalidFill,
		ErrOtherAccount, ErrNoOrder, ErrNoPlacement,
	} {
		if errors.Is(err, is) {
			return true
		}
	}
	return false
}

// toLedger books the event to the ledger.
func (g *Gateway) toLedger(ctx context.Context, r *Received) (EventOutcome, error) {
	if r.Intent == "" && r.Kind != EventFill {
		return "", ErrNoPlacement
	}
	switch r.Kind {
	case EventAccepted:
		_, err := g.ledger.Accept(ctx, r.Intent, r.order())
		return OutcomeBooked, err
	case EventRejected:
		return g.rejected(ctx, r)
	case EventFill:
		return g.filled(ctx, r)
	case EventCancelled, eventDone:
		return g.cancelled(ctx, r)
	case eventNotSent:
		return g.notPlaced(ctx, r)
	}
	return "", fmt.Errorf("%w: an unknown kind of event", execution.ErrInvalidOrder)
}

// notPlaced releases an intent whose order was never placed, unless the broker's
// rejection did.
func (g *Gateway) notPlaced(ctx context.Context, r *Received) (EventOutcome, error) {
	over, err := g.neverWas(ctx, r)
	if err != nil || over {
		return OutcomeRepeated, err
	}
	return g.cancelled(ctx, r)
}

// order is the broker's order that the event names, as the ledger takes it.
func (r *Received) order() *execution.Order {
	return &execution.Order{BrokerID: r.BrokerID, Account: r.Account, Quantity: r.Quantity, Limit: r.Limit}
}

// bookKept books the fief's fills kept while its rows couldn't be read, before
// anything else changes it (BudgetLedger.BookKept). While one still can't be
// booked only another fill goes on, to be kept behind it. It says whether one was
// repaired, which may halt a fief as any fill may.
func (g *Gateway) bookKept(ctx context.Context, r *Received) (bool, error) {
	if r.Intent == "" {
		return false, nil
	}
	fief, err := g.intents.Fief(ctx, r.Intent)
	if err != nil {
		return false, fmt.Errorf("finding the intent: %w", err)
	}
	kept, err := g.ledger.BookKept(ctx, fief)
	repaired := slices.ContainsFunc(kept, func(k KeptFill) bool { return k.Unbooked != WhyUnreadable })
	if r.Kind == EventFill {
		return repaired, nil
	}
	return repaired, err
}

// rejected ends the intent whose order the broker refused, once the placement is
// ended so. A rejection of an attempt that others followed, or that an order of
// theirs is known of, ends nothing.
func (g *Gateway) rejected(ctx context.Context, r *Received) (EventOutcome, error) {
	p, err := g.store.Placement(ctx, r.Intent)
	if err != nil {
		return "", fmt.Errorf("reading the placement: %w", err)
	}
	if p.State != PlacementRejected {
		return OutcomeStale, nil
	}
	_, err = g.ledger.BrokerReject(ctx, r.Intent)
	if !errors.Is(err, execution.ErrTransition) {
		return OutcomeBooked, err
	}
	over, bad := g.neverWas(ctx, r)
	if bad != nil {
		return "", bad
	}
	if over {
		return OutcomeRepeated, nil
	}
	return "", err
}

// neverWas says whether the ledger has the event's intent released without an
// order ever.
func (g *Gateway) neverWas(ctx context.Context, r *Received) (bool, error) {
	p, err := g.intents.Intent(ctx, r.Intent)
	if err != nil {
		return false, fmt.Errorf("reading the intent: %w", err)
	}
	return p.Intent.State == execution.StateReleased && p.Order == nil, nil
}

// filled books a fill. One under a reference we have no record of is kept as one
// of an intent by that name.
func (g *Gateway) filled(ctx context.Context, r *Received) (EventOutcome, error) {
	id := r.Intent
	if id == "" {
		id = execution.IntentID(r.Ref)
	}
	order := r.order()
	order.Side, order.Instrument = r.Side, r.Instrument
	booked, err := g.ledger.Fill(ctx, id, order, &r.Fill)
	switch {
	case err != nil:
		return "", err
	case booked.Unbooked != "":
		return OutcomeKept, nil
	case booked.Repeated:
		return OutcomeRepeated, nil
	}
	return OutcomeBooked, nil
}

// cancelled books a confirmation of a cancel, or that the order was never placed.
// The broker can only cancel an order it took, so one the ledger hasn't heard of
// is accepted first.
func (g *Gateway) cancelled(ctx context.Context, r *Received) (EventOutcome, error) {
	event, err := g.store.Requested(ctx, OrderKey{Account: r.Account, Ref: r.Ref})
	if err != nil {
		return "", fmt.Errorf("looking for the cancel asked for: %w", err)
	}
	switch {
	case event == "" && r.Kind == eventNotSent:
		// Nobody asked for it: the fief was halted before the call.
		event = execution.EventKill
	case event == "":
		event = execution.EventCancel
	}
	if r.Kind != eventNotSent {
		if bad := g.acceptFirst(ctx, r); bad != nil {
			return "", bad
		}
	}
	did, err := g.ledger.ConfirmCancel(ctx, r.Intent, &Cancellation{
		Event: event, By: r.cancelledBy(),
		Confirmation: execution.Confirmation{Filled: r.Filled, Reference: r.Reference, At: r.At, Received: r.Received},
	})
	if err != nil {
		return "", err
	}
	if did.Repeated {
		return OutcomeRepeated, nil
	}
	return OutcomeBooked, nil
}

// cancelledBy returns whose word the end of the order is: the broker's, or the core's where
// it never sent the order or the owner settled it.
func (r *Received) cancelledBy() fiefsapp.Party {
	if r.Kind == eventNotSent || r.Reference == ownersWord {
		return fiefsapp.PartyCore
	}
	return fiefsapp.PartyBroker
}

// acceptFirst records the order of a cancel whose acceptance hasn't come. It
// refuses the cancel of another order than the intent's.
func (g *Gateway) acceptFirst(ctx context.Context, r *Received) error {
	p, err := g.intents.Intent(ctx, r.Intent)
	if err != nil {
		return fmt.Errorf("reading the intent: %w", err)
	}
	if o := p.Order; o != nil {
		if o.BrokerID != "" && (o.BrokerID != r.BrokerID || o.Account != r.Account) {
			return fmt.Errorf("%w: the cancel is of another order than the intent's", execution.ErrInvalidOrder)
		}
		return nil
	}
	_, err = g.ledger.Accept(ctx, r.Intent, r.order())
	return err
}

// settleTries is how often an order that changes while it is settled is read.
const settleTries = 3

// settle ends the intent's order once the broker is done with it and every fill
// it confirmed is booked, unless another replica did. What waits for fills that
// never come waits for the broker's correction or the owner (D-279), and an order
// with a fill that came and is kept waits until that is in the books (ErrFillKept).
func (g *Gateway) settle(ctx context.Context, id execution.IntentID) error {
	var last error
	for range settleTries {
		p, err := g.intents.Intent(ctx, id)
		if err != nil {
			return fmt.Errorf("reading the intent: %w", err)
		}
		if !p.settles() {
			return nil
		}
		// One that isn't in the state it was read in is read again.
		_, last = g.ledger.Settle(ctx, id)
		if errors.Is(last, ErrFillKept) {
			return nil
		}
		if !errors.Is(last, execution.ErrTransition) {
			return last
		}
	}
	return last
}

// settles says whether Settle has something to end: a filled order, or a
// cancelled one that awaits no fill and whose intent isn't released with nothing
// of it filled already.
func (p *Placed) settles() bool {
	switch {
	case p.Order == nil:
		return false
	case p.Order.State == execution.OrderFilled:
		return true
	}
	released := p.Intent.State == execution.StateReleased && p.Order.Filled().IsZero()
	return p.Order.State == execution.OrderCancelled && p.Order.Pending().IsZero() && !released
}
