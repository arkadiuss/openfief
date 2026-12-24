package ui

import (
	"net/http"
	"net/url"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/durationpb"

	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// Where a signed enrollment link is posted to be issued: the owner's own, from
// the settings, and a viewer's, from the Access page.
const (
	issueLinkPath   = "/settings/enrollment-links/issue"
	issueInvitePath = accessPath + "/invites/issue"
	// linkTime is how the pages write when a link stops working.
	linkTime = "2006-01-02 15:04 MST"
)

// The fields of the form that issues a signed link.
const (
	ceremonyField   = "ceremony"
	credentialField = "credential"
)

// enrollmentToSign is the JSON that asks the owner to confirm a new passkey with
// one they already have (D-183): the ceremony, and the name and the host that
// are signed.
type enrollmentToSign struct {
	ceremonyStart

	Name string `json:"name"`
	Host string `json:"host"`
}

// linkToSign is an enrollment link the core issues once one of the owner's
// passkeys signs exactly it (D-183): the ceremony, and what the page says is
// signed.
type linkToSign struct {
	CeremonyID string
	Options    string
	// Action is the path the signature is posted to.
	Action string
	// Host is where the link works, and Expires until when, as linkTime.
	Host    string
	Expires string
	// Viewer is who it invites, and Holds what they start with, in words; both
	// empty for a passkey of the owner's.
	Viewer string
	Holds  []string
}

// newLinkToSign returns what the page shows of the link of resp, to post to
// action once it is signed.
func newLinkToSign(resp *identityv1.BeginEnrollmentLinkResponse, action string) *linkToSign {
	return &linkToSign{
		CeremonyID: resp.GetCeremonyId(), Options: resp.GetOptionsJson(), Action: action,
		Host: hostOf(resp.GetTargetOrigin()), Expires: resp.GetLinkExpiresAt().AsTime().UTC().Format(linkTime),
	}
}

// hostOf returns the host of origin, or origin when it has none.
func hostOf(origin string) string {
	if u, err := url.Parse(origin); err == nil && u.Host != "" {
		return u.Host
	}
	return origin
}

// linkRow is an enrollment link nobody used yet, as the settings list it.
type linkRow struct {
	// Host is where it works, and Expires until when, as linkTime.
	Host    string
	Expires string
	// SignedBy is the name of the passkey that signed it; empty when the core
	// doesn't know it or it is gone.
	SignedBy string
	// Cancel is the path the cancel form posts to.
	Cancel string
}

// loadSignIns loads the owner's passkeys and unused enrollment links into data,
// or returns which call failed. A core from before the links' list has none to
// show.
func (s *server) loadSignIns(r *http.Request, sess session, data *settingsData) (string, error) {
	keys, err := s.auth.ListPasskeys(r.Context(), connect.NewRequest(&identityv1.ListPasskeysRequest{Origin: sess.Origin, SessionToken: sess.Token}))
	if err != nil {
		return "ListPasskeys", err //nolint:wrapcheck // the caller reads the core's code
	}
	data.Passkeys = keys.Msg.GetPasskeys()
	links, err := s.auth.ListEnrollmentLinks(r.Context(), connect.NewRequest(&identityv1.ListEnrollmentLinksRequest{Origin: sess.Origin, SessionToken: sess.Token}))
	if connect.CodeOf(err) == connect.CodeUnimplemented {
		return "", nil
	}
	if err != nil {
		return "ListEnrollmentLinks", err //nolint:wrapcheck // the caller reads the core's code
	}
	names := map[string]string{}
	for _, k := range data.Passkeys {
		names[k.GetId()] = k.GetName()
	}
	for _, l := range links.Msg.GetLinks() {
		data.Links = append(data.Links, linkRow{
			Host: hostOf(l.GetTargetOrigin()), Expires: l.GetExpiresAt().AsTime().UTC().Format(linkTime), SignedBy: names[l.GetSignedBy()],
			Cancel: "/settings/enrollment-links/" + url.PathEscape(l.GetId()) + "/cancel",
		})
	}
	return "", nil
}

// cancelEnrollmentLink cancels an unused enrollment link (CancelEnrollmentLink).
// Like a removal it goes back to the settings, but it needs no passkey check,
// since it only takes a way in away.
func (s *server) cancelEnrollmentLink(w http.ResponseWriter, r *http.Request, sess session) {
	_, err := s.auth.CancelEnrollmentLink(r.Context(), connect.NewRequest(&identityv1.CancelEnrollmentLinkRequest{
		Origin: sess.Origin, SessionToken: sess.Token, LinkId: r.PathValue("id"),
	}))
	if err != nil {
		s.actionFailed(w, r, sess, "CancelEnrollmentLink", err)
		return
	}
	http.Redirect(w, r, "/settings#enroll-title", http.StatusSeeOther)
}

// passkeyEnrollmentRoutes maps the three steps that add a passkey in the
// owner's session, each a call of the page's script.
func (s *server) passkeyEnrollmentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /settings/passkeys/begin", s.withOwner(s.passkeyEnrollmentBegin))
	mux.HandleFunc("POST /settings/passkeys/sign", s.withOwner(s.passkeyEnrollmentSign))
	mux.HandleFunc("POST /settings/passkeys/finish", s.withOwner(s.passkeyEnrollmentFinish))
}

// passkeyEnrollmentBegin starts adding a passkey on this host
// (BeginPasskeyEnrollment): the browser creates it.
func (s *server) passkeyEnrollmentBegin(w http.ResponseWriter, r *http.Request, sess session) {
	resp, err := s.auth.BeginPasskeyEnrollment(r.Context(), connect.NewRequest(&identityv1.BeginPasskeyEnrollmentRequest{
		Origin: sess.Origin, SessionToken: sess.Token,
	}))
	if err != nil {
		s.jsonFailed(w, r, "BeginPasskeyEnrollment", err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, ceremonyStart{CeremonyID: resp.Msg.GetCeremonyId(), Options: resp.Msg.GetOptionsJson()})
}

// passkeyEnrollmentSign hands the core the new passkey, which it keeps aside, and
// asks for its signature by a passkey the owner has (SignPasskeyEnrollment).
func (s *server) passkeyEnrollmentSign(w http.ResponseWriter, r *http.Request, sess session) {
	var in ceremonyEnd
	if !s.readJSON(w, r, &in) {
		return
	}
	resp, err := s.auth.SignPasskeyEnrollment(r.Context(), connect.NewRequest(&identityv1.SignPasskeyEnrollmentRequest{
		Origin: sess.Origin, SessionToken: sess.Token, CeremonyId: in.CeremonyID, CredentialJson: in.Credential, Name: in.Name,
	}))
	if err != nil {
		s.jsonFailed(w, r, "SignPasskeyEnrollment", err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, enrollmentToSign{
		ceremonyStart: ceremonyStart{CeremonyID: resp.Msg.GetCeremonyId(), Options: resp.Msg.GetOptionsJson()},
		Name:          resp.Msg.GetName(), Host: resp.Msg.GetRpId(),
	})
}

// passkeyEnrollmentFinish stores the new passkey once it is signed
// (FinishPasskeyEnrollment) and opens the settings, which list it.
func (s *server) passkeyEnrollmentFinish(w http.ResponseWriter, r *http.Request, sess session) {
	var in ceremonyEnd
	if !s.readJSON(w, r, &in) {
		return
	}
	_, err := s.auth.FinishPasskeyEnrollment(r.Context(), connect.NewRequest(&identityv1.FinishPasskeyEnrollmentRequest{
		Origin: sess.Origin, SessionToken: sess.Token, CeremonyId: in.CeremonyID, CredentialJson: in.Credential,
	}))
	if err != nil {
		s.jsonFailed(w, r, "FinishPasskeyEnrollment", err)
		return
	}
	s.jsonRedirect(w, r, "/settings")
}

// createEnrollmentLink starts a one-time link for creating a passkey on another
// allowed origin, or on this one when the form names none (D-60): it shows the
// link's host and expiry for the owner to sign (D-183). There is no link yet.
func (s *server) createEnrollmentLink(w http.ResponseWriter, r *http.Request, sess session) {
	resp, err := s.auth.BeginEnrollmentLink(r.Context(), connect.NewRequest(&identityv1.BeginEnrollmentLinkRequest{
		Origin: sess.Origin, SessionToken: sess.Token, TargetOrigin: r.PostFormValue("target_origin"),
	}))
	if err != nil {
		s.actionFailed(w, r, sess, "BeginEnrollmentLink", err)
		return
	}
	s.renderSettings(w, r, sess, http.StatusOK, &settingsData{ToSign: newLinkToSign(resp.Msg, issueLinkPath)})
}

// issueEnrollmentLink issues the link the owner just signed and shows it, this
// once.
func (s *server) issueEnrollmentLink(w http.ResponseWriter, r *http.Request, sess session) {
	link, err := s.finishLink(r, sess)
	if err != nil {
		s.actionFailed(w, r, sess, "FinishEnrollmentLink", err)
		return
	}
	s.renderSettings(w, r, sess, http.StatusOK, &settingsData{Enrollment: link})
}

// beginInvite starts the invitation of a viewer called posted.Name for minutes,
// with grants, and shows it for the owner to sign (D-183): who, what they start
// with, where and until when. There is no link yet.
func (s *server) beginInvite(w http.ResponseWriter, r *http.Request, sess session, posted *inviteForm, grants []*identityv1.GrantTarget, minutes int) {
	resp, err := s.auth.BeginEnrollmentLink(r.Context(), connect.NewRequest(&identityv1.BeginEnrollmentLinkRequest{
		Origin: sess.Origin, SessionToken: sess.Token, Ttl: durationpb.New(time.Duration(minutes) * time.Minute),
		Viewer: &identityv1.InvitedViewer{Name: posted.Name, Grants: grants},
	}))
	if err != nil {
		if status, refused := refusalStatus(connect.CodeOf(err)); refused {
			s.renderAccess(w, r, sess, status, &accessData{Error: connectMessage(err), Invite: *posted})
			return
		}
		s.coreFailed(w, r, "BeginEnrollmentLink", err)
		return
	}
	link := newLinkToSign(resp.Msg, issueInvitePath)
	link.Viewer = posted.Name
	s.renderAccess(w, r, sess, http.StatusOK, &accessData{ToSign: link, toGrant: grants})
}

// issueInvite issues the invitation the owner just signed and shows its link,
// this once: the core keeps only a hash of its code.
func (s *server) issueInvite(w http.ResponseWriter, r *http.Request, sess session) {
	link, err := s.finishLink(r, sess)
	if err != nil {
		s.accessFailed(w, r, sess, "FinishEnrollmentLink", err, nil)
		return
	}
	s.renderAccess(w, r, sess, http.StatusOK, &accessData{Invite: inviteForm{Link: link}})
}

// finishLink hands the core the posted signature of a link
// (FinishEnrollmentLink).
func (s *server) finishLink(r *http.Request, sess session) (*identityv1.FinishEnrollmentLinkResponse, error) {
	resp, err := s.auth.FinishEnrollmentLink(r.Context(), connect.NewRequest(&identityv1.FinishEnrollmentLinkRequest{
		Origin: sess.Origin, SessionToken: sess.Token,
		CeremonyId: r.PostFormValue(ceremonyField), CredentialJson: r.PostFormValue(credentialField),
	}))
	if err != nil {
		return nil, err //nolint:wrapcheck // the caller reads the core's code and message
	}
	return resp.Msg, nil
}

// describe fills what the invited viewer starts with, in words.
func (l *linkToSign) describe(targets []*identityv1.GrantTarget, sleeves []*viewsv1.Sleeve, accounts []*viewsv1.Account) {
	l.Holds = targetsInWords(targets, sleeves, accounts)
}
