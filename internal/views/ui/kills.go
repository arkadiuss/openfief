package ui

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"connectrpc.com/connect"

	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const (
	// killPath is the page the owner kills on (D-245, D-275). Without a scope in its address it
	// asks which agents.
	killPath = fiefsPath + "/kill"
	// killsPath is over the page of each kill that stands, by its number.
	killsPath = fiefsPath + "/kills"
	// killTitle is the title of the pages.
	killTitle = "Kill agents"
	// killLabel names a kill that ran.
	killLabel = "A kill"
)

// The query parameters of killPath: what to kill, and that the last kill from the page wasn't
// recorded, or stands while its number isn't known. Signing in drops them, so a link from elsewhere leads to the choice.
const (
	killScopeParam   = "scope"
	killIDParam      = "id"
	notRecordedParam = "not-recorded"
	ranParam         = "ran"
)

// The scopes as the addresses have them.
const (
	killsAgent      = "agent"
	killsSleeve     = "sleeve"
	killsEverything = "everything"
)

// noKills is what the pages say with a core that serves no kills.
const noKills = "This core takes no kill from here."

// killOf is what a kill stops, as the pages name it. Agent and Sleeve are other people's text.
type killOf struct {
	// Kind and ID are the scope as an address has it.
	Kind, ID string
	// Name is the sleeve's; its ID when the core has no name for it.
	Name string
}

// Href is the page that asks the owner to confirm the kill.
func (k killOf) Href() string {
	q := url.Values{killScopeParam: {k.Kind}}
	if k.ID != "" {
		q.Set(killIDParam, k.ID)
	}
	return killPath + "?" + q.Encode()
}

// Agent reports a kill of one agent, and Sleeve one of a sleeve's agents. Else it is of every agent.
func (k killOf) Agent() bool { return k.Kind == killsAgent }

// Sleeve reports a kill of the agents of one sleeve.
func (k killOf) Sleeve() bool { return k.Kind == killsSleeve }

// scope returns k as the core has it.
func (k killOf) scope() *viewsv1.KillScope {
	kinds := map[string]viewsv1.KillScopeKind{
		killsAgent: viewsv1.KillScopeKind_KILL_SCOPE_KIND_AGENT, killsSleeve: viewsv1.KillScopeKind_KILL_SCOPE_KIND_SLEEVE,
		killsEverything: viewsv1.KillScopeKind_KILL_SCOPE_KIND_GLOBAL,
	}
	return &viewsv1.KillScope{Kind: kinds[k.Kind], Id: k.ID}
}

// killNamed returns the kill that kind and id name, and false when they name none: an agent or a
// sleeve without its ID never becomes a kill of everything.
func killNamed(kind, id string) (killOf, bool) {
	switch kind {
	case killsAgent, killsSleeve:
		return killOf{Kind: kind, ID: id, Name: id}, id != ""
	case killsEverything:
		return killOf{Kind: kind}, id == ""
	}
	return killOf{}, false
}

// killWas returns what a kill of the core's stops; one of a kind this UI doesn't know has none.
func killWas(s *viewsv1.KillScope, sleeve string) killOf {
	kinds := map[viewsv1.KillScopeKind]string{
		viewsv1.KillScopeKind_KILL_SCOPE_KIND_AGENT: killsAgent, viewsv1.KillScopeKind_KILL_SCOPE_KIND_SLEEVE: killsSleeve,
		viewsv1.KillScopeKind_KILL_SCOPE_KIND_GLOBAL: killsEverything,
	}
	out := killOf{Kind: kinds[s.GetKind()], ID: s.GetId(), Name: s.GetId()}
	if sleeve != "" {
		out.Name = sleeve
	}
	return out
}

// killRow is a kill that stands.
type killRow struct {
	Of       killOf
	Href, At string
	Finished bool
	// Newest reports that no newer kill of the same scope stands: the one the owner clears.
	Newest bool

	number int64
}

// killsNow is what the core says of the kills that stand.
type killsNow struct {
	// Served reports that the core takes kills, Unread that it didn't say just now which stand, and
	// Clearing that it takes a request to clear one.
	Served, Unread, Clearing bool
	Rows                     []killRow
}

// newestOf returns the newest kill of the scope k that stands, nil when none does.
func (n *killsNow) newestOf(k killOf) *killRow {
	for i := range n.Rows {
		if n.Rows[i].Newest && n.Rows[i].Of.Kind == k.Kind && n.Rows[i].Of.ID == k.ID {
			return &n.Rows[i]
		}
	}
	return nil
}

// killReach is a fief that a kill reaches.
type killReach struct {
	Href, Agent, Sleeve string
	// Is says what state it is in and which orders are open.
	Is string
	// ByHand reports that the owner cancels its orders at the broker themselves, and OwnSales that
	// a sale the owner ordered stays open.
	ByHand, OwnSales bool

	sleeveID string
	// stopped reports that a kill has nothing left to do for it: it isn't open, nor has it an order
	// that may be.
	stopped bool
}

// killReaches is what a kill finds, or what it left open.
type killReaches struct {
	Fiefs []killReach
	// Trading reports that the core trades: else it cancels nothing at a broker.
	Trading bool
	// Unread reports that the core didn't say just now.
	Unread bool
}

// ByHand reports whether the owner cancels orders of any of the fiefs themselves.
func (k *killReaches) ByHand() bool {
	for i := range k.Fiefs {
		if k.Fiefs[i].ByHand {
			return true
		}
	}
	return false
}

// OwnSales reports whether a sale the owner ordered stays open.
func (k *killReaches) OwnSales() bool {
	for i := range k.Fiefs {
		if k.Fiefs[i].OwnSales {
			return true
		}
	}
	return false
}

// Reaches says how many fiefs there are.
func (k *killReaches) Reaches() string { return countWords(len(k.Fiefs), "fief", "fiefs") }

// sameAgent leaves the agent off each fief when the kill is of that agent alone.
func (k *killReaches) sameAgent(of killOf) {
	for i := range k.Fiefs {
		if of.Agent() {
			k.Fiefs[i].Agent = ""
		}
	}
}

// killData is what killPath shows: the kill to confirm, or the choice when there is none.
type killData struct {
	killReaches

	Crumbs []crumb
	// Agents and Sleeves are what there is to choose.
	Agents, Sleeves []killOf
	// Of is the kill to confirm, nil for the choice.
	Of *killOf
	// Stands is the kill of the same scope that stands already.
	Stands *killRow
	// NoPasskey reports that the owner has no passkey for this address, so can't kill here.
	NoPasskey bool
	// CantClear reports that this core has no way yet to clear a kill.
	CantClear bool
	// Unsure reports that the core gave no answer to the last kill from this page, and NotRecorded
	// that it couldn't record it.
	Unsure, NotRecorded bool
	// Unproven reports that the address says that a kill stands, which nothing proves while the core
	// doesn't say. Again is the address to look again at, of one that is proven.
	Unproven bool
	Again    string
	// StandsUnread reports that the core didn't say just now which kills stand.
	StandsUnread bool
}

// killedData is what the page of a kill that stands shows.
type killedData struct {
	killRow
	killReaches

	Crumbs []crumb
	// Newer is the kill of the same scope that the owner clears instead; empty for the newest.
	Newer string
	// CanClear reports that the owner can ask to clear it now.
	CanClear  bool
	CantClear bool
	// SellHref sells what the fiefs it reached hold (D-245); empty with a core that serves no sales.
	SellHref string
}

// killRoutes maps the owner's kills, every one the owner's alone.
func (s *server) killRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+killPath, s.withOwner(s.killPage))
	mux.HandleFunc("POST "+killPath+"/sign/begin", s.withOwner(s.killBegin))
	mux.HandleFunc("POST "+killPath+"/sign/finish", s.withOwner(s.killFinish))
	mux.HandleFunc("GET "+killsPath+"/{number}", s.withOwner(s.killedPage))
	mux.HandleFunc("POST "+killsPath+"/{number}/clear", s.withOwner(s.killClear))
}

// killsStanding reads the kills that stand. A core older than the kills serves none; one that fails to
// answer now may, so killing stays offered.
func (s *server) killsStanding(r *http.Request, sess session) (killsNow, error) {
	if s.kills == nil {
		return killsNow{}, nil
	}
	got, err := s.kills.ListKills(r.Context(), connect.NewRequest(&viewsv1.ListKillsRequest{Origin: sess.Origin, SessionToken: sess.Token}))
	switch {
	case connect.CodeOf(err) == connect.CodeUnimplemented:
		return killsNow{}, nil
	case err != nil:
		return killsNow{Served: true, Unread: true}, s.partFailed(r, "ListKills", err)
	}
	out := killsNow{Served: true, Clearing: got.Msg.GetClearingServed()}
	newest := map[string]int{}
	for i, k := range got.Msg.GetKills() {
		row := killRow{
			Of: killWas(k.GetScope(), k.GetSleeveName()), At: stamp(k.GetRecordedAt()), Finished: k.GetFinished(), Newest: true,
			Href: killedPath(k.GetKillId()), number: k.GetKillId(),
		}
		scope := row.Of.Kind + " " + row.Of.ID
		if before, ok := newest[scope]; ok {
			out.Rows[before].Newest = false
		}
		newest[scope] = i
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}

// killedPath is the page of the kill that stands under number.
func killedPath(number int64) string { return killsPath + "/" + strconv.FormatInt(number, 10) }

// killPreview reads what a kill of k would stop now, and names its sleeve.
func (s *server) killPreview(r *http.Request, sess session, k *killOf) (killReaches, error) {
	got, err := s.kills.PreviewKill(r.Context(), connect.NewRequest(&viewsv1.PreviewKillRequest{Origin: sess.Origin, SessionToken: sess.Token, Scope: k.scope()}))
	if err != nil {
		return killReaches{Unread: true}, s.partFailed(r, "PreviewKill", err)
	}
	if name := got.Msg.GetSleeveName(); name != "" && k.Sleeve() {
		k.Name = name
	}
	out := killReaches{Trading: got.Msg.GetTrading()}
	for _, f := range got.Msg.GetFiefs() {
		out.Fiefs = append(out.Fiefs, killReachOf(f, out.Trading))
	}
	return out, nil
}

// killReachOf puts a fief that a kill reaches in words.
func killReachOf(f *viewsv1.KillFief, trading bool) killReach {
	may := f.GetOpenOrders() > 0 || f.GetOrdersUnknown()
	is, runs := killStateWord(f.GetState())
	return killReach{
		Href: fiefsPath + "/" + url.PathEscape(f.GetFiefId()), Agent: f.GetAgentId(), Sleeve: f.GetSleeveName(), sleeveID: f.GetSleeveId(),
		Is: strings.Join(append([]string{is}, killOrderWords(f)...), ", "), ByHand: trading && !f.GetConnected() && may, OwnSales: f.GetOwnSales() > 0,
		stopped: !runs && !may && f.GetOwnSales() == 0,
	}
}

// killStateWord says what state a fief is in, and whether a kill has still to stop it.
func killStateWord(s viewsv1.FiefState) (is string, runs bool) { //nolint:nonamedreturns // they say which is which
	switch s {
	case viewsv1.FiefState_FIEF_STATE_PROPOSED:
		return "waits for your approval", false
	case viewsv1.FiefState_FIEF_STATE_APPROVED:
		return "approved, not open yet", true
	case viewsv1.FiefState_FIEF_STATE_ACTIVE:
		return "active", true
	case viewsv1.FiefState_FIEF_STATE_SUSPENDED:
		return "suspended", false
	case viewsv1.FiefState_FIEF_STATE_REVOKED:
		return "revoked", false
	case viewsv1.FiefState_FIEF_STATE_CLOSED:
		return "closed", false
	case viewsv1.FiefState_FIEF_STATE_UNSPECIFIED:
	}
	return "in a state this UI doesn't know", true
}

// killOrderWords says which orders of a fief may be open; nothing when none is.
func killOrderWords(f *viewsv1.KillFief) []string {
	var out []string
	if n := f.GetOpenOrders(); n > 0 {
		out = append(out, "with "+countWords(int(n), "open order", "open orders"))
	}
	if n := f.GetOwnSales(); n > 0 {
		out = append(out, "with "+countWords(int(n), "open sale you ordered", "open sales you ordered"))
	}
	if f.GetOrdersUnknown() {
		out = append(out, "with orders that OpenFief can't read")
	}
	return out
}

// killPage asks the owner to confirm the kill its address names, or which agents to kill.
func (s *server) killPage(w http.ResponseWriter, r *http.Request, sess session) {
	q := r.URL.Query()
	k, named := killNamed(q.Get(killScopeParam), q.Get(killIDParam))
	if !named {
		k, _ = killNamed(killsEverything, "")
	}
	now, err := s.killsStanding(r, sess)
	if err != nil {
		s.coreFailed(w, r, "ListKills", err)
		return
	}
	if !now.Served {
		s.errorPage(w, r, http.StatusNotFound, noKills)
		return
	}
	if s.killRan(w, r, sess, k, &now) {
		return
	}
	data := &killData{Crumbs: killCrumbs("Kill"), StandsUnread: now.Unread, CantClear: !now.Unread && !now.Clearing}
	if data.killReaches, err = s.killPreview(r, sess, &k); err != nil {
		s.coreFailed(w, r, "PreviewKill", err)
		return
	}
	if !named {
		data.Agents, data.Sleeves = killChoice(data.Fiefs)
		s.show(w, r, http.StatusOK, "kill", page{Title: killTitle, OfFiefs: true, Session: &sess, Data: data})
		return
	}
	data.Of, data.Stands = &k, now.newestOf(k)
	data.sameAgent(k)
	data.Unsure, data.NotRecorded, data.Unproven = q.Has(unsureParam), q.Has(notRecordedParam), q.Has(ranParam) && now.Unread
	data.NoPasskey = s.noPasskeyHere(r, sess)
	s.show(w, r, http.StatusOK, "kill", page{Title: killTitle, OfFiefs: true, Session: &sess, Data: data})
}

// killRan answers at the address that ranParam names, after a kill of k that stands but whose number the core couldn't say, and reports whether
// it did: it leads to the kill's page once the core says which kills stand, and says what isn't known
// while it doesn't. That one stands is said only with the proof that the core told this session so (killProofs):
// without one, and when none stands any more, the page to kill on answers.
func (s *server) killRan(w http.ResponseWriter, r *http.Request, sess session, k killOf, now *killsNow) bool {
	q := r.URL.Query()
	if !q.Has(ranParam) {
		return false
	}
	if row := now.newestOf(k); row != nil {
		http.Redirect(w, r, row.Href, http.StatusSeeOther)
		return true
	}
	proof := q.Get(ranParam)
	if !now.Unread || !s.killProofs.good(proof, sess.Token, k, s.now()) {
		return false
	}
	s.show(w, r, http.StatusOK, "killran", page{Title: killLabel, OfFiefs: true, Session: &sess, Data: &killData{Crumbs: killCrumbs("Kill"), Of: &k, Again: k.Href() + "&" + ranParam + "=" + proof}})
	return true
}

// killCrumbs leads back from a page of the kills.
func killCrumbs(here string) []crumb {
	return []crumb{{Href: accountsPath, Text: accountsTitle}, {Href: fiefsPath, Text: fiefsTitle}, {Text: here}}
}

// killChoice returns the agents and the sleeves of the fiefs that a kill of everything reaches,
// each once: those there is something to kill of.
func killChoice(fiefs []killReach) (agents, sleeves []killOf) { //nolint:nonamedreturns // they say which is which
	seen := map[killOf]bool{}
	for i := range fiefs {
		agent, isAgent := killNamed(killsAgent, fiefs[i].Agent)
		if isAgent && !seen[agent] {
			seen[agent] = true
			agents = append(agents, agent)
		}
		sleeve, isSleeve := killNamed(killsSleeve, fiefs[i].sleeveID)
		if isSleeve && !seen[sleeve] {
			seen[sleeve] = true
			if fiefs[i].Sleeve != "" {
				sleeve.Name = fiefs[i].Sleeve
			}
			sleeves = append(sleeves, sleeve)
		}
	}
	return agents, sleeves
}

// noPasskeyHere reports that the owner has no passkey for the page's address. While the core
// doesn't say, it isn't known, and beginning a kill tells.
func (s *server) noPasskeyHere(r *http.Request, sess session) bool {
	got, err := s.auth.GetLoginMethods(r.Context(), connect.NewRequest(&identityv1.GetLoginMethodsRequest{Origin: sess.Origin}))
	if err != nil {
		s.log.WarnContext(r.Context(), "call to the core failed", "method", "GetLoginMethods", "code", connect.CodeOf(err).String())
		return false
	}
	return !got.Msg.GetPasskeyRegistered()
}

// killStart is the JSON a kill's signature starts with: the scope the page shows.
type killStart struct {
	Scope string `json:"scope"`
	ID    string `json:"id"`
}

// killEnd is the JSON it finishes with. The scope is only where the page leads next: what is
// killed is what was signed.
type killEnd struct {
	killStart

	CeremonyID string `json:"ceremonyId"`
	Credential string `json:"credential"`
}

// killBegin asks the core for what the owner's passkey is to sign (BeginKill). Nothing is stopped
// yet.
func (s *server) killBegin(w http.ResponseWriter, r *http.Request, sess session) {
	var in killStart
	if !s.readJSON(w, r, &in) {
		return
	}
	k, named := killNamed(in.Scope, in.ID)
	if !named || s.kills == nil {
		s.jsonError(w, r, http.StatusBadRequest, "malformed request")
		return
	}
	got, err := s.kills.BeginKill(r.Context(), connect.NewRequest(&viewsv1.BeginKillRequest{Origin: sess.Origin, SessionToken: sess.Token, Scope: k.scope()}))
	if err != nil {
		s.killRefused(w, r, "BeginKill", err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, ceremonyStart{CeremonyID: got.Msg.GetCeremonyId(), Options: got.Msg.GetOptionsJson()})
}

// killFinish hands the passkey's signature to the core, which kills at once (Kill), and opens the
// page that says what came of it. Without the core's answer nobody can say, and the page to kill on
// says that.
func (s *server) killFinish(w http.ResponseWriter, r *http.Request, sess session) {
	var in killEnd
	if !s.readJSON(w, r, &in) {
		return
	}
	k, named := killNamed(in.Scope, in.ID)
	if !named || s.kills == nil {
		s.jsonError(w, r, http.StatusBadRequest, "malformed request")
		return
	}
	got, err := s.kills.Kill(r.Context(), connect.NewRequest(&viewsv1.KillRequest{
		Origin: sess.Origin, SessionToken: sess.Token, CeremonyId: in.CeremonyID, CredentialJson: in.Credential,
	}))
	if err != nil && !clearlyRefused(err) {
		s.log.WarnContext(r.Context(), "call to the core failed", "method", "Kill", "code", connect.CodeOf(err).String())
		s.jsonRedirect(w, r, k.Href()+"&"+unsureParam)
		return
	}
	if err != nil {
		s.killRefused(w, r, "Kill", err)
		return
	}
	s.jsonRedirect(w, r, killLeadsTo(got.Msg, k, s.killProofs.of(sess.Token, k, s.now())))
}

// killLeadsTo is the page that says what came of the kill of k. proof is for one that stands and whose
// number the core couldn't say.
func killLeadsTo(did *viewsv1.KillResponse, k killOf, proof string) string {
	switch did.GetOutcome() {
	case viewsv1.KillOutcome_KILL_OUTCOME_DONE, viewsv1.KillOutcome_KILL_OUTCOME_UNFINISHED:
		if did.GetKillId() == 0 {
			return k.Href() + "&" + ranParam + "=" + proof // it stands, and the core couldn't say under which number
		}
		return killedPath(did.GetKillId())
	case viewsv1.KillOutcome_KILL_OUTCOME_NOT_RECORDED:
		return k.Href() + "&" + notRecordedParam
	case viewsv1.KillOutcome_KILL_OUTCOME_UNSPECIFIED:
	}
	return k.Href() + "&" + unsureParam
}

// killRefusalOf returns why the core did nothing; unspecified when err says no reason.
func killRefusalOf(err error) viewsv1.KillRefusalReason {
	ce, ok := errors.AsType[*connect.Error](err)
	if !ok {
		return viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_UNSPECIFIED
	}
	for _, d := range ce.Details() {
		msg, valueErr := d.Value()
		if valueErr != nil {
			continue
		}
		if refused, is := msg.(*viewsv1.KillRefused); is {
			return refused.GetReason()
		}
	}
	return viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_UNSPECIFIED
}

// killRefusalWords says why nothing was done; empty for a reason this UI doesn't know.
func killRefusalWords(reason viewsv1.KillRefusalReason) string {
	return map[viewsv1.KillRefusalReason]string{
		viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_NO_PASSKEY:          "Nothing was stopped. Killing needs a passkey for this address, and you have none here.",
		viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_NOT_SIGNED:          "Nothing was stopped. What came back isn't a signature of this kill by a passkey you have now. Try again.",
		viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_CEREMONY_OVER:       "This attempt stopped nothing: its passkey prompt was too old, or used already. Try again.",
		viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_CHANGED:             "Nothing was asked. This isn't the newest kill that stands there. Go back to the fiefs and open that one.",
		viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_UNFINISHED:          "Nothing was asked. The kill hasn't stopped everything yet, and can be cleared only once it has.",
		viewsv1.KillRefusalReason_KILL_REFUSAL_REASON_CLEARING_NOT_SERVED: "Nothing was asked. This version of OpenFief can't clear a kill yet.",
	}[reason]
}

// killRefused answers the page's script when no kill was begun or none was done.
func (s *server) killRefused(w http.ResponseWriter, r *http.Request, method string, err error) {
	if words := killRefusalWords(killRefusalOf(err)); words != "" {
		s.jsonError(w, r, http.StatusConflict, words)
		return
	}
	s.jsonFailed(w, r, method, err)
}

// killNumbered returns the kill that stands under the number in r's address, nil when none does,
// having answered when the core didn't say.
func (s *server) killNumbered(w http.ResponseWriter, r *http.Request, sess session) (*killRow, *killsNow) {
	now, err := s.killsStanding(r, sess)
	if err != nil {
		s.coreFailed(w, r, "ListKills", err)
		return nil, nil
	}
	if now.Unread {
		s.errorPage(w, r, http.StatusBadGateway, "The OpenFief core could not answer. Try again in a moment.")
		return nil, nil
	}
	for i := range now.Rows {
		if strconv.FormatInt(now.Rows[i].number, 10) == r.PathValue("number") {
			return &now.Rows[i], &now
		}
	}
	s.errorPage(w, r, http.StatusNotFound, "No such kill stands. If you cleared it, that is why.")
	return nil, nil
}

// killedPage shows a kill that stands: whether it is finished, and what it left open.
func (s *server) killedPage(w http.ResponseWriter, r *http.Request, sess session) {
	row, now := s.killNumbered(w, r, sess)
	if row == nil {
		return
	}
	data := &killedData{
		killRow: *row, Crumbs: killCrumbs(killLabel), CantClear: !now.Clearing, CanClear: now.Clearing && row.Finished && row.Newest,
	}
	if newest := now.newestOf(row.Of); newest != nil && !row.Newest {
		data.Newer = newest.Href
	}
	if s.sales != nil {
		data.SellHref = sellKilledHref(row.Of)
	}
	var err error
	if data.killReaches, err = s.killPreview(r, sess, &data.Of); err != nil {
		s.coreFailed(w, r, "PreviewKill", err)
		return
	}
	data.sameAgent(data.Of)
	data.Fiefs = slices.DeleteFunc(data.Fiefs, func(f killReach) bool { return f.stopped })
	s.show(w, r, http.StatusOK, "killed", page{Title: killLabel, OfFiefs: true, Session: &sess, Data: data})
}

// killClear asks for the owner's approval to clear a kill (AskKillClear) and opens it. It clears
// nothing.
func (s *server) killClear(w http.ResponseWriter, r *http.Request, sess session) {
	row, _ := s.killNumbered(w, r, sess)
	if row == nil {
		return
	}
	got, err := s.kills.AskKillClear(r.Context(), connect.NewRequest(&viewsv1.AskKillClearRequest{
		Origin: sess.Origin, SessionToken: sess.Token, Scope: row.Of.scope(), KillId: row.number,
	}))
	if words := killRefusalWords(killRefusalOf(err)); words != "" {
		s.errorPage(w, r, http.StatusConflict, words)
		return
	}
	if err != nil {
		s.coreFailed(w, r, "AskKillClear", err)
		return
	}
	http.Redirect(w, r, approvalPath(got.Msg.GetApprovalId()), http.StatusSeeOther)
}
