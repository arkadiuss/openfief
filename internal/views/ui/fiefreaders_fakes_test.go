package ui

import (
	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// readsFiefs says whether the session token is of a reader who may see the fakes' fiefs, and with
// their theses: a viewer has both grants and a demo session the accounts' alone.
func readsFiefs(token string) (fiefs, theses bool) { //nolint:nonamedreturns // they say which is which
	return token == viewerSession || token == demoSession, token == viewerSession
}

// seen returns those of fiefs that the session may see, for a reader as the core gives them.
func (*fakeFiefs) seen(token string, fiefs []*viewsv1.Fief) []*viewsv1.Fief {
	if owner(token) == nil {
		return fiefs
	}
	reads, theses := readsFiefs(token)
	if !reads {
		return nil
	}
	out := make([]*viewsv1.Fief, 0, len(fiefs))
	for _, whole := range fiefs {
		f := proto.CloneOf(whole)
		f.DisputedPrices, f.ExitReserveLacks, f.OpenOrders, f.Kills = nil, nil, nil, nil
		for _, k := range whole.GetKills() {
			if !k.GetUncertain() {
				f.Kills = append(f.Kills, &viewsv1.FiefKill{Scope: k.GetScope(), KilledAt: k.GetKilledAt()})
			}
		}
		if f.GetVoided() != viewsv1.FiefVoiding_FIEF_VOIDING_UNSPECIFIED {
			f.Voided = viewsv1.FiefVoiding_FIEF_VOIDING_WITHHELD
		}
		if !theses && !f.GetUnreadable() {
			f.Thesis, f.ThesisWithheld = nil, true
		}
		out = append(out, f)
	}
	return out
}

// found refuses a reader the orders and the history of a fief they may not see, and what waits for
// the owner.
func (f *fakeFiefs) found(token, id string, awaiting bool) error {
	if owner(token) == nil {
		return nil
	}
	if awaiting {
		return codeErr(connect.CodePermissionDenied, nil)
	}
	for _, seen := range f.seen(token, f.fiefs) {
		if seen.GetId() == id {
			return nil
		}
	}
	return codeErr(connect.CodeNotFound, errNoSuchFief)
}

// entriesFor returns entries as the core gives them to the session.
func entriesFor(token string, entries []*viewsv1.FiefHistoryEntry) []*viewsv1.FiefHistoryEntry {
	if owner(token) == nil {
		return entries
	}
	out := make([]*viewsv1.FiefHistoryEntry, 0, len(entries))
	for _, whole := range entries {
		if t := whole.GetTransition(); t != nil && t.GetFrom() == viewsv1.FiefState_FIEF_STATE_UNSPECIFIED {
			continue // the proposal is from before the first approval
		}
		e := proto.CloneOf(whole)
		if t := e.GetTransition(); t.GetVoided() != viewsv1.FiefVoiding_FIEF_VOIDING_UNSPECIFIED {
			t.Voided = viewsv1.FiefVoiding_FIEF_VOIDING_WITHHELD
		}
		if b := e.GetBreach(); b != nil {
			b.FillId = ""
		}
		out = append(out, e)
	}
	return out
}
