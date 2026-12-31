package ui

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"connectrpc.com/connect"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const (
	// sellPath is the page the owner sells on what suspended or revoked fiefs hold (D-245, D-246,
	// D-271).
	sellPath = fiefsPath + "/sell"
	// sellTitle is its title.
	sellTitle = "Sell what a fief holds"
	// noSales is what it says with a core that serves no sales.
	noSales = "This core takes no sale from here."
)

// The query parameters of sellPath beside a kill's scope (killScopeParam, killIDParam): the fiefs, or an
// order of the fief, the percentage, and what came of the last sale from the page.
const (
	sellFiefParam   = "fief"
	sellOrderParam  = "order"
	sellBelowParam  = "below"
	sellResultParam = "sold"
)

// saleResultKind is what a proof of a sale's result is of (killProofs). No kill is of it.
const saleResultKind = "sale-result"

// saleOf is what the owner sells everything of, as an address has it.
type saleOf struct {
	Fiefs []string
	Order string
	Scope *killOf
}

// saleNamed returns what the query names, and false when that is nothing or more than one thing.
func saleNamed(q url.Values) (saleOf, bool) {
	out := saleOf{Fiefs: q[sellFiefParam], Order: q.Get(sellOrderParam)}
	named := 0
	if len(out.Fiefs) > 0 {
		named++
	}
	if out.Order != "" {
		named++
	}
	if q.Has(killScopeParam) {
		k, ok := killNamed(q.Get(killScopeParam), q.Get(killIDParam))
		if !ok {
			return saleOf{}, false
		}
		out.Scope = &k
		named++
	}
	return out, named == 1
}

// query returns the address's parameters of o at below percent.
func (o *saleOf) query(below string) url.Values {
	q := url.Values{}
	for _, id := range o.Fiefs {
		q.Add(sellFiefParam, id)
	}
	if o.Order != "" {
		q.Set(sellOrderParam, o.Order)
	}
	if o.Scope != nil {
		q.Set(killScopeParam, o.Scope.Kind)
		if o.Scope.ID != "" {
			q.Set(killIDParam, o.Scope.ID)
		}
	}
	if below != "" {
		q.Set(sellBelowParam, below)
	}
	return q
}

// sellFiefHref is the page that sells what the fief holds.
func sellFiefHref(id string) string {
	return sellPath + "?" + url.Values{sellFiefParam: {id}}.Encode()
}

// sellKilledHref is the page that sells what the fiefs hold that the kill reached (D-245).
func sellKilledHref(k killOf) string {
	of := saleOf{Scope: &k}
	return sellPath + "?" + of.query("").Encode()
}

// saleRow is a holding that would be sold.
type saleRow struct {
	*viewsv1.SaleHolding

	Fief, Currency string
	// Age says how old its latest price is; empty for one of the latest session.
	Age string
}

// saleFief is a fief with what a sale of it would sell.
type saleFief struct {
	*viewsv1.SaleFief

	Href string
	// State is its state in words, for one whose holdings aren't the owner's to sell.
	StateIs string
	// Over reports that the fief is revoked, and its account has what it held.
	Over bool
	// Unconnected reports that it has units to sell and nothing here can sell them, since its account has
	// no trading connection now. It has no Rows then.
	Unconnected bool
	// Rows are the holdings with units to sell, and OnSale those with units that open sales have.
	Rows   []saleRow
	OnSale []*viewsv1.SaleHolding
}

// soldFief is what the last sale from the page did for a fief.
type soldFief struct {
	ID        string `json:"id"`
	Outcome   int32  `json:"outcome"`
	Orders    int32  `json:"orders"`
	Unpriced  int32  `json:"unpriced"`
	OpenEnded int32  `json:"openEnded"`

	// Account is the name of its account, as the page's card of the fief has it.
	Account string `json:"-"`
}

// Href is the fief's page.
func (f *soldFief) Href() string { return fiefsPath + "/" + url.PathEscape(f.ID) }

// Says says what came of the sale for the fief.
func (f *soldFief) Says() string {
	switch viewsv1.SaleOutcome(f.Outcome) {
	case viewsv1.SaleOutcome_SALE_OUTCOME_SOLD:
		return f.soldWords()
	case viewsv1.SaleOutcome_SALE_OUTCOME_CHANGED:
		return "Nothing was sold. The fief or the price of a holding is no longer as this page showed. Look at it below as it is now, and sell again."
	case viewsv1.SaleOutcome_SALE_OUTCOME_UNAVAILABLE:
		return "Nothing was sold. OpenFief couldn't read all it needs for a sale just now. Try again in a moment."
	case viewsv1.SaleOutcome_SALE_OUTCOME_REFUSED:
		return "Nothing was sold. By now the fief is no longer suspended, or its account has what it held. Look at it below as it is now."
	case viewsv1.SaleOutcome_SALE_OUTCOME_NO_CONNECTION:
		return "Nothing was sold. The fief's account has no trading connection now, so sell at your broker."
	case viewsv1.SaleOutcome_SALE_OUTCOME_FAILED, viewsv1.SaleOutcome_SALE_OUTCOME_UNSPECIFIED:
	}
	return "Nobody can say yet whether it was sold. The fief's page lists the sales that are open."
}

func (f *soldFief) soldWords() string {
	left := ""
	if f.Unpriced > 0 {
		left = " " + countWords(int(f.Unpriced), "holding without a price stays unsold.", "holdings without a price stay unsold.")
	}
	if f.Orders == 0 {
		return "Nothing was sold." + left
	}
	return countWords(int(f.Orders), "sale is", "sales are") + " ordered." + left + f.endWords()
}

// endWords says when the sales end that aren't filled.
func (f *soldFief) endWords() string {
	switch {
	case f.OpenEnded == 0:
		return " What isn't sold when the market closes ends then, and your Inbox tells you."
	case f.OpenEnded >= f.Orders:
		return " OpenFief can't tell when the market closes, so what isn't sold stays open until you cancel it on the fief's page."
	}
	return " " + countWords(int(f.OpenEnded), "of them stays open until you cancel it on the fief's page, since OpenFief can't tell when its market closes.",
		"of them stay open until you cancel them on the fief's page, since OpenFief can't tell when their market closes.") +
		" What isn't sold of the others when the market closes ends then, and your Inbox tells you."
}

// sellData is what sellPath shows.
type sellData struct {
	Crumbs []crumb
	Of     saleOf
	Fiefs  []saleFief
	// Below is the percentage the prices shown are worked out with.
	Below string
	// Here is the page's address with that percentage, and Unsure the one to open when no answer
	// comes to a sale.
	Here, UnsureHref string
	Trading          bool
	NoPasskey        bool
	// Unsure reports that the core gave no answer to the last sale from this page.
	Unsure bool
	// Sold is what the last sale from the page did.
	Sold []soldFief
	// Max is how many holdings one sale takes, 0 for a core that doesn't say.
	Max int
}

// Count is how many holdings there are to sell.
func (d *sellData) Count() int {
	n := 0
	for i := range d.Fiefs {
		n += len(d.Fiefs[i].Rows)
	}
	return n
}

// TooMany reports whether these are more holdings than one sale takes, and Together whether they are
// several fiefs', each of which has a page of its own to sell from.
func (d *sellData) TooMany() bool { return d.Max > 0 && d.Count() > d.Max }

// Together is TooMany's.
func (d *sellData) Together() bool {
	n := 0
	for i := range d.Fiefs {
		if len(d.Fiefs[i].Rows) > 0 {
			n++
		}
	}
	return n > 1
}

// Closing reports whether it can be told of any holding when its market closes.
func (d *sellData) Closing() bool { return len(d.unclosing(true))+len(d.unclosing(false)) < d.Count() }

// Unclosing are the instruments that are sold and of which nobody can tell when their market closes, and
// UnclosingUnpriced those that are sold only once the owner gives them a price.
func (d *sellData) Unclosing() []*viewsv1.Instrument { return d.unclosing(true) }

// UnclosingUnpriced is Unclosing's.
func (d *sellData) UnclosingUnpriced() []*viewsv1.Instrument { return d.unclosing(false) }

// Any reports whether there is anything to sell.
func (d *sellData) Any() bool { return d.Count() > 0 }

// Unpriced reports whether a holding has no latest price.
func (d *sellData) Unpriced() bool {
	for i := range d.Fiefs {
		for _, r := range d.Fiefs[i].Rows {
			if r.GetLatestPrice() == nil {
				return true
			}
		}
	}
	return false
}

// unclosing returns those with a latest price, or those without one.
func (d *sellData) unclosing(priced bool) []*viewsv1.Instrument {
	var out []*viewsv1.Instrument
	for i := range d.Fiefs {
		for _, r := range d.Fiefs[i].Rows {
			if r.GetCloseUnknown() && (r.GetLatestPrice() != nil) == priced {
				out = append(out, r.GetInstrument())
			}
		}
	}
	return out
}

// saleRoutes maps the owner's own sale, every one the owner's alone.
func (s *server) saleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+sellPath, s.withOwner(s.sellPage))
	mux.HandleFunc("POST "+sellPath+"/sign/begin", s.withOwner(s.sellBegin))
	mux.HandleFunc("POST "+sellPath+"/sign/finish", s.withOwner(s.sellFinish))
	mux.HandleFunc("POST "+sellPath+"/cancel", s.withOwner(s.sellCancel))
}

// sellPage shows what a sale of what its address names would sell, and has the owner sell it.
func (s *server) sellPage(w http.ResponseWriter, r *http.Request, sess session) {
	q := r.URL.Query()
	of, named := saleNamed(q)
	if s.sales == nil {
		s.errorPage(w, r, http.StatusNotFound, noSales)
		return
	}
	if !named {
		s.errorPage(w, r, http.StatusNotFound, "This address names no fief to sell from. Open the fief, and sell from there.")
		return
	}
	req := &viewsv1.PreviewSaleRequest{
		Origin: sess.Origin, SessionToken: sess.Token, FiefIds: of.Fiefs, OrderId: of.Order,
		BelowPercent: strings.ReplaceAll(strings.TrimSpace(q.Get(sellBelowParam)), ",", "."),
	}
	if of.Scope != nil {
		req.Scope = of.Scope.scope()
	}
	got, err := s.sales.PreviewSale(r.Context(), connect.NewRequest(req))
	switch connect.CodeOf(err) { //nolint:exhaustive // the others are the core's to log
	case connect.CodeUnimplemented:
		s.errorPage(w, r, http.StatusNotFound, noSales)
		return
	case connect.CodeInvalidArgument:
		s.errorPage(w, r, http.StatusBadRequest, "Nothing was sold. Give a percentage above 0 and below 100, such as 3.")
		return
	}
	if err != nil {
		s.coreFailed(w, r, "PreviewSale", err)
		return
	}
	data := &sellData{
		Crumbs: killCrumbs("Sell"), Of: of, Below: got.Msg.GetBelowPercent(), Trading: got.Msg.GetTrading(), Max: int(got.Msg.GetMaxHoldings()),
		Unsure: q.Has(unsureParam), Sold: s.saleResult(q.Get(sellResultParam), sess), NoPasskey: s.noPasskeyHere(r, sess),
	}
	data.Here = sellPath + "?" + of.query(data.Below).Encode()
	data.UnsureHref = data.Here + "&" + unsureParam
	for _, f := range got.Msg.GetFiefs() {
		data.Fiefs = append(data.Fiefs, saleFiefOf(f))
		for i := range data.Sold {
			if data.Sold[i].ID == f.GetFiefId() {
				data.Sold[i].Account = f.GetAccountName()
			}
		}
	}
	s.show(w, r, http.StatusOK, "sell", page{Title: sellTitle, OfFiefs: true, Session: &sess, Data: data})
}

// saleFiefOf puts a fief of a sale in words.
func saleFiefOf(f *viewsv1.SaleFief) saleFief {
	is, _ := killStateWord(f.GetState())
	out := saleFief{SaleFief: f, Href: fiefsPath + "/" + url.PathEscape(f.GetFiefId()), StateIs: is, Over: !f.GetSellable() && f.GetState() == viewsv1.FiefState_FIEF_STATE_REVOKED}
	for _, h := range f.GetHoldings() {
		if !isZero(h.GetOnSaleQuantity()) {
			out.OnSale = append(out.OnSale, h)
		}
		if isZero(h.GetQuantity()) {
			continue
		}
		row := saleRow{SaleHolding: h, Fief: f.GetFiefId(), Currency: f.GetCurrency()}
		if n := h.GetPriceAgeTradingDays(); n > 0 {
			row.Age = countWords(int(n), "trading day", "trading days") + " old"
		}
		out.Rows = append(out.Rows, row)
	}
	if len(out.Rows) > 0 && !f.GetConnected() && !f.GetByHand() {
		out.Unconnected, out.Rows = true, nil
	}
	return out
}

// sellStart is the JSON a sale's signature starts with: the percentage and the holdings the page
// shows.
type sellStart struct {
	Below    string        `json:"below"`
	Holdings []sellHolding `json:"holdings"`
}

// sellHolding is a holding as the page shows it. Price is the owner's for one without a latest price,
// as they typed it, and empty for one that stays unsold.
type sellHolding struct {
	Fief     string `json:"fief"`
	ISIN     string `json:"isin"`
	Symbol   string `json:"symbol"`
	Units    string `json:"units"`
	Currency string `json:"currency"`
	Quoted   bool   `json:"quoted"`
	Price    string `json:"price"`
}

// signed returns h as the owner signs it.
func (h *sellHolding) signed() *viewsv1.SaleOrderHolding {
	out := &viewsv1.SaleOrderHolding{
		FiefId: h.Fief, Instrument: &viewsv1.Instrument{Isin: h.ISIN, Symbol: h.Symbol}, Quantity: h.Units, Pricing: viewsv1.SalePricing_SALE_PRICING_LEFT,
	}
	switch price := postedAmount(h.Price); {
	case h.Quoted:
		out.Pricing = viewsv1.SalePricing_SALE_PRICING_PERCENT
	case price != "":
		out.Pricing, out.Price = viewsv1.SalePricing_SALE_PRICING_PRICE, &viewsv1.Money{Amount: price, Currency: h.Currency}
	}
	return out
}

// sellBegin asks the core for what the owner's passkey is to sign (BeginSale). Nothing is sold yet.
func (s *server) sellBegin(w http.ResponseWriter, r *http.Request, sess session) {
	var in sellStart
	if !s.readJSON(w, r, &in) {
		return
	}
	if s.sales == nil {
		s.jsonError(w, r, http.StatusBadRequest, "malformed request")
		return
	}
	req := &viewsv1.BeginSaleRequest{Origin: sess.Origin, SessionToken: sess.Token, BelowPercent: in.Below}
	sells := false
	for i := range in.Holdings {
		h := in.Holdings[i].signed()
		sells = sells || h.GetPricing() != viewsv1.SalePricing_SALE_PRICING_LEFT
		req.Holdings = append(req.Holdings, h)
	}
	if !sells {
		s.jsonError(w, r, http.StatusBadRequest, "Nothing here has a price, so nothing would be sold. Give a holding a price first.")
		return
	}
	got, err := s.sales.BeginSale(r.Context(), connect.NewRequest(req))
	if connect.CodeOf(err) == connect.CodeInvalidArgument {
		s.jsonError(w, r, http.StatusBadRequest, "Nothing was sold. Check the prices you gave: each has to be a number above 0, such as 9.50.")
		return
	}
	if err != nil {
		s.saleRefused(w, r, "BeginSale", err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, ceremonyStart{CeremonyID: got.Msg.GetCeremonyId(), Options: got.Msg.GetOptionsJson()})
}

// sellEnd is the JSON it finishes with.
type sellEnd struct {
	CeremonyID string `json:"ceremonyId"`
	Credential string `json:"credential"`
}

// sellFinish hands the passkey's signature to the core, which orders the sale of each fief (Sell), and
// opens the page again with what came of each, and what there still is to sell at the same percentage.
// Without the core's answer nobody can say, and an answer that leads nowhere has the page's script say
// that.
func (s *server) sellFinish(w http.ResponseWriter, r *http.Request, sess session) {
	var in sellEnd
	if !s.readJSON(w, r, &in) {
		return
	}
	if s.sales == nil {
		s.jsonError(w, r, http.StatusBadRequest, "malformed request")
		return
	}
	got, err := s.sales.Sell(r.Context(), connect.NewRequest(&viewsv1.SellRequest{
		Origin: sess.Origin, SessionToken: sess.Token, CeremonyId: in.CeremonyID, CredentialJson: in.Credential,
	}))
	if err != nil && !clearlyRefused(err) {
		s.log.WarnContext(r.Context(), "call to the core failed", "method", "Sell", "code", connect.CodeOf(err).String())
		s.jsonRedirect(w, r, "")
		return
	}
	if err != nil {
		s.saleRefused(w, r, "Sell", err)
		return
	}
	of := saleOf{}
	result := make([]soldFief, 0, len(got.Msg.GetFiefs()))
	for _, f := range got.Msg.GetFiefs() {
		of.Fiefs = append(of.Fiefs, f.GetFiefId())
		result = append(result, soldFief{ID: f.GetFiefId(), Outcome: int32(f.GetOutcome()), Orders: f.GetOrders(), Unpriced: f.GetUnpriced(), OpenEnded: f.GetOpenEnded()})
	}
	q := of.query(got.Msg.GetBelowPercent())
	q.Set(sellResultParam, s.saleProof(result, sess))
	s.jsonRedirect(w, r, sellPath+"?"+q.Encode())
}

// saleProof returns the result for the address of the page that says it, signed for the session:
// nobody may make one up that tells the owner of a sale that never was.
func (s *server) saleProof(result []soldFief, sess session) string {
	data, err := json.Marshal(result)
	if err != nil {
		return "" // it has nothing that fails
	}
	text := base64.RawURLEncoding.EncodeToString(data)
	return text + "." + s.killProofs.of(sess.Token, killOf{Kind: saleResultKind, ID: text}, s.now())
}

// saleResult returns the result that the proof has, nil for none that this UI signed for the session
// lately.
func (s *server) saleResult(proof string, sess session) []soldFief {
	text, signed, _ := strings.Cut(proof, ".")
	if !s.killProofs.good(signed, sess.Token, killOf{Kind: saleResultKind, ID: text}, s.now()) {
		return nil
	}
	data, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		return nil
	}
	var out []soldFief
	if json.Unmarshal(data, &out) != nil {
		return nil
	}
	return out
}

// sellCancel cancels an open sale of the owner's, and opens its fief's page again.
func (s *server) sellCancel(w http.ResponseWriter, r *http.Request, sess session) {
	if s.sales == nil {
		s.errorPage(w, r, http.StatusNotFound, noSales)
		return
	}
	_, err := s.sales.CancelSale(r.Context(), connect.NewRequest(&viewsv1.CancelSaleRequest{
		Origin: sess.Origin, SessionToken: sess.Token, OrderId: r.PostFormValue(sellOrderParam),
	}))
	if words := saleRefusalWords(saleRefusalOf(err)); words != "" {
		s.errorPage(w, r, http.StatusConflict, words)
		return
	}
	if err != nil {
		s.coreFailed(w, r, "CancelSale", err)
		return
	}
	http.Redirect(w, r, fiefsPath+"/"+url.PathEscape(r.PostFormValue(sellFiefParam)), http.StatusSeeOther)
}

// saleRefusalOf returns why the core did nothing; unspecified when err says no reason.
func saleRefusalOf(err error) viewsv1.SaleRefusalReason {
	ce, ok := errors.AsType[*connect.Error](err)
	if !ok {
		return viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_UNSPECIFIED
	}
	for _, d := range ce.Details() {
		msg, valueErr := d.Value()
		if valueErr != nil {
			continue
		}
		if refused, is := msg.(*viewsv1.SaleRefused); is {
			return refused.GetReason()
		}
	}
	return viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_UNSPECIFIED
}

// saleRefusalWords says why nothing was done; empty for a reason this UI doesn't know.
func saleRefusalWords(reason viewsv1.SaleRefusalReason) string {
	return map[viewsv1.SaleRefusalReason]string{
		viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_NO_PASSKEY:         "Nothing was sold. Selling needs a passkey for this address, and you have none here.",
		viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_NOT_SIGNED:         "Nothing was sold. What came back isn't a signature of this sale by a passkey you have now. Try again.",
		viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_CEREMONY_OVER:      "This attempt sold nothing: its passkey prompt was too old, or used already. Try again.",
		viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_TRADING_OFF:        "Nothing was done. Trading is off, so OpenFief can reach no broker.",
		viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_NOT_A_SALE:         "Nothing was cancelled. That order isn't a sale you ordered.",
		viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_CANCEL_UNCONFIRMED: "The broker hasn't confirmed the cancel yet. OpenFief goes on asking. Look at the fief again in a moment.",
		viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_TOO_MANY_HOLDINGS:  "Nothing was sold. These are more holdings than one sale takes. Sell from each fief's own page.",
		viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_PLACED_BY_HAND:     "Nothing was cancelled. You place this order at your broker yourself, so cancel it there.",
		viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_TRANSACTION_HELD:   "Nothing was cancelled. An imported transaction may be this order, and only you can say whether it is. The fief's page lists it.",
		viewsv1.SaleRefusalReason_SALE_REFUSAL_REASON_SALE_MOVED_ON:      "Nothing was cancelled. This sale changed just as you cancelled it. Look at the fief as it is now.",
	}[reason]
}

// saleRefused answers the page's script when no sale was begun or none was made.
func (s *server) saleRefused(w http.ResponseWriter, r *http.Request, method string, err error) {
	if words := saleRefusalWords(saleRefusalOf(err)); words != "" {
		s.jsonError(w, r, http.StatusConflict, words)
		return
	}
	s.jsonFailed(w, r, method, err)
}

// ownSaleRow is a sale the owner ordered that may still be filled.
type ownSaleRow struct {
	fiefOrderRow

	// Fief is the fief it is of, whose page opens after its cancel.
	Fief string
}

// ownSales are the owner's open sales of a fief, and the way to sell what it holds.
type ownSales struct {
	Open []ownSaleRow
	// Sell is the page that sells what the fief holds; empty when the owner can't, or it holds nothing.
	Sell string
}

// ownSalesOf returns what a fief's page says of the owner's own sales of it. manual is whether the core
// serves the orders the owner places by hand, without which an account needs a trading connection.
func (s *server) ownSalesOf(f *viewsv1.Fief, manual bool, open []*viewsv1.FiefOrder) ownSales {
	var out ownSales
	if s.sales == nil {
		return out
	}
	for _, o := range open {
		out.Open = append(out.Open, ownSaleRow{fiefOrderRow: orderRowOf(o), Fief: f.GetId()})
	}
	over := f.GetState() == viewsv1.FiefState_FIEF_STATE_SUSPENDED || f.GetState() == viewsv1.FiefState_FIEF_STATE_REVOKED
	if over && (f.GetConnected() || manual) && len(f.GetHoldings()) > 0 && f.GetHandedOverAt() == nil {
		out.Sell = sellFiefHref(f.GetId())
	}
	return out
}

// itemSale returns the page that sells for what an attention item says, and the words of its link: again
// what the owner's own sale left unsold (D-306), or what a suspended fief holds. Empty for any other.
func itemSale(kind, subject string) (string, string) { //nolint:gocritic // the page and its words, as attentionItemKind has them
	_, name, named := strings.Cut(subject, "/")
	if !named || name == "" {
		return "", ""
	}
	switch kind {
	case "sale-unsold":
		return sellPath + "?" + url.Values{sellOrderParam: {name}}.Encode(), "Sell again at new prices"
	case "fief-suspended":
		return sellFiefHref(name), "Sell what it holds"
	}
	return "", ""
}
