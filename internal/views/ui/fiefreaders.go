package ui

import (
	"net/http"
	"strings"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// readerFiefPage shows one fief to a reader: somebody else than the owner who may view its account
// (D-297). The core leaves out what isn't theirs, and this page asks for nothing else and leads
// to nothing that changes a fief.
func (s *server) readerFiefPage(w http.ResponseWriter, r *http.Request, sess session, f *viewsv1.Fief) {
	data := &fiefData{fiefRow: readerRowOf(f), Crumbs: fiefCrumbs(), Why: whyHeld(f).forReader(), Kills: killsOf(f), Thesis: thesisOf(f.GetThesis())}
	var err error
	if data.Orders, err = s.fiefOrders(r, sess, f.GetId(), ordersParam); err == nil {
		data.History, err = s.fiefHistory(r, sess, f.GetId())
	}
	if err != nil {
		s.fiefsFailed(w, r, "GetFief", err)
		return
	}
	for i := range data.Orders.Rows {
		data.Orders.Rows[i].forReader()
	}
	for i := range data.History.Rows {
		e := &data.History.Rows[i]
		e.Title, e.Detail = toReader(e.Title), toReader(e.Detail)
	}
	s.show(w, r, http.StatusOK, "fief", page{Title: fiefTitle, Session: &sess, Data: data})
}

// readerRowOf puts a fief in a reader's words.
func readerRowOf(f *viewsv1.Fief) fiefRow {
	out := fiefRowOf(f)
	out.Reader = true
	out.State, out.Mode, out.Gains = out.State.forReader(), out.Mode.forReader(), out.Gains.forReader()
	out.Worth.Unknown.Before = toReader(out.Worth.Unknown.Before)
	return out
}

// forReader puts the row in a reader's words.
func (o *fiefOrderRow) forReader() {
	o.Reader, o.Status = true, o.Status.forReader()
	for i := range o.Decisions {
		for k := range o.Decisions[i].Rules {
			rule := &o.Decisions[i].Rules[k]
			rule.Words = toReader(rule.Words)
		}
	}
}

func (w fiefWord) forReader() fiefWord {
	w.Label, w.Says = toReader(w.Label), toReader(w.Says)
	return w
}

// toReader turns a sentence that speaks to the owner into one about them. The words of a fief are
// written once, to the owner; this has the turn of each phrase they are spoken to with, and
// TestNoWordForAReaderSpeaksToTheOwner has every word there is.
func toReader(s string) string {
	return strings.NewReplacer(
		"until you approve it", "until the owner approves it",
		"which you set when you approve it again", "which the owner sets when they approve it again",
		"when you approve it again", "when the owner approves it again",
		"You approved it", "The owner approved it",
		"You took its authority", "The owner took its authority",
		"You killed it", "The owner killed it",
		"You place each order", "The owner places each order",
		"You placed it", "The owner placed it",
		"your approval", "the owner's approval",
		"Waits for you", "Waits for the owner",
		"until you decide", "until the owner decides",
		"until you settle it", "until the owner settles it",
		"Settled by you", "Settled by the owner",
		"Cancelled by you", "Cancelled by the owner",
		"You settled it", "The owner settled it",
		"on your word", "on their word",
		"You said", "The owner said",
		"Your own sale", "The owner's own sale",
		" Update the UI plugin to see it.", "",
		". The core's log says why", "",
	).Replace(s)
}
