package ui

import (
	"context"
	"net/http"
	"net/url"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// fiefsPath is the page of the fiefs, a view of the Accounts place, since
// each fief lives inside an account (D-192, D-285). A fief's own page is under it,
// by its ID. Changing a fief (fiefproposing.go, fiefchanging.go, fiefending.go) and killing agents
// (kills.go) have pages of their own, which these lead the owner to. A reader, who may view a
// fief's account (D-297), gets both pages without what is the owner's (fiefreaders.go).
const fiefsPath = "/fiefs"

const (
	// fiefsTitle is the list's title.
	fiefsTitle = "Fiefs"
	fiefTitle  = "Fief"
	// fiefPart is how many orders and how many entries of the history a fief's
	// page shows at a time.
	fiefPart = 20
)

// The query parameters that hold the page tokens of the parts of a fief's page.
const (
	waitingParam = "waiting"
	ordersParam  = "orders"
	historyParam = "history"
)

// noFiefs is what the pages say with a core that serves no fiefs.
const noFiefs = "This core serves no fiefs."

// meterPart is a part of a fief's usage on the meter: where it starts and how wide
// it is, in percent of the lease.
type meterPart struct {
	Name, X, Width string
	Series         int
}

// fiefRow is a fief as both pages show it: what the core gave and the words for it.
// Agent and Thesis are the agent's own text.
type fiefRow struct {
	*viewsv1.Fief

	Href  string
	State fiefWord
	Since string
	// Mode, Gains and Limit are its terms in words; empty until the owner sets
	// them.
	Mode, Gains fiefWord
	Limit       string
	// Agent is the ID of its agent, and Statement the start of its thesis.
	Agent     string
	Statement [][]textPart
	Meter     []meterPart
	// Used is the usage in percent of the lease; empty when the core gave none.
	Used string
	// Manual is whether the core serves manual mode; only a fief's own pages ask.
	Manual bool
	// Worth is what it is worth, as far as that is known.
	Worth fiefWorth
	// Over reports a fief that is no more: closed, revoked or handed over.
	Over bool
	// Runs reports that its lease is open: only then may more of it be used, and
	// only then is it worth something. Uses reports that something may still use the
	// lease, as in a revoked fief until its account takes over what it holds.
	Runs, Uses bool
	// Reader reports that the page is a reader's and not the owner's.
	Reader bool
	// HandedOver is when its account took over what it held; empty before.
	HandedOver string
}

// fiefsData is what the list shows.
type fiefsData struct {
	Fiefs []fiefRow
	// Next links to the next page; empty on the last.
	Next string
	// Kills are the kills that stand.
	Kills killsNow
	// Propose is the page a fief is proposed on; empty when the core takes none.
	Propose string
	// Reader reports that the page is a reader's and not the owner's.
	Reader bool
}

// fiefThesis is the thesis on a fief's page, all of it the agent's text.
type fiefThesis struct {
	// Missing reports that no text could be read: ID is all there is then.
	Missing                            bool
	ID                                 string
	Version, Approved, Latest          int32
	Horizon                            string
	Statement                          [][]textPart
	Instruments, Invalidation, Sources [][][]textPart
}

// fiefOrderRow is an order on a fief's page.
type fiefOrderRow struct {
	*viewsv1.FiefOrder

	Status    fiefWord
	At, Ends  string
	Side      string
	Decisions []fiefDecisionRow
	Filled    []fiefFillRow
	// Reader reports that the page is a reader's and not the owner's.
	Reader bool
}

// fiefDecisionRow is a decision of the rules on an order in words.
type fiefDecisionRow struct {
	When    string
	Allowed bool
	Rules   []ruleName
	Version string
	Price   *viewsv1.Money
	// Basis says what Price is.
	Basis string
}

// ruleName is a rule in words; one this UI doesn't know has only its ID.
type ruleName struct{ Words, ID string }

// fiefFillRow is a fill of an order.
type fiefFillRow struct {
	*viewsv1.FiefFill

	At string
}

// fiefList is a part of a fief's page that comes a page at a time.
type fiefList[T any] struct {
	Rows []T
	// Later reports that these rows aren't the first, and Next links to those
	// after them.
	Later bool
	Next  string
	// First links back to the first rows.
	First string
	// Unread reports that the core didn't give them just now.
	Unread bool
}

// fiefEntry is a thing that happened to a fief, in words.
type fiefEntry struct {
	At, Title string
	// Detail explains it; empty when the title says all.
	Detail string
	// Terms are the fief's terms after a decision on them; nil for the rest.
	Terms *fiefTerms
	// Fill is the ID of the fill that raised a breach.
	Fill string
}

// fiefTerms are a fief's terms as a decision left them.
type fiefTerms struct {
	Lease, Ceiling *viewsv1.Money
	Mode, Gains    string
	Limit          string
}

// fiefData is what a fief's page shows.
type fiefData struct {
	fiefRow

	Crumbs []crumb
	// Why says why the fief is suspended, or why its approval was voided; empty
	// when neither is so.
	Why   fiefWord
	Kills []fiefKill
	// Asks is what it and what is over it wait for from the owner, or that nothing waits.
	Asks fiefAsks
	// Waits is what else of it waits for the owner.
	Waits fiefWaits
	// Sales are the owner's own sales of it that are open, and the way to sell what it holds.
	Sales   ownSales
	Thesis  fiefThesis
	Waiting fiefList[fiefOrderRow]
	Orders  fiefList[fiefOrderRow]
	History fiefList[fiefEntry]
	// NoPrice says why an instrument the fief may trade has no price; empty when each
	// has one.
	NoPrice string
	// Approvals reports that the core has a page of what waits for the owner's
	// signature.
	Approvals bool
	// Kill is the page that kills the fief's agent; empty when there is none to kill.
	Kill string
	// Changes are the pages that change the fief; none when the core takes no change.
	Changes fiefChanges
	// Changed says what holds since the change the owner just made, and Unsure reports one that
	// the core gave no answer to.
	Changed string
	Unsure  bool
}

// fiefChanges are the pages that change a fief as its state allows, each empty when it doesn't.
type fiefChanges struct {
	Terms, TakeBack, Again, Change, End string
}

// Suspended reports whether the fief is suspended now.
func (d *fiefData) Suspended() bool {
	return d.GetState() == viewsv1.FiefState_FIEF_STATE_SUSPENDED
}

// Proposed reports whether the fief still waits to be approved.
func (d *fiefData) Proposed() bool { return d.GetState() == viewsv1.FiefState_FIEF_STATE_PROPOSED }

// ToApprove reports whether the owner may find something of the fief to approve.
func (d *fiefData) ToApprove() bool {
	return d.Approvals && (len(d.Waiting.Rows) > 0 || (!d.GetUnreadable() && (d.Proposed() || d.Suspended())))
}

// fiefKill is a kill that still holds the fief.
type fiefKill struct{ What, At string }

// fiefRoutes maps the fiefs' pages, which a reader may open too, and those that change and stop
// them, every one the owner's.
func (s *server) fiefRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+fiefsPath, s.withSession(s.fiefsPage))
	mux.HandleFunc("GET "+fiefsPath+"/{id}", s.withSession(s.fiefPage))
	s.killRoutes(mux)
	s.changeRoutes(mux)
	s.saleRoutes(mux)
}

// hasFiefs reports whether the Accounts page links to the fiefs: to the owner, once
// there is one or one can be proposed, and to a reader once there is one they may see. A core that is
// older than fiefs has none; one that fails to answer now may, so the owner's link stays.
func (s *server) hasFiefs(r *http.Request, sess session) bool {
	if s.fiefs == nil {
		return false
	}
	got, err := s.fiefs.HasFiefs(r.Context(), connect.NewRequest(&viewsv1.HasFiefsRequest{Origin: sess.Origin, SessionToken: sess.Token}))
	if connect.CodeOf(err) == connect.CodeUnimplemented {
		return false
	}
	if err != nil {
		s.log.WarnContext(r.Context(), "looking for fiefs", "code", connect.CodeOf(err).String())
		return sess.Owner()
	}
	return got.Msg.GetAny() || (sess.Owner() && s.takesChanges(r, sess))
}

// fiefsPage lists the fiefs, those that are over last.
func (s *server) fiefsPage(w http.ResponseWriter, r *http.Request, sess session) {
	if s.fiefs == nil {
		s.errorPage(w, r, http.StatusNotFound, noFiefs)
		return
	}
	got, err := s.fiefs.ListFiefs(r.Context(), connect.NewRequest(&viewsv1.ListFiefsRequest{
		Origin: sess.Origin, SessionToken: sess.Token, PageToken: r.URL.Query().Get("after"),
	}))
	if err != nil {
		s.fiefsFailed(w, r, "ListFiefs", err)
		return
	}
	data, rowOf := &fiefsData{Reader: !sess.Owner()}, readerRowOf
	if sess.Owner() {
		rowOf = fiefRowOf
		if data.Kills, err = s.killsStanding(r, sess); err != nil {
			s.fiefsFailed(w, r, "ListKills", err)
			return
		}
		if s.takesChanges(r, sess) {
			data.Propose = proposePath
		}
	}
	if next := got.Msg.GetNextPageToken(); next != "" {
		data.Next = fiefsPath + "?after=" + url.QueryEscape(next)
	}
	for _, f := range got.Msg.GetFiefs() {
		data.Fiefs = append(data.Fiefs, rowOf(f))
	}
	s.show(w, r, http.StatusOK, "fiefs", page{Title: fiefsTitle, Session: &sess, Data: data})
}

// fiefPage shows one fief. Its orders and its history are read apart, so one that
// fails takes nothing else off the page.
func (s *server) fiefPage(w http.ResponseWriter, r *http.Request, sess session) {
	if s.fiefs == nil {
		s.errorPage(w, r, http.StatusNotFound, noFiefs)
		return
	}
	id, unsure := r.PathValue("id"), sess.Owner() && r.URL.Query().Has(unsureParam)
	f := s.readFief(w, r, sess, id, unsure)
	if f == nil {
		return
	}
	if !sess.Owner() {
		s.readerFiefPage(w, r, sess, f)
		return
	}
	data := &fiefData{
		fiefRow: fiefRowOf(f), Crumbs: fiefCrumbs(),
		Why: whyHeld(f), Kills: killsOf(f), Thesis: thesisOf(f.GetThesis()), Approvals: sess.Inbox.Approvals.Served,
		Unsure: unsure, Changed: changedWordsOf(r.URL.Query(), f),
	}
	s.setFiefLinks(r, sess, f, data)
	if unpriced(f) {
		data.NoPrice = s.fiefPrices(r, sess).Says
	}
	if err := s.fiefParts(r, sess, id, data); err != nil {
		s.fiefsFailed(w, r, "GetFief", err)
		return
	}
	data.Sales = s.ownSalesOf(f, data.Manual, data.Waits.OwnSales)
	data.Asks = asksOf(f, &data.Waits, &data.Waiting)
	s.show(w, r, http.StatusOK, "fief", page{Title: fiefTitle, Session: &sess, Data: data})
}

// setFiefLinks sets the owner's ways from the page of f to the pages that change it and kill its agent.
func (s *server) setFiefLinks(r *http.Request, sess session, f *viewsv1.Fief, data *fiefData) {
	if !f.GetUnreadable() {
		var takes bool
		if takes, data.Manual = s.changesServed(r, sess); takes {
			data.Changes = changesOf(f)
		}
	}
	if k, named := killNamed(killsAgent, f.GetAgentId()); named && s.kills != nil && !data.Over {
		data.Kill = k.Href()
	}
}

// fiefCrumbs lead from the accounts to a fief's page.
func fiefCrumbs() []crumb {
	return []crumb{{Href: accountsPath, Text: accountsTitle}, {Href: fiefsPath, Text: fiefsTitle}, {Text: fiefTitle}}
}

// readFief reads the fief id for its page, nil when it has answered already. unsure is set when the page
// follows a proposal that nobody can say of whether it was taken.
func (s *server) readFief(w http.ResponseWriter, r *http.Request, sess session, id string, unsure bool) *viewsv1.Fief {
	got, err := s.fiefs.GetFief(r.Context(), connect.NewRequest(&viewsv1.GetFiefRequest{Origin: sess.Origin, SessionToken: sess.Token, FiefId: id}))
	switch {
	case err == nil:
		return got.Msg.GetFief()
	case unsure && connect.CodeOf(err) == connect.CodeNotFound:
		s.errorPage(w, r, http.StatusNotFound, neverProposed)
	default:
		s.fiefsFailed(w, r, "GetFief", err)
	}
	return nil
}

// fiefParts reads the parts of a fief's page that the core gives apart.
func (s *server) fiefParts(r *http.Request, sess session, id string, data *fiefData) error {
	var err error
	if data.Waits, err = s.fiefWaits(r, sess, id); err != nil {
		return err
	}
	if data.Waiting, err = s.fiefOrders(r, sess, id, waitingParam); err != nil {
		return err
	}
	if data.Orders, err = s.fiefOrders(r, sess, id, ordersParam); err != nil {
		return err
	}
	data.History, err = s.fiefHistory(r, sess, id)
	return err
}

// fiefOrders reads the page of a fief's orders that the query parameter param
// names: those that wait for the owner, or all.
func (s *server) fiefOrders(r *http.Request, sess session, id, param string) (fiefList[fiefOrderRow], error) {
	got, token, err := partOf(r, param, func(ctx context.Context, token string) (*connect.Response[viewsv1.ListFiefOrdersResponse], error) {
		return s.fiefs.ListFiefOrders(ctx, connect.NewRequest(&viewsv1.ListFiefOrdersRequest{
			Origin: sess.Origin, SessionToken: sess.Token, FiefId: id, AwaitingOwner: param == waitingParam, PageSize: fiefPart, PageToken: token,
		}))
	})
	if err != nil {
		return fiefList[fiefOrderRow]{Unread: true}, s.partFailed(r, "ListFiefOrders", err)
	}
	out := fiefList[fiefOrderRow]{Later: token != "", Next: nextPart(r, param, got.Msg.GetNextPageToken()), First: partPath(r, param, "")}
	for _, o := range got.Msg.GetOrders() {
		out.Rows = append(out.Rows, orderRowOf(o))
	}
	return out, nil
}

// fiefHistory reads the page of a fief's history that the address names.
func (s *server) fiefHistory(r *http.Request, sess session, id string) (fiefList[fiefEntry], error) {
	got, token, err := partOf(r, historyParam, func(ctx context.Context, token string) (*connect.Response[viewsv1.ListFiefHistoryResponse], error) {
		return s.fiefs.ListFiefHistory(ctx, connect.NewRequest(&viewsv1.ListFiefHistoryRequest{
			Origin: sess.Origin, SessionToken: sess.Token, FiefId: id, PageSize: fiefPart, PageToken: token,
		}))
	})
	if err != nil {
		return fiefList[fiefEntry]{Unread: true}, s.partFailed(r, "ListFiefHistory", err)
	}
	out := fiefList[fiefEntry]{Later: token != "", Next: nextPart(r, historyParam, got.Msg.GetNextPageToken()), First: partPath(r, historyParam, "")}
	for _, e := range got.Msg.GetEntries() {
		out.Rows = append(out.Rows, entryOf(e))
	}
	return out, nil
}

// partOf reads the page of a part of a fief's page that the query parameter param
// names, and returns the token it is of. A token the core doesn't take, as in an old
// or a damaged link, gives the part's first page and leaves the other parts alone.
func partOf[T any](r *http.Request, param string, read func(ctx context.Context, token string) (*connect.Response[T], error)) (*connect.Response[T], string, error) {
	token := r.URL.Query().Get(param)
	got, err := read(r.Context(), token)
	if token != "" && connect.CodeOf(err) == connect.CodeInvalidArgument {
		token = ""
		got, err = read(r.Context(), "")
	}
	return got, token, err
}

// partFailed returns nil for a failure that only takes a part off a fief's page,
// which the part then says, and err when the core refused the request.
func (s *server) partFailed(r *http.Request, method string, err error) error {
	if _, refused := refusalStatus(connect.CodeOf(err)); refused || connect.CodeOf(err) == connect.CodeUnauthenticated {
		return err
	}
	s.log.WarnContext(r.Context(), "reading a part of a fief's page", "method", method, "code", connect.CodeOf(err).String())
	return nil
}

// fiefsFailed answers for a call about fiefs that failed.
func (s *server) fiefsFailed(w http.ResponseWriter, r *http.Request, method string, err error) {
	if connect.CodeOf(err) == connect.CodeUnimplemented {
		s.errorPage(w, r, http.StatusNotFound, noFiefs)
		return
	}
	s.coreFailed(w, r, method, err)
}

// nextPart links to the next page of one part of a fief's page; empty without a
// token.
func nextPart(r *http.Request, param, token string) string {
	if token == "" {
		return ""
	}
	return partPath(r, param, token)
}

// partPath links to the page of one part of a fief's page that token names, the
// first without one, the other parts staying where they are.
func partPath(r *http.Request, param, token string) string {
	q := url.Values{}
	for _, p := range []string{waitingParam, ordersParam, historyParam} {
		if v := r.URL.Query().Get(p); v != "" {
			q.Set(p, v)
		}
	}
	q.Del(param)
	if token != "" {
		q.Set(param, token)
	}
	path := r.URL.EscapedPath()
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	return path + "#" + param
}

// fiefRowOf puts a fief in words.
func fiefRowOf(f *viewsv1.Fief) fiefRow {
	u := f.GetUsage()
	out := fiefRow{
		Fief: f, Href: fiefsPath + "/" + url.PathEscape(f.GetId()), State: stateWord(f.GetState()), Since: stamp(f.GetStateSince()),
		Mode: modeWord(f.GetMode()), Gains: gainsWord(f.GetGains()), Limit: f.GetDrawdownLimitPercentOfPeak(),
		Agent: f.GetAgentId(), Meter: meterOf(u),
		Used: u.GetTotalPercentOfLease(), Worth: worthOf(f),
		Over:       f.GetState() == viewsv1.FiefState_FIEF_STATE_CLOSED || f.GetState() == viewsv1.FiefState_FIEF_STATE_REVOKED || f.GetHandedOverAt() != nil,
		HandedOver: stamp(f.GetHandedOverAt()),
	}
	out.Runs = f.GetState() == viewsv1.FiefState_FIEF_STATE_ACTIVE || f.GetState() == viewsv1.FiefState_FIEF_STATE_SUSPENDED
	out.Uses = out.Runs || (f.GetState() == viewsv1.FiefState_FIEF_STATE_REVOKED && f.GetHandedOverAt() == nil)
	if f.GetState() == viewsv1.FiefState_FIEF_STATE_ACTIVE && f.GetMode() == viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY {
		out.State.Says = "Its agent writes up what it would do, and nothing is placed."
	}
	if f.GetThesis().GetVersion() != 0 {
		out.Statement = shownText(preview(f.GetThesis().GetStatement()))
	}
	return out
}

// Uncompared reports that nothing compares the fief's account with a broker: the owner places the
// orders of a fief in manual mode at an institution OpenFief has no trading connection to (D-291).
func (r *fiefRow) Uncompared() bool {
	return r.GetMode() == viewsv1.FiefMode_FIEF_MODE_MANUAL && !r.Over
}

// under reports that x is less than y, both amounts in one currency; one that is no number is not.
func under(x, y string) bool {
	a, errA := kernel.ParseDecimal(x)
	b, errB := kernel.ParseDecimal(y)
	return errA == nil && errB == nil && a.Cmp(b) < 0
}

// PastLease reports that an active fief uses more than its lease: fees took it there (D-236), or an
// order filled at a worse price, after which the owner approved the fief again without giving that back.
func (r *fiefRow) PastLease() bool {
	return r.GetState() == viewsv1.FiefState_FIEF_STATE_ACTIVE && !r.GetUnreadable() && under(r.GetLease().GetAmount(), r.GetUsage().GetTotal().GetAmount())
}

// DraftOnly reports whether the fief's agent only drafts orders now.
func (r *fiefRow) DraftOnly() bool {
	return r.GetMode() == viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY
}

// AgentIs says what the page knows of the image its agent was seen to run last: that it runs, or once
// its plugin was uninstalled that it did. It is empty, and the page claims neither, while the core can't
// tell.
func (r *fiefRow) AgentIs() string {
	switch {
	case r.AgentInstalled == nil:
		return ""
	case r.GetAgentInstalled():
		return "Runs"
	}
	return "Last ran"
}

// AgentSince is since when its agent's plugin runs the image it was seen to run last.
func (r *fiefRow) AgentSince() string { return stamp(r.GetAgentImageSince()) }

// offer is which modes a form may offer for the fief.
func (r *fiefRow) offer() modeOffer { return offerFor(r.GetConnected(), r.Manual) }

// stamp writes a time as the pages write it; empty for one the core didn't give.
func stamp(t *timestamppb.Timestamp) string {
	if t == nil {
		return ""
	}
	return when(t.AsTime())
}

// meterOf lays the parts of a fief's usage side by side on a meter as long as its
// lease. The meter ends at the lease: what a breach took past it doesn't fit, and
// the figure beside it says so.
func meterOf(u *viewsv1.FiefUsage) []meterPart {
	full, at := kernel.NewDecimal(100, 0), kernel.Decimal{} //nolint:mnd // percent
	var out []meterPart
	for i, p := range []struct{ name, share string }{
		{"Holdings, at cost", u.GetCostPercentOfLease()},
		{"Open orders", u.GetReservedPercentOfLease()},
		{"Kept for the fees of selling", u.GetExitReservePercentOfLease()},
		{"Losses and fees not won back", u.GetShortfallPercentOfLease()},
	} {
		width, err := kernel.ParseDecimal(p.share)
		if err != nil || width.Sign() <= 0 {
			continue
		}
		if left := full.Sub(at); left.Cmp(width) < 0 {
			width = left
		}
		out = append(out, meterPart{Name: p.name, X: at.String(), Width: width.String(), Series: i + 1})
		at = at.Add(width)
	}
	return out
}

// thesisOf returns the thesis on a fief's page.
func thesisOf(t *viewsv1.FiefThesis) fiefThesis {
	out := fiefThesis{
		ID: t.GetId(), Missing: t.GetVersion() == 0, Version: t.GetVersion(), Approved: t.GetApprovedVersion(), Latest: t.GetLatestVersion(),
		Horizon: longTerm, Statement: shownText(t.GetStatement()),
	}
	if t.GetHorizon() == horizonShortTerm {
		out.Horizon = shortTerm
	}
	for _, l := range []struct {
		from []string
		to   *[][][]textPart
	}{{t.GetInstruments(), &out.Instruments}, {t.GetInvalidation(), &out.Invalidation}, {t.GetSources(), &out.Sources}} {
		for _, text := range l.from {
			*l.to = append(*l.to, shownText(text))
		}
	}
	return out
}

// orderRowOf puts an order in words.
func orderRowOf(o *viewsv1.FiefOrder) fiefOrderRow {
	out := fiefOrderRow{FiefOrder: o, Status: orderWord(o), At: stamp(o.GetSubmittedAt()), Ends: stamp(o.GetExpiresAt()), Side: sideWord(o.GetSide())}
	for _, d := range []struct {
		when string
		d    *viewsv1.FiefDecision
	}{{"When it was sent", o.GetDecision()}, {"Before it went out", o.GetRoutingDecision()}} {
		if d.d == nil {
			continue
		}
		row := fiefDecisionRow{When: d.when, Allowed: d.d.GetAllowed(), Version: d.d.GetPolicyVersion(), Price: d.d.GetQuotePrice(), Basis: basisWords(d.d)}
		for _, id := range d.d.GetRules() {
			row.Rules = append(row.Rules, ruleOf(id))
		}
		out.Decisions = append(out.Decisions, row)
	}
	for _, fill := range o.GetFills() {
		out.Filled = append(out.Filled, fiefFillRow{FiefFill: fill, At: stamp(fill.GetFilledAt())})
	}
	return out
}

// fiefWord is a word for a state of something about a fief: how its pill looks, its
// label, and what it means.
type fiefWord struct {
	Tone        answer.Tone
	Label, Says string
}

// Pill is the class of the pill that shows w.
func (w fiefWord) Pill() string { return toneClass(w.Tone) }
