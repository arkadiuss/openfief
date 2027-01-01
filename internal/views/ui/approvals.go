package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/views/app/answer"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// approvalsPath is the owner's page of what waits for their approval (D-244), in the
// Inbox, where what needs the owner gathers (D-192). A
// notification may link to a request's page under it: opening one decides nothing.
const approvalsPath = "/inbox/approvals"

const (
	// approvalsPageSize is how many requests a page lists. Each row reads its
	// request's content, for what it asks.
	approvalsPageSize = 20
	// approvalsReadTime is how long all the reads of one page take together at most,
	// well below what one call to the core may: a request that isn't read by then says so.
	approvalsReadTime = 10 * time.Second
	// approvalsCounted is how many the navigation counts at most, the core's largest
	// page.
	approvalsCounted = 200
)

// noApprovals is what the pages say with a core that asks for no approval.
const noApprovals = "This core asks for no approvals."

// inboxCount is what needs the person whose session it is.
type inboxCount struct {
	// Items is how many attention items are open (D-130).
	Items     int
	Approvals approvalsCount
}

// Total is how many things in the Inbox are open: the items, and the requests that
// wait for an approval.
func (n *inboxCount) Total() int { return n.Items + n.Approvals.Open }

// approvalsCount is what waits for the owner's approval (D-244).
type approvalsCount struct {
	// Served reports that the core asks for approvals: without it nothing links to
	// them.
	Served bool
	// Open is how many requests wait for the owner; More that there are more.
	Open int
	More bool
	// Unknown reports that the core couldn't say how many wait.
	Unknown bool
}

// Waiting reports whether a request waits for the owner, or may.
func (n approvalsCount) Waiting() bool { return n.Open > 0 || n.Unknown }

// approvalStatus is what became of a request, as the pages show it.
type approvalStatus struct {
	// Tone is how the status pill looks and Label its word.
	Tone  answer.Tone
	Label string
	// Says is what it means for the owner.
	Says string
	// Open and Unused say what the owner can still do: approve or deny it, or take
	// their approval back.
	Open, Unused bool
}

// Pill is the class of the status pill.
func (st approvalStatus) Pill() string { return toneClass(st.Tone) }

// approvalRow is a request as the list shows it.
type approvalRow struct {
	Href string
	// Kind is what the owner calls the kind; empty for one this UI doesn't know,
	// whose ID is KindID.
	Kind, KindID string
	// Unread reports that the core didn't give the request when the list asked.
	Unread bool
	// Known reports whether this UI can put the request in words: Asks and About
	// are then the view's, and otherwise empty and the record's ID.
	Known   bool
	Asks    string
	About   [][]textPart
	Expires string
	Status  approvalStatus
}

// approvalsData is what the list shows.
type approvalsData struct {
	Waiting, Unused []approvalRow
	// Next links to the next page; empty on the last.
	Next string
}

// approvalFact is a part of a request in words.
type approvalFact struct {
	Label string
	Value [][]textPart
}

// approvalData is what a request's page shows.
type approvalData struct {
	approvalRow

	Facts []approvalFact
	Does  string
	// Text is the exact content that is signed; NotText reports one that is no text,
	// which isn't shown.
	Text    [][]textPart
	NotText bool
	// Hash is the SHA-256 of the content.
	Hash string
	// ID, Subject, Format and ExpiresExact are, with KindID, what is signed with it.
	ID, Subject, Format, ExpiresExact string
	// Requested is when it was asked for, and Rule the ID of the rule that refused
	// it, if one did.
	Requested, Rule string
	// RuleSays is what the refusal means and what the owner can do, empty for a rule this UI
	// has no words for.
	RuleSays string
	// NoPrices says why the instruments of the new fief it asks for would get no price;
	// empty when a connector is told them, and for every other request.
	NoPrices string
	// Unsure reports that the core's answer to the owner's decision never came.
	Unsure bool
	// Shown is the digest of what the page shows, which the core checks before the
	// owner signs; empty when the request can't be approved here.
	Shown string
	// Action is the path the page's forms and its script post under.
	Action string
	// Thesis is the text of the thesis version it names, nil when it names none, and
	// named that version.
	Thesis *approvalThesis
	named  *approvals.Thesis
	// Worth is what the fief worthOf is worth now, nil for a request that shows no worth or
	// is over.
	Worth   *approvalWorth
	worthOf string
	// ThesisSince says whether the thesis of the order it is about changed since, empty for a
	// request that is about no order or is over, and written is the version the order names.
	ThesisSince string
	written     *writtenUnder
	// Prices say of each instrument it names whether there is a close and a volume now, nil
	// for a request that names none or is over, and listed are those instruments.
	Prices *approvalPrices
	listed []approvals.Listed
}

// approvalRoutes maps the approvals' pages and what the owner decides there, every
// one the owner's. A GET decides nothing.
func (s *server) approvalRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+approvalsPath, s.withOwner(s.approvalsPage))
	mux.HandleFunc("GET "+approvalsPath+"/{id}", s.withOwner(s.approvalPage))
	mux.HandleFunc("POST /inbox/approvals/{id}/sign/begin", s.withOwner(s.approvalBegin))
	mux.HandleFunc("POST /inbox/approvals/{id}/sign/finish", s.withOwner(s.approvalFinish))
	mux.HandleFunc("POST /inbox/approvals/{id}/deny", s.withOwner(s.denyApproval))
	mux.HandleFunc("POST /inbox/approvals/{id}/withdraw", s.withOwner(s.withdrawApproval))
}

// approvalPath is the path of the page of the request id.
func approvalPath(id string) string { return approvalsPath + "/" + url.PathEscape(id) }

// unsureParam has a request's page say that the core's answer to the owner's decision
// never came (unsurePath).
const unsureParam = "unsure"

// stillUnsure is said there while the core doesn't answer that page either.
const stillUnsure = "OpenFief gave no answer to your last decision on an approval request, so nobody can say yet whether it counts, and it doesn't answer now either. Reload this page in a minute to see what became of it."

// unsurePath is where the owner goes when nobody knows what became of their decision on
// the request id: its page, which asks the core anew.
func unsurePath(id string) string { return approvalPath(id) + "?" + unsureParam }

// notWithdrawnParam has a request's page say that the core refused to take the approval
// back, as it does once its time has run out by its own clock.
const notWithdrawnParam = "not-withdrawn"

// notWithdrawn is st, of an approval the core refused to take back and has not noted
// the end of yet: it is not offered again.
func notWithdrawn(st approvalStatus) approvalStatus {
	st.Unused = false
	st.Label = "Approved, about to end"
	st.Says = "The core didn't take your approval back: its time has run out, or something else is ending it now. Reload this page in a minute to see what became of it."
	return st
}

// clearlyRefused reports whether err is the core's answer that it did not do what was
// asked. After any other failure it may have.
func clearlyRefused(err error) bool {
	code := connect.CodeOf(err)
	_, refused := refusalStatus(code)
	return refused || code == connect.CodeUnauthenticated
}

// openApprovals returns what the navigation shows of the approvals to the owner. A
// core that serves no kind of approval, or is older than them, has none; one that
// fails to answer now may, so the link stays, without a count.
func (s *server) openApprovals(r *http.Request, sess session) approvalsCount {
	if s.approvals == nil || !sess.Owner() {
		return approvalsCount{}
	}
	got, err := s.approvals.ListApprovals(r.Context(), connect.NewRequest(&identityv1.ListApprovalsRequest{
		Origin: sess.Origin, SessionToken: sess.Token, PageSize: approvalsCounted,
	}))
	if connect.CodeOf(err) == connect.CodeUnimplemented {
		return approvalsCount{}
	}
	if err != nil {
		s.log.WarnContext(r.Context(), "counting approvals", "code", connect.CodeOf(err).String())
		return approvalsCount{Served: true, Unknown: true}
	}
	nav := approvalsCount{Served: true, More: got.Msg.GetNextPageToken() != ""}
	for _, a := range got.Msg.GetApprovals() {
		if statusOf(a, s.now()).Open {
			nav.Open++
		}
	}
	return nav
}

// approvalsPage lists what the owner can still do something about, the one that
// expires first first.
func (s *server) approvalsPage(w http.ResponseWriter, r *http.Request, sess session) {
	if !sess.Inbox.Approvals.Served {
		s.errorPage(w, r, http.StatusNotFound, noApprovals)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), s.approvalsTime)
	defer cancel()
	got, err := s.approvals.ListApprovals(ctx, connect.NewRequest(&identityv1.ListApprovalsRequest{
		Origin: sess.Origin, SessionToken: sess.Token, PageSize: approvalsPageSize, PageToken: r.URL.Query().Get("after"),
	}))
	if err != nil {
		s.approvalFailed(w, r, "ListApprovals", err)
		return
	}
	data := &approvalsData{}
	if next := got.Msg.GetNextPageToken(); next != "" {
		data.Next = approvalsPath + "?after=" + url.QueryEscape(next)
	}
	rows := s.listedApprovals(ctx, sess, got.Msg.GetApprovals())
	for i := range rows {
		row := &rows[i]
		switch { // it may have ended since the core listed it
		case row.Status.Open:
			data.Waiting = append(data.Waiting, *row)
		case row.Status.Unused:
			data.Unused = append(data.Unused, *row)
		}
	}
	s.show(w, r, http.StatusOK, "approvals", page{Title: "Approvals", Session: &sess, Data: data})
}

// listedApprovals returns the rows of what the core listed. Their reads share the time
// of ctx, so once one of them got no answer in it, none is asked for any more, whichever
// of the two clocks ended it: the core's call or ctx.
func (s *server) listedApprovals(ctx context.Context, sess session, listed []*identityv1.Approval) []approvalRow {
	out := make([]approvalRow, 0, len(listed))
	late := false
	for _, a := range listed {
		if late = late || ctx.Err() != nil; late {
			out = append(out, s.unreadApproval(a))
			continue
		}
		row, err := s.listedApproval(ctx, sess, a)
		late = connect.CodeOf(err) == connect.CodeDeadlineExceeded
		out = append(out, row)
	}
	return out
}

// unreadApproval returns the row of a that the core listed and didn't give.
func (s *server) unreadApproval(a *identityv1.Approval) approvalRow {
	row := s.describeApproval(&identityv1.GetApprovalResponse{Approval: a}).approvalRow
	row.Unread = true
	return row
}

// listedApproval returns the row of a, which the core listed, with what it asks. When
// the core doesn't give the request now, the row says so: it hides no other one.
func (s *server) listedApproval(ctx context.Context, sess session, a *identityv1.Approval) (approvalRow, error) {
	full, err := s.getApproval(ctx, sess, a.GetId())
	if err != nil {
		s.log.WarnContext(ctx, "reading a listed approval", "code", connect.CodeOf(err).String())
		return s.unreadApproval(a), err
	}
	return s.describeApproval(full).approvalRow, nil
}

// approvalPage shows one request with everything that is signed, and what became of
// it. Only an open one can be approved or denied there.
func (s *server) approvalPage(w http.ResponseWriter, r *http.Request, sess session) {
	if !sess.Inbox.Approvals.Served {
		s.errorPage(w, r, http.StatusNotFound, noApprovals)
		return
	}
	got, err := s.getApproval(r.Context(), sess, r.PathValue("id"))
	if err != nil {
		s.approvalFailed(w, r, "GetApproval", err)
		return
	}
	data := s.describeApproval(got)
	s.readBeside(r.Context(), sess, data)
	if r.URL.Query().Has(notWithdrawnParam) && data.Status.Unused {
		data.Status = notWithdrawn(data.Status)
	}
	// What became of it is known once it has ended, whatever the owner's decision came to.
	data.Unsure = r.URL.Query().Has(unsureParam) && (data.Status.Open || data.Status.Unused)
	if data.Status.Open && data.KindID == approvals.KindNewFief {
		if source := s.fiefPrices(r, sess); !source.Asked {
			data.NoPrices = source.Says
		}
	}
	s.show(w, r, http.StatusOK, "approval", page{Title: "Approval request", Session: &sess, Data: data})
}

// getApproval reads the request id with its content.
func (s *server) getApproval(ctx context.Context, sess session, id string) (*identityv1.GetApprovalResponse, error) {
	got, err := s.approvals.GetApproval(ctx, connect.NewRequest(&identityv1.GetApprovalRequest{
		Origin: sess.Origin, SessionToken: sess.Token, ApprovalId: id,
	}))
	if err != nil {
		return nil, fmt.Errorf("GetApproval: %w", err)
	}
	return got.Msg, nil
}

// readBeside reads what stands on the page of a request beside its content: the text of the
// thesis it names, without which it can't be approved there, and while it is open what the
// fief is worth now, whether the thesis of an order changed since and what prices there are of
// its instruments. None of these three holds the owner up for longer than a page's reads may take together.
func (s *server) readBeside(ctx context.Context, sess session, data *approvalData) {
	if data.named != nil {
		data.Thesis = s.thesisSigned(ctx, sess, data.named)
		if data.Thesis.Missing != "" {
			data.Shown = ""
		}
	}
	if !data.Status.Open {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, s.approvalsTime)
	defer cancel()
	if data.worthOf != "" {
		data.Worth = s.worthNow(ctx, sess, data.worthOf)
	}
	if data.written != nil {
		data.ThesisSince = s.thesisSince(ctx, sess, data.written)
	}
	if len(data.listed) > 0 {
		data.Prices = s.pricesOf(ctx, sess, data.listed)
	}
}

// describeApproval returns a request as its page shows it. It has a digest to
// approve it with only when it is open and every part of it is in words. When it names a
// thesis, the caller takes the digest away again unless it shows the text.
func (s *server) describeApproval(got *identityv1.GetApprovalResponse) *approvalData {
	a, content := got.GetApproval(), got.GetContent()
	hash := sha256.Sum256(content)
	d := &approvalData{
		approvalRow: approvalRow{
			Href: approvalPath(a.GetId()), KindID: a.GetKind(), About: shownText(a.GetSubject()),
			Expires: when(a.GetExpiresAt().AsTime()), Status: statusOf(a, s.now()),
		},
		Hash: hex.EncodeToString(hash[:]), ID: a.GetId(), Subject: a.GetSubject(), Format: a.GetContentFormat(),
		Requested: exactly(a.GetRequestedAt().AsTime()), Rule: a.GetRefusedByRule(), RuleSays: refusedWords(a.GetRefusedByRule()), ExpiresExact: exactly(a.GetExpiresAt().AsTime()),
		Action: approvalPath(a.GetId()), NotText: !utf8.Valid(content),
	}
	if !d.NotText {
		d.Text = shownText(string(content))
	}
	v, words, err := s.readApproval(a, content)
	d.Kind = v.name
	if err != nil {
		return d
	}
	d.Known, d.Asks, d.About, d.Does = true, words.Asks, shownText(words.About), words.Does
	d.named, d.worthOf, d.written, d.listed = words.Thesis, words.WorthOf, words.written, words.Instruments
	for _, f := range words.Facts {
		d.Facts = append(d.Facts, approvalFact{Label: f.Label, Value: shownText(f.Value)})
	}
	if d.Status.Open {
		shown := shownDigest(&v, a, content)
		d.Shown = hex.EncodeToString(shown[:])
	}
	return d
}

// exactly writes a time as it is signed, to the microsecond, in UTC.
func exactly(t time.Time) string { return t.UTC().Format("2006-01-02 15:04:05.999999") + " UTC" }

// approvalStatuses are what the pages say of each state; {decided} and {expires} stand
// for the request's own times.
func approvalStatuses() map[identityv1.ApprovalState]approvalStatus {
	return map[identityv1.ApprovalState]approvalStatus{
		identityv1.ApprovalState_APPROVAL_STATE_UNSPECIFIED: {Tone: answer.ToneNeutral, Label: "Unknown", Says: "The core is newer than this UI, which doesn't know what became of this request. Update the UI plugin to see it."},
		identityv1.ApprovalState_APPROVAL_STATE_OPEN:        {Tone: answer.ToneWarn, Label: "Waiting for you", Says: "It waits for you until {expires}. Until you approve it, nothing is done.", Open: true},
		identityv1.ApprovalState_APPROVAL_STATE_APPROVED:    {Tone: answer.ToneOK, Label: "Approved, not used yet", Says: "You approved it at {decided}. What it asks for is not done yet, and can be until {expires}. You can still take your approval back.", Unused: true},
		identityv1.ApprovalState_APPROVAL_STATE_DENIED:      {Tone: answer.ToneNeutral, Label: "Denied", Says: "You denied it at {decided}. Nothing was done."},
		identityv1.ApprovalState_APPROVAL_STATE_USED:        {Tone: answer.ToneOK, Label: "Used", Says: "OpenFief acted on your approval at {decided}. It can't be used again. What became of it since isn't shown here: an order may still have been withdrawn before it was sent, and a fief stopped before it started."},
		identityv1.ApprovalState_APPROVAL_STATE_EXPIRED:     {Tone: answer.ToneNeutral, Label: "Expired", Says: "Its time ran out at {expires} before it was done. Nothing was done, and it can't be approved any more."},
		identityv1.ApprovalState_APPROVAL_STATE_SUPERSEDED:  {Tone: answer.ToneNeutral, Label: "Replaced", Says: "A newer request about the same record took its place. Nothing was done with this one, and it can't be approved any more."},
		identityv1.ApprovalState_APPROVAL_STATE_WITHDRAWN:   {Tone: answer.ToneNeutral, Label: "Withdrawn", Says: "Either OpenFief no longer asks, or the approval was taken back: by you, by signing out everywhere, or by removing the passkey that signed it. Nothing was done, and it can't be approved any more."},
		identityv1.ApprovalState_APPROVAL_STATE_REFUSED:     {Tone: answer.ToneDanger, Label: "Refused by a rule", Says: "You approved it, and a rule then refused it. Nothing was done, and it can't be approved any more."},
	}
}

// statusOf says what became of the request a at now. An open one whose expiry has come
// has expired, whether the core has noted it yet or not. One the owner approved can be
// taken back until the core says that it ended: this clock may be ahead of the core's,
// which could still use the approval. Past its expiry it says that this
// probably comes too late. A state this UI doesn't know leaves the owner nothing to do.
func statusOf(a *identityv1.Approval, now time.Time) approvalStatus {
	statuses := approvalStatuses()
	st, known := statuses[a.GetState()]
	if !known {
		st = statuses[identityv1.ApprovalState_APPROVAL_STATE_UNSPECIFIED]
	}
	expires := a.GetExpiresAt().AsTime()
	if st.Open && !now.Before(expires) {
		st = statuses[identityv1.ApprovalState_APPROVAL_STATE_EXPIRED]
	}
	if st.Unused && !now.Before(expires) {
		st.Says = "You approved it at {decided}. Its time has probably run out: it could be used until {expires}. You can still try to take your approval back."
	}
	st.Says = strings.NewReplacer("{decided}", when(a.GetDecidedAt().AsTime()), "{expires}", when(expires)).Replace(st.Says)
	return st
}

// approvalStart is the JSON a signature starts with: the digest of what the page
// shows, in hex.
type approvalStart struct {
	Shown string `json:"shown"`
}

// approvalBegin starts signing the request with the digest the page was served with
// (BeginApproval). It is never made anew here: the core refuses it when the page
// shows something else than what waits now.
func (s *server) approvalBegin(w http.ResponseWriter, r *http.Request, sess session) {
	var in approvalStart
	if !s.readJSON(w, r, &in) {
		return
	}
	shown, err := hex.DecodeString(in.Shown)
	if err != nil || len(shown) != sha256.Size || !sess.Inbox.Approvals.Served {
		s.jsonError(w, r, http.StatusBadRequest, "malformed request")
		return
	}
	got, err := s.approvals.BeginApproval(r.Context(), connect.NewRequest(&identityv1.BeginApprovalRequest{
		Origin: sess.Origin, SessionToken: sess.Token, ApprovalId: r.PathValue("id"), ShownSha256: shown,
	}))
	if connect.CodeOf(err) == connect.CodeInvalidArgument {
		s.jsonError(w, r, http.StatusConflict, "This page doesn't show what waits now. Reload it and read it again before you approve.")
		return
	}
	if err != nil {
		s.jsonFailed(w, r, "BeginApproval", err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, ceremonyStart{CeremonyID: got.Msg.GetCeremonyId(), Options: got.Msg.GetOptionsJson()})
}

// approvalFinish hands the passkey's signature to the core (FinishApproval) and
// opens the request's page again, which says what became of it, also when the core
// didn't answer and may have taken the approval or still be at it. When the core
// couldn't take the approval just now it says why instead: the request still waits.
func (s *server) approvalFinish(w http.ResponseWriter, r *http.Request, sess session) {
	var in ceremonyEnd
	if !s.readJSON(w, r, &in) {
		return
	}
	if !sess.Inbox.Approvals.Served {
		s.jsonError(w, r, http.StatusNotFound, noApprovals)
		return
	}
	got, err := s.approvals.FinishApproval(r.Context(), connect.NewRequest(&identityv1.FinishApprovalRequest{
		Origin: sess.Origin, SessionToken: sess.Token, CeremonyId: in.CeremonyID, CredentialJson: in.Credential,
	}))
	if err != nil && !clearlyRefused(err) {
		s.log.WarnContext(r.Context(), "call to the core failed", "method", "FinishApproval", "code", connect.CodeOf(err).String())
		s.jsonRedirect(w, r, unsurePath(r.PathValue("id")))
		return
	}
	if err != nil {
		s.jsonFailed(w, r, "FinishApproval", err)
		return
	}
	if why := got.Msg.GetNotTaken(); why != nil {
		s.jsonError(w, r, http.StatusConflict, notTakenWords(why))
		return
	}
	s.jsonRedirect(w, r, approvalPath(got.Msg.GetApproval().GetId()))
}

const (
	// ruleAgentInstalled is the rule that a fief's agent is installed and runs.
	ruleAgentInstalled = "agent_installed"
	// ruleFees is the rule that the owner said what the broker of an account without a trading
	// connection charges.
	ruleFees = "fee_rule"
	// ruleKill is the rule of a kill that stands.
	ruleKill = "kill"
	// The rules that refuse both a request the owner signed and a change they ask for.
	ruleSleeveCash        = "sleeve_cash"
	ruleAccountCash       = "account_cash"
	ruleAccountConnection = "account_connection"
	ruleDrawdownLimit     = "drawdown_limit"
	ruleChangedSince      = "changed_since"
	ruleFiefValue         = "fief_value"
	ruleFiefState         = "fief_state"
)

// refusedWords says what it means that the rule refused a request the owner signed, and what
// they can do.
func refusedWords(rule string) string {
	if words, ok := refusalWords()[rule]; ok {
		return words
	}
	return refusedOrderWords(rule)
}

// refusalWords are the words for each rule that refuses a request about a fief, or one about
// an order before its fief's own rules are asked (approvals.RefusalRules).
func refusalWords() map[string]string {
	return map[string]string{
		ruleChangedSince:   "Something this request names changed after you were asked, such as the fief itself or what you settled by hand. Nothing was done. Look at it as it is now, and ask again.",
		ruleAgentInstalled: "The fief's agent isn't installed, so nobody would be there to use its money. Nothing was done. Install the agent's plugin, and ask again.",
		"agent_replaced": "The plugin of the fief's agent was installed again, so it is another agent than the one you were asked about, or the one the fief is leased to. " +
			"Nothing was done. The new one can do nothing with the fief unless you approve a request that names it. " +
			"If the fief is active, kill the agent, clear the kill, and make the fief active again: that request names the new one.",
		"agent_eval": "The version that the fief's agent runs hasn't passed the agent eval, so it can only draft orders. Nothing was done. Ask again with the mode in which it drafts only.",
		"too_much_by_hand": "One request can't name every order and fill you have to judge, so this fief can't be made active again. " +
			"Either you settled too much by hand since you last approved it, or the name that an agent or a broker gave an order or a fill is too long. Nothing was done. " +
			"What is left is to revoke the fief, take over what it holds, and lease a new one.",
		"too_many_rules":      "The rules name more instruments than one request can hold. Nothing was done. Ask again with fewer.",
		"rule_set":            "The fief has no rules that hold, so nothing its agent sends could be checked. Nothing was done. Ask again with new rules.",
		"rule_set_expired":    "The rules had ended by the time you approved, so they would allow nothing. Nothing was done. Ask again with a later end.",
		"kept_fill":           "The broker reported a fill that the fief's books lack. Nothing was done. Say whether it is the fief's, and then ask again.",
		ruleDrawdownLimit:     "The fief is too far below its highest value for this drawdown limit. Nothing was done. Ask again with a wider limit, or once it has recovered.",
		ruleKill:              "A kill stands over the fief, so its agent can be given nothing. Nothing was done. Clear the kill first, and then ask again.",
		"thesis_version":      "The version of the thesis that this request names isn't there any more. Nothing was done. Ask again with the thesis as it is now.",
		ruleSleeveCash:        "With this, the sleeve's leases would be more than its cash. Nothing was done. Ask again for less, or once the sleeve has more cash.",
		ruleAccountCash:       "With this, the account's fiefs would have more left to spend than the account has cash. Nothing was done. Ask again for less, or once the account has more cash.",
		"account":             "The fief can't use the account this request names: it isn't in the fief's sleeve, or the fief has another one already. Nothing was done. Ask again with an account it can use.",
		ruleAccountConnection: "The account's connection to its broker doesn't allow the mode this request asks for. Nothing was done. Ask again with a mode it allows.",
		ruleFees:              "OpenFief can't trade on this fief's account, so it needs to know what your broker charges, and the account has no fee rule. Nothing was done. Set one on the account, 0 if your broker charges nothing, and ask again.",
		"fee_rule_currency":   "The minimum in the account's fee rule is in another currency than the fief's lease, so OpenFief can't tell the fief's fees by it. Nothing was done. Set the minimum in the lease's currency, and ask again.",
		"manual_mode":         "This version of OpenFief can't run a fief in manual mode yet, in which you place the orders yourself. Nothing was done. Ask again with draft-only.",
		"lease_ceiling":       "This is more than the ceiling you set for the fief's lease. Nothing was done. Ask again for less, or raise the ceiling with it.",
		"lease_usage":         "The fief already uses more than this would leave it. Nothing was done. Ask again with a larger lease, or once the fief has sold something.",
		"open_orders":         "The fief still has orders that aren't settled. Nothing was done. Wait until each of them is, and then ask again.",
		"exit_reserve":        "The lease doesn't cover the fees for selling what the fief holds. Nothing was done. Ask again with a larger lease.",
		ruleFiefValue:         "What the fief is worth doesn't allow this: one that is worth nothing takes no money, and you can't take out all that it is worth. Nothing was done. Ask again for another amount.",
		ruleFiefState:         "The fief's state doesn't allow this any more, as when it was suspended or closed since you were asked. Nothing was done. Look at the fief as it is now, and ask again if you still want it.",
	}
}

// refusedOrderWords is refusedWords for an order.
func refusedOrderWords(rule string) string {
	switch rule {
	case "order_expired":
		return "It was too late for this order when you approved. Nothing was done, and it isn't sent."
	case "order_state":
		return "The order didn't wait for your approval any more, as when its agent withdrew it or a kill ended it, or the fief's mode has changed since. Nothing was done."
	case "agent.replaced":
		return "The plugin of the agent that sent this order was uninstalled or installed again since, so it isn't the agent you leased the fief to. The order isn't sent, and what it held is free again."
	case "agent.eval":
		return "The fief's agent was upgraded since to a version that hasn't passed the agent eval, so it can only draft orders. The order isn't sent, and what it held is free again."
	}
	if words, ok := orderRules()[rule]; ok {
		return "The fief's rules deny this order now: " + words + ". It isn't sent, and the money it held is free again. The agent is told which rule it was."
	}
	return ""
}

// orderRules say what an order that a pre-trade rule denies has against it, by the rule's ID.
func orderRules() map[string]string {
	return map[string]string{
		"instrument.allow-list": "they no longer let the agent buy its instrument",
		"price-band":            "its limit price is too far from the latest price",
		"no-leverage":           "the fief hasn't the money, or the units, for it",
		"minimum-liquidity":     "its instrument trades too little for its size",
		"scope.side":            "they no longer allow its side",
		"scope.max-notional":    "it is larger than one purchase may be",
		"scope.expiry":          "they have ended",
	}
}

// notTakenWords says why a request the owner signed still waits, and what to do about it.
func notTakenWords(why *identityv1.ApprovalNotTaken) string {
	if why.GetRule() == "waiting_intents" {
		return "Not approved: the fief has orders that wait for your decision. Decide on each of those first, and then approve this request again. " +
			"Nothing was done and your signature was dropped."
	}
	if why.GetRule() == ruleKill && why.GetReason() == "unfinished" {
		return "Not approved: the kill hasn't stopped every fief it reaches yet. It goes on by itself, so approve this request again a little later. " +
			"Nothing was done and your signature was dropped."
	}
	if words := waitingForAgentWords(why.GetRule(), why.GetReason()); words != "" {
		return "Not approved: " + words + " Then approve this request again. Nothing was done and your signature was dropped."
	}
	if why.GetRule() == ruleFees {
		return "Not approved: OpenFief can't read the fee rule of the fief's account now. Approve this request again in a moment. Nothing was done and your signature was dropped."
	}
	const again = "Nothing was done and your signature was dropped. The order still waits, so you can approve it again until this request ends."
	switch {
	case why.GetRule() == "pre_trade_rules":
		return "Not approved: the fief's rules or the prices they need can't be read now. " + again
	case why.GetRule() == ruleFiefState && why.GetReason() == "not_active":
		return "Not approved: the fief isn't active, so none of its orders goes out. " + again
	case orderRules()[why.GetRule()] != "":
		return "Not approved: OpenFief lacks the prices or the volumes that a rule of the fief needs for this order (“" + why.GetReason() + "”). " + again
	}
	return "Not approved: the rule “" + why.GetRule() + "” can't be checked now (“" + why.GetReason() +
		"”). Nothing was done and your signature was dropped. The request still waits, so you can try again later."
}

// waitingForAgentWords says what the owner does first about a request that waits for its fief's
// agent by the rule for the reason, and nothing for any other rule.
func waitingForAgentWords(rule, reason string) string {
	switch {
	case rule == "agents" && reason == "not_enforced":
		return "agents run only on a core that asks SpiceDB for permissions (--authz=spicedb), and this one doesn't. Start it that way first."
	case rule == "agents":
		return "agents are off. Turn them on in Settings first."
	case rule == ruleAgentInstalled && reason == "not_running":
		return "the fief's agent is installed, but no version of it runs now. Its plugin waits for you to grant what it asks for, its image was refused, or the cluster keeps it from running for a while. Settle that first, or wait until it runs again."
	case rule == ruleAgentInstalled:
		return "OpenFief doesn't know yet which agents are installed. Wait a little."
	}
	return ""
}

// denyApproval denies an open request (DenyApproval). It takes no passkey, since a
// denial leaves everything as it is.
func (s *server) denyApproval(w http.ResponseWriter, r *http.Request, sess session) {
	id := r.PathValue("id")
	s.decideApproval(w, r, sess, "DenyApproval", approvalPath(id), func() error {
		_, err := s.approvals.DenyApproval(r.Context(), connect.NewRequest(&identityv1.DenyApprovalRequest{Origin: sess.Origin, SessionToken: sess.Token, ApprovalId: id}))
		return err //nolint:wrapcheck // decideApproval answers by its code
	})
}

// withdrawApproval takes back an approval that wasn't used yet (WithdrawApproval).
func (s *server) withdrawApproval(w http.ResponseWriter, r *http.Request, sess session) {
	id := r.PathValue("id")
	s.decideApproval(w, r, sess, "WithdrawApproval", approvalPath(id)+"?"+notWithdrawnParam, func() error {
		_, err := s.approvals.WithdrawApproval(r.Context(), connect.NewRequest(&identityv1.WithdrawApprovalRequest{Origin: sess.Origin, SessionToken: sess.Token, ApprovalId: id}))
		return err //nolint:wrapcheck // decideApproval answers by its code
	})
}

// decideApproval runs decide, the owner's call named method, and opens the request's
// page again. When the request can't be decided on any more, that page, at late, says
// what became of it, so it is the answer too, as it is when the core didn't answer.
func (s *server) decideApproval(w http.ResponseWriter, r *http.Request, sess session, method, late string, decide func() error) {
	if !sess.Inbox.Approvals.Served {
		s.errorPage(w, r, http.StatusNotFound, noApprovals)
		return
	}
	// Every path stays under approvalsPath whatever the ID is: approvalPath escapes it.
	to := approvalPath(r.PathValue("id"))
	switch err := decide(); {
	case err == nil:
	case connect.CodeOf(err) == connect.CodeFailedPrecondition:
		to = late
	case clearlyRefused(err):
		s.approvalFailed(w, r, method, err)
		return
	default:
		s.log.WarnContext(r.Context(), "call to the core failed", "method", method, "code", connect.CodeOf(err).String())
		to = unsurePath(r.PathValue("id"))
	}
	http.Redirect(w, r, to, http.StatusSeeOther) //nolint:gosec // G710: the target is this site's own path
}

// approvalFailed answers a failed call about approvals: a request that doesn't
// exist is a 404, anything else as every failed call is answered.
func (s *server) approvalFailed(w http.ResponseWriter, r *http.Request, method string, err error) {
	if connect.CodeOf(err) == connect.CodeNotFound {
		s.errorPage(w, r, http.StatusNotFound, "There is no such approval request.")
		return
	}
	s.coreFailed(w, r, method, err)
}
