package ui

import (
	"strconv"

	"github.com/arkadiuss/openfief/internal/views/app/answer"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// newerCore is what a word this UI doesn't know says: the core is newer.
const newerCore = "The core is newer than this UI, which doesn't know this. Update the UI plugin to see it."

// strangeWord is the word for a value of the contract this UI doesn't know.
func strangeWord() fiefWord { return fiefWord{Label: unknownWord, Says: newerCore} }

// wordFor returns the word words has for key, or that it isn't known.
func wordFor[K comparable](words map[K]fiefWord, key K) fiefWord {
	if w, ok := words[key]; ok {
		return w
	}
	return strangeWord()
}

// stateWord says where a fief is in its life (D-239).
func stateWord(s viewsv1.FiefState) fiefWord {
	return wordFor(map[viewsv1.FiefState]fiefWord{
		viewsv1.FiefState_FIEF_STATE_PROPOSED:  {Label: "Proposed", Tone: answer.ToneWarn, Says: "It has no lease and no authority until you approve it."},
		viewsv1.FiefState_FIEF_STATE_APPROVED:  {Label: "Approved", Says: "You approved it, and it isn't open yet."},
		viewsv1.FiefState_FIEF_STATE_ACTIVE:    {Label: "Active", Tone: answer.ToneOK, Says: "Its agent can ask to trade, within the lease and the rules."},
		viewsv1.FiefState_FIEF_STATE_SUSPENDED: {Label: "Suspended", Tone: answer.ToneDanger, Says: "What its agent asks to trade is refused. The holdings stay, and it goes on only when you approve it again."},
		viewsv1.FiefState_FIEF_STATE_REVOKED:   {Label: "Revoked", Says: "You took its authority back for good."},
		viewsv1.FiefState_FIEF_STATE_CLOSED:    {Label: "Closed", Says: "It is over."},
	}, s)
}

// modeWord says how an agent's order comes to be placed (D-235); empty before the
// owner sets a mode.
func modeWord(m viewsv1.FiefMode) fiefWord {
	if m == viewsv1.FiefMode_FIEF_MODE_UNSPECIFIED {
		return fiefWord{}
	}
	return wordFor(map[viewsv1.FiefMode]fiefWord{
		viewsv1.FiefMode_FIEF_MODE_DRAFT_ONLY:   {Label: "Draft-only", Says: "The agent writes up what it would do. Nothing is placed."},
		viewsv1.FiefMode_FIEF_MODE_MANUAL:       {Label: "Manual", Says: "You place each order by hand at the institution."},
		viewsv1.FiefMode_FIEF_MODE_APPROVE_EACH: {Label: "Approve-each", Says: "Every order waits for your approval."},
		viewsv1.FiefMode_FIEF_MODE_AUTOTRADE:    {Label: "Autotrade", Says: "Orders within the lease and the rules go straight to the broker."},
	}, m)
}

// gainsWord says what becomes of a fief's gains (D-237); empty before the owner sets
// it.
func gainsWord(g viewsv1.FiefGains) fiefWord {
	if g == viewsv1.FiefGains_FIEF_GAINS_UNSPECIFIED {
		return fiefWord{}
	}
	return wordFor(map[viewsv1.FiefGains]fiefWord{
		viewsv1.FiefGains_FIEF_GAINS_SWEEP:    {Label: "Sweep", Says: "Gains go back to the sleeve."},
		viewsv1.FiefGains_FIEF_GAINS_COMPOUND: {Label: "Compound", Says: "Realized gains raise the lease, up to its ceiling."},
	}, g)
}

// suspensionWord says why a fief is suspended (D-239).
func suspensionWord(s viewsv1.FiefSuspension) fiefWord {
	return wordFor(map[viewsv1.FiefSuspension]fiefWord{
		viewsv1.FiefSuspension_FIEF_SUSPENSION_KILL:                    {Label: killLabel, Says: "You killed it, its agent, its sleeve or everything."},
		viewsv1.FiefSuspension_FIEF_SUSPENSION_LEASE_BREACH:            {Label: "Lease breach", Says: "A fill took more than its order held of the lease, or took the usage past the lease."},
		viewsv1.FiefSuspension_FIEF_SUSPENSION_DRAWDOWN_LIMIT:          {Label: limitLabel, Says: "Its value fell to its drawdown limit. It can go on only with a wider limit, which you set when you approve it again."},
		viewsv1.FiefSuspension_FIEF_SUSPENSION_RECONCILIATION_MISMATCH: {Label: "Reconciliation mismatch", Says: "What the broker reported differs from what OpenFief's books and the fief's orders say."},
	}, s)
}

// voidingWord says why the owner's approval of a fief was voided (D-239).
func voidingWord(v viewsv1.FiefVoiding) fiefWord {
	return wordFor(map[viewsv1.FiefVoiding]fiefWord{
		viewsv1.FiefVoiding_FIEF_VOIDING_KILL:            {Label: killLabel, Says: "A kill voided your approval before the fief opened."},
		viewsv1.FiefVoiding_FIEF_VOIDING_PASSKEY_REMOVED: {Label: "Passkey removed", Says: "The passkey that approved it was removed before the fief opened."},
		viewsv1.FiefVoiding_FIEF_VOIDING_TAKEN_BACK:      {Label: "Approval taken back", Says: "You took your approval back, or signed out everywhere, before the fief opened."},
		viewsv1.FiefVoiding_FIEF_VOIDING_WITHHELD:        {Label: "Its approval no longer holds", Says: "It goes on once the owner approves it again."},
	}, v)
}

// whyHeld says why a fief is suspended, or why its approval was voided; empty when
// neither is so.
func whyHeld(f *viewsv1.Fief) fiefWord {
	switch {
	case f.GetUnreadable():
		return fiefWord{} // the core doesn't know
	case f.GetState() == viewsv1.FiefState_FIEF_STATE_SUSPENDED:
		return suspensionWord(f.GetSuspension())
	case f.GetState() == viewsv1.FiefState_FIEF_STATE_PROPOSED && f.GetVoided() != viewsv1.FiefVoiding_FIEF_VOIDING_UNSPECIFIED:
		return voidingWord(f.GetVoided())
	}
	return fiefWord{}
}

// killsOf says which kills still hold a fief (D-245).
func killsOf(f *viewsv1.Fief) []fiefKill {
	what := map[viewsv1.FiefKillScope]string{
		viewsv1.FiefKillScope_FIEF_KILL_SCOPE_EVERYTHING: "A kill of everything holds it",
		viewsv1.FiefKillScope_FIEF_KILL_SCOPE_SLEEVE:     "A kill of its sleeve holds it",
		viewsv1.FiefKillScope_FIEF_KILL_SCOPE_AGENT:      "A kill of its agent holds it",
	}
	out := make([]fiefKill, 0, len(f.GetKills()))
	for _, k := range f.GetKills() {
		words := what[k.GetScope()]
		if words == "" {
			words = "A kill holds it"
		}
		if k.GetUncertain() {
			words = "A kill of an agent or a sleeve may hold it"
		}
		out = append(out, fiefKill{What: words, At: stamp(k.GetKilledAt())})
	}
	return out
}

// orderWord says what became of what an agent asked to trade (D-249).
func orderWord(o *viewsv1.FiefOrder) fiefWord {
	if w, ended := endWord(o); ended {
		return w
	}
	if o.GetByHand() && o.GetStatus() == viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_ROUTED {
		return fiefWord{Label: "Placed by hand", Says: "You placed it, and it isn't matched with an import yet."}
	}
	if o.GetByHand() && o.GetStatus() == viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_PARTIALLY_FILLED {
		return fiefWord{Label: "Partly filled", Says: "You placed it, and the import has a part of it so far."}
	}
	return wordFor(map[viewsv1.FiefOrderStatus]fiefWord{
		viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_REJECTED:         {Label: "Denied", Tone: answer.ToneDanger, Says: "A rule denied it when it was sent."},
		viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_RESERVED:         {Label: "Reserved", Says: "The rules allowed it, and it holds its part of the lease."},
		viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_AWAITING_OWNER:   {Label: "Waits for you", Tone: answer.ToneWarn, Says: "It holds its part of the lease until you decide or it ends."},
		viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_RELEASED:         {Label: "Released", Says: "It was given up before it went out, and holds nothing any more."},
		viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_ROUTED:           {Label: "On its way", Says: "It is on its way to the broker."},
		viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_WORKING:          {Label: "Working", Says: "It is open at the broker."},
		viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_PARTIALLY_FILLED: {Label: "Partly filled", Says: "Part of it is filled, and the rest is open at the broker."},
		viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_FILLED:           {Label: "Filled", Tone: answer.ToneOK, Says: "All of it is filled."},
		viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_CANCELLED:        {Label: "Cancelled", Says: "It is no longer open at the broker."},
		viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_COMMITTED:        {Label: "Booked", Tone: answer.ToneOK, Says: "Its fills are in the ledger."},
		viewsv1.FiefOrderStatus_FIEF_ORDER_STATUS_RECONCILED:       {Label: "Reconciled", Tone: answer.ToneOK, Says: "Its fills are in the ledger and match the broker's."},
	}, o.GetStatus())
}

// sideWord says whether an order buys or sells.
func sideWord(s viewsv1.TradeSide) string {
	switch s {
	case viewsv1.TradeSide_TRADE_SIDE_BUY:
		return "Buy"
	case viewsv1.TradeSide_TRADE_SIDE_SELL:
		return "Sell"
	case viewsv1.TradeSide_TRADE_SIDE_UNSPECIFIED:
	}
	return unknownWord
}

// ruleOf puts the rule id in words (D-242), or gives only its ID.
func ruleOf(id string) ruleName {
	return ruleName{ID: id, Words: map[string]string{
		"lease.reservation":     "Room in the lease",
		"instrument.allow-list": "Allowed instruments",
		"order.limit-only":      "Limit orders only",
		"price-band":            "Price band",
		"rate-limit":            "Rate limit",
		"no-leverage":           "No leverage",
		"minimum-liquidity":     "Minimum liquidity",
		"owner.sell-all":        "Your own sale of everything",
		"agent.replaced":        "Its agent still installed",
		"agent.eval":            "Its agent past the agent eval",
	}[id]}
}

// basisWords says what the price is that the rules judged an order by, and how old
// it was (D-278); empty when they judged by none.
func basisWords(d *viewsv1.FiefDecision) string {
	if d.GetQuotePrice() == nil {
		return ""
	}
	words := map[viewsv1.FiefQuoteBasis]string{
		viewsv1.FiefQuoteBasis_FIEF_QUOTE_BASIS_SESSION:               "a quote of the open session",
		viewsv1.FiefQuoteBasis_FIEF_QUOTE_BASIS_LAST_CLOSE:            "the last close, the exchange being closed",
		viewsv1.FiefQuoteBasis_FIEF_QUOTE_BASIS_LAST_CLOSE_IN_SESSION: "the last close, though the exchange was open",
	}[d.GetQuoteBasis()]
	if words == "" {
		words = "a price of a kind this UI doesn't know"
	}
	switch age := int(d.GetQuoteAgeTradingDays()); age {
	case 0:
		return words
	case 1:
		return words + ", 1 trading day old"
	default:
		return words + ", " + strconv.Itoa(age) + " trading days old"
	}
}

// entryOf puts an entry of a fief's history in words.
func entryOf(e *viewsv1.FiefHistoryEntry) fiefEntry {
	out := fiefEntry{At: stamp(e.GetAt())}
	switch {
	case e.GetTransition() != nil:
		out.Title, out.Detail = transitionWords(e.GetTransition())
	case e.GetTerms() != nil:
		t := e.GetTerms()
		out.Title, out.Detail = termsWords(t)
		if !t.GetUnreadable() {
			out.Terms = &fiefTerms{
				Lease: t.GetLease(), Ceiling: t.GetCeiling(), Mode: modeWord(t.GetMode()).Label, Gains: gainsWord(t.GetGains()).Label,
				Limit: t.GetDrawdownLimitPercentOfPeak(),
			}
		}
	case e.GetBreach() != nil:
		out.Title, out.Detail, out.Fill = "Breach", breachWords(e.GetBreach().GetKind()), e.GetBreach().GetFillId()
	case e.GetAgentUpgrade() != nil:
		out.Title, out.Detail = "Agent upgraded", upgradeWords(e.GetAgentUpgrade())
	default:
		out.Title, out.Detail = unknownWord, newerCore
	}
	return out
}

// upgradeWords says what an upgrade of the fief's agent changed (D-307).
func upgradeWords(u *viewsv1.FiefAgentUpgrade) string {
	return "It runs " + u.GetToImage() + " since, and ran " + u.GetFromImage() + " before. It is the same install, so the fief went on without a new approval."
}

// transitionWords says a change of a fief's state and its reason (D-239).
func transitionWords(t *viewsv1.FiefTransition) (title, detail string) { //nolint:nonamedreturns // two strings
	from, to := t.GetFrom(), t.GetTo()
	switch {
	case to == viewsv1.FiefState_FIEF_STATE_SUSPENDED:
		w := suspensionWord(t.GetSuspension())
		return "Suspended: " + w.Label, w.Says
	case to == viewsv1.FiefState_FIEF_STATE_CLOSED:
		return "Closed", closedWords(from)
	case to == viewsv1.FiefState_FIEF_STATE_PROPOSED && t.GetVoided() == viewsv1.FiefVoiding_FIEF_VOIDING_WITHHELD:
		return "Back to proposed", "Its approval no longer held."
	case from == viewsv1.FiefState_FIEF_STATE_APPROVED && to == viewsv1.FiefState_FIEF_STATE_PROPOSED:
		w := voidingWord(t.GetVoided())
		return "Back to proposed: " + w.Label, w.Says
	case from == viewsv1.FiefState_FIEF_STATE_SUSPENDED && to == viewsv1.FiefState_FIEF_STATE_ACTIVE:
		return "Active again", "You approved it again."
	}
	return stateWord(to).Label, stateWord(to).Says
}

// closedWords says why a fief closed from the state from. What the core keeps doesn't
// tell a rejected proposal from a withdrawn one, so the words name both.
func closedWords(from viewsv1.FiefState) string {
	if from == viewsv1.FiefState_FIEF_STATE_PROPOSED {
		return "The proposal was rejected or withdrawn."
	}
	if from == viewsv1.FiefState_FIEF_STATE_APPROVED {
		return "It wasn't opened before your approval ended."
	}
	return "Its holdings were sold, and the capital went back to the sleeve."
}

// termsWords says a decision on a fief's terms (D-244, D-265).
func termsWords(t *viewsv1.FiefTermsDecision) (title, detail string) { //nolint:nonamedreturns // two strings
	title = map[viewsv1.FiefTermsEvent]string{
		viewsv1.FiefTermsEvent_FIEF_TERMS_EVENT_APPROVE:         "Terms approved",
		viewsv1.FiefTermsEvent_FIEF_TERMS_EVENT_CHANGE_LEASE:    "Lease changed",
		viewsv1.FiefTermsEvent_FIEF_TERMS_EVENT_CHANGE_MODE:     "Mode changed",
		viewsv1.FiefTermsEvent_FIEF_TERMS_EVENT_CHANGE_SETTINGS: "Settings changed",
		viewsv1.FiefTermsEvent_FIEF_TERMS_EVENT_REAPPROVE:       "Terms approved again",
	}[t.GetEvent()]
	if title == "" {
		return "Terms changed", newerCore
	}
	switch {
	case t.GetUnreadable():
		detail = "Its record can't be read."
	case t.GetApproved():
		detail = "With your approval."
	default:
		detail = "It took no approval."
	}
	return title, detail
}

// breachWords says what a fill broke (D-247).
func breachWords(k viewsv1.FiefBreachKind) string {
	words := map[viewsv1.FiefBreachKind]string{
		viewsv1.FiefBreachKind_FIEF_BREACH_KIND_PAST_LIMIT:           "A fill's price was past its order's limit.",
		viewsv1.FiefBreachKind_FIEF_BREACH_KIND_PAST_ORDER:           "A fill was for more units than its order had left.",
		viewsv1.FiefBreachKind_FIEF_BREACH_KIND_PAST_RESERVATION:     "A fill took more than its order held of the lease.",
		viewsv1.FiefBreachKind_FIEF_BREACH_KIND_PAST_LEASE:           "A fill took the usage past the lease.",
		viewsv1.FiefBreachKind_FIEF_BREACH_KIND_PAST_HOLDINGS:        "A fill sold more than the fief held.",
		viewsv1.FiefBreachKind_FIEF_BREACH_KIND_PAST_FEE_SCHEDULE:    "A fill's fee was above the broker's fee table.",
		viewsv1.FiefBreachKind_FIEF_BREACH_KIND_FEE_PAST_RESERVATION: "The fees of an order came to more than was reserved for it, by what the broker's fee table explains. That alone doesn't suspend the fief.",
		viewsv1.FiefBreachKind_FIEF_BREACH_KIND_PAST_FEE_RULE:        "A fill's fee was above what the account's fee rule explains. The rule may be off. That alone doesn't suspend the fief.",
		viewsv1.FiefBreachKind_FIEF_BREACH_KIND_FEE_NOT_CHECKED:      "A fill's fee couldn't be compared with the broker's fee table.",
	}[k]
	if words == "" {
		return newerCore
	}
	return words
}
