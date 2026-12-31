package ui

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/kernel"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// The labels of the fields that a wrong value is named by.
const (
	leaseLabel    = "Lease"
	ceilingLabel  = "Ceiling, for compound"
	listedLabel   = "Instruments it may buy"
	largestLabel  = "Largest purchase"
	bandLabel     = "Limit price"
	turnoverLabel = "Least turnover of an instrument"
)

// laterDay is said of a last day of the rules that isn't after today.
const laterDay = "The rules end: pick a later day."

// ruleDay is the window of the rate limit that the forms set.
const ruleDay = 24 * time.Hour

// fiefForm is a form about a fief as the owner typed it, which the page shows again when a field is
// wrong.
type fiefForm struct {
	ID, Thesis, Agent, Sleeve, Account, Lease         string
	Mode, Gains, Ceiling, Drawdown                    string
	Instruments, Largest, Band, Rate, Turnover, Until string
	MayBuy, MaySell, Restore                          bool

	// SeenRules is the version of the rules the page showed, and the others the settings it showed,
	// as the core writes them: what the owner decided on.
	SeenRules, SeenGains, SeenCeiling, SeenDrawdown string
}

// newFiefForm is the form of a new fief as it opens: the values the author chose, and nothing where
// only the owner can say. drawdown is the limit the core suggests.
func newFiefForm(drawdown string) fiefForm {
	return fiefForm{Mode: modeEach, Gains: gainsSweep, Drawdown: typedAs(drawdown), Band: "5", Rate: "10", MayBuy: true, MaySell: true}
}

// postedFiefForm reads a posted form, nil for one that is malformed.
func postedFiefForm(r *http.Request) *fiefForm {
	if r.ParseForm() != nil {
		return nil
	}
	f := r.PostForm
	return &fiefForm{
		ID: f.Get("id"), Thesis: f.Get("thesis"), Agent: f.Get("agent"), Sleeve: f.Get("sleeve"), Account: f.Get("account"), Lease: f.Get("lease"),
		Mode: f.Get("mode"), Gains: f.Get("gains"), Ceiling: f.Get("ceiling"), Drawdown: f.Get("drawdown"),
		Instruments: f.Get("instruments"), Largest: f.Get("largest"), Band: f.Get("band"), Rate: f.Get("rate"), Turnover: f.Get("turnover"), Until: f.Get("until"),
		MayBuy: f.Has("buy"), MaySell: f.Has("sell"), Restore: f.Has("restore"),
		SeenRules: f.Get("seen"), SeenGains: f.Get("seen-gains"), SeenCeiling: f.Get("seen-ceiling"), SeenDrawdown: f.Get("seen-drawdown"),
	}
}

// seesNow has the form say that the owner saw the fief as it is now.
func (f *fiefForm) seesNow(fief *viewsv1.Fief) {
	f.SeenRules, f.SeenGains = strconv.Itoa(int(fief.GetRulesVersion())), f.Gains
	f.SeenCeiling, f.SeenDrawdown = fief.GetCeiling().GetAmount(), fief.GetDrawdownLimitPercentOfPeak()
}

// seen are the settings the page showed, for a fief whose lease is in currency.
func (f *fiefForm) seen(currency string) *viewsv1.FiefSettings {
	out := &viewsv1.FiefSettings{Gains: gainsOf(f.SeenGains), DrawdownLimitPercent: f.SeenDrawdown}
	if f.SeenCeiling != "" {
		out.Ceiling = &viewsv1.Money{Amount: f.SeenCeiling, Currency: currency}
	}
	return out
}

func gainsOf(key string) viewsv1.FiefGains {
	switch key {
	case gainsSweep:
		return viewsv1.FiefGains_FIEF_GAINS_SWEEP
	case gainsCompound:
		return viewsv1.FiefGains_FIEF_GAINS_COMPOUND
	}
	return viewsv1.FiefGains_FIEF_GAINS_UNSPECIFIED
}

// withTermsOf fills in what the fief has already.
func (f *fiefForm) withTermsOf(fief *viewsv1.Fief) {
	if key := modeKey(fief.GetMode()); key != "" {
		f.Mode = key
	}
	f.withSettingsOf(fief)
	f.withRules(fief.GetRules())
}

// withSettingsOf fills in the fief's gains setting, ceiling and drawdown limit.
func (f *fiefForm) withSettingsOf(fief *viewsv1.Fief) {
	switch fief.GetGains() {
	case viewsv1.FiefGains_FIEF_GAINS_COMPOUND:
		f.Gains = gainsCompound
	case viewsv1.FiefGains_FIEF_GAINS_SWEEP:
		f.Gains = gainsSweep
	case viewsv1.FiefGains_FIEF_GAINS_UNSPECIFIED:
	}
	if c := fief.GetCeiling(); c != nil {
		f.Ceiling = typedAs(c.GetAmount())
	}
	if limit := fief.GetDrawdownLimitPercentOfPeak(); limit != "" {
		f.Drawdown = typedAs(limit)
	}
}

// withRules fills in the rules the fief has; without any it leaves the form as it is.
func (f *fiefForm) withRules(rules *viewsv1.FiefRules) {
	if rules == nil {
		return
	}
	lines := make([]string, 0, len(rules.GetInstruments()))
	for _, in := range rules.GetInstruments() {
		lines = append(lines, in.GetIsin()+" "+in.GetSymbol())
	}
	f.Instruments, f.MayBuy, f.MaySell = strings.Join(lines, "\n"), rules.GetMayBuy(), rules.GetMaySell()
	f.Largest, f.Band, f.Turnover = typedAs(rules.GetLargestBuy().GetAmount()), typedAs(rules.GetBandPercent()), typedAs(rules.GetMinTurnover().GetAmount())
	f.Rate, f.Until = strconv.Itoa(int(rules.GetMaxOrders())), dayOf(rules.GetExpiresAt())
}

// dayOf is the day of a time as a browser takes it; empty without one.
func dayOf(t *timestamppb.Timestamp) string {
	if t == nil {
		return ""
	}
	return t.AsTime().UTC().Format(dayFormat)
}

// typedAs writes a decimal of the core's so that typedNumber reads the same back: one with three
// digits after the point could else be read as a thousand.
func typedAs(decimal string) string {
	if _, sure := typedNumber(decimal); sure {
		return decimal
	}
	return decimal + "0"
}

// typedNumber reads a number the owner typed, such as "20 000,00", as the decimal the core takes, and
// reports whether it can only mean that: "1.000" may be one or a thousand. A text that is no number is
// returned as nothing.
func typedNumber(typed string) (decimal string, sure bool) { //nolint:nonamedreturns // they say which is which
	typed = strings.Join(strings.FieldsFunc(typed, unicode.IsSpace), "")
	whole, rest, cut := strings.Cut(strings.ReplaceAll(typed, ",", "."), ".")
	if whole == "" || strings.ContainsFunc(whole+rest, func(r rune) bool { return r < '0' || r > '9' }) || cut && rest == "" {
		return "", true
	}
	if !cut {
		return whole, true
	}
	const group = 3
	return whole + "." + rest, len(rest) != group || len(whole) > group || whole[0] == '0'
}

// fiefFields reads the fields of a form and gathers what is wrong with all of them, so the owner
// mends them at once.
type fiefFields struct {
	form *fiefForm
	// currency is the lease's.
	currency string
	today    kernel.Date
	wrong    []string
}

func (f *fiefFields) say(label, what string) { f.wrong = append(f.wrong, label+": "+what) }

// number reads what is typed under label as a decimal, which is what: "an amount". It returns nothing
// for one that is wrong.
func (f *fiefFields) number(label, typed, what, like string) (kernel.Decimal, bool) {
	if strings.TrimSpace(typed) == "" {
		f.say(label, "type "+what+".")
		return kernel.Decimal{}, false
	}
	text, sure := typedNumber(typed)
	d, err := kernel.ParseDecimal(text)
	switch {
	case !sure:
		f.say(label, "“"+typed+"” can be read in two ways. Write it like "+like+".")
	case text == "" || err != nil:
		f.say(label, "“"+typed+"” isn't "+what+". Write it like "+like+".")
	default:
		return d, true
	}
	return kernel.Decimal{}, false
}

// amount reads an amount above 0 in the lease's currency, nil for one that is wrong.
func (f *fiefFields) amount(label, typed string) *viewsv1.Money {
	d, ok := f.number(label, typed, "an amount", "1000,50")
	if !ok {
		return nil
	}
	if d.Sign() <= 0 {
		f.say(label, "it has to be more than 0.")
		return nil
	}
	return &viewsv1.Money{Amount: d.String(), Currency: f.currency}
}

// percent reads a percentage above 0 that in allows; range says which.
func (f *fiefFields) percent(label, typed string, in func(kernel.Decimal) bool, allowed string) string {
	d, ok := f.number(label, typed, "a percentage", "7,5")
	if !ok {
		return ""
	}
	if d.Sign() <= 0 || !in(d) {
		f.say(label, "it has to be "+allowed+".")
		return ""
	}
	return d.String()
}

// hundredPercent is all of something.
func hundredPercent() kernel.Decimal { return kernel.NewDecimal(100, 0) } //nolint:mnd // percent

// drawdown reads the drawdown limit (D-246).
func (f *fiefFields) drawdown() string {
	return f.percent(limitLabel, f.form.Drawdown, func(d kernel.Decimal) bool { return d.Cmp(hundredPercent()) <= 0 }, "above 0 and at most 100")
}

// mode reads what the agent may do on its own, of the modes offered.
func (f *fiefFields) mode(o modeOffer) viewsv1.FiefMode {
	mode := modeOf(f.form.Mode)
	switch {
	case mode == viewsv1.FiefMode_FIEF_MODE_UNSPECIFIED:
		f.wrong = append(f.wrong, "Choose what the agent may do on its own.")
	case !o.has(mode) && (o.Manual || !o.Connected):
		f.wrong = append(f.wrong, accountModeWords(o.Manual))
	case !o.has(mode):
		f.wrong = append(f.wrong, "Choose what the agent may do on its own.")
	}
	return mode
}

// settings reads the gains setting, the ceiling and the drawdown limit of a fief with this lease. A
// ceiling typed beside sweep counts for nothing.
func (f *fiefFields) settings(lease *viewsv1.Money) *viewsv1.FiefSettings {
	out := &viewsv1.FiefSettings{}
	switch f.form.Gains {
	case gainsSweep:
		out.Gains = viewsv1.FiefGains_FIEF_GAINS_SWEEP
	case gainsCompound:
		out.Gains, out.Ceiling = viewsv1.FiefGains_FIEF_GAINS_COMPOUND, f.amount(ceilingLabel, f.form.Ceiling)
		if out.GetCeiling() != nil && lease != nil && under(out.GetCeiling().GetAmount(), lease.GetAmount()) {
			f.say(ceilingLabel, "it has to be at least the lease.")
		}
	default:
		f.wrong = append(f.wrong, "Choose what becomes of gains.")
	}
	out.DrawdownLimitPercent = f.drawdown()
	return out
}

// rules reads the rules for the agent's orders. was are the ones the fief has, nil for none: what the
// form doesn't show of them stays.
func (f *fiefFields) rules(was *viewsv1.FiefRules) *viewsv1.FiefRules {
	out := &viewsv1.FiefRules{
		Instruments: f.instruments(), MayBuy: f.form.MayBuy, MaySell: f.form.MaySell,
		LargestBuy:  f.amount(largestLabel, f.form.Largest),
		BandPercent: f.percent(bandLabel, f.form.Band, func(d kernel.Decimal) bool { return d.Cmp(hundredPercent()) < 0 }, "above 0 and below 100"),
		Window:      durationpb.New(ruleWindow(was)), MinTurnover: f.turnover(),
	}
	out.MaxOrders = f.rate(ruleWindow(was))
	out.ExpiresAt = f.until(was)
	if !out.GetMayBuy() && !out.GetMaySell() {
		f.wrong = append(f.wrong, "Let it buy, sell or both.")
	}
	return out
}

// turnover reads the least turnover, which 0 switches off.
func (f *fiefFields) turnover() *viewsv1.Money {
	d, ok := f.number(turnoverLabel, f.form.Turnover, "an amount", "1000,50")
	if !ok {
		return nil
	}
	return &viewsv1.Money{Amount: d.String(), Currency: f.currency}
}

// rate reads how many orders the agent may send within the window.
func (f *fiefFields) rate(window time.Duration) int32 {
	n, err := strconv.ParseInt(strings.Join(strings.FieldsFunc(f.form.Rate, unicode.IsSpace), ""), 10, 32)
	if err != nil || n < 1 {
		f.say(rateLabel(window), "type a whole number, at least 1.")
		return 0
	}
	return int32(n)
}

// until reads the day the rules end, which is as that day begins in UTC. The day they have already
// keeps its time.
func (f *fiefFields) until(was *viewsv1.FiefRules) *timestamppb.Timestamp {
	if had := was.GetExpiresAt(); had != nil && f.form.Until == dayOf(had) {
		return had
	}
	day, err := time.Parse(dayFormat, strings.TrimSpace(f.form.Until))
	if err != nil {
		f.wrong = append(f.wrong, "The rules end: choose a day.")
		return nil
	}
	if f.form.Until <= f.today.String() {
		f.wrong = append(f.wrong, laterDay)
	}
	return timestamppb.New(day)
}

// instruments reads the instruments the agent may buy, one to a line.
func (f *fiefFields) instruments() []*viewsv1.Instrument {
	var out []*viewsv1.Instrument
	seen := map[string]bool{}
	n := 0
	for line := range strings.Lines(strings.ReplaceAll(f.form.Instruments, "\r\n", "\n")) {
		n++
		if strings.TrimSpace(line) == "" {
			continue
		}
		isin, symbol, _ := strings.Cut(strings.TrimSpace(line), " ")
		isin, symbol = strings.ToUpper(isin), strings.TrimSpace(symbol)
		at := listedLabel + ", line " + strconv.Itoa(n)
		switch {
		case !isISIN(isin):
			f.say(at, "“"+isin+"” isn't an ISIN. Write the ISIN, then the symbol.")
		case symbol == "":
			f.say(at, "the symbol is missing. Write the ISIN, then the symbol.")
		case seen[isin+" "+symbol]:
			f.say(at, "it is there already.")
		}
		seen[isin+" "+symbol] = true
		out = append(out, &viewsv1.Instrument{Isin: isin, Symbol: symbol})
	}
	if len(out) == 0 {
		f.say(listedLabel, "name at least one.")
	}
	return out
}

// isISIN reports whether text is an ISIN with its check digit: every second digit of its digits, from
// the last but one, counts double in the sum.
func isISIN(text string) bool {
	const base = 10
	digits := isinDigits(text)
	sum := 0
	for i, d := range slices.Backward(digits) {
		if (len(digits)-1-i)%2 == 1 {
			d *= 2
		}
		sum += d/base + d%base
	}
	return len(digits) > 0 && sum%base == 0
}

// isinDigits returns the digits an ISIN is summed over, its letters counting as 10 to 35: none unless
// text is two letters, nine letters or digits and a digit.
func isinDigits(text string) []int {
	const length, country, base, letters = 12, 2, 10, 'A' - 10
	if len(text) != length || text[length-1] > '9' {
		return nil
	}
	digits := make([]int, 0, length+length)
	for i, r := range text {
		switch {
		case r >= '0' && r <= '9' && i >= country:
			digits = append(digits, int(r-'0'))
		case r >= 'A' && r <= 'Z':
			digits = append(digits, int(r-letters)/base, int(r-letters)%base)
		default:
			return nil
		}
	}
	return digits
}

// ruleWindow is the window the rate limit counts over: the fief's own, or a day.
func ruleWindow(was *viewsv1.FiefRules) time.Duration {
	if w := was.GetWindow().AsDuration(); w > 0 {
		return w
	}
	return ruleDay
}

// rateLabel is the label of the rate limit.
func rateLabel(window time.Duration) string {
	if window == ruleDay {
		return "Orders a day"
	}
	return "Orders in " + windowWords(window)
}

// The modes and gains settings as the forms have them.
const (
	modeDraft     = "draft-only"
	modeManual    = "manual"
	modeEach      = "approve-each"
	modeAuto      = "autotrade"
	gainsSweep    = "sweep"
	gainsCompound = "compound"
)

// fiefOption is a choice of a form with what it means.
type fiefOption struct {
	Key, Label, Says string
	On               bool
	mode             viewsv1.FiefMode
}

// allModes are the modes from what an agent does least in to what it does most in.
func allModes() []fiefOption {
	return []fiefOption{
		{Key: modeDraft, Label: "Draft-only", Says: "The agent writes up what it would do. Nothing is placed.", mode: viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY},
		{Key: modeManual, Label: "Manual", Says: "You place each order by hand at the institution.", mode: viewsv1.FiefMode_FIEF_MODE_MANUAL},
		{Key: modeEach, Label: "Approve-each", Says: "Every order waits for your approval.", mode: viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH},
		{Key: modeAuto, Label: "Autotrade", Says: "Orders within the lease and the rules go straight to the broker, without asking you.", mode: viewsv1.FiefMode_FIEF_MODE_AUTOTRADE},
	}
}

// modeOffer is what decides which modes a form offers.
type modeOffer struct {
	// Connected is whether an account of the form has a trading connection, and ByHand whether the
	// owner may place the orders in one that has none.
	Connected, ByHand bool
	// Manual is whether the core serves manual mode (GetFiefChoicesResponse.serves_manual).
	Manual bool
}

// offerFor is what decides the modes in one account.
func offerFor(connected, manual bool) modeOffer {
	return modeOffer{Connected: connected, ByHand: manual && !connected, Manual: manual}
}

// has reports whether a fief can have the mode m. With a trading connection the owner places no order
// by hand, and without one the agent places none (D-291).
func (o modeOffer) has(m viewsv1.FiefMode) bool {
	switch m {
	case viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY:
		return true
	case viewsv1.FiefMode_FIEF_MODE_MANUAL:
		return o.ByHand
	case viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH, viewsv1.FiefMode_FIEF_MODE_AUTOTRADE:
		return o.Connected
	case viewsv1.FiefMode_FIEF_MODE_UNSPECIFIED:
	}
	return false
}

// modeOptions are the modes a form offers, with chosen on, or the only one there is.
func modeOptions(chosen string, o modeOffer) []fiefOption {
	out := slices.DeleteFunc(allModes(), func(m fiefOption) bool { return !o.has(m.mode) })
	if len(out) == 1 {
		chosen = out[0].Key
	}
	for i := range out {
		out[i].On = out[i].Key == chosen
	}
	return out
}

// upTo returns the modes in which an agent does no more on its own than in the mode m.
func upTo(m viewsv1.FiefMode, all []fiefOption) []fiefOption {
	for i := range all {
		if all[i].mode == m {
			return all[:i+1]
		}
	}
	return all[:1]
}

func modeOf(key string) viewsv1.FiefMode {
	for _, o := range allModes() {
		if o.Key == key {
			return o.mode
		}
	}
	return viewsv1.FiefMode_FIEF_MODE_UNSPECIFIED
}

func modeKey(m viewsv1.FiefMode) string {
	for _, o := range allModes() {
		if o.mode == m {
			return o.Key
		}
	}
	return ""
}

// gainsOptions are the gains settings a form offers.
func gainsOptions(chosen string) []fiefOption {
	return []fiefOption{
		{Key: gainsSweep, Label: "Sweep", Says: "Gains go back to the sleeve. The lease stays as it is.", On: chosen == gainsSweep},
		{Key: gainsCompound, Label: "Compound", Says: "Gains raise the lease, up to a ceiling you set.", On: chosen == gainsCompound},
	}
}

// fiefTermsForm is the part that the form of a new fief and those that change one share.
type fiefTermsForm struct {
	fiefForm

	// Currency is the lease's, empty while the account decides it.
	Currency      string
	Modes, Growth []fiefOption
	// RateLabel and RateOver say over how long the orders are counted.
	RateLabel, RateOver string
}

// termsFormOf returns the shared part for the form.
func termsFormOf(form *fiefForm, currency string, modes []fiefOption, was *viewsv1.FiefRules) fiefTermsForm {
	over := windowWords(ruleWindow(was))
	return fiefTermsForm{fiefForm: *form, Currency: currency, Modes: modes, Growth: gainsOptions(form.Gains), RateLabel: rateLabel(ruleWindow(was)), RateOver: over}
}

// typedOne is a field of a form with what is typed in it and the unit beside it.
type typedOne struct{ Name, Value, Unit string }

func typedField(name, value, unit string) typedOne { return typedOne{name, value, unit} }

// pickOne is a radio button.
type pickOne struct {
	Name string
	Of   fiefOption
}

func pickOf(name string, of fiefOption) pickOne { return pickOne{name, of} }

// formErrors are what is wrong with a form, under what that means.
type formErrors struct {
	Head   string
	Errors []string
}

func formErrorsOf(head string, errs []string) formErrors { return formErrors{head, errs} }
