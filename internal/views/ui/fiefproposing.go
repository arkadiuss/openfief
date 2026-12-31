package ui

import (
	"crypto/rand"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"connectrpc.com/connect"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const (
	// proposePath is the page a fief is proposed on.
	proposePath = fiefsPath + "/new"
	// fiefTermsPath is over the page that sets the terms of a fief that is only proposed.
	fiefTermsPath = fiefsPath + "/terms"

	proposeTitle   = "Propose a fief"
	fiefTermsTitle = "Set its terms"
	// thesisParam has the page propose a fief on that thesis.
	thesisParam = "thesis"
)

// fiefNeed is something that has to be there before a fief can be proposed, and where to add it.
// Command is what the owner runs for it on their computer, empty when the page linked to is enough.
type fiefNeed struct{ Says, Href, Link, Command string }

// textOption is a choice of a form by a text that others may have written.
type textOption struct {
	Key, Text string
	On        bool
}

// fiefAccount is an account of a sleeve that a fief can lease cash in, in one currency.
type fiefAccount struct {
	Key, ID, Name, Sleeve, SleeveName string
	Free                              *viewsv1.Money
	Connected                         bool
}

// proposeData is what the page that proposes a fief shows, and the one that sets its terms.
type proposeData struct {
	Form fiefTermsForm

	Crumbs []crumb
	Errors []string
	// Fief is the fief that is proposed already, nil for a new one.
	Fief *fiefRow
	// Needs are what is missing before there can be a form.
	Needs []fiefNeed
	// Theses, Agents, Sleeves and Accounts are what there is to choose from.
	Theses, Agents, Sleeves, Accounts []textOption
	AgentsUnknown                     bool
	// Free is what can be leased where. ManySleeves has each name its sleeve.
	Free        []fiefAccount
	ManySleeves bool
	// Unsaid are accounts whose free cash nobody can say now, and Hand and NoHand those with and
	// without a trading connection.
	Unsaid, Hand, NoHand []string
	// Manual is whether the core serves manual mode, so that an account without one takes more than
	// draft-only.
	Manual bool
}

// takesChanges reports whether the core takes changes of fiefs from the owner. One that fails to
// answer now may, so what leads to them stays.
func (s *server) takesChanges(r *http.Request, sess session) bool {
	takes, _ := s.changesServed(r, sess)
	return takes
}

// changesServed is takesChanges, and whether a form may offer manual mode: only once the core said so.
func (s *server) changesServed(r *http.Request, sess session) (takes, manual bool) { //nolint:nonamedreturns // the names tell the two apart
	if s.fiefChanges == nil || !sess.Owner() {
		return false, false
	}
	got, err := s.fiefChanges.GetFiefChoices(r.Context(), connect.NewRequest(&viewsv1.GetFiefChoicesRequest{Origin: sess.Origin, SessionToken: sess.Token, ServedOnly: true}))
	if err == nil {
		return true, got.Msg.GetServesManual()
	}
	if connect.CodeOf(err) == connect.CodeUnimplemented || changeReason(err) == viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_SERVED {
		return false, false
	}
	s.log.WarnContext(r.Context(), "asking whether fiefs can be changed", "code", connect.CodeOf(err).String())
	return true, false
}

// changeHandler answers a page that changes the fief its address names.
type changeHandler func(w http.ResponseWriter, r *http.Request, sess session, f *fiefRow)

// withFief runs h with the fief the address names while the core takes changes. One in none of the
// states has nothing to change there, so its own page answers, which says what it is.
func (s *server) withFief(h changeHandler, states ...viewsv1.FiefState) http.HandlerFunc {
	return s.withOwner(func(w http.ResponseWriter, r *http.Request, sess session) {
		takes, manual := s.changesServed(r, sess)
		if s.fiefs == nil || !takes {
			s.errorPage(w, r, http.StatusNotFound, changesOff)
			return
		}
		row, err := s.fiefNow(r, sess, r.PathValue("id"))
		if err != nil {
			s.fiefsFailed(w, r, "GetFief", err)
			return
		}
		if row.GetUnreadable() || !slices.Contains(states, row.GetState()) {
			http.Redirect(w, r, row.Href, http.StatusSeeOther)
			return
		}
		row.Manual = manual
		h(w, r, sess, row)
	})
}

// fiefNow reads the fief id.
func (s *server) fiefNow(r *http.Request, sess session, id string) (*fiefRow, error) {
	got, err := s.fiefs.GetFief(r.Context(), connect.NewRequest(&viewsv1.GetFiefRequest{Origin: sess.Origin, SessionToken: sess.Token, FiefId: id}))
	if err != nil {
		return nil, err //nolint:wrapcheck // fiefsFailed answers by its code
	}
	row := fiefRowOf(got.Msg.GetFief())
	return &row, nil
}

// changeRoutes maps the pages that propose, change and end a fief, every one the owner's.
func (s *server) changeRoutes(mux *http.ServeMux) {
	const proposed, approved = viewsv1.FiefState_FIEF_STATE_PROPOSED, viewsv1.FiefState_FIEF_STATE_APPROVED
	const active, suspended = viewsv1.FiefState_FIEF_STATE_ACTIVE, viewsv1.FiefState_FIEF_STATE_SUSPENDED
	mux.HandleFunc("GET "+proposePath, s.withOwner(s.proposePage))
	mux.HandleFunc("POST "+proposePath, s.withOwner(s.propose))
	mux.HandleFunc("GET "+fiefTermsPath+"/{id}", s.withFief(s.fiefTermsPage, proposed))
	mux.HandleFunc("POST "+fiefTermsPath+"/{id}", s.withFief(s.askFiefTerms, proposed))
	mux.HandleFunc("POST "+fiefTermsPath+"/{id}/reject", s.withFief(s.rejectFief, proposed))
	mux.HandleFunc("POST "+fiefTermsPath+"/{id}/take-back", s.withFief(s.takeBackFief, approved))
	mux.HandleFunc("GET "+fiefChangePath+"/{id}", s.withFief(s.fiefChangePage, active, suspended))
	mux.HandleFunc("POST "+fiefChangePath+"/{id}/{what}", s.withFief(s.changeFief, active, suspended))
	mux.HandleFunc("GET "+fiefAgainPath+"/{id}", s.withFief(s.fiefAgainPage, suspended))
	mux.HandleFunc("POST "+fiefAgainPath+"/{id}", s.withFief(s.askFiefAgain, suspended))
	mux.HandleFunc("GET "+fiefEndPath+"/{id}", s.withFief(s.fiefEndPage, active, suspended))
	mux.HandleFunc("POST "+fiefEndPath+"/{id}/close", s.withFief(s.closeFief, active, suspended))
	mux.HandleFunc("POST "+fiefEndPath+"/{id}/sign/begin", s.withOwner(s.revokeBegin))
	mux.HandleFunc("POST "+fiefEndPath+"/{id}/sign/finish", s.withOwner(s.revokeFinish))
}

// changeCrumbs leads back from a page about the fief, or about a new one when it is nil.
func changeCrumbs(f *fiefRow, here string) []crumb {
	out := []crumb{{Href: accountsPath, Text: accountsTitle}, {Href: fiefsPath, Text: fiefsTitle}}
	if f != nil {
		name := fiefTitle
		if in := f.GetAccountName(); in != "" {
			name = "Fief in " + in
		}
		out = append(out, crumb{Href: f.Href, Text: name})
	}
	return append(out, crumb{Text: here})
}

// readChoices reads what a fief can be made of, nil when it has answered already.
func (s *server) readChoices(w http.ResponseWriter, r *http.Request, sess session) *viewsv1.GetFiefChoicesResponse {
	if s.fiefChanges == nil {
		s.errorPage(w, r, http.StatusNotFound, changesOff)
		return nil
	}
	got, err := s.fiefChanges.GetFiefChoices(r.Context(), connect.NewRequest(&viewsv1.GetFiefChoicesRequest{Origin: sess.Origin, SessionToken: sess.Token}))
	switch {
	case err == nil:
		return got.Msg
	case connect.CodeOf(err) == connect.CodeUnimplemented, changeReason(err) == viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_SERVED:
		s.errorPage(w, r, http.StatusNotFound, changesOff)
	default:
		s.coreFailed(w, r, "GetFiefChoices", err)
	}
	return nil
}

// proposePage shows the form of a new fief, on the thesis the address names.
func (s *server) proposePage(w http.ResponseWriter, r *http.Request, sess session) {
	from := s.readChoices(w, r, sess)
	if from == nil {
		return
	}
	form := newFiefForm(from.GetSuggestedDrawdownLimitPercent())
	form.ID, form.Thesis = strings.ToLower(rand.Text()), r.URL.Query().Get(thesisParam)
	s.showPropose(w, r, sess, http.StatusOK, proposeOf(from, nil, &form, nil))
}

func (s *server) showPropose(w http.ResponseWriter, r *http.Request, sess session, status int, data *proposeData) {
	title := proposeTitle
	if data.Fief != nil {
		title = fiefTermsTitle
	}
	s.show(w, r, status, "fiefpropose", page{Title: title, OfFiefs: true, Session: &sess, Data: data})
}

// proposeOf lays the form out over what there is to choose. f is the fief that is proposed already, nil
// for a new one.
func proposeOf(from *viewsv1.GetFiefChoicesResponse, f *fiefRow, form *fiefForm, wrong []string) *proposeData {
	accounts, unsaid := accountsIn(from, f)
	data := &proposeData{
		Crumbs: changeCrumbs(f, proposeTitle), Errors: wrong, Fief: f, Free: accounts, Unsaid: unsaid, AgentsUnknown: from.GetAgentsUnknown(),
	}
	if f == nil {
		data.Needs = firstNeeds(from, accounts, unsaid)
		data.offer(from, form)
	} else {
		data.Crumbs = changeCrumbs(f, fiefTermsTitle)
	}
	data.offerAccounts(form.Account)
	offer := offerFor(len(data.Hand) > 0, from.GetServesManual())
	offer.ByHand, data.Manual = offer.Manual && len(data.NoHand) > 0, offer.Manual
	currency, rules := oneCurrency(accounts), (*viewsv1.FiefRules)(nil)
	if f != nil {
		rules = f.GetRules()
		currency = f.GetLease().GetCurrency()
		if f.GetAccountId() != "" {
			offer = offerFor(f.GetConnected(), offer.Manual)
			data.keepsAccount(f)
		}
	} else if currency == "" {
		nameCurrencies(data.Accounts)
	}
	data.Form = termsFormOf(form, currency, modeOptions(form.Mode, offer), rules)
	return data
}

// keepsAccount has the page say of the fief's own account alone whether it has a trading connection.
func (d *proposeData) keepsAccount(f *fiefRow) {
	d.Hand, d.NoHand, d.Unsaid = nil, nil, nil
	if f.GetConnected() {
		d.Hand = []string{f.GetAccountName()}
	} else {
		d.NoHand = []string{f.GetAccountName()}
	}
}

// offerAccounts fills in the accounts to choose from, each once however many sleeves it has part of, and
// which of them have a trading connection.
func (d *proposeData) offerAccounts(chosen string) {
	seen := map[string]bool{}
	for i := range d.Free {
		a := &d.Free[i]
		if !seen[a.Key] {
			d.Accounts = append(d.Accounts, textOption{Key: a.Key, Text: a.Name, On: a.Key == chosen})
		}
		if !seen[a.ID] && a.Connected {
			d.Hand = append(d.Hand, a.Name)
		} else if !seen[a.ID] {
			d.NoHand = append(d.NoHand, a.Name)
		}
		seen[a.Key], seen[a.ID] = true, true
	}
}

// offer fills in the theses, the agents and the sleeves there are to choose from.
func (d *proposeData) offer(from *viewsv1.GetFiefChoicesResponse, form *fiefForm) {
	for _, t := range from.GetTheses() {
		d.Theses = append(d.Theses, textOption{Key: t.GetId(), Text: plainShown(preview(t.GetStatement())), On: t.GetId() == form.Thesis})
	}
	for _, id := range from.GetAgentIds() {
		d.Agents = append(d.Agents, textOption{Key: id, Text: plainShown(id), On: id == form.Agent})
	}
	for _, sl := range from.GetSleeves() {
		if slices.ContainsFunc(d.Free, func(a fiefAccount) bool { return a.Sleeve == sl.GetId() }) {
			d.Sleeves = append(d.Sleeves, textOption{Key: sl.GetId(), Text: sl.GetName(), On: sl.GetId() == form.Sleeve})
		}
	}
	d.ManySleeves = len(d.Sleeves) > 1
}

// plainShown writes a text others wrote in one line of plain text, as an option of a form has to be,
// with the sign of each character that would not show.
func plainShown(text string) string {
	var out strings.Builder
	for _, p := range shownID(text) {
		out.WriteString(p.Text)
	}
	return out.String()
}

// accountsIn returns the accounts there is something free in, and the names of those nobody can say it
// of now: of every sleeve for a new fief, and else of the fief's, in its lease's currency.
func accountsIn(from *viewsv1.GetFiefChoicesResponse, f *fiefRow) (free []fiefAccount, unsaid []string) { //nolint:nonamedreturns // they say which is which
	for _, sl := range from.GetSleeves() {
		if f != nil && sl.GetId() != f.GetSleeveId() {
			continue
		}
		for _, a := range sl.GetAccounts() {
			if a.GetFreeUnknown() && !slices.Contains(unsaid, a.GetName()) {
				unsaid = append(unsaid, a.GetName())
			}
			free = append(free, freeIn(sl, a, f)...)
		}
	}
	return free, unsaid
}

// freeIn returns what is free in an account of a sleeve, a currency at a time: in the fief's alone when there is one.
func freeIn(sl *viewsv1.FiefChoiceSleeve, a *viewsv1.FiefChoiceAccount, f *fiefRow) []fiefAccount {
	var out []fiefAccount
	for _, m := range a.GetFree() {
		if f == nil || m.GetCurrency() == f.GetLease().GetCurrency() {
			out = append(out, fiefAccount{
				Key: m.GetCurrency() + "/" + a.GetId(), ID: a.GetId(), Name: a.GetName(), Sleeve: sl.GetId(), SleeveName: sl.GetName(), Free: m, Connected: a.GetConnected(),
			})
		}
	}
	return out
}

// oneCurrency is the currency of every account, empty when they have more than one.
func oneCurrency(accounts []fiefAccount) string {
	out := ""
	for i := range accounts {
		if c := accounts[i].Free.GetCurrency(); out == "" {
			out = c
		} else if c != out {
			return ""
		}
	}
	return out
}

// nameCurrencies has each account say its currency.
func nameCurrencies(accounts []textOption) {
	for i := range accounts {
		currency, _, _ := strings.Cut(accounts[i].Key, "/")
		accounts[i].Text += ", in " + currency
	}
}

// firstNeeds says what is missing before a fief can be proposed; nothing when there is all.
func firstNeeds(from *viewsv1.GetFiefChoicesResponse, accounts []fiefAccount, unsaid []string) []fiefNeed {
	var out []fiefNeed
	if len(from.GetTheses()) == 0 {
		out = append(out, fiefNeed{"A thesis. A fief is for one, and you have none yet. Ask for one in the Ask box, and save it as a draft.", "/", "Open the Ask box", ""})
	}
	if len(from.GetAgentIds()) == 0 {
		says, command := "An agent. None is installed.", "openfief plugin install"
		if from.GetAgentsUnknown() {
			says, command = "An agent. "+agentsUnsaid, ""
		}
		out = append(out, fiefNeed{says, "/plugins", "Open the plugins", command})
	}
	inSleeve := slices.ContainsFunc(from.GetSleeves(), func(s *viewsv1.FiefChoiceSleeve) bool { return len(s.GetAccounts()) > 0 })
	switch {
	case len(from.GetSleeves()) == 0:
		out = append(out, fiefNeed{"An offensive sleeve. The money of a fief comes from one, and you have none.", sleevesPath, "Open the sleeves", ""})
	case !inSleeve:
		out = append(out, fiefNeed{"An account in an offensive sleeve. A fief trades in one.", sleevesPath, "Open the sleeves", ""})
	case len(accounts) == 0 && len(unsaid) > 0:
		out = append(out, fiefNeed{"Free cash. OpenFief can't say just now how much there is. Reload the page to try again.", accountsPath, "Open the accounts", ""})
	case len(accounts) == 0:
		out = append(out, fiefNeed{"Free cash. No account of an offensive sleeve has any that isn't leased to another fief.", accountsPath, "Open the accounts", ""})
	}
	return out
}

// agentsUnsaid is said while the core can't say which agents are installed.
const agentsUnsaid = "The core didn't say just now which are installed."

// propose proposes the fief and asks for its approval, which the owner gives on the page it leads to.
func (s *server) propose(w http.ResponseWriter, r *http.Request, sess session) {
	form := postedFiefForm(r)
	if form == nil {
		s.errorPage(w, r, http.StatusBadRequest, "The form is malformed.")
		return
	}
	from := s.readChoices(w, r, sess)
	if from == nil {
		return
	}
	again := func(wrong ...string) {
		s.showPropose(w, r, sess, http.StatusBadRequest, proposeOf(from, nil, form, wrong))
	}
	req, wrong := s.proposalOf(from, form, requestFormat(r))
	if len(wrong) > 0 {
		again(wrong...)
		return
	}
	req.Origin, req.SessionToken = sess.Origin, sess.Token
	got, err := s.fiefChanges.ProposeFief(r.Context(), connect.NewRequest(req))
	itsPage := fiefPathOf(form.ID)
	if changeReason(err) == viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_EXISTS {
		http.Redirect(w, r, itsPage, http.StatusSeeOther) // the same form was sent twice
		return
	}
	if err != nil {
		s.changeFailed(w, r, "ProposeFief", itsPage, err, func(why string) { again(why) })
		return
	}
	http.Redirect(w, r, approvalPath(got.Msg.GetApprovalId()), http.StatusSeeOther) //nolint:gosec // G710: the target is this site's own path
}

// fiefPathOf is the page of the fief id.
func fiefPathOf(id string) string { return fiefsPath + "/" + url.PathEscape(id) }

// proposalOf reads the form of a new fief, and says everything that is wrong with it.
func (s *server) proposalOf(from *viewsv1.GetFiefChoicesResponse, form *fiefForm, format numberFormat) (req *viewsv1.ProposeFiefRequest, wrong []string) { //nolint:nonamedreturns // they say which is which
	currency, account, _ := strings.Cut(form.Account, "/")
	f := &fiefFields{form: form, currency: currency, today: s.today()}
	if form.Thesis == "" {
		f.say("Thesis", "choose one.")
	}
	if form.Agent == "" {
		f.say("Agent", "choose one.")
	}
	accounts, _ := accountsIn(from, nil)
	i := slices.IndexFunc(accounts, func(a fiefAccount) bool { return a.Key == form.Account && a.Sleeve == form.Sleeve })
	if i < 0 {
		f.say("Account", "choose one of the sleeve that has cash free.")
	}
	lease := f.amount(leaseLabel, form.Lease)
	if i >= 0 && lease != nil && under(accounts[i].Free.GetAmount(), lease.GetAmount()) {
		f.say(leaseLabel, "only "+format.money(accounts[i].Free)+" is free there.")
	}
	// An account that isn't offered is the one thing wrong with it.
	on := f.conditions(offerFor(i < 0 || accounts[i].Connected, from.GetServesManual()), lease, nil)
	on.AccountId = account
	return &viewsv1.ProposeFiefRequest{FiefId: form.ID, AgentId: form.Agent, SleeveId: form.Sleeve, ThesisId: form.Thesis, Lease: lease, Conditions: on}, f.wrong
}

// conditions reads the owner's terms for a fief with this lease.
func (f *fiefFields) conditions(o modeOffer, lease *viewsv1.Money, was *viewsv1.FiefRules) *viewsv1.FiefConditions {
	return &viewsv1.FiefConditions{Mode: f.mode(o), Settings: f.settings(lease), Rules: f.rules(was)}
}

// fiefTermsPage shows the form that sets the terms of a fief that is only proposed.
func (s *server) fiefTermsPage(w http.ResponseWriter, r *http.Request, sess session, f *fiefRow) {
	from := s.readChoices(w, r, sess)
	if from == nil {
		return
	}
	form := newFiefForm(from.GetSuggestedDrawdownLimitPercent())
	form.withTermsOf(f.Fief)
	s.showPropose(w, r, sess, http.StatusOK, proposeOf(from, f, &form, nil))
}

// askFiefTerms asks for the approval of a proposed fief on the terms the owner typed.
func (s *server) askFiefTerms(w http.ResponseWriter, r *http.Request, sess session, f *fiefRow) {
	form := postedFiefForm(r)
	if form == nil {
		s.errorPage(w, r, http.StatusBadRequest, "The form is malformed.")
		return
	}
	from := s.readChoices(w, r, sess)
	if from == nil {
		return
	}
	again := func(wrong ...string) {
		s.showPropose(w, r, sess, http.StatusBadRequest, proposeOf(from, f, form, wrong))
	}
	on, wrong := s.termsOf(from, f, form)
	if len(wrong) > 0 {
		again(wrong...)
		return
	}
	got, err := s.fiefChanges.AskFiefApproval(r.Context(), connect.NewRequest(&viewsv1.AskFiefApprovalRequest{
		Origin: sess.Origin, SessionToken: sess.Token, FiefId: f.GetId(), Conditions: on,
	}))
	if err != nil {
		s.changeFailed(w, r, "AskFiefApproval", f.Href, err, func(why string) { again(why) })
		return
	}
	http.Redirect(w, r, approvalPath(got.Msg.GetApprovalId()), http.StatusSeeOther)
}

// termsOf reads the terms of a proposed fief, and says everything that is wrong with them.
func (s *server) termsOf(from *viewsv1.GetFiefChoicesResponse, f *fiefRow, form *fiefForm) (terms *viewsv1.FiefConditions, wrong []string) { //nolint:nonamedreturns // they say which is which
	in := &fiefFields{form: form, currency: f.GetLease().GetCurrency(), today: s.today()}
	connected, account := f.GetConnected(), f.GetAccountId()
	if account == "" {
		accounts, _ := accountsIn(from, f)
		i := slices.IndexFunc(accounts, func(a fiefAccount) bool { return a.Key == form.Account })
		if i < 0 {
			in.say("Account", "choose one of the sleeve that has cash free.")
			connected = true // the account is the one thing wrong with it
		} else {
			connected, account = accounts[i].Connected, accounts[i].ID
		}
	}
	on := in.conditions(offerFor(connected, from.GetServesManual()), f.GetLease(), f.GetRules())
	on.AccountId = account
	return on, in.wrong
}

// rejectFief ends a fief that is only proposed.
func (s *server) rejectFief(w http.ResponseWriter, r *http.Request, sess session, f *fiefRow) {
	_, err := s.fiefChanges.RejectFief(r.Context(), connect.NewRequest(&viewsv1.RejectFiefRequest{Origin: sess.Origin, SessionToken: sess.Token, FiefId: f.GetId()}))
	s.fiefClicked(w, r, "RejectFief", f, changedRejected, err)
}

// takeBackFief takes the owner's approval of a fief back that isn't active yet.
func (s *server) takeBackFief(w http.ResponseWriter, r *http.Request, sess session, f *fiefRow) {
	_, err := s.fiefChanges.TakeBackFiefApproval(r.Context(), connect.NewRequest(&viewsv1.TakeBackFiefApprovalRequest{Origin: sess.Origin, SessionToken: sess.Token, FiefId: f.GetId()}))
	s.fiefClicked(w, r, "TakeBackFiefApproval", f, changedTakenBack, err)
}

// fiefClicked answers a change that takes a click alone: the fief's page says what holds now.
func (s *server) fiefClicked(w http.ResponseWriter, r *http.Request, method string, f *fiefRow, did string, err error) {
	if err != nil {
		s.changeFailed(w, r, method, f.Href, err, func(why string) { s.errorPage(w, r, http.StatusConflict, why) })
		return
	}
	http.Redirect(w, r, f.Href+"?"+changedParam+"="+did, http.StatusSeeOther) //nolint:gosec // G710: the target is this site's own path
}
