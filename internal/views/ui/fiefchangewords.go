package ui

import (
	"errors"
	"net/http"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

const (
	// changesOff is what the pages say while the core takes no change of a fief.
	changesOff = "Trading is off in this OpenFief, so no fief can be changed."
	// invalidChange answers values that the core can't take and the form didn't name.
	invalidChange = "OpenFief can't take what you typed. Look at each field, and send it again."
	// onlyDraft says why an account without a trading connection takes draft-only alone.
	onlyDraft = "OpenFief can't trade in this account yet, so choose draft-only."
	// noPasskeyToRevoke is said where the owner has no passkey for the page's address.
	noPasskeyToRevoke = "Revoking needs a passkey for this address, and you have none here."
)

// servesManual reports whether the core serves manual mode: no core says so yet (D-305), and no form
// offers the mode before one does.
func servesManual() bool { return false }

// detailOf returns the detail of err that is a T, none when it has none.
func detailOf[T proto.Message](err error) T { //nolint:ireturn // T is the detail's own type
	var none T
	ce, ok := errors.AsType[*connect.Error](err)
	if !ok {
		return none
	}
	for _, d := range ce.Details() {
		msg, valueErr := d.Value()
		if valueErr != nil {
			continue
		}
		if detail, is := msg.(T); is {
			return detail
		}
	}
	return none
}

// changeReason returns why the core refused a change of a fief; unspecified when err says no reason.
func changeReason(err error) viewsv1.FiefChangeRefusalReason {
	return detailOf[*viewsv1.FiefChangeRefused](err).GetReason()
}

// changeRefusal says why the core didn't make a change of a fief, and what the owner can do; empty
// for a failure that is no refusal of what they asked.
func changeRefusal(err error) string {
	why := detailOf[*viewsv1.FiefChangeRefused](err)
	if why == nil {
		if connect.CodeOf(err) == connect.CodeInvalidArgument {
			return invalidChange
		}
		return ""
	}
	if why.GetReason() == viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_RULE {
		return changeRuleWords(why.GetRule(), why.GetLater())
	}
	if words := map[viewsv1.FiefChangeRefusalReason]string{
		viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_SERVED:             changesOff,
		viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_EXISTS:                 "This fief is proposed already.",
		viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_LOOSER_WHILE_SUSPENDED: "The fief is suspended, so it can only be made stricter here. For more, approve it again.",
		viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_EMPTY:              "The fief still holds something, or one of its orders is still open, so it can't be closed.",
		viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NO_PASSKEY:             noPasskeyToRevoke,
		viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_SIGNED:             "What came back isn't a signature of this by a passkey you have now. Try again.",
		viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_CEREMONY_OVER:          "The passkey prompt was too old, or used already. Try again.",
		viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_ASKED_TOO_OFTEN:        "You asked for this too often within the last hour, so OpenFief takes no more requests for it now. Try again in an hour.",
		viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_TOO_MANY_WAIT:          "Too many requests of this kind wait for your approval. Decide on some of them in the Inbox, then send this again.",
	}[why.GetReason()]; words != "" {
		return words
	}
	return "OpenFief refused it for a reason this UI doesn't know. " + newerCore
}

// changeRuleWords says what it means that the rule refused a change the owner asks for. later says
// why it may pass without another change, and is empty when it can't.
func changeRuleWords(rule, later string) string {
	if later != "" {
		return laterRuleWords(rule, later)
	}
	if words := map[string]string{
		ruleSleeveCash:        "Lease: the sleeve has less cash free than that.",
		ruleAccountCash:       "Lease: this account has less cash free than that.",
		"account":             "Account: choose one of the fief's sleeve. A fief that has an account keeps it.",
		ruleAccountConnection: accountModeWords(),
		"lease_ceiling":       "Lease: it is above the ceiling. Raise the ceiling first.",
		"lease_usage":         "Lease: the fief uses more than that.",
		ruleDrawdownLimit:     "Drawdown limit: it has to be wider than what the fief is down now.",
		"rule_set":            "The fief has no rules that hold. Set its terms again.",
		"rule_set_expired":    laterDay,
		"too_many_rules":      "Instruments it may buy: there are more than one request can hold.",
		ruleChangedSince:      "Something of the fief changed after you opened this page. Look at it as it is now, and send it again.",
		ruleAgentInstalled:    "Agent: it isn't installed. Install its plugin first.",
		"agent_replaced":      "Agent: its plugin was installed again, so it is another agent than the one this fief is leased to.",
		ruleKill:              "A kill over this fief stands. Clear it first.",
		"kept_fill":           "The broker reported a fill that the fief's books lack. Say whether it is the fief's first.",
		"thesis_version":      "Thesis: it can't be read any more.",
		"open_orders":         "One of its orders is still open. Wait until it is done.",
		"exit_reserve":        "The fief lacks money that is kept for the fees of selling what it holds.",
		ruleFiefValue:         "What the fief is worth now doesn't allow that.",
		ruleFiefState:         "The fief isn't in a state for that any more. Look at its page.",
	}[rule]; words != "" {
		return words
	}
	if words := refusedWords(rule); words != "" {
		return words
	}
	return "The rule “" + rule + "” refused it."
}

// accountModeWords says what it means that a mode doesn't fit the account's trading connection.
func accountModeWords() string {
	if servesManual() {
		return "Mode: it doesn't fit the account. With a trading connection you place no order by hand, and without one the agent places none."
	}
	return "Mode: " + onlyDraft
}

// valueNeeded is said where a change needs the fief's value and nobody can say it.
const valueNeeded = "Nobody can say now what the fief is worth, and this needs it. Its page says why."

// laterRuleWords says what the rule waits for, for the reason.
func laterRuleWords(rule, reason string) string {
	switch rule {
	case "waiting_intents":
		return "The fief has orders that wait for your decision. Decide on each of those first."
	case ruleKill:
		return "The kill hasn't stopped every fief it reaches yet. It goes on by itself, so try again a little later."
	case ruleFiefValue:
		return valueNeeded
	case ruleAccountConnection:
		return "OpenFief can't say now whether the account has a trading connection. Try again a little later."
	case ruleFiefState, ruleSleeveCash, ruleAccountCash:
		return "Something else is changing the same fief, sleeve or account now. Try again in a moment."
	}
	if words := waitingForAgentWords(rule, reason); words != "" {
		return "It can't be done now: " + words
	}
	return "The rule “" + rule + "” can't be checked now. Try again later."
}

// changeFailed answers a change that the core didn't make: in the form's own words when it refused
// it, and by the fief's page, at to, when it gave no answer, since nobody can say then whether the
// change was made. again shows the form with why.
func (s *server) changeFailed(w http.ResponseWriter, r *http.Request, method, to string, err error, again func(why string)) {
	if changeReason(err) == viewsv1.FiefChangeRefusalReason_FIEF_CHANGE_REFUSAL_REASON_NOT_SERVED {
		s.errorPage(w, r, http.StatusNotFound, changesOff)
		return
	}
	if why := changeRefusal(err); why != "" {
		again(why)
		return
	}
	if clearlyRefused(err) {
		s.fiefsFailed(w, r, method, err)
		return
	}
	s.log.WarnContext(r.Context(), "call to the core failed", "method", method, "code", connect.CodeOf(err).String())
	http.Redirect(w, r, to+"?"+unsureParam, http.StatusSeeOther) //nolint:gosec // G710: the target is this site's own path
}
