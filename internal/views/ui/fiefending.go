package ui

import (
	"net/http"
	"net/url"
	"slices"

	"connectrpc.com/connect"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const (
	// fiefEndPath is over the page that closes or revokes a fief.
	fiefEndPath  = fiefsPath + "/end"
	fiefEndTitle = "End this fief"
)

// endData is what the page that ends a fief shows.
type endData struct {
	Fief *fiefRow

	Crumbs []crumb
	Action string
	// Empty reports that it holds nothing and has no order open, so a click closes it. Else revoking it
	// takes the owner's passkey.
	Empty bool
	// NoPasskey reports that the owner has none for this address.
	NoPasskey bool
	// NoPasskeySays is what the page says then.
	NoPasskeySays string
}

// fiefEndPage shows how a fief ends: closed when it is empty, and else revoked.
func (s *server) fiefEndPage(w http.ResponseWriter, r *http.Request, sess session, f *fiefRow) {
	data := &endData{
		Fief: f, Crumbs: changeCrumbs(f, "End it"), Action: fiefEndPath + "/" + url.PathEscape(f.GetId()),
		Empty: len(f.GetHoldings()) == 0 && len(f.GetReservations()) == 0, NoPasskeySays: noPasskeyToRevoke,
	}
	data.NoPasskey = !data.Empty && s.noPasskeyHere(r, sess)
	s.show(w, r, http.StatusOK, "fiefend", page{Title: fiefEndTitle, OfFiefs: true, Session: &sess, Data: data})
}

// AgentsOrder reports whether an order of the fief's agent is open, and OwnSale whether a sale is that the
// owner ordered: a revocation cancels the first and leaves the second.
func (d *endData) AgentsOrder() bool { return d.reserved(false) }

// OwnSale is AgentsOrder's.
func (d *endData) OwnSale() bool { return d.reserved(true) }

// reserved reports whether an open order is the owner's, or else the agent's.
func (d *endData) reserved(owners bool) bool {
	return slices.ContainsFunc(d.Fief.GetReservations(), func(r *viewsv1.FiefReservation) bool { return r.GetOwners() == owners })
}

// closeFief closes a fief that holds nothing.
func (s *server) closeFief(w http.ResponseWriter, r *http.Request, sess session, f *fiefRow) {
	_, err := s.fiefChanges.CloseFief(r.Context(), connect.NewRequest(&viewsv1.CloseFiefRequest{Origin: sess.Origin, SessionToken: sess.Token, FiefId: f.GetId()}))
	s.fiefClicked(w, r, "CloseFief", f, changedClosed, err)
}

// revokeBegin asks the core for what the owner's passkey is to sign (BeginFiefRevocation). Nothing is
// revoked yet.
func (s *server) revokeBegin(w http.ResponseWriter, r *http.Request, sess session) {
	if s.fiefChanges == nil {
		s.jsonError(w, r, http.StatusNotFound, changesOff)
		return
	}
	got, err := s.fiefChanges.BeginFiefRevocation(r.Context(), connect.NewRequest(&viewsv1.BeginFiefRevocationRequest{Origin: sess.Origin, SessionToken: sess.Token, FiefId: r.PathValue("id")}))
	if err != nil {
		s.revokeRefused(w, r, "BeginFiefRevocation", err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, ceremonyStart{CeremonyID: got.Msg.GetCeremonyId(), Options: got.Msg.GetOptionsJson()})
}

// revokeEnd is the JSON the signature of a revocation comes in.
type revokeEnd struct {
	CeremonyID string `json:"ceremonyId"`
	Credential string `json:"credential"`
}

// revokeFinish hands the passkey's signature to the core, which revokes the fief that was signed at once
// (RevokeFief). Without the core's answer nobody can say whether it did, and the fief's page says that.
func (s *server) revokeFinish(w http.ResponseWriter, r *http.Request, sess session) {
	var in revokeEnd
	if !s.readJSON(w, r, &in) {
		return
	}
	if s.fiefChanges == nil {
		s.jsonError(w, r, http.StatusNotFound, changesOff)
		return
	}
	got, err := s.fiefChanges.RevokeFief(r.Context(), connect.NewRequest(&viewsv1.RevokeFiefRequest{
		Origin: sess.Origin, SessionToken: sess.Token, CeremonyId: in.CeremonyID, CredentialJson: in.Credential,
	}))
	if err != nil && !clearlyRefused(err) {
		s.log.WarnContext(r.Context(), "call to the core failed", "method", "RevokeFief", "code", connect.CodeOf(err).String())
		s.jsonRedirect(w, r, fiefPathOf(r.PathValue("id"))+"?"+unsureParam)
		return
	}
	if err != nil {
		s.revokeRefused(w, r, "RevokeFief", err)
		return
	}
	s.jsonRedirect(w, r, fiefPathOf(got.Msg.GetFiefId())+"?"+changedParam+"="+changedRevoked)
}

// revokeRefused answers the page's script when nothing was revoked.
func (s *server) revokeRefused(w http.ResponseWriter, r *http.Request, method string, err error) {
	if words := changeRefusal(err); words != "" {
		s.jsonError(w, r, http.StatusConflict, "Nothing was revoked. "+words)
		return
	}
	s.jsonFailed(w, r, method, err)
}
