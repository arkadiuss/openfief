package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// The query parameters of the overview: the date a page shows, the value
// the allocation splits and the value the value-over-time chart draws.
const (
	dateParam  = "date"
	valueParam = "value"
	chartParam = "chart"
)

// errBadDate reports a date query parameter that is not YYYY-MM-DD.
var errBadDate = errors.New("date must be YYYY-MM-DD")

// accountRow is one account on the overview: its valuation status (D-36),
// its gross, net and liquidation values with cash on the date in the
// reporting currency (D-77, D-106), and how many of its balance
// assertions are flagged.
type accountRow struct {
	Account *viewsv1.Account
	Status  *viewsv1.ValuationStatus
	// Total is the account's total on the date; nil when nothing is valued.
	Total   *viewsv1.DateTotal
	Flagged int
	// Change is the gross value's change since the end of last month
	// (D-193); nil when either day has none.
	Change *viewsv1.Money
	// Pill is the account's status pill on the overview (accountPill).
	Pill statusPill
}

// allocationRow is one group of the allocation with its share of the total.
type allocationRow struct {
	Key   string
	Value *viewsv1.Money
	Share string
}

// allocationView is the allocation chart and table for one dimension (D-30).
// It splits one of the three values, gross unless the switch picks
// another (D-77).
type allocationView struct {
	Date       string
	Dimension  dimension
	Dimensions []dimension
	Value      valueKind
	Values     []valueKind
	Total      *viewsv1.Money
	Groups     []allocationRow
	Unvalued   []*viewsv1.UnvaluedHolding
	Chart      string
	// Bars are the groups as bars, each a link where a page shows what
	// is behind it (D-193, D-195).
	Bars []allocationBar
}

// Link is the URL that shows the allocation by d on the same date.
func (a *allocationView) Link(d dimension) string { return "/?" + a.query(d, a.Value) }

// FragmentLink is Link's htmx counterpart, which returns only the fragment.
func (a *allocationView) FragmentLink(d dimension) string {
	return "/allocation?" + a.query(d, a.Value)
}

// ValueLink is the URL that shows the allocation of value k by the same
// dimension on the same date.
func (a *allocationView) ValueLink(k valueKind) string { return "/?" + a.query(a.Dimension, k) }

// ValueFragmentLink is ValueLink's htmx counterpart.
func (a *allocationView) ValueFragmentLink(k valueKind) string {
	return "/allocation?" + a.query(a.Dimension, k)
}

// query is the allocation's query on the same date, by d, of value k, on
// the chart card's allocation tab (D-193).
func (a *allocationView) query(d dimension, k valueKind) string {
	return url.Values{"by": {d.Key}, valueParam: {k.Key}, dateParam: {a.Date}, overParam: {overAllocation}}.Encode()
}

// overviewData is what the overview shows (D-193): the status sentence
// and the Ask box, the value card, the chart card, the first open items,
// the recent activity, the accounts by sleeve and the allocation.
type overviewData struct {
	Date     string
	Status   statusLine
	Ask      askBox
	Hero     heroView
	Accounts []accountRow
	Sleeves  []sleeveGroup
	// FirstSteps are the accounts with the step that brings each its first
	// data, in place of the total and the charts while none has any (D-314).
	// Anyone but the owner gets the accounts alone, in NoData.
	FirstSteps *firstSteps
	NoData     []*viewsv1.Account
	// Total is the portfolio's gross, net and liquidation values with cash
	// on Date; nil when the date has no total.
	Total   *viewsv1.DateTotal
	Flagged int
	// FlaggedPrices counts the flagged price checks (D-22).
	FlaggedPrices int
	// Over is the chart card: the value or the performance over time, or
	// the allocation.
	Over *overTimeView
	// Open counts the open attention items; Needs are the first of them,
	// Failing the connector instances whose sync keeps failing.
	Open     int
	Needs    []inboxItem
	Failing  []string
	Activity []activityEntry
	// DemoLoading is whether this is a demo deployment whose demo data is
	// still loading; the empty overview then says so.
	DemoLoading bool
	// Offline is what of this overview the installed app keeps for
	// reading offline (D-151), as JSON.
	Offline string
}

// chartData is the data a chart canvas carries for app.js: amounts stay
// exact decimal strings, which the script turns into numbers only to draw.
type chartData struct {
	Kind string `json:"kind"`
	// Group and Decimal are the number format's separators, which the
	// axes and tooltips write numbers with (D-113).
	Group    string   `json:"group"`
	Decimal  string   `json:"decimal"`
	Label    string   `json:"label"`
	Currency string   `json:"currency"`
	Labels   []string `json:"labels"`
	Values   []string `json:"values"`
	// Series are more lines on a line chart, such as the model portfolio's.
	Series []chartSeries `json:"series,omitempty"`
	// Mark is the day a time chart marks where tracking began (D-138),
	// one of Labels or "".
	Mark string `json:"mark,omitempty"`
}

// encode returns the chart data as JSON for a data attribute.
func (c *chartData) encode() string {
	b, err := json.Marshal(c)
	if err != nil { // strings only: it always encodes
		return "{}"
	}
	return string(b)
}

// asOfDate is the date a page shows: the date query parameter when given,
// otherwise the latest date any account is valued through, otherwise today.
func asOfDate(query string, statuses []*viewsv1.ValuationStatus, today kernel.Date) (kernel.Date, error) {
	if query != "" {
		d, err := kernel.ParseDate(query)
		if err != nil {
			return kernel.Date{}, fmt.Errorf("%w: %w", errBadDate, err)
		}
		return d, nil
	}
	return answer.LatestValued(statuses, today), nil
}

// buildAllocation turns GetAllocation's answer into the chart and table,
// the chart writing numbers in f.
func buildAllocation(resp *viewsv1.GetAllocationResponse, d dimension, k valueKind, f numberFormat) *allocationView {
	total := resp.GetTotalReporting()
	v := &allocationView{
		Date: resp.GetDate(), Dimension: d, Dimensions: dimensions(), Value: k, Values: valueKinds(),
		Total: total, Unvalued: resp.GetUnvalued(),
	}
	chart := chartData{
		Kind: "bar", Label: k.Label + " value by " + d.Label, Currency: total.GetCurrency(),
		Group: f.Group, Decimal: f.Decimal,
	}
	for _, g := range resp.GetGroups() {
		value := g.GetValueReporting()
		v.Groups = append(v.Groups, allocationRow{Key: g.GetKey(), Value: value, Share: share(value.GetAmount(), total.GetAmount())})
		chart.Labels = append(chart.Labels, g.GetKey())
		chart.Values = append(chart.Values, value.GetAmount())
	}
	v.Chart = chart.encode()
	v.Bars = allocationBars(v)
	return v
}

// overview shows the whole portfolio on one date: the allocation's total
// with how many balance assertions and price checks are flagged, every
// account with its valuation status, the allocation chart and the
// value over time as the time-weighted return, with the model portfolio
// while it is on. The page also carries what of it the installed app keeps
// for reading offline (D-151).
func (s *server) overview(w http.ResponseWriter, r *http.Request, sess session) {
	ctx := r.Context()
	accounts, err := s.read.ListAccounts(ctx, bearer(&viewsv1.ListAccountsRequest{}, sess))
	if err != nil {
		s.coreFailed(w, r, "ListAccounts", err)
		return
	}
	if emptyForViewer(sess, len(accounts.Msg.GetAccounts())) {
		s.nothingShared(w, r, sess, "Overview")
		return
	}
	demo, answered := s.firstRunAnswer(w, r, sess, len(accounts.Msg.GetAccounts()))
	if answered {
		return
	}
	statuses, err := s.read.ListValuationStatuses(ctx, bearer(&viewsv1.ListValuationStatusesRequest{}, sess))
	if err != nil {
		s.coreFailed(w, r, "ListValuationStatuses", err)
		return
	}
	date, err := asOfDate(r.URL.Query().Get(dateParam), statuses.Msg.GetStatuses(), s.today())
	if err != nil {
		s.errorPage(w, r, http.StatusBadRequest, err.Error())
		return
	}
	start, err := parseStart(r.URL.Query().Get(startParam))
	if err != nil {
		s.errorPage(w, r, http.StatusBadRequest, err.Error())
		return
	}
	data := overviewData{Date: date.String(), DemoLoading: demo.GetDemoLoading()}
	if method, chartErr := s.charts(r, sess, date, start, &data); chartErr != nil {
		s.coreFailed(w, r, method, chartErr)
		return
	}
	if method, homeErr := s.home(r, sess, date, accounts.Msg.GetAccounts(), statuses.Msg.GetStatuses(), &data); homeErr != nil {
		s.coreFailed(w, r, method, homeErr)
		return
	}
	offline := buildOfflineOverview(&data, sessionEnd(sess.Described), requestFormat(r))
	data.Offline = offline.encode()
	s.show(w, r, http.StatusOK, "overview", page{Title: "Overview", Session: &sess, Data: data})
}

// home reads the overview's account rows on date, its counts of flagged
// checks, its other places (homeData), its status sentence and the Ask
// box's answer to the request's question, if any, into data. It returns
// what failed with its error.
func (s *server) home(r *http.Request, sess session, date kernel.Date, accounts []*viewsv1.Account, statuses []*viewsv1.ValuationStatus, data *overviewData) (string, error) {
	var err error
	if data.Accounts, err = s.accountRows(r, sess, date, accounts, statuses); err != nil {
		return "account rows", err
	}
	for _, a := range data.Accounts {
		data.Flagged += a.Flagged
	}
	if stepsErr := s.withoutData(r, sess, accounts, statuses, data); stepsErr != nil {
		return "first steps", stepsErr
	}
	if data.FlaggedPrices, err = s.flaggedPriceChecks(r, sess); err != nil {
		return "ListPriceChecks", err
	}
	if homeErr := s.homeData(r, sess, data); homeErr != nil {
		return "overview", homeErr
	}
	data.Status = statusLine{ValuedThrough: latestValued(statuses), Open: data.Open + sess.Inbox.Approvals.Open, More: sess.Inbox.Approvals.More, Uncounted: sess.Inbox.Approvals.Unknown, Failing: data.Failing, Waiting: data.FirstSteps.waiting()}
	model := s.askModelFor(r, sess)
	data.Ask.Model, data.Ask.Off = model == askModelOn, model == askModelOff
	data.Ask.Owner = sess.Owner()
	if data.Ask.Model && s.turnstile != nil {
		data.Ask.TurnstileSiteKey = s.turnstile.cfg.SiteKey
	}
	if q := r.URL.Query().Get(askParam); q != "" {
		card, askErr := s.askCard(r, sess, q)
		if askErr != nil {
			return "ask", askErr
		}
		data.Ask.Question, data.Ask.Answer = q, &card
	}
	return "", nil
}

// latestValued returns the latest day any of statuses is valued through,
// or "" when none is.
func latestValued(statuses []*viewsv1.ValuationStatus) string {
	latest := ""
	for _, st := range statuses {
		latest = max(latest, st.GetValuedThrough())
	}
	return latest
}

// firstRunAnswer answers the overview's request itself when sess, seeing
// an install with accounts accounts, is on its first run: with the
// redirect to the first-run wizard (D-73), or with the core's failure.
// Only an owner without accounts asks the core whether this is a demo
// deployment, which has no first run; it returns the core's answer, nil
// when it didn't ask, for the overview to say whether the demo data is
// still loading, then whether it answered the request.
func (s *server) firstRunAnswer(w http.ResponseWriter, r *http.Request, sess session, accounts int) (*identityv1.GetLoginMethodsResponse, bool) {
	var demo *identityv1.GetLoginMethodsResponse
	if sess.Owner() && accounts == 0 {
		var err error
		if demo, err = s.demoMethods(r); err != nil {
			s.coreFailed(w, r, "GetLoginMethods", err)
			return nil, true
		}
	}
	if firstRun(sess, accounts, demoDeployment(demo)) {
		http.Redirect(w, r, setupSleeves, http.StatusSeeOther)
		return nil, true
	}
	return demo, false
}

// charts reads the overview's charts on date into data: the chart card
// (overTime) with the allocation, the portfolio's total on date and the
// value card. It returns the method that failed with its error.
func (s *server) charts(r *http.Request, sess session, date, start kernel.Date, data *overviewData) (string, error) {
	var err error
	if data.Over, err = s.overTime(r, sess, date, start); err != nil {
		return "over time", err
	}
	data.Total = data.Over.Value.Last
	data.Hero, err = s.hero(r, sess, date, data.Over)
	if err != nil {
		return "ListValuationTotals", err
	}
	return "", nil
}

// hero returns the value card on date (D-193): the total's three values
// from over's value chart, the gross value's change since the end of last
// month and the time-weighted return this year.
func (s *server) hero(r *http.Request, sess session, date kernel.Date, over *overTimeView) (heroView, error) {
	f := requestFormat(r)
	h := heroView{Date: date.String()}
	if t := over.Value.Last; t != nil {
		h.Gross, h.Net, h.Liquidation = t.GetValueReporting(), t.GetNetReporting(), t.GetLiquidationReporting()
	}
	month, err := s.read.ListValuationTotals(r.Context(), bearer(&viewsv1.ListValuationTotalsRequest{
		From: answer.MonthStart(date).AddDays(-monthLookback).String(), To: date.String(),
	}, sess))
	if err != nil {
		return heroView{}, fmt.Errorf("ListValuationTotals: %w", err)
	}
	change := monthChange(month.Msg.GetTotals(), date, f)
	h.MonthChange, h.MonthPercent = change.Money, change.Percent
	perf, err := s.read.GetPerformance(r.Context(), bearer(&viewsv1.GetPerformanceRequest{
		From: answer.YearStart(date.Year()).AddDays(-monthLookback).String(), To: date.String(),
	}, sess))
	if err != nil {
		return heroView{}, fmt.Errorf("GetPerformance: %w", err)
	}
	year := yearReturn(perf.Msg.GetDays(), date, f)
	h.YearReturn, h.YearOpening = year.Percent, year.Opening
	return h, nil
}

// monthLookback is how many days before a month or year the value card
// looks for the last valued day before it.
const monthLookback = 14

// allocation reads the allocation of value k on date by d.
func (s *server) allocation(r *http.Request, sess session, date kernel.Date, d dimension, k valueKind) (*allocationView, error) {
	resp, err := s.read.GetAllocation(r.Context(), bearer(&viewsv1.GetAllocationRequest{Date: date.String(), By: d.Enum, Value: k.Enum}, sess))
	if err != nil {
		return nil, fmt.Errorf("GetAllocation: %w", err)
	}
	return buildAllocation(resp.Msg, d, k, requestFormat(r)), nil
}

// accountRows reads, for every account, its total on date and
// its flagged balance assertions, and pairs it with its valuation status.
func (s *server) accountRows(r *http.Request, sess session, date kernel.Date, accounts []*viewsv1.Account, statuses []*viewsv1.ValuationStatus) ([]accountRow, error) {
	byID := map[string]*viewsv1.ValuationStatus{}
	for _, st := range statuses {
		byID[st.GetAccountId()] = st
	}
	rows := make([]accountRow, 0, len(accounts))
	for _, a := range accounts {
		vals, err := s.read.ListAccountValuations(r.Context(), bearer(&viewsv1.ListAccountValuationsRequest{
			AccountId: a.GetId(), From: answer.MonthStart(date).AddDays(-monthLookback).String(), To: date.String(),
		}, sess))
		if err != nil {
			return nil, fmt.Errorf("ListAccountValuations: %w", err)
		}
		flagged, err := s.read.ListAssertionChecks(r.Context(), bearer(&viewsv1.ListAssertionChecksRequest{
			AccountId: a.GetId(), Status: viewsv1.AssertionStatus_ASSERTION_STATUS_FLAGGED,
		}, sess))
		if err != nil {
			return nil, fmt.Errorf("ListAssertionChecks: %w", err)
		}
		row := accountRow{Account: a, Status: byID[a.GetId()], Flagged: len(flagged.Msg.GetChecks())}
		if totals := vals.Msg.GetTotals(); len(totals) > 0 && totals[len(totals)-1].GetDate() == date.String() {
			row.Total = totals[len(totals)-1]
		}
		row.Change = monthChange(vals.Msg.GetTotals(), date, requestFormat(r)).Money
		rows = append(rows, row)
	}
	return rows, nil
}

// allocationFragment answers the allocation's switches: htmx swaps in the
// allocation for another dimension or value; a browser without htmx gets the whole
// overview instead.
func (s *server) allocationFragment(w http.ResponseWriter, r *http.Request, sess session) {
	q := r.URL.Query()
	if !isHTMX(r) {
		back := url.Values{"by": {q.Get("by")}, dateParam: {q.Get(dateParam)}, overParam: {overAllocation}}
		if v := q.Get(valueParam); v != "" {
			back.Set(valueParam, v)
		}
		http.Redirect(w, r, "/?"+back.Encode(), http.StatusSeeOther)
		return
	}
	date, err := asOfDate(q.Get(dateParam), nil, s.today())
	if err != nil {
		s.errorPage(w, r, http.StatusBadRequest, err.Error())
		return
	}
	view, err := s.allocation(r, sess, date, parseDimension(q.Get("by")), parseValueKind(q.Get(valueParam)))
	if err != nil {
		s.coreFailed(w, r, "GetAllocation", err)
		return
	}
	s.showTemplate(w, r, http.StatusOK, "overview", "allocation", view)
}
