package ui

import (
	"net/http"
	"strings"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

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
	Unwatched     []fiefOrderRow
	Inbox         []fiefInboxRow
	// AccountInbox is what the Inbox has about the fief's whole account.
	AccountInbox []fiefInboxRow
	More         bool
	// OwnSales are the owner's own sales that are open. They wait for nobody.
	OwnSales []*viewsv1.FiefOrder
	// Connection is whether the core trades on the fief's account.
	Connection viewsv1.FiefTradingConnection
	// none is None.
	none bool
}

// fiefInboxRow is an item of the Inbox, with the title it has there.
type fiefInboxRow struct {
	ID    int64
	Title string
}

// None reports that the core said that nothing waits.
func (w *fiefWaits) None() bool { return w.none }

// waitsOf puts the core's answer in words. Nothing waits only by an answer that has nothing else
// than the trading connection and the owner's own open sales, so whatever a later core adds to it counts, known here or not.
func waitsOf(got *viewsv1.GetFiefWaitingResponse) fiefWaits {
	out := fiefWaits{
		Missing: got.GetMissingTransactions(), Changed: got.GetChangedTransactions(), More: got.GetMore(), Connection: got.GetTradingConnection(), OwnSales: got.GetOwnSales(),
		Older: got.GetTradingConnection() == viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_UNSPECIFIED,
	}
	out.none = !out.Older && viewsv1.FiefTradingConnection_name[int32(out.Connection)] != "" && proto.Equal(got, &viewsv1.GetFiefWaitingResponse{TradingConnection: out.Connection, OwnSales: out.OwnSales})
	for _, k := range got.GetKeptFills() {
		row := fiefKeptRow{FiefKeptFill: k, Why: keptWords(k.GetReason()), At: stamp(k.GetFilledAt())}
		if k.GetSide() != viewsv1.TradeSide_TRADE_SIDE_UNSPECIFIED {
			row.Side = sideWord(k.GetSide())
		}
		out.Kept = append(out.Kept, row)
	}
	for _, h := range got.GetHeldTransactions() {
		out.Held = append(out.Held, fiefHeldRow{FiefHeldTransaction: h, Why: heldWords(h.GetReason()), Side: sideWord(h.GetSide())})
	}
	for _, o := range got.GetUnaccountedOrders() {
		out.Unaccounted = append(out.Unaccounted, orderRowOf(o))
	}
	for _, o := range got.GetUnwatchedOrders() {
		out.Unwatched = append(out.Unwatched, orderRowOf(o))
	}
	for _, it := range got.GetInboxItems() {
		row := fiefInboxRow{ID: it.GetId(), Title: itemTitle(&viewsv1.AttentionItem{Kind: it.GetKind()})}
		if it.GetOfAccount() {
			out.AccountInbox = append(out.AccountInbox, row)
		} else {
			out.Inbox = append(out.Inbox, row)
		}
	}
	return out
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

// fiefAsks is what a fief itself, a kill over it and its value ask of the owner, each empty for
// nothing, and whether nothing of the fief waits for them at all.
type fiefAsks struct {
	Fief, Kill, Value string
	// Nothing is set by asksOf alone.
	Nothing bool
}

// asksOf is the one place that says that nothing of a fief waits for the owner. It takes all that
// may wait, and says so only when each part was given and has nothing: a fief that can't be read,
// or a state or a part that this UI doesn't know, may have something. So may one with a field of a
// later core.
func asksOf(f *viewsv1.Fief, waits *fiefWaits, orders *fiefList[fiefOrderRow]) fiefAsks {
	out := fiefAsks{Fief: fiefNeeds(f), Kill: killNeeds(f, waits.Connection), Value: valueNeeds(f)}
	out.Nothing = out == fiefAsks{} && len(f.ProtoReflect().GetUnknown()) == 0 && len(f.GetDisputedPrices()) == 0 && waits.None() &&
		!orders.Unread && !orders.Later && orders.Next == "" && len(orders.Rows) == 0
	return out
}

// fiefNeeds says what a fief itself, not one of its orders, waits for from the owner; empty for
// nothing.
func fiefNeeds(f *viewsv1.Fief) string {
	if f.GetUnreadable() {
		return unreadableNeeds(f.GetState())
	}
	switch f.GetState() {
	case viewsv1.FiefState_FIEF_STATE_PROPOSED:
		return "This fief is proposed. It opens only when you approve it."
	case viewsv1.FiefState_FIEF_STATE_SUSPENDED:
		return "This fief is suspended. It goes on only when you approve it again."
	case viewsv1.FiefState_FIEF_STATE_REVOKED:
		if f.GetHandedOverAt() == nil && len(f.GetHoldings()) > 0 {
			return "You revoked this fief. What it holds is yours once each of its orders is done and booked. Revoking sells nothing."
		}
		return ""
	case viewsv1.FiefState_FIEF_STATE_APPROVED, viewsv1.FiefState_FIEF_STATE_ACTIVE, viewsv1.FiefState_FIEF_STATE_CLOSED:
		return ""
	case viewsv1.FiefState_FIEF_STATE_UNSPECIFIED:
	}
	return newerCore
}

// unreadableNeeds says what a fief in the state s waits for whose record can't be read.
func unreadableNeeds(s viewsv1.FiefState) string {
	state := map[viewsv1.FiefState]string{
		viewsv1.FiefState_FIEF_STATE_PROPOSED:  "It is proposed, and opens only when you approve it.",
		viewsv1.FiefState_FIEF_STATE_APPROVED:  "You approved it, and it can't open before that.",
		viewsv1.FiefState_FIEF_STATE_ACTIVE:    "It is active, and nothing checks its drawdown limit before that.",
		viewsv1.FiefState_FIEF_STATE_SUSPENDED: "It is suspended, and goes on only when you approve it again.",
		viewsv1.FiefState_FIEF_STATE_REVOKED:   "You revoked it. If it still holds something, that is yours once each of its orders is done and booked.",
		viewsv1.FiefState_FIEF_STATE_CLOSED:    "It is closed.",
	}[s]
	if state == "" {
		state = newerCore
	}
	return "The core can't read this fief's record, so this page can't say all that waits for you. The record has to be repaired first. " + state
}

// valueNeeds says that nobody can check the fief's drawdown limit for want of its value; empty while
// it is known, and for a fief that isn't open. Where the core didn't look at the prices, one of them
// may wait too.
func valueNeeds(f *viewsv1.Fief) string {
	out := ""
	switch f.GetState() {
	case viewsv1.FiefState_FIEF_STATE_ACTIVE:
		out = "This fief's value isn't known, so its drawdown limit isn't checked. Its budget below says why."
	case viewsv1.FiefState_FIEF_STATE_SUSPENDED:
		out = "This fief's value isn't known, and its drawdown limit can't be checked without it. Its budget below says why."
	case viewsv1.FiefState_FIEF_STATE_UNSPECIFIED, viewsv1.FiefState_FIEF_STATE_PROPOSED, viewsv1.FiefState_FIEF_STATE_APPROVED,
		viewsv1.FiefState_FIEF_STATE_REVOKED, viewsv1.FiefState_FIEF_STATE_CLOSED:
	}
	if out == "" || f.GetUnreadable() || f.GetLatestValue() != nil || f.GetValue() != nil {
		return ""
	}
	if len(f.GetHoldings()) > 0 && !pricesLookedAt(f.GetValueUnknown().GetReason()) {
		out += " This page can't say whether the price of a holding waits for you. Your Inbox says so of every instrument."
	}
	return out
}

// pricesLookedAt reports whether a core that gives this reason looked at the prices of what the fief
// holds.
func pricesLookedAt(r viewsv1.FiefValueUnknownReason) bool {
	switch r {
	case viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NO_PRICE, viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_PRICE_TOO_OLD,
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_PRICE_BEFORE_BUY, viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_OTHER_CURRENCY,
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NO_CALENDAR, viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_PRICE_DISPUTED,
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_FLOW_UNVALUED:
		return true
	case viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_UNSPECIFIED, viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NOT_VALUED,
		viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_FAILED, viewsv1.FiefValueUnknownReason_FIEF_VALUE_UNKNOWN_REASON_NO_HISTORY:
	}
	return false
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
	return waitsOf(got.Msg), nil
}

// killNeeds says what the kills over the fief leave to the owner; empty without one.
func killNeeds(f *viewsv1.Fief, connection viewsv1.FiefTradingConnection) string {
	var over, unfinished, uncertain bool
	for _, k := range f.GetKills() {
		if k.GetUncertain() {
			uncertain = true
			continue
		}
		over, unfinished = true, unfinished || k.GetUnfinished()
	}
	out := ""
	switch {
	case unfinished:
		out = unfinishedKill(connection)
	case over:
		out = "A kill over it stands until you clear it."
	}
	if uncertain {
		out += " A kill of an agent or a sleeve may be over it. The core can't read which agent and sleeve are its own."
	}
	return strings.TrimSpace(out)
}

// unfinishedKill says what of a kill that isn't finished is still to do: nothing goes on with it
// at a broker that the core has no trading connection to.
func unfinishedKill(connection viewsv1.FiefTradingConnection) string {
	switch connection {
	case viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_CONNECTED:
		return "A kill over it isn't finished: OpenFief still goes on with it, and orders may be open at the broker until it is. It stands until you clear it."
	case viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_NONE:
		return "A kill over it isn't finished, and OpenFief has no trading connection to its account, so it cancels nothing there. An order that is open at the broker stays open until you cancel it there. The kill stands until you clear it."
	case viewsv1.FiefTradingConnection_FIEF_TRADING_CONNECTION_UNSPECIFIED:
	}
	return "A kill over it isn't finished, and orders may be open at the broker. It stands until you clear it."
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
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_WAITING_PART:    "It has fewer units than an order that you haven't marked as placed, so it may be a part of it.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_PART_PAST_LIMIT: "It may be a part of the order, but its price is past the limit.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_PART_OTHER_DAY:  "It may be a part of the order, but it is on another day than you said.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_MORE_UNITS:      "It has more units than the order.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_OTHER_CURRENCY:  "It was paid in another currency than the order's.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_MERGED:          "Transactions that filled a part of the order are gone from the import. It may be them and more of the order in one.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_WAITING:         "It fits an order that you haven't marked as placed.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_SEVERAL:         "It fits the order, and may be another one's too.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_PAST_LIMIT:      "It fits the order, but its price is past the limit.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_OTHER_DAY:       "It fits the order, but it is on another day than you said.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_PART:            "It has fewer units than the order, so it may be a part of it.",
		viewsv1.FiefHeldReason_FIEF_HELD_REASON_LOST:            "A transaction like it was the order's fill, and the import doesn't have that one any more.",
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
