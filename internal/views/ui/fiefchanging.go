package ui

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"connectrpc.com/connect"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const (
	// fiefChangePath is over the page that changes a fief, and fiefAgainPath over the one that has the
	// owner approve a suspended fief again.
	fiefChangePath = fiefsPath + "/change"
	fiefAgainPath  = fiefsPath + "/again"

	fiefChangeTitle = "Change this fief"
	fiefAgainTitle  = "Approve this fief again"
)

// The query parameters of a fief's page after a change of it: what was changed, and what it ended or
// did to the fief.
const (
	changedParam   = "changed"
	endedParam     = "ended"
	suspendedParam = "suspended"
)

// What was changed, as the address says it.
const (
	changedLease     = "lease"
	changedMode      = "mode"
	changedRules     = "rules"
	changedSettings  = "settings"
	changedRejected  = "rejected"
	changedTakenBack = "taken-back"
	changedClosed    = "closed"
	changedRevoked   = "revoked"
)

// changeData is what the page that changes a fief shows.
type changeData struct {
	Form fiefTermsForm
	Fief *fiefRow

	Crumbs []crumb
	Errors []string
	// Action is the address each form is sent under, and Again the page that approves a suspended
	// fief again.
	Action, Again string
	// More and Less report that a form offers a mode in which the agent does more on its own than now,
	// or less.
	More, Less bool
	// Waits says how many orders wait for the owner; empty when nobody can say.
	Waits string
	// Fallen reports that the fief is below its highest value now, and Unvalued that nobody can say.
	Fallen, Unvalued bool
	// Compounds reports that its gains raise the lease now.
	Compounds bool
}

// Suspended reports whether the fief is suspended, and so only made stricter here (D-270).
func (d *changeData) Suspended() bool {
	return d.Fief.GetState() == viewsv1.FiefState_FIEF_STATE_SUSPENDED
}

// fiefChangePage shows what the owner can change of a fief.
func (s *server) fiefChangePage(w http.ResponseWriter, r *http.Request, sess session, f *fiefRow) {
	form := formNow(f)
	s.showChange(w, r, sess, http.StatusOK, f, &form, nil)
}

// formNow is the form with everything as the fief has it.
func formNow(f *fiefRow) fiefForm {
	out := newFiefForm()
	out.Lease = typedAs(f.GetLease().GetAmount())
	out.withTermsOf(f.Fief)
	return out
}

func (s *server) showChange(w http.ResponseWriter, r *http.Request, sess session, status int, f *fiefRow, form *fiefForm, wrong []string) {
	modes := changeModes(f)
	waiting, err := s.fiefOrders(r, sess, f.GetId(), waitingParam)
	if err != nil {
		s.fiefsFailed(w, r, "ListFiefOrders", err)
		return
	}
	for i := range modes {
		modes[i].On = modes[i].Key == form.Mode
	}
	data := &changeData{
		Fief: f, Form: termsFormOf(form, f.GetLease().GetCurrency(), modes, f.GetRules()),
		Crumbs: changeCrumbs(f, "Change it"), Errors: wrong, Action: fiefChangePath + "/" + url.PathEscape(f.GetId()), Again: againPathOf(f.GetId()),
		More: modes[len(modes)-1].mode != f.GetMode(), Less: f.GetMode() != viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY, Waits: waitsNow(&waiting),
		Fallen: !isZero(f.Worth.Fall), Unvalued: f.Worth.Fall == "", Compounds: f.GetGains() == viewsv1.FiefGains_FIEF_GAINS_COMPOUND,
	}
	s.show(w, r, status, "fiefchange", page{Title: fiefChangeTitle, OfFiefs: true, Session: &sess, Data: data})
}

// changeModes are the modes the fief can have: a suspended one none with more than it has.
func changeModes(f *fiefRow) []fiefOption {
	all := modeOptions("", f.GetConnected())
	if f.GetState() == viewsv1.FiefState_FIEF_STATE_SUSPENDED {
		return upTo(f.GetMode(), all)
	}
	return all
}

// waitsNow says how many orders wait for the owner.
func waitsNow(waiting *fiefList[fiefOrderRow]) string {
	switch {
	case waiting.Unread:
		return ""
	case waiting.Next != "":
		return "more than " + strconv.Itoa(len(waiting.Rows)) + " now"
	case len(waiting.Rows) == 0:
		return "none now"
	}
	return strconv.Itoa(len(waiting.Rows)) + " now"
}

// changeFief sends one of the page's forms: the lease, the mode, the rules or the settings. What gives
// the agent less holds at once, and anything else leads to the owner's approval.
func (s *server) changeFief(w http.ResponseWriter, r *http.Request, sess session, f *fiefRow) {
	typed := postedFiefForm(r)
	if typed == nil {
		s.errorPage(w, r, http.StatusBadRequest, "The form is malformed.")
		return
	}
	what := r.PathValue("what")
	form := formNow(f)
	in := &fiefFields{form: typed, currency: f.GetLease().GetCurrency(), today: s.today()}
	var method string
	var send func() (*viewsv1.FiefChanged, error)
	switch what {
	case changedLease:
		form.Lease = typed.Lease
		method, send = "ChangeFiefLease", s.leaseChange(r, sess, f, in)
	case changedMode:
		form.Mode = typed.Mode
		method, send = "ChangeFiefMode", s.modeChange(r, sess, f, in)
	case changedRules:
		form.Instruments, form.Largest, form.Band, form.Rate = typed.Instruments, typed.Largest, typed.Band, typed.Rate
		form.Turnover, form.Until, form.MayBuy, form.MaySell = typed.Turnover, typed.Until, typed.MayBuy, typed.MaySell
		method, send = "ChangeFiefRules", s.rulesChange(r, sess, f, in)
	case changedSettings:
		form.Gains, form.Ceiling, form.Drawdown = typed.Gains, typed.Ceiling, typed.Drawdown
		method, send = "ChangeFiefSettings", s.settingsChange(r, sess, f, in)
	default:
		s.errorPage(w, r, http.StatusNotFound, "There is nothing here.")
		return
	}
	again := func(wrong ...string) { s.showChange(w, r, sess, http.StatusBadRequest, f, &form, wrong) }
	if len(in.wrong) > 0 {
		again(in.wrong...)
		return
	}
	did, err := send()
	if err != nil {
		s.changeFailed(w, r, method, f.Href, err, func(why string) { again(why) })
		return
	}
	http.Redirect(w, r, changeLeadsTo(f, what, did), http.StatusSeeOther)
}

// changeLeadsTo is the request to approve, or the fief's page, which says what holds now.
func changeLeadsTo(f *fiefRow, what string, did *viewsv1.FiefChanged) string {
	if did.GetApprovalId() != "" {
		return approvalPath(did.GetApprovalId())
	}
	q := url.Values{changedParam: {what}}
	if n := did.GetEndedOrders(); n > 0 {
		q.Set(endedParam, strconv.Itoa(int(n)))
	}
	if did.GetSuspended() {
		q.Set(suspendedParam, "")
	}
	return f.Href + "?" + q.Encode()
}

// leaseChange reads another lease, and returns the call that asks for it.
func (s *server) leaseChange(r *http.Request, sess session, f *fiefRow, in *fiefFields) func() (*viewsv1.FiefChanged, error) {
	if f.GetState() != viewsv1.FiefState_FIEF_STATE_ACTIVE {
		in.wrong = append(in.wrong, "The fief is suspended, so it can only be made stricter here. For more, approve it again.")
		return nil
	}
	lease := in.amount("New lease", in.form.Lease)
	if lease != nil && !under(lease.GetAmount(), f.GetLease().GetAmount()) && !under(f.GetLease().GetAmount(), lease.GetAmount()) {
		in.say("New lease", "that is the lease it has now.")
	}
	return func() (*viewsv1.FiefChanged, error) {
		got, err := s.fiefChanges.ChangeFiefLease(r.Context(), connect.NewRequest(&viewsv1.ChangeFiefLeaseRequest{Origin: sess.Origin, SessionToken: sess.Token, FiefId: f.GetId(), Lease: lease}))
		if err != nil {
			return nil, err //nolint:wrapcheck // changeFailed answers by its code
		}
		return &viewsv1.FiefChanged{ApprovalId: got.Msg.GetApprovalId()}, nil
	}
}

// modeChange reads another mode, and returns the call that sets it or asks for it.
func (s *server) modeChange(r *http.Request, sess session, f *fiefRow, in *fiefFields) func() (*viewsv1.FiefChanged, error) {
	mode := in.mode(modeOptions("", f.GetConnected()), f.GetConnected())
	return func() (*viewsv1.FiefChanged, error) {
		got, err := s.fiefChanges.ChangeFiefMode(r.Context(), connect.NewRequest(&viewsv1.ChangeFiefModeRequest{Origin: sess.Origin, SessionToken: sess.Token, FiefId: f.GetId(), Mode: mode}))
		if err != nil {
			return nil, err //nolint:wrapcheck // changeFailed answers by its code
		}
		return got.Msg.GetChanged(), nil
	}
}

// rulesChange reads other rules, and returns the call that sets them or asks for them. They are of the
// version the page showed.
func (s *server) rulesChange(r *http.Request, sess session, f *fiefRow, in *fiefFields) func() (*viewsv1.FiefChanged, error) {
	rules := in.rules(f.GetRules())
	seen, err := strconv.ParseInt(r.PostForm.Get("seen"), 10, 32)
	if err != nil {
		in.wrong = append(in.wrong, invalidChange)
	}
	return func() (*viewsv1.FiefChanged, error) {
		got, err := s.fiefChanges.ChangeFiefRules(r.Context(), connect.NewRequest(&viewsv1.ChangeFiefRulesRequest{
			Origin: sess.Origin, SessionToken: sess.Token, FiefId: f.GetId(), SeenVersion: int32(seen), Rules: rules, //nolint:gosec // parsed as 32 bits
		}))
		if err != nil {
			return nil, err //nolint:wrapcheck // changeFailed answers by its code
		}
		return got.Msg.GetChanged(), nil
	}
}

// settingsChange reads the gains setting, the ceiling and the drawdown limit, and returns the call that
// sets them or asks for them.
func (s *server) settingsChange(r *http.Request, sess session, f *fiefRow, in *fiefFields) func() (*viewsv1.FiefChanged, error) {
	settings := in.settings(f.GetLease())
	return func() (*viewsv1.FiefChanged, error) {
		got, err := s.fiefChanges.ChangeFiefSettings(r.Context(), connect.NewRequest(&viewsv1.ChangeFiefSettingsRequest{Origin: sess.Origin, SessionToken: sess.Token, FiefId: f.GetId(), Settings: settings}))
		if err != nil {
			return nil, err //nolint:wrapcheck // changeFailed answers by its code
		}
		return got.Msg.GetChanged(), nil
	}
}

// neverProposed is said of a fief whose proposal the core gave no answer to, and that isn't there.
const neverProposed = "OpenFief gave no answer to your proposal, and there is no such fief by now. Look at your fiefs in a moment before you propose it again."

// changesOf are the pages that change the fief as it is now (D-239, D-270).
func changesOf(f *viewsv1.Fief) fiefChanges {
	id := url.PathEscape(f.GetId())
	switch f.GetState() {
	case viewsv1.FiefState_FIEF_STATE_PROPOSED:
		return fiefChanges{Terms: fiefTermsPath + "/" + id}
	case viewsv1.FiefState_FIEF_STATE_APPROVED:
		return fiefChanges{TakeBack: fiefTermsPath + "/" + id + "/take-back"}
	case viewsv1.FiefState_FIEF_STATE_ACTIVE:
		return fiefChanges{Change: fiefChangePath + "/" + id, End: fiefEndPath + "/" + id}
	case viewsv1.FiefState_FIEF_STATE_SUSPENDED:
		return fiefChanges{Again: againPathOf(f.GetId()), Change: fiefChangePath + "/" + id, End: fiefEndPath + "/" + id}
	case viewsv1.FiefState_FIEF_STATE_UNSPECIFIED, viewsv1.FiefState_FIEF_STATE_REVOKED, viewsv1.FiefState_FIEF_STATE_CLOSED:
	}
	return fiefChanges{}
}

// changedWordsOf says what holds since the change the address names; empty when the fief isn't as such a
// change leaves it, or the address names none.
func changedWordsOf(q url.Values, f *viewsv1.Fief) string {
	what := q.Get(changedParam)
	switch f.GetState() {
	case viewsv1.FiefState_FIEF_STATE_ACTIVE, viewsv1.FiefState_FIEF_STATE_SUSPENDED:
		return holdsNowWords(what, q, f)
	case viewsv1.FiefState_FIEF_STATE_PROPOSED:
		if what == changedTakenBack {
			return "Your approval is taken back. The fief is only proposed again."
		}
	case viewsv1.FiefState_FIEF_STATE_CLOSED:
		if what == changedRejected {
			return "You rejected it. Nothing was leased."
		}
		if what == changedClosed {
			return "You closed it. Its lease went back to the sleeve."
		}
	case viewsv1.FiefState_FIEF_STATE_REVOKED:
		if what == changedRevoked {
			return "You revoked it. Nothing was sold."
		}
	case viewsv1.FiefState_FIEF_STATE_UNSPECIFIED, viewsv1.FiefState_FIEF_STATE_APPROVED:
	}
	return ""
}

// holdsNowWords says it of a change that held at once, on a fief that runs or is suspended.
func holdsNowWords(what string, q url.Values, f *viewsv1.Fief) string {
	switch what {
	case changedMode:
		return "The mode is " + strings.ToLower(modeWord(f.GetMode()).Label) + " now." + endedWords(q.Get(endedParam))
	case changedRules:
		return "The new rules hold now, for every order that is checked from here on, one that already waits included."
	case changedSettings:
		if q.Has(suspendedParam) && f.GetState() == viewsv1.FiefState_FIEF_STATE_SUSPENDED {
			return "The new settings hold now. The fief had fallen as far as the new drawdown limit already, so it is suspended. Nothing was sold."
		}
		return "The new settings hold now."
	}
	return ""
}

// endedWords says how many orders a lower mode ended.
func endedWords(count string) string {
	n, err := strconv.Atoi(count)
	switch {
	case err != nil || n < 1:
		return ""
	case n == 1:
		return " 1 order that waited for you has ended."
	}
	return " " + strconv.Itoa(n) + " orders that waited for you have ended."
}

// againData is what the page that approves a suspended fief again shows.
type againData struct {
	Form fiefTermsForm
	Fief *fiefRow

	Crumbs []crumb
	Errors []string
	Action string
	Why    fiefWord
	// Killed reports a kill over it that stands, which the owner clears first.
	Killed bool
	// Lost is what losses and fees took from its lease, nil for nothing.
	Lost *viewsv1.Money
}

// againPathOf is the page that approves the fief id again.
func againPathOf(id string) string { return fiefAgainPath + "/" + url.PathEscape(id) }

// fiefAgainPage shows on what terms a suspended fief can go on (D-239, D-270).
func (s *server) fiefAgainPage(w http.ResponseWriter, r *http.Request, sess session, f *fiefRow) {
	form := formNow(f)
	if f.Worth.Fall != "" && !under(f.Worth.Fall, form.Drawdown) {
		form.Drawdown = "" // it needs a wider one, and only the owner can say which
	}
	s.showAgain(w, r, sess, http.StatusOK, f, &form, nil)
}

func (s *server) showAgain(w http.ResponseWriter, r *http.Request, sess session, status int, f *fiefRow, form *fiefForm, wrong []string) {
	data := &againData{
		Fief: f, Form: termsFormOf(form, f.GetLease().GetCurrency(), modeOptions(form.Mode, f.GetConnected()), nil),
		Crumbs: changeCrumbs(f, "Approve it again"), Errors: wrong, Action: againPathOf(f.GetId()), Why: whyHeld(f.Fief), Killed: len(f.GetKills()) > 0,
	}
	if lost := f.GetUsage().GetShortfall(); !isZero(lost.GetAmount()) {
		data.Lost = lost
	}
	s.show(w, r, status, "fiefagain", page{Title: fiefAgainTitle, OfFiefs: true, Session: &sess, Data: data})
}

// askFiefAgain asks for the approval that lets a suspended fief go on.
func (s *server) askFiefAgain(w http.ResponseWriter, r *http.Request, sess session, f *fiefRow) {
	form := postedFiefForm(r)
	if form == nil {
		s.errorPage(w, r, http.StatusBadRequest, "The form is malformed.")
		return
	}
	in := &fiefFields{form: form, currency: f.GetLease().GetCurrency(), today: s.today()}
	mode, limit := in.mode(modeOptions("", f.GetConnected()), f.GetConnected()), in.drawdown()
	if limit != "" && f.Worth.Fall != "" && !under(f.Worth.Fall, limit) {
		in.wrong = append(in.wrong, changeRuleWords(ruleDrawdownLimit, ""))
	}
	again := func(wrong ...string) { s.showAgain(w, r, sess, http.StatusBadRequest, f, form, wrong) }
	if len(in.wrong) > 0 {
		again(in.wrong...)
		return
	}
	got, err := s.fiefChanges.AskFiefReapproval(r.Context(), connect.NewRequest(&viewsv1.AskFiefReapprovalRequest{
		Origin: sess.Origin, SessionToken: sess.Token, FiefId: f.GetId(), Mode: mode, DrawdownLimitPercent: limit, RestoreLease: form.Restore,
	}))
	if err != nil {
		s.changeFailed(w, r, "AskFiefReapproval", f.Href, err, func(why string) { again(why) })
		return
	}
	http.Redirect(w, r, approvalPath(got.Msg.GetApprovalId()), http.StatusSeeOther)
}
