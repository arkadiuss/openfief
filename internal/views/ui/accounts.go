package ui

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"unicode"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// connectorCapability is the capability of a plugin that feeds accounts.
const connectorCapability = "connector"

// accountsTitle is the title of the accounts' page, and the name of its place in the
// navigation.
const accountsTitle = "Accounts"

// accountsData is what the account forms show (D-72): the accounts with
// the connector instances bound to each, the broker accounts the
// instances reported, mapped and unmapped, the sleeves and connector
// instances to pick from, the page the forms return to, and the core's
// reason when it refused one.
type accountsData struct {
	// HasFiefs reports that the page links to the owner\'s fiefs: there is one, or
	// the core could not say.
	HasFiefs  bool
	Owner     bool
	Accounts  []accountEntry
	Sleeves   []*viewsv1.Sleeve
	Instances []string
	// Sources are where a new account's data can come from (D-314), empty when
	// no connector that feeds accounts is installed.
	Sources []accountSource
	// InstancesUnknown says the core can't read its cluster, so the
	// instances offered are only those it has seen.
	InstancesUnknown bool
	Brokers          []*ingestv1.BrokerAccount
	// Wrappers are the tax wrappers an account can have, the pack's
	// default first (D-76), and Terms what each asks of an account: its
	// forms (D-147) and whether it takes earlier payments (D-149), in the
	// reporting currency Currency.
	Wrappers []string
	Terms    wrapperTerms
	Next     string
	Error    string
}

// wrapperTerms is what the tax wrappers ask of an account beyond their key
// (GetSettings' wrapper_terms), with the currency earlier payments are in.
type wrapperTerms struct {
	Terms    []*viewsv1.WrapperTerms
	Currency string
}

// accountEntry is one account with the connector instances bound to it.
type accountEntry struct {
	Account   *viewsv1.Account
	Instances []string
}

// Unmapped returns the broker accounts no account is mapped to: their
// transactions are not booked until the owner picks an account for them.
func (d *accountsData) Unmapped() []*ingestv1.BrokerAccount {
	var out []*ingestv1.BrokerAccount
	for _, b := range d.Brokers {
		if b.GetAccountId() == "" {
			out = append(out, b)
		}
	}
	return out
}

// loadAccounts reads what the account forms show.
func (s *server) loadAccounts(r *http.Request, sess session, next string) (*accountsData, error) {
	ctx := r.Context()
	accounts, err := s.read.ListAccounts(ctx, bearer(&viewsv1.ListAccountsRequest{}, sess))
	if err != nil {
		return nil, fmt.Errorf("ListAccounts: %w", err)
	}
	sleeves, err := s.read.ListSleeves(ctx, bearer(&viewsv1.ListSleevesRequest{}, sess))
	if err != nil {
		return nil, fmt.Errorf("ListSleeves: %w", err)
	}
	bindings, err := s.read.ListConnectorBindings(ctx, bearer(&viewsv1.ListConnectorBindingsRequest{}, sess))
	if err != nil {
		return nil, fmt.Errorf("ListConnectorBindings: %w", err)
	}
	brokers, err := s.brokerAccounts(r, sess)
	if err != nil {
		return nil, err
	}
	data := &accountsData{
		Owner: sess.Owner(), Sleeves: sleeves.Msg.GetSleeves(), Brokers: brokers, Next: next,
		Wrappers: sess.Settings.GetTaxWrappers(),
		Terms:    wrapperTerms{Terms: sess.Settings.GetWrapperTerms(), Currency: sess.Settings.GetReportingCurrency()},
	}
	for _, a := range accounts.Msg.GetAccounts() {
		e := accountEntry{Account: a}
		for _, b := range bindings.Msg.GetBindings() {
			if b.GetAccountId() == a.GetId() {
				e.Instances = append(e.Instances, b.GetConnectorInstance())
			}
		}
		data.Accounts = append(data.Accounts, e)
	}
	s.connectorInstances(r, sess, data, bindings.Msg.GetBindings())
	return data, nil
}

// connectorInstances adds to data the installed connector instances, in name
// order, to bind accounts to, and the sources a new account can have. When the
// core can't read its cluster these are the instances the core has seen, bound
// or reporting broker accounts, and no source.
func (s *server) connectorInstances(r *http.Request, sess session, data *accountsData, bindings []*viewsv1.ConnectorBinding) {
	var out []string
	plugins, err := s.read.ListPlugins(r.Context(), bearer(&viewsv1.ListPluginsRequest{}, sess))
	if err == nil {
		for _, p := range plugins.Msg.GetPlugins() {
			if isConnector(p) {
				out = append(out, p.GetInstance())
			}
		}
		slices.Sort(out)
		data.Instances, data.Sources = out, accountSources(plugins.Msg.GetPlugins())
		return
	}
	for _, b := range bindings {
		out = append(out, b.GetConnectorInstance())
	}
	for _, b := range data.Brokers {
		out = append(out, b.GetConnectorInstance())
	}
	slices.Sort(out)
	data.Instances, data.InstancesUnknown = slices.Compact(out), true
}

// accountsPage shows the accounts, the connector instances bound to each
// and the broker accounts, mapped and unmapped (D-72), with the owner's
// forms to create and change accounts and bind their connectors.
func (s *server) accountsPage(w http.ResponseWriter, r *http.Request, sess session) {
	s.renderAccounts(w, r, sess, http.StatusOK, accountsPath, "")
}

// renderAccounts shows the account forms on the page next names, the
// accounts page or the wizard's step, with message as the core's refusal.
func (s *server) renderAccounts(w http.ResponseWriter, r *http.Request, sess session, status int, next, message string) {
	if strings.HasPrefix(next, "/setup") {
		s.renderSetup(w, r, sess, status, stepAccounts, message)
		return
	}
	if next == inboxPath {
		s.renderInbox(w, r, sess, status, "", "The core refused this: "+message)
		return
	}
	data, err := s.loadAccounts(r, sess, accountsPath)
	if err != nil {
		s.coreFailed(w, r, "ListAccounts", err)
		return
	}
	if emptyForViewer(sess, len(data.Accounts)) {
		s.nothingShared(w, r, sess, accountsTitle)
		return
	}
	data.Error, data.HasFiefs = message, s.hasFiefs(r, sess)
	s.show(w, r, status, "accounts", page{Title: accountsTitle, Session: &sess, Data: data})
}

// accountEntryDone sends the browser back where the form came from, or,
// when the core refused the entry, shows the form's page again with the
// reason.
func (s *server) accountEntryDone(w http.ResponseWriter, r *http.Request, sess session, method string, err error) {
	next := returnTo(r.PostFormValue("next"), accountsPath)
	if err == nil {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	if status, refused := refusalStatus(connect.CodeOf(err)); refused {
		s.renderAccounts(w, r, sess, status, next, connectMessage(err))
		return
	}
	s.coreFailed(w, r, method, err)
}

// brokerPick is a posted broker account choice: the instance that
// reported it and its ID.
type brokerPick struct {
	Instance, ID string
}

// brokerChoice reads a posted broker account choice, "instance/id" as the
// form offers it; an empty choice is neither. An instance name never holds
// a slash, so the first one splits them.
func brokerChoice(v string) brokerPick {
	instance, id, _ := strings.Cut(v, "/")
	return brokerPick{Instance: instance, ID: id}
}

// createAccount hands a new account to the core (CreateAccount): its name,
// institution, sleeve, tax wrapper (D-76), its form for an OKI account
// (D-147), sale fee rule (D-78), its mark of being opened on its seeding
// day (D-168), and the connector instance that feeds it, or a broker
// account that instance reported, picked from a list so the owner never
// types an account number (D-72). The choice of where its data comes from sets
// the instance and the institution, and the owner then goes to the first entry
// that data needs (D-314).
func (s *server) createAccount(w http.ResponseWriter, r *http.Request, sess session) {
	instance := r.PostFormValue("instance")
	broker := ""
	if choice := r.PostFormValue("broker"); choice != "" {
		pick := brokerChoice(choice)
		instance, broker = pick.Instance, pick.ID
	}
	req := &ingestv1.CreateAccountRequest{
		Origin: sess.Origin, SessionToken: sess.Token, Name: strings.TrimSpace(r.PostFormValue("name")),
		Institution: strings.TrimSpace(r.PostFormValue("institution")), Sleeve: r.PostFormValue("sleeve"),
		ConnectorInstance: instance, BrokerAccount: broker,
		TaxWrapper: r.PostFormValue("tax_wrapper"), FeeRule: postedFeeRule(r), AccountForm: r.PostFormValue("account_form"),
		OpenedOnSeedingDay: r.PostFormValue("opened_on_seeding_day") != "",
	}
	chosenSource(r, req)
	got, err := s.accounts.CreateAccount(r.Context(), connect.NewRequest(req))
	if err == nil && r.PostFormValue("source") != "" {
		next := returnTo(r.PostFormValue("next"), accountsPath)
		http.Redirect(w, r, afterCreating(got.Msg.GetAccount(), req.GetConnectorInstance(), next), http.StatusSeeOther)
		return
	}
	s.accountEntryDone(w, r, sess, "CreateAccount", err)
}

// updateAccount hands an account's new name, sleeve, tax wrapper, sale
// fee rule or payout setting (D-135), with the day a payout change takes
// effect from (D-162), its mark of being opened on its seeding day
// (D-168), and its form when it has none yet (D-147) or earlier payments
// (D-149) to the core (UpdateAccount).
func (s *server) updateAccount(w http.ResponseWriter, r *http.Request, sess session) {
	_, err := s.accounts.UpdateAccount(r.Context(), connect.NewRequest(&ingestv1.UpdateAccountRequest{
		Origin: sess.Origin, SessionToken: sess.Token, AccountId: r.PathValue("id"),
		Name: strings.TrimSpace(r.PostFormValue("name")), Sleeve: r.PostFormValue("sleeve"),
		TaxWrapper: r.PostFormValue("tax_wrapper"), FeeRule: postedFeeRule(r), BondPayout: postedPayout(r),
		BondPayoutFrom:     strings.TrimSpace(r.PostFormValue("bond_payout_from")),
		OpenedOnSeedingDay: postedOpened(r),
		AccountForm:        r.PostFormValue("account_form"), EarlierPayments: postedAmount(r.PostFormValue("earlier_payments")),
	}))
	s.accountEntryDone(w, r, sess, "UpdateAccount", err)
}

// postedOpened reads an account form's mark of being opened on its seeding
// day (D-168): nil when the form didn't show the checkbox, which keeps the
// account's mark, and otherwise whether it is checked, since an unchecked
// box sends nothing.
func postedOpened(r *http.Request) *bool {
	if r.PostFormValue("opened_on_seeding_day_shown") == "" {
		return nil
	}
	opened := r.PostFormValue("opened_on_seeding_day") != ""
	return &opened
}

// bindAccount binds a connector instance to an account, or maps a broker
// account an instance reported to it (BindAccount), as `core connector
// bind` does.
func (s *server) bindAccount(w http.ResponseWriter, r *http.Request, sess session) {
	instance, broker := r.PostFormValue("instance"), ""
	if choice := r.PostFormValue("broker"); choice != "" {
		pick := brokerChoice(choice)
		instance, broker = pick.Instance, pick.ID
	}
	_, err := s.accounts.BindAccount(r.Context(), connect.NewRequest(&ingestv1.BindAccountRequest{
		Origin: sess.Origin, SessionToken: sess.Token, AccountId: r.PostFormValue("account"),
		ConnectorInstance: instance, BrokerAccount: broker,
	}))
	s.accountEntryDone(w, r, sess, "BindAccount", err)
}

// brokerAccounts returns the broker accounts the connectors reported, from
// the owner's AccountService (D-121): a session that isn't the owner's sees
// none, as the read API serves none.
func (s *server) brokerAccounts(r *http.Request, sess session) ([]*ingestv1.BrokerAccount, error) {
	if !sess.Owner() {
		return nil, nil
	}
	resp, err := s.accounts.ListBrokerAccounts(r.Context(), connect.NewRequest(&ingestv1.ListBrokerAccountsRequest{
		Origin: sess.Origin, SessionToken: sess.Token,
	}))
	if err != nil {
		return nil, fmt.Errorf("ListBrokerAccounts: %w", err)
	}
	return resp.Msg.GetBrokerAccounts(), nil
}

// deleteAccount asks the core to delete an account (DeleteAccount); it
// refuses one that holds transactions (D-120), and the page shows why.
func (s *server) deleteAccount(w http.ResponseWriter, r *http.Request, sess session) {
	_, err := s.accounts.DeleteAccount(r.Context(), connect.NewRequest(&ingestv1.DeleteAccountRequest{
		Origin: sess.Origin, SessionToken: sess.Token, AccountId: r.PathValue("id"),
	}))
	s.accountEntryDone(w, r, sess, "DeleteAccount", err)
}

// remapBrokerAccount maps a broker account to another account, or leaves it
// unmapped when none is picked (RemapBrokerAccount); the core refuses while
// its account holds transactions from it (D-120).
func (s *server) remapBrokerAccount(w http.ResponseWriter, r *http.Request, sess session) {
	pick := brokerChoice(r.PostFormValue("broker"))
	_, err := s.accounts.RemapBrokerAccount(r.Context(), connect.NewRequest(&ingestv1.RemapBrokerAccountRequest{
		Origin: sess.Origin, SessionToken: sess.Token, ConnectorInstance: pick.Instance, BrokerAccount: pick.ID,
		AccountId: r.PostFormValue("account"),
	}))
	s.accountEntryDone(w, r, sess, "RemapBrokerAccount", err)
}

// sleeveChoice is what an account form's sleeve select shows: its ID, the
// sleeves and the one chosen.
type sleeveChoice struct {
	ID      string
	Sleeves []*viewsv1.Sleeve
	Current string
}

// sleeveSelect returns the sleeve select with id over sleeves, current
// chosen.
func sleeveSelect(id string, sleeves []*viewsv1.Sleeve, current string) sleeveChoice {
	return sleeveChoice{ID: id, Sleeves: sleeves, Current: current}
}

// fromPercent turns a percentage the owner typed, such as "0,29" or
// "0.29", into the decimal fraction the core takes, "0.0029". Text that
// isn't a decimal goes to the core as typed, which refuses it with its
// reason.
func fromPercent(typed string) string {
	typed = strings.ReplaceAll(strings.TrimSpace(typed), ",", ".")
	d, err := kernel.ParseDecimal(typed)
	if err != nil {
		return typed
	}
	return d.Mul(kernel.NewDecimal(1, -2)).String()
}

// toPercent writes a decimal fraction as the percentage a form field
// shows, without the sign: "0.0029" is "0.29"; empty for zero or none.
func toPercent(fraction string) string {
	if isZero(fraction) {
		return ""
	}
	return strings.TrimSuffix(percent(fraction), "%")
}

// postedFeeRule reads the fee rule fields of an account form (D-78): the
// sale rate and conversion rate in percent, and the minimum with its
// currency. All empty is nil: no rule on a new account, the account's own
// on a change.
func postedFeeRule(r *http.Request) *ingestv1.FeeRule {
	rate, conversion := r.PostFormValue("fee_rate"), r.PostFormValue("fee_conversion")
	minimum := strings.ReplaceAll(strings.TrimSpace(r.PostFormValue("fee_minimum")), ",", ".")
	currency := strings.ToUpper(strings.TrimSpace(r.PostFormValue("fee_minimum_currency")))
	if strings.TrimSpace(rate) == "" && strings.TrimSpace(conversion) == "" && minimum == "" {
		return nil
	}
	rule := &ingestv1.FeeRule{Rate: cmp.Or(fromPercent(rate), "0"), ConversionRate: cmp.Or(fromPercent(conversion), "0")}
	if minimum != "" && !isZero(minimum) {
		rule.Minimum, rule.MinimumCurrency = minimum, currency
	}
	return rule
}

// postedAmount reads an amount the owner typed, such as "30 000,00": its
// spaces dropped and a decimal comma read as a point. Text that isn't a
// decimal goes to the core as typed, which refuses it with its reason.
func postedAmount(typed string) string {
	typed = strings.Join(strings.FieldsFunc(typed, unicode.IsSpace), "")
	return strings.ReplaceAll(typed, ",", ".")
}

// postedPayout reads an account form's payout setting (D-135): "cash" or
// "paid-out"; anything else, such as a form without the field, keeps the
// account's.
func postedPayout(r *http.Request) ingestv1.BondPayout {
	switch r.PostFormValue("bond_payout") {
	case "cash":
		return ingestv1.BondPayout_BOND_PAYOUT_CASH
	case "paid-out":
		return ingestv1.BondPayout_BOND_PAYOUT_PAID_OUT
	}
	return ingestv1.BondPayout_BOND_PAYOUT_UNSPECIFIED
}

// termsForm is what an account form's tax wrapper and fee rule fields
// show: their ID prefix, the wrappers to pick from, and the account's own
// terms, or none for a new account, with a hand-entered bond account's
// payout setting.
type termsForm struct {
	Prefix     string
	Wrappers   []string
	Wrapper    string
	Rate       string
	Minimum    string
	Currency   string
	Conversion string
	// Bond says the account is a hand-entered bond account, which has a
	// payout setting (D-135); PaidOut says its payouts are paid out.
	Bond    bool
	PaidOut bool
	// OpenedOnSeedingDay says the owner marked the account as opened on
	// its seeding day (D-168).
	OpenedOnSeedingDay bool
	// Forms are the forms to pick from while the account has none, such as
	// OKI's (D-147); Form is the account's, set once.
	Forms []string
	Form  string
	// EarlierPayments says the account's wrapper takes earlier payments
	// (D-149); Paid is what the owner entered, in PaidCurrency.
	EarlierPayments bool
	Paid            string
	PaidCurrency    string
}

// termsFields returns the tax wrapper and fee rule fields with IDs under
// prefix over wrappers, filled with acc's terms; nil acc is a new account.
// The form fields come from terms: a choice of form while acc has none
// (D-147), and its earlier payments when its wrapper takes them (D-149).
func termsFields(prefix string, wrappers []string, acc *viewsv1.Account, terms wrapperTerms) termsForm {
	f := termsForm{
		Prefix: prefix, Wrappers: wrappers, Wrapper: acc.GetTaxWrapper(),
		Bond: acc.GetInstitution() == bondInstitution, PaidOut: acc.GetBondPayout() == viewsv1.BondPayout_BOND_PAYOUT_PAID_OUT,
		OpenedOnSeedingDay: acc.GetOpenedOnSeedingDay(),
		Form:               acc.GetAccountForm(), PaidCurrency: terms.Currency,
	}
	for _, t := range terms.Terms {
		if f.Form == "" {
			f.Forms = append(f.Forms, t.GetAccountForms()...)
		}
		if acc != nil && t.GetTaxWrapper() == acc.GetTaxWrapper() && t.GetEarlierPayments() {
			f.EarlierPayments, f.Paid = true, acc.GetEarlierPayments().GetAmount()
		}
	}
	fillFees(&f, acc.GetFeeRule())
	return f
}

// fillFees fills f in with the account's fee rule, nil for one that was never set. One that charges
// nothing shows a rate of 0, which keeps it apart from that (D-291).
func fillFees(f *termsForm, rule *viewsv1.FeeRule) {
	f.Rate, f.Conversion = toPercent(rule.GetRate()), toPercent(rule.GetConversionRate())
	if !isZero(rule.GetMinimum().GetAmount()) {
		f.Minimum, f.Currency = rule.GetMinimum().GetAmount(), rule.GetMinimum().GetCurrency()
	}
	if rule != nil && f.Rate == "" && f.Minimum == "" && f.Conversion == "" {
		f.Rate = "0"
	}
}
