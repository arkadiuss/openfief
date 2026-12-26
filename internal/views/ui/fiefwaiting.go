package ui

import (
	"net/http"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/views/app/answer"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// fiefWaits is what of a fief waits for the owner besides its approval and the orders that wait
// for theirs. The pages only say it: none takes the owner's answer yet.
type fiefWaits struct {
	// Unread reports that the core didn't say it just now, and Older that it is too old to.
	Unread, Older bool
	Kept          []fiefKeptRow
	Held          []fiefHeldRow
	Missing       []*viewsv1.FiefMissingTransaction
	Changed       []*viewsv1.FiefChangedTransaction
	Unaccounted   []fiefOrderRow
	More          bool
}

// None reports that the core said that nothing waits.
func (w *fiefWaits) None() bool {
	return !w.Unread && !w.Older && !w.More && len(w.Kept)+len(w.Held)+len(w.Missing)+len(w.Changed)+len(w.Unaccounted) == 0
}

// fiefKeptRow is a fill that isn't booked. Side is empty when its report named none, and At when
// it had no time.
type fiefKeptRow struct {
	*viewsv1.FiefKeptFill

	Why, Side, At string
}

// fiefHeldRow is an imported transaction that may be an order of the fief.
type fiefHeldRow struct {
	*viewsv1.FiefHeldTransaction

	Why, Side string
}

// NothingWaits reports that nothing of the fief waits for the owner, as far as the core said: a
// part that it didn't give may have something.
func (d *fiefData) NothingWaits() bool {
	return d.Needs == "" && len(d.Kills) == 0 && !d.Waiting.Unread && !d.Waiting.Later && len(d.Waiting.Rows) == 0 && d.Waits.None()
}

// fiefWaits reads what else of the fief waits for the owner.
func (s *server) fiefWaits(r *http.Request, sess session, id string) (fiefWaits, error) {
	got, err := s.fiefs.GetFiefWaiting(r.Context(), connect.NewRequest(&viewsv1.GetFiefWaitingRequest{Origin: sess.Origin, SessionToken: sess.Token, FiefId: id}))
	if connect.CodeOf(err) == connect.CodeUnimplemented {
		return fiefWaits{Older: true}, nil
	}
	if err != nil {
		return fiefWaits{Unread: true}, s.partFailed(r, "GetFiefWaiting", err)
	}
	out := fiefWaits{Missing: got.Msg.GetMissingTransactions(), Changed: got.Msg.GetChangedTransactions(), More: got.Msg.GetMore()}
	for _, k := range got.Msg.GetKeptFills() {
		row := fiefKeptRow{FiefKeptFill: k, Why: keptWords(k.GetReason()), At: stamp(k.GetFilledAt())}
		if k.GetSide() != viewsv1.TradeSide_TRADE_SIDE_UNSPECIFIED {
			row.Side = sideWord(k.GetSide())
		}
		out.Kept = append(out.Kept, row)
	}
	for _, h := range got.Msg.GetHeldTransactions() {
		out.Held = append(out.Held, fiefHeldRow{FiefHeldTransaction: h, Why: heldWords(h.GetReason()), Side: sideWord(h.GetSide())})
	}
	for _, o := range got.Msg.GetUnaccountedOrders() {
		out.Unaccounted = append(out.Unaccounted, orderRowOf(o))
	}
	return out, nil
}

// killNeeds says what a kill over the fief leaves to the owner; empty without one.
func killNeeds(f *viewsv1.Fief) string {
	if len(f.GetKills()) == 0 {
		return ""
	}
	for _, k := range f.GetKills() {
		if k.GetUnfinished() {
			return "A kill over it isn't finished: OpenFief still goes on with it, and orders may be open at the broker until it is. It stands until you clear it."
		}
	}
	return "A kill over it stands until you clear it."
}

// keptWords says why a fill isn't booked (D-294).
func keptWords(r viewsv1.FiefKeptFillReason) string {
	words := map[viewsv1.FiefKeptFillReason]string{
		viewsv1.FiefKeptFillReason_FIEF_KEPT_FILL_REASON_UNEXPLAINED:        "It is of an order that OpenFief never sent.",
		viewsv1.FiefKeptFillReason_FIEF_KEPT_FILL_REASON_UNREADABLE:         "OpenFief's own records of its order can't be read.",
		viewsv1.FiefKeptFillReason_FIEF_KEPT_FILL_REASON_OTHER_ACCOUNT:      "It is on another account than the fief's.",
		viewsv1.FiefKeptFillReason_FIEF_KEPT_FILL_REASON_UNKNOWN_INTENT:     "It names no order that OpenFief knows.",
		viewsv1.FiefKeptFillReason_FIEF_KEPT_FILL_REASON_INVALID_ORDER:      "What it says of its order isn't what was ordered.",
		viewsv1.FiefKeptFillReason_FIEF_KEPT_FILL_REASON_FEE_NOT_BOOKABLE:   "Its fee is below zero, or in another currency than its price.",
		viewsv1.FiefKeptFillReason_FIEF_KEPT_FILL_REASON_NO_TIME:            "The broker gave no time for it.",
		viewsv1.FiefKeptFillReason_FIEF_KEPT_FILL_REASON_EXECUTION_ID_TAKEN: "Another order's fill has the same ID.",
	}[r]
	if words == "" {
		return "This page can't say why it is kept. The core's log may."
	}
	return words
}

// heldWords says why an imported transaction isn't matched to an order by itself (D-291).
func heldWords(r viewsv1.FiefHeldReason) string {
	words := map[viewsv1.FiefHeldReason]string{
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_WAITING:    "It fits an order that you haven't marked as placed.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_SEVERAL:    "It fits the order, and may be another one's too.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_PAST_LIMIT: "It fits the order, but its price is past the limit.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_OTHER_DAY:  "It fits the order, but it is on another day than you said.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_PART:       "It has fewer units than the order, so it may be a part of it.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_LOST:       "A transaction like it was the order's fill, and the import doesn't have that one any more.",
	}[r]
	if words == "" {
		return newerCore
	}
	return words
}

// endWord says how an order ended that didn't end as the broker said: nobody can account for it,
// or it ended on the owner's word. It is false for every other.
func endWord(o *viewsv1.FiefOrder) (fiefWord, bool) {
	switch u := o.GetUnaccounted(); {
	case u != viewsv1.FiefUnaccounted_FIEF_UNACCOUNTED_UNSPECIFIED:
		return fiefWord{Label: "Unaccounted for", Tone: answer.ToneDanger, Says: unaccountedWords(u) + " It keeps its part of the lease until you settle it."}, true
	case o.GetSettledByOwnerAt() != nil:
		return fiefWord{Label: "Settled by you", Says: "You settled it on " + stamp(o.GetSettledByOwnerAt()) + ", on your word that it filled no further than was booked by then. The broker didn't confirm that."}, true
	case o.GetByHand() && len(o.GetFills()) == 0 && overWithout(o.GetStatus()):
		return fiefWord{Label: "Cancelled by you", Says: "You said that it won't be filled, and it holds nothing any more. No institution confirmed that."}, true
	}
	return fiefWord{}, false
}

// overWithout says whether an order placed by hand that has no fill is over in the status s: only
// the owner's word ends one so.
func overWithout(s viewsv1.FiefOrderStatus) bool {
	return s == viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_CANCELLED || s == viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_COMMITTED ||
		s == viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_RECONCILED
}

// unaccountedWords says why nobody can say how an order ended (D-292).
func unaccountedWords(u viewsv1.FiefUnaccounted) string {
	words := map[viewsv1.FiefUnaccounted]string{
		viewsv1.FiefUnaccounted_FIEF_UNACCOUNTED_NO_ANSWER:     "The broker never answered when it was sent, so nobody knows whether it was placed or filled.",
		viewsv1.FiefUnaccounted_FIEF_UNACCOUNTED_FORGOTTEN:     "It is open here, and the broker doesn't know it, so nobody knows how it ended.",
		viewsv1.FiefUnaccounted_FIEF_UNACCOUNTED_MISSING_FILLS: "The broker says that it filled further than the fills it reported.",
	}[u]
	if words == "" {
		return "Nobody can say how it ended."
	}
	return words
}
