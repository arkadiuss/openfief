package ui

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"connectrpc.com/connect"

	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// The Lots tab's query after lots were entered (D-315): the keys (lotKey) of
// those that were new, that changed one entered before and that the account had
// already, and whether the form goes on with the next one.
const (
	addedParam       = "added"
	changedLotsParam = "changed"
	hadParam         = "had"
	nextLotParam     = "next"
	// keySeparator is between two keys.
	keySeparator = "."
	// maxNamedLots is how many lots the query names. Of more it gives only how
	// many there are: every proxy logs an address, and the browser gets it in a
	// header.
	maxNamedLots = 5
)

// lotKey names an open lot in the query by its series and purchase date.
func lotKey(series, purchased string) string { return series + "_" + purchased }

// lotsAddedHref is the account's Lots tab saying which lots were just entered,
// their keys by the parameter that says what became of them, or only how many
// for more than maxNamedLots: at the form for the next one, or at the open lots.
func lotsAddedHref(id string, keys map[string][]string, next bool) string {
	q, n := url.Values{tabParam: {tabLots}}, 0
	for _, of := range keys {
		n += len(of)
	}
	for param, of := range keys {
		if n > maxNamedLots {
			q.Set(param, strconv.Itoa(len(of)))
			continue
		}
		q.Set(param, strings.Join(of, keySeparator))
	}
	at := "#lots-title"
	if next {
		q.Set(nextLotParam, "1")
		at = "#bond-lot-title"
	}
	return "/accounts/" + url.PathEscape(id) + "?" + q.Encode() + at
}

// lotRow is an open lot on the Lots tab.
type lotRow struct {
	*viewsv1.Lot

	// Marked says the owner just added or changed it.
	Marked bool
	// Valuing says it has no value yet and the revaluation that gives it one is
	// under way.
	Valuing bool
	// Reading is the index reading its value waits for, nil without one.
	Reading *lotReading
}

// lotReading is an index reading the lots of a series wait for.
type lotReading struct {
	Series string
	// What names the reading, such as "the inflation reading for March 2026".
	What string
	// Loading says the account's connector is still loading its history, so its
	// next sync brings the reading.
	Loading bool
}

// lotsAdded are the lots the owner just entered, as the ledger has them, or only
// how many when the query doesn't name them.
type lotsAdded struct {
	Lots []lotRow
	// accountValuing says that the account is being valued, and so are lots
	// just entered that the query doesn't name.
	accountValuing bool
	// Added, Changed and Had are how many of them were new, changed one entered
	// before, and were in the account already.
	Added, Changed, Had int
}

// Valuing reports whether any of them is being valued.
func (a *lotsAdded) Valuing() bool {
	return a.accountValuing || slices.ContainsFunc(a.Lots, func(l lotRow) bool { return l.Valuing })
}

// valuing reports whether a revaluation is under way.
func valuing(st *viewsv1.ValuationStatus) bool { return st.GetPending() || st.GetRunning() }

// One returns the lot when it is the only one.
func (a *lotsAdded) One() *lotRow {
	if len(a.Lots) != 1 {
		return nil
	}
	return &a.Lots[0]
}

// takeCounts reads how many lots were entered from a query that names none, and
// reports whether it says so.
func (a *lotsAdded) takeCounts(q url.Values, st *viewsv1.ValuationStatus) bool {
	n := 0
	for param, count := range map[string]*int{addedParam: &a.Added, changedLotsParam: &a.Changed, hadParam: &a.Had} {
		if v, err := strconv.ParseUint(q.Get(param), 10, 8); err == nil {
			*count = int(v)
			n += int(v)
		}
	}
	a.accountValuing = a.Added+a.Changed > 0 && valuing(st)
	return n > maxNamedLots
}

// take counts row when the query q names it, and marks it when it is new or
// changed.
func (a *lotsAdded) take(q url.Values, row *lotRow) bool {
	key := lotKey(row.GetInstrument().GetSymbol(), row.GetOpened())
	named := func(param string) bool { return slices.Contains(strings.Split(q.Get(param), keySeparator), key) }
	switch {
	case named(addedParam):
		a.Added++
		row.Marked = true
	case named(changedLotsParam):
		a.Changed++
		row.Marked = true
	case named(hadParam):
		a.Had++
	default:
		return false
	}
	return true
}

// lots reads the Lots tab into data: the open lots, on a bond account why one
// has no value yet, and those the request says the owner just entered. It
// returns the method that failed with its error.
func (s *server) lots(r *http.Request, sess session, data *accountData) (string, error) {
	// The core's day can be ahead of this clock's UTC one, and no lot is
	// booked later than the core's, so tomorrow leaves none out.
	on := data.Picked
	if on == "" {
		on = s.today().AddDays(1).String()
	}
	lots, err := s.read.ListLots(r.Context(), bearer(&viewsv1.ListLotsRequest{AccountId: data.Account.GetId(), Date: on}, sess))
	if err != nil {
		return "ListLots", fmt.Errorf("ListLots: %w", err)
	}
	bonds, q := data.Account.GetInstitution() == bondInstitution, r.URL.Query()
	entered := &lotsAdded{}
	for _, l := range lots.Msg.GetLots() {
		row := lotRow{Lot: l}
		named := data.BondLot != nil && entered.take(q, &row)
		if bonds {
			row.awaitValue(data.Status)
		}
		if data.Lots = append(data.Lots, row); named {
			entered.Lots = append(entered.Lots, row)
		}
	}
	if len(entered.Lots) > 0 || data.BondLot != nil && entered.takeCounts(q, data.Status) {
		data.sayAdded(entered, q.Has(nextLotParam))
	}
	return "", nil
}

// awaitValue says why the bond lot has no value yet, by its account's valuation
// status: a revaluation is under way, and the account wasn't valued since the
// lot was bought or the owner just entered it, or the series lacks an index
// reading.
func (l *lotRow) awaitValue(st *viewsv1.ValuationStatus) {
	if valuing(st) && (l.Marked || st.GetValuedThrough() < l.GetOpened()) {
		l.Valuing = true
		return
	}
	for _, m := range st.GetMissingInputs() {
		if m.GetReason() == reasonIndexReading && instrumentKey(m.GetInstrument()) == instrumentKey(l.GetInstrument()) {
			l.Reading = &lotReading{Series: instrumentName(l.GetInstrument()), What: readingInWords(m), Loading: m.GetLoading() && !l.GetNoLongerUpdated()}
			return
		}
	}
}

// readingInWords names the index reading m lacks, by its month.
func readingInWords(m *viewsv1.MissingInput) string {
	switch m.GetIndex() {
	case "cpi":
		return "the inflation reading for " + monthInWords(m.GetMonth())
	case "reference_rate":
		return "the reference rate for " + monthInWords(m.GetMonth())
	}
	return "an index reading for " + dayInWords(m.GetDate())
}

// Readings are the index readings the account's open lots wait for, one for
// each series.
func (d *accountData) Readings() []*lotReading {
	var out []*lotReading
	for i := range d.Lots {
		w := d.Lots[i].Reading
		if w != nil && !slices.ContainsFunc(out, func(o *lotReading) bool { return o.Series == w.Series }) {
			out = append(out, w)
		}
	}
	return out
}

// sayAdded has the page say what became of the lots the owner entered, and with
// next opens the form for the next one, with the purchase date of the one
// entered.
func (d *accountData) sayAdded(entered *lotsAdded, next bool) {
	d.Added = entered
	if one := entered.One(); one != nil && next && d.BondLot.Series == "" {
		d.BondLot.Next, d.BondLot.PurchaseDate = true, one.GetOpened()
	}
}

// manyLotsForm is the "Many lots at once" box (D-315): the list as posted and,
// once the core has read it, its lines to confirm.
type manyLotsForm struct {
	Text  string
	Lines []lotLine
	// LeftOut are the lines that name no lot, and Terms says of each series
	// whose terms the owner entered that booking the list replaces them.
	LeftOut []*ingestv1.LeftOutLine
	Terms   []string
	// Replaces names everything entered before that booking the list replaces, as
	// the core named it. The confirmation carries it, so it covers only what the
	// table showed.
	Replaces []string
	// Error is why the core didn't take the list.
	Error string
}

// Fixes are the numbers of the lines that need a fix.
func (f *manyLotsForm) Fixes() []int32 {
	var out []int32
	for _, l := range f.Lines {
		if l.GetProblem() != "" {
			out = append(out, l.GetNumber())
		}
	}
	return out
}

// FixLines names the lines that need a fix, such as "line 4" or "lines 2, 3 and 6".
func (f *manyLotsForm) FixLines() string {
	fixes := f.Fixes()
	last := len(fixes) - 1
	if last < 1 {
		return fmt.Sprintf("line %d", fixes[last])
	}
	before := make([]string, last)
	for i, n := range fixes[:last] {
		before[i] = strconv.Itoa(int(n))
	}
	return fmt.Sprintf("lines %s and %d", strings.Join(before, ", "), fixes[last])
}

// Ready is how many lines need none.
func (f *manyLotsForm) Ready() int { return len(f.Lines) - len(f.Fixes()) - f.count(lotLine.isSkipped) }

// Had is how many lines name a lot the account has as it is.
func (f *manyLotsForm) Had() int { return len(f.keys()[hadParam]) }

// Held reports whether a purchase date was worked out from a maturity date for a
// lot read as bought for cash: the table copied doesn't say how it was bought.
func (f *manyLotsForm) Held() bool {
	return f.count(func(l lotLine) bool { return l.GetMaturityDate() != "" && !l.Exchange() }) > 0
}

// Matures reports whether a line's purchase date was worked out from its
// maturity date: the table copied may show several purchases as one.
func (f *manyLotsForm) Matures() bool {
	return f.count(func(l lotLine) bool { return l.GetMaturityDate() != "" }) > 0
}

// Orders reports whether a line is an order.
func (f *manyLotsForm) Orders() bool { return f.count(lotLine.GetOrdered) > 0 }

// New is how many lines name a lot the account doesn't have.
func (f *manyLotsForm) New() int { return len(f.keys()[addedParam]) }

// Changes is how many lines change a lot the account has.
func (f *manyLotsForm) Changes() int { return len(f.keys()[changedLotsParam]) }

// count is how many lines are what is says.
func (f *manyLotsForm) count(is func(lotLine) bool) int {
	n := 0
	for _, l := range f.Lines {
		if is(l) {
			n++
		}
	}
	return n
}

// keys are the lots of the lines that need no fix, by what booking them does.
func (f *manyLotsForm) keys() map[string][]string {
	out := map[string][]string{}
	for _, l := range f.Lines {
		if l.GetProblem() != "" || l.isSkipped() {
			continue
		}
		param := addedParam
		switch {
		case l.GetChanges():
			param = changedLotsParam
		case l.GetEnteredQuantity() != "":
			param = hadParam
		}
		out[param] = append(out[param], lotKey(l.GetLot().GetSeries(), l.GetLot().GetPurchaseDate()))
	}
	return out
}

// setLines takes the lines the core read.
func (f *manyLotsForm) setLines(lines []*ingestv1.BondLotLine) {
	f.Lines = make([]lotLine, len(lines))
	for i, l := range lines {
		f.Lines[i] = lotLine{l}
	}
}

// lotLine is a line of the list as the core read it.
type lotLine struct{ *ingestv1.BondLotLine }

// Exchange reports whether the line's bonds were bought by exchange.
func (l lotLine) Exchange() bool {
	return l.GetLot().GetPurchase() == ingestv1.BondPurchase_BOND_PURCHASE_EXCHANGE
}

// Cost is what the line's lot cost, nil for one that can't be booked.
func (l lotLine) Cost() *viewsv1.Money {
	if l.GetCostPln() == "" {
		return nil
	}
	return &viewsv1.Money{Amount: l.GetCostPln(), Currency: "PLN"}
}

// OtherBonds reports whether the line changes the number of bonds of a lot, and
// not only what it cost.
func (l lotLine) OtherBonds() bool { return l.GetEnteredQuantity() != l.GetLot().GetQuantity() }

// isSkipped reports whether the line adds no lot although nothing is wrong.
func (l lotLine) isSkipped() bool { return l.GetSkipped() != "" }

// addManyBondLots has the core read the posted list and shows it as a table
// (ReadBondLots), and once the owner confirms that, has it book every lot
// (AddBondLots). The button that confirms names how many lots it changes, and
// the owner's own terms it replaces. The list travels with the confirmation, and so
// does what the table said it replaces: the core reads the list again, books
// nothing that a line forbids, and asks again before it replaces anything else.
func (s *server) addManyBondLots(w http.ResponseWriter, r *http.Request, sess session) {
	if err := r.ParseForm(); err != nil || len(r.PostForm["lots"]) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "The bond lot form is malformed.")
		return
	}
	f := &manyLotsForm{Text: r.PostForm.Get("lots")}
	if r.PostForm.Get("confirm") == "1" {
		s.bookManyLots(w, r, sess, f)
		return
	}
	if err := s.readManyLots(r, sess, f); err != nil {
		s.manyLotsFailed(w, r, sess, f, "ReadBondLots", err)
		return
	}
	status := http.StatusOK
	if len(f.Fixes()) > 0 {
		status = http.StatusBadRequest
	}
	s.renderAccount(w, r, sess, status, accountForm{Tab: tabLots, Many: f})
}

// bookManyLots books the list the owner confirmed. When that fails, the table
// stays with the reason, or, when the list can't be read either, the list alone.
func (s *server) bookManyLots(w http.ResponseWriter, r *http.Request, sess session, f *manyLotsForm) {
	id, replaces := r.PathValue("id"), r.PostForm["replaces"]
	got, err := s.bondLots.AddBondLots(r.Context(), connect.NewRequest(&ingestv1.AddBondLotsRequest{
		Origin: sess.Origin, SessionToken: sess.Token, AccountId: id, Text: f.Text, Replace: len(replaces) > 0, Replaces: replaces,
	}))
	if err != nil {
		if readErr := s.readManyLots(r, sess, f); readErr != nil {
			f.Lines = nil
		}
		s.manyLotsFailed(w, r, sess, f, "AddBondLots", err)
		return
	}
	f.setLines(got.Msg.GetLines())
	http.Redirect(w, r, lotsAddedHref(id, f.keys(), false), http.StatusSeeOther) //nolint:gosec // G710: the target is this site's own path
}

// readManyLots has the core read f's list into its lines.
func (s *server) readManyLots(r *http.Request, sess session, f *manyLotsForm) error {
	got, err := s.bondLots.ReadBondLots(r.Context(), connect.NewRequest(&ingestv1.ReadBondLotsRequest{
		Origin: sess.Origin, SessionToken: sess.Token, AccountId: r.PathValue("id"), Text: f.Text,
	}))
	if err != nil {
		return fmt.Errorf("ReadBondLots: %w", err)
	}
	f.setLines(got.Msg.GetLines())
	f.LeftOut, f.Terms, f.Replaces = got.Msg.GetLeftOut(), got.Msg.GetReplacedTerms(), got.Msg.GetReplaces()
	return nil
}

// manyLotsFailed shows the list again with why the core didn't take it.
func (s *server) manyLotsFailed(w http.ResponseWriter, r *http.Request, sess session, f *manyLotsForm, method string, err error) {
	code := connect.CodeOf(err)
	if code == connect.CodeUnavailable {
		f.Error = "No lot was added: the account's connector can't be reached now. Try again in a moment."
		s.renderAccount(w, r, sess, http.StatusServiceUnavailable, accountForm{Tab: tabLots, Many: f})
		return
	}
	if status, refused := refusalStatus(code); refused {
		f.Error = connectMessage(err)
		s.renderAccount(w, r, sess, status, accountForm{Tab: tabLots, Many: f})
		return
	}
	s.coreFailed(w, r, method, err)
}

// bonds writes how many bonds q are, with the word.
func (f numberFormat) bonds(q string) string {
	if n := f.amount(q); n != "1" {
		return n + " bonds"
	}
	return "1 bond"
}
