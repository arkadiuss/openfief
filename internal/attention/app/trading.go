package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Trading reads what agent trading stopped, or did, that the owner has to know of.
// cmd/core implements it over the fiefs' and the orders' own records, so whatever
// process stored something there, the next sweep finds it.
type Trading interface {
	TradingReports
	TradingAgents
	TradingGaps

	// SuspendedFiefs returns the suspended fiefs, but for those a kill that stands
	// suspended: the kill's item says it.
	SuspendedFiefs(ctx context.Context) ([]SuspendedFief, error)
	// UnaccountedOrders returns the orders whose end nobody can say (D-292).
	UnaccountedOrders(ctx context.Context) ([]UnaccountedOrder, error)
	// KeptFills returns the fills that are kept and hold a fief back (D-294).
	KeptFills(ctx context.Context) ([]KeptFill, error)
	// BrokerDifferences returns what the last completed comparisons confirmed to differ,
	// but for what the other methods return, in the accounts that are compared.
	BrokerDifferences(ctx context.Context) ([]BrokerDifference, error)
	// LeftDifferences returns the same of the accounts that nobody compares any more.
	LeftDifferences(ctx context.Context) ([]BrokerDifference, error)
	// StandingKills returns the kills the owner hasn't cleared, one for each scope.
	StandingKills(ctx context.Context) ([]StandingKill, error)
	// UnvaluedFiefs returns the fiefs whose value around a flow of cash isn't known (D-272).
	UnvaluedFiefs(ctx context.Context) ([]UnvaluedFief, error)
}

// TradingAgents reads what is wrong with the agents' wakes (D-260).
type TradingAgents interface {
	// UnstoppedAgents returns the agents that were told to stop too long ago.
	UnstoppedAgents(ctx context.Context) ([]UnstoppedAgent, error)
	// EventsSetAside returns the fiefs whose agent isn't told of everything any more, but
	// for those whose agent still fails.
	EventsSetAside(ctx context.Context) ([]EventsSetAside, error)
	// FailingAgents returns the agents that failed too many times in a row.
	FailingAgents(ctx context.Context) ([]FailingAgent, error)
	// UnwokenAgents returns the active fiefs whose planned wake is long overdue, or whose
	// wakes reached nobody too many times in a row.
	UnwokenAgents(ctx context.Context) ([]UnwokenAgent, error)
	// LostAgents returns the approved and the active fiefs that no agent holds, since its
	// plugin isn't the install the owner leased the fief to.
	LostAgents(ctx context.Context) ([]LostAgent, error)
	// IdleFiefs returns the fiefs approved some minutes ago that aren't active, but for those
	// LostAgents tells of, and the fiefs closed because they never were.
	IdleFiefs(ctx context.Context) ([]IdleFief, error)
}

// TradingGaps reads what of agent trading the core can't see, check or end.
type TradingGaps interface {
	// LateComparisons returns the accounts whose last completed comparison with the
	// broker is older than one is good for (D-286).
	LateComparisons(ctx context.Context) ([]LateComparison, error)
	// UnwatchedOrders returns the accounts with orders that may be open at a broker the core
	// has no trading connection to.
	UnwatchedOrders(ctx context.Context) ([]UnwatchedOrders, error)
	// StuckIntents returns the fiefs whose agents' waiting intents nothing can route or end.
	StuckIntents(ctx context.Context) ([]StuckIntents, error)
	// UnwatchedFiefs returns the active fiefs whose drawdown limit can't be checked now, but
	// for those UnvaluedFiefs is to tell of (D-246).
	UnwatchedFiefs(ctx context.Context) ([]UnwatchedFief, error)
	// UnjudgedDays returns the past days on which a fief had no value, each gap once.
	UnjudgedDays(ctx context.Context) ([]UnjudgedDays, error)
}

// TradingReports reads what the broker reported that is no fief's, or that a fief books and
// the owner only has to know of. All of it stays.
type TradingReports interface {
	// DirectTrades returns the trades and the open orders on accounts kept for agents
	// that OpenFief didn't send (D-281).
	DirectTrades(ctx context.Context) ([]OutsideTrade, error)
	// OutsideFiefFills returns the orders filled after their fief was over (D-247).
	OutsideFiefFills(ctx context.Context) ([]OutsideTrade, error)
	// FeesPastReserved returns the orders whose fees came to more than was reserved for them,
	// though the fee schedule explains each (D-247).
	FeesPastReserved(ctx context.Context) ([]FeesPastReserved, error)
	// FeesPastRule returns the orders with a fee that the owner's rule for the account doesn't
	// explain (D-291).
	FeesPastRule(ctx context.Context) ([]FeesPastReserved, error)
	// UnsoldSales returns the owner's own sales that ended with units unsold (D-306).
	UnsoldSales(ctx context.Context) ([]UnsoldSale, error)
	// UnbookedReports returns what can't be booked and no fief can answer for.
	UnbookedReports(ctx context.Context) ([]UnbookedReport, error)
}

// OutsideTrade is an order that traded outside any fief: Fills is how many fills of it
// are booked, none while it is only open, and First when the first was, or when the
// order was first seen.
type OutsideTrade struct {
	Account ledger.AccountID
	Order   string
	Sold    bool
	Symbol  string
	Fills   int
	First   time.Time
}

// FeesPastReserved is an order of a fief, a buy or a sale of Symbol, whose fees came to more
// than was reserved for it, or than the owner's fee rule explains.
type FeesPastReserved struct {
	Account ledger.AccountID
	Fief    string
	Order   string
	Sold    bool
	Symbol  string
}

// UnsoldSale is a sale of Symbol that the owner ordered to get a fief out of its holdings and
// that ended with units unsold.
type UnsoldSale struct {
	Account ledger.AccountID
	Fief    string
	Order   string
	Symbol  string
}

// SuspendedFief is a fief that is suspended. Why is the cause as the fiefs' records name
// it (D-239), and Reapproved when the owner last approved it again, zero for never.
type SuspendedFief struct {
	Account    ledger.AccountID
	Fief       string
	Why        string
	Reapproved time.Time
}

// UnaccountedOrder is an order whose end nobody can say. MissingFills says that the
// broker says it filled further than what it reported fill by fill.
type UnaccountedOrder struct {
	Account      ledger.AccountID
	Order        string
	Fief         string
	MissingFills bool
}

// KeptFill is a fill the ledger keeps. Damaged says that it only waits for OpenFief's own
// records to be repaired.
type KeptFill struct {
	Account ledger.AccountID
	Fill    string
	Damaged bool
}

// UnbookedReport is what the broker reported under one name.
type UnbookedReport struct {
	Account ledger.AccountID
	Name    string
	Reports int
	First   time.Time
}

// LateComparison is an account that wasn't compared lately. Last is when the last
// completed comparison began, zero for never. Missing says that the ledger has no such account.
type LateComparison struct {
	Account ledger.AccountID
	Last    time.Time
	Missing bool
}

// StuckIntents is how many intents of a fief's agent wait while its rules can't be read.
type StuckIntents struct {
	Account ledger.AccountID
	Fief    string
	Intents int
}

// UnwatchedOrders is how many orders of an account may still be open at its broker, where
// OpenFief doesn't look.
type UnwatchedOrders struct {
	Account ledger.AccountID
	Orders  int
}

// BrokerDifference is what differs between the broker and OpenFief's books in an account:
// Kind as the comparison names it, of one order, or of the units of an instrument, or of
// the cash in a currency.
type BrokerDifference struct {
	Account  ledger.AccountID
	Kind     string
	Order    string
	ISIN     string
	Symbol   string
	Currency string
}

// StandingKill is the kill of one scope: an agent, a sleeve, or with neither everything.
type StandingKill struct {
	Agent, Sleeve string
	Since         time.Time
	Finished      bool
}

// UnstoppedAgent is an agent that still runs though it was told to stop: since when, and
// why as orchestration names it, empty when its time was up.
type UnstoppedAgent struct {
	Fief, Agent string
	Since       time.Time
	Why         string
}

// EventsSetAside is how many things an agent isn't told of any more, and when the latest
// of them happened.
type EventsSetAside struct {
	Fief   string
	Events int
	Latest time.Time
}

// FailingAgent is an agent that failed each time it was woken since the time.
type FailingAgent struct {
	Fief  string
	Since time.Time
}

// UnwokenAgent is an agent that should have woken at Planned and wasn't reached, or, when
// Planned is zero, whose wakes couldn't be planned, or didn't reach it, since Since.
type UnwokenAgent struct {
	Fief           string
	Planned, Since time.Time
	// Unreached says that the wakes since Since were tried, and none reached the agent.
	Unreached bool
	// Unreadable says that the fief's records can't be read, so that nothing wakes its agent.
	Unreadable bool
}

// LostAgent is a fief whose agent isn't the one the owner leased it to: Gone says that none of
// its name is installed, and Active that the fief trades already.
type LostAgent struct {
	Account      ledger.AccountID
	Fief, Agent  string
	Gone, Active bool
}

// IdleFief is a fief that was approved and never became active. It can until Until, unless it is
// Closed, as it is after that. Kept is one that should have been closed by now and wasn't.
type IdleFief struct {
	Account ledger.AccountID
	Fief    string
	Until   time.Time
	Closed  bool
	Kept    bool
}

// UnvaluedFief is a fief whose value isn't known around a flow of cash at Since, the first
// of them.
type UnvaluedFief struct {
	Account ledger.AccountID
	Fief    string
	Since   time.Time
}

// UnwatchedFief is a fief whose drawdown limit is checked against nothing. Why is the reason
// as the fiefs' records name it, empty when the check itself fails, and Symbol the
// instrument's it is about, if any.
type UnwatchedFief struct {
	Account     ledger.AccountID
	Fief        string
	Why, Symbol string
}

// UnjudgedDays are the days from From on that follow each other and have no value, with the
// reason of the first.
type UnjudgedDays struct {
	Account     ledger.AccountID
	Fief        string
	From        kernel.Date
	Why, Symbol string
}

// TradingChecks are the checks of what agent trading needs the owner for: that nothing
// of it stops, or trades past the agents, without the owner being told. Orders that the owner
// wasn't asked about have theirs in OrdersNotAsked.
func TradingChecks(t Trading) []Check {
	return []Check{
		fewOfADay(attention.KindDirectTrade, t.DirectTrades, sayDirect, sayMoreDirect),
		tradingCheck(attention.KindOutsideFiefFill, t.OutsideFiefFills, sayOutside),
		tradingCheck(attention.KindFeesPastReserved, t.FeesPastReserved, sayFees),
		tradingCheck(attention.KindFeesPastRule, t.FeesPastRule, sayPastRule),
		tradingCheck(attention.KindSaleUnsold, t.UnsoldSales, sayUnsold),
		fewOfADay(attention.KindBrokerReportUnbooked, t.UnbookedReports, sayReport, sayMoreReports),
		tradingCheck(attention.KindFiefSuspended, t.SuspendedFiefs, saySuspended),
		tradingCheck(attention.KindOrderUnaccounted, t.UnaccountedOrders, sayUnaccounted),
		tradingCheck(attention.KindFillKept, t.KeptFills, sayKept),
		tradingCheck(attention.KindComparisonLate, t.LateComparisons, sayLate),
		tradingCheck(attention.KindOrdersUnwatched, t.UnwatchedOrders, sayUnwatched),
		tradingCheck(attention.KindIntentsStuck, t.StuckIntents, sayStuck),
		tradingCheck(attention.KindBrokerDifference, t.BrokerDifferences, sayDifference),
		tradingCheck(attention.KindBrokerDifferenceLeft, t.LeftDifferences, sayLeft),
		tradingCheck(attention.KindKillStands, t.StandingKills, sayKill),
		tradingCheck(attention.KindAgentNotStopped, t.UnstoppedAgents, sayUnstopped),
		tradingCheck(attention.KindAgentEventsSetAside, t.EventsSetAside, saySetAside),
		tradingCheck(attention.KindAgentFailing, t.FailingAgents, sayFailing),
		tradingCheck(attention.KindAgentNotWoken, t.UnwokenAgents, sayUnwoken),
		tradingCheck(attention.KindFiefAgentLost, t.LostAgents, sayLostAgent),
		tradingCheck(attention.KindFiefNotStarted, t.IdleFiefs, sayIdle),
		tradingCheck(attention.KindFiefUnvalued, t.UnvaluedFiefs, sayUnvalued),
		tradingCheck(attention.KindFiefUnwatched, t.UnwatchedFiefs, sayUnwatchedFief),
		tradingCheck(attention.KindFiefUnjudged, t.UnjudgedDays, sayUnjudged),
	}
}

// saying is what an item is about, its subject, and what it says.
type saying struct{ about, text string }

// tradingCheck is the check of kind that has one condition for each subject say names of
// what list returns: the first, when several have the same one.
func tradingCheck[T any](kind attention.Kind, list func(context.Context) ([]T, error), say func(*T) saying) Check {
	return Check{Kind: kind, Find: func(ctx context.Context) ([]attention.Condition, error) {
		found, err := list(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing %s: %w", kind, err)
		}
		out := make([]saying, 0, len(found))
		for i := range found {
			out = append(out, say(&found[i]))
		}
		return conditions(kind, out), nil
	}}
}

// conditions returns one condition for each subject of said, by the first that has it.
func conditions(kind attention.Kind, said []saying) []attention.Condition {
	out, named := make([]attention.Condition, 0, len(said)), map[string]bool{}
	for _, s := range said {
		if named[s.about] {
			continue
		}
		named[s.about] = true
		// One detail too long would keep every item of the kind from being raised.
		detail := cut(s.text, attention.MaxDetailLen-len("...")) // cut adds the mark
		out = append(out, attention.Condition{Kind: kind, Subject: s.about, Detail: detail})
	}
	return out
}

// subjectOf names what an item is about in an account. A name of the broker's may be
// longer than a subject takes, and one item too many must not keep the others of its kind
// from being raised, so its hash stands for a long one.
func subjectOf(account ledger.AccountID, names ...string) string {
	name := strings.Join(names, "/")
	if s := string(account) + "/" + name; len(s) <= attention.MaxSubjectLen {
		return s
	}
	return string(account) + "/" + hashOf(name)
}

// hashedIfLong is the name as a subject of its own.
func hashedIfLong(name string) string {
	if len(name) <= attention.MaxSubjectLen {
		return name
	}
	return hashOf(name)
}

func hashOf(name string) string {
	sum := sha256.Sum256([]byte(name))
	return hex.EncodeToString(sum[:])
}

// maxNameInText is how many bytes of a name a detail shows, so it fits
// attention.MaxDetailLen.
const maxNameInText = 40

// atText returns at to the minute in UTC, as the items say it.
func atText(at time.Time) string { return at.UTC().Format("2006-01-02 15:04") + " UTC" }

// traded says what the order did, such as "bought ETF1, 2 fills, the first 2026-03-02
// 10:00 UTC".
func (t *OutsideTrade) traded() string {
	did := "bought"
	if t.Sold {
		did = "sold"
	}
	fills := "1 fill"
	if t.Fills != 1 {
		fills = fmt.Sprintf("%d fills", t.Fills)
	}
	return fmt.Sprintf("%s %s, %s, the first %s", did, cut(t.Symbol, maxNameInText), fills, atText(t.First))
}

// sayDirect names no amount, and says first what to do if it wasn't the owner: it may be
// an intruder's.
func sayDirect(t *OutsideTrade) saying {
	did, booked := t.traded(), "It is booked on the account, outside any fief; a fief it leaves short is suspended."
	if t.Fills == 0 {
		did = fmt.Sprintf("an open order for %s, first seen %s", cut(t.Symbol, maxNameInText), atText(t.First))
		booked = "OpenFief doesn't cancel it."
	}
	return saying{subjectOf(t.Account, t.Order), "Somebody traded in this broker account directly, not through OpenFief: " + did +
		". If it wasn't you, act now: sign in at the broker, cancel what you don't know, change the password and call them. " +
		booked + " If it was you, resolve this."}
}

func sayOutside(t *OutsideTrade) saying {
	return saying{subjectOf(t.Account, t.Order), "The broker filled an order of a fief that is closed or handed over: " + t.traded() +
		". It is booked on the account, outside any fief, so no agent looks after it. " +
		"Check it at the broker, decide what to do with it, then resolve this."}
}

// sayFees says the same whatever comes later of the order, a fee that nothing explains
// included, so one the owner resolved stays so.
func sayFees(o *FeesPastReserved) saying {
	return saying{subjectOf(o.Account, o.Order), fmt.Sprintf(
		"The fees of a %s of %s by fief %q came to more than was reserved for it, as when the broker charges its minimum fee on each part of an order. "+
			"What the broker's fee table, or your own fee rule for the account, explains of that is booked and suspends nothing. If a fee was above that too, another item says so. "+
			countTowardTheLease+"Resolve this once you have seen it.", o.side(), cut(o.Symbol, maxNameInText), cut(o.Fief, maxNameInText))}
}

// countTowardTheLease says what fees do to the fief that paid them.
const countTowardTheLease = "The fees count toward its lease: once it uses more than the lease, it can't buy, and it can still sell a holding whole, in one order. "

// side says what the order was.
func (o *FeesPastReserved) side() string {
	if o.Sold {
		return "sale"
	}
	return "buy"
}

func sayPastRule(o *FeesPastReserved) saying {
	return saying{subjectOf(o.Account, o.Order), fmt.Sprintf(
		"The import shows a fee of a %s of %s by fief %q that the account's fee rule doesn't explain, so the rule may be off. "+
			"The fee is booked as the import has it and suspends nothing. "+countTowardTheLease+
			"Check what your broker charges, and correct the account's sale commission, minimum or currency conversion on the Accounts page. Then resolve this.",
		o.side(), cut(o.Symbol, maxNameInText), cut(o.Fief, maxNameInText))}
}

func sayUnsold(u *UnsoldSale) saying {
	return saying{subjectOf(u.Account, u.Order), fmt.Sprintf(
		"The sale of %s that you ordered for fief %q ended with its trading session, and not all of it was sold. "+
			"The fief still holds the rest. To sell it, order another sale at a price of now. Then resolve this.",
		cut(u.Symbol, maxNameInText), cut(u.Fief, maxNameInText))}
}

func sayReport(r *UnbookedReport) saying {
	reports := "a report"
	if r.Reports != 1 {
		reports = fmt.Sprintf("%d reports", r.Reports)
	}
	return saying{subjectOf(r.Account, r.Name), fmt.Sprintf(
		"The broker sent %s that OpenFief can't book, the first %s, so the books may lack a trade. "+
			"Look in the broker's own history for what happened then. If the account's units or cash differ, another item says so. Then resolve this.",
		reports, atText(r.First))}
}

// saySuspended says why the fief stopped. A fief approved again and suspended for the
// same cause before the next sweep has another detail, so its item opens again.
func saySuspended(f *SuspendedFief) saying {
	again := ""
	if !f.Reapproved.IsZero() {
		again = " You last approved it again " + atText(f.Reapproved) + "."
	}
	return saying{subjectOf(f.Account, f.Fief), fmt.Sprintf(
		"Fief %q is suspended: %s It sends no new orders and keeps what it holds; nothing is sold by itself.%s %s",
		cut(f.Fief, maxNameInText), whySuspended(f.Why), again, afterSuspension(f.Why))}
}

// whySuspended says what a cause of D-239 means.
func whySuspended(why string) string {
	switch why {
	case "kill":
		return "your kill stopped it, and clearing the kill starts nothing again."
	case "lease_breach":
		return "the broker filled an order beyond what the fief's lease or the order allowed."
	case "drawdown_limit":
		return "its value fell as far below its highest as the limit you set allows."
	case "reconciliation_mismatch":
		return "the broker and OpenFief's books don't agree on its orders, holdings or cash."
	}
	return "OpenFief stopped it."
}

// afterSuspension says what the owner can do.
func afterSuspension(why string) string {
	switch why {
	case "drawdown_limit":
		return "Decide whether to sell what it holds, approve it again with a wider limit, or revoke it."
	case "reconciliation_mismatch":
		return "Settle the other items about this account first, then approve it again or revoke it."
	}
	return "Approve it again or revoke it."
}

func sayUnaccounted(o *UnaccountedOrder) saying {
	what := "OpenFief sent an order of fief %q and neither it nor the broker's list can say what became of it."
	if o.MissingFills {
		what = "The broker says an order of fief %q filled further than the fills it reported."
	}
	return saying{subjectOf(o.Account, o.Order), fmt.Sprintf(what, cut(o.Fief, maxNameInText)) +
		" Its money stays reserved, the order is never sent again, and the fief sends no new ones." +
		" Look the order up in the broker's own history. If it filled no further, settle it. If it did, import the account: the fill comes with it."}
}

func sayKept(f *KeptFill) saying {
	what := "The broker reported a fill that doesn't fit the order or the account it names, so it isn't in the books." +
		" The fief can't be approved again or closed meanwhile. Look the fill up in the broker's own history and say whether it is the fief's."
	if f.Damaged {
		what = "The broker reported a fill that OpenFief can't book, since it can't read its own records of the fief." +
			" The fill is kept, and booked once the records are repaired. The fief can't be approved again or closed meanwhile. Check the database's health."
	}
	return saying{subjectOf(f.Account, f.Fill), what}
}

func sayLate(c *LateComparison) saying {
	if c.Missing {
		return saying{string(c.Account), "A fief trades on this account, but OpenFief's ledger has no such account, so it can't be compared with the broker. Until it can, no agent's order is sent from it." +
			" Orders already at the broker stay there. Add the account again, or revoke the fief."}
	}
	// It doesn't say which side failed last: when both do in turn, that would open the item again.
	since := "has never compared this account with the broker"
	if !c.Last.IsZero() {
		since = "last compared this account with the broker " + atText(c.Last)
	}
	return saying{string(c.Account), "OpenFief " + since + ". Until it can, no agent's order is sent from it, and a trade somebody else makes there may go unseen." +
		" Orders already at the broker stay there. Check that the trading connection is up and signed in, and the database's health."}
}

func sayUnwatched(u *UnwatchedOrders) saying {
	orders, them := "An order", "it"
	if u.Orders != 1 {
		orders, them = fmt.Sprintf("%d orders", u.Orders), "them"
	}
	return saying{string(u.Account), fmt.Sprintf("%s of this account may still be open at the broker, and OpenFief has no trading connection to it, so it neither cancels %s, not even for a kill, nor books what fills. "+
		"Cancel %s at the broker, or start OpenFief with trading switched on again. This closes once it is, and has seen how each order ended.", orders, them, them)}
}

// sayStuck gives no number, which would open the item again with each new one.
func sayStuck(s *StuckIntents) saying {
	return saying{subjectOf(s.Account, s.Fief), fmt.Sprintf("OpenFief can't read the rules of fief %q, so orders that its agent asked for are neither sent nor ended, and the budget they reserve stays taken. "+
		"No order gets past the rules meanwhile. Check the database's health, or kill the agent, which ends them. This closes once the rules are read again.", cut(s.Fief, maxNameInText))}
}

// subject names the account and what of it differs.
func (d *BrokerDifference) subject() string {
	switch {
	case d.Currency != "":
		return subjectOf(d.Account, "cash", d.Currency)
	case d.Order != "":
		return subjectOf(d.Account, "order", d.Order)
	}
	return subjectOf(d.Account, "units", d.ISIN, d.Symbol)
}

// sayLeft asks the owner, since no comparison will ever say that both agree.
func sayLeft(d *BrokerDifference) saying {
	return saying{d.subject(), whatDiffers(d) + " Nobody compares this account any more, so OpenFief can't see whether that is still so. Compare the broker's own history with the account here, import what is missing, then resolve this."}
}

func sayDifference(d *BrokerDifference) saying {
	return saying{d.subject(), whatDiffers(d) + " Compare the broker's own history with the account here, and import what is missing. This closes once both agree."}
}

// whatDiffers says what a kind of difference is and what it means for the money.
func whatDiffers(d *BrokerDifference) string {
	symbol := cut(d.Symbol, maxNameInText)
	const suspended = " Its fief is suspended."
	switch d.Kind {
	case "still_open":
		return "An order for " + symbol + " is open at the broker that OpenFief has ended or never sent, so it may still trade. Look at it at the broker now."
	case "unreported_fill":
		return "The broker's list shows more filled of an order for " + symbol + " than it reported fill by fill." + suspended
	case "unreported_end":
		return "The broker is done with an order for " + symbol + " that is still open in OpenFief." + suspended
	case "overbooked":
		return "OpenFief booked more fills of an order for " + symbol + " than the broker says there were." + suspended
	case "other_terms":
		return "An order for " + symbol + " has other terms at the broker than OpenFief sent." + suspended
	case "duplicate_order":
		return "The broker has two orders for " + symbol + " where OpenFief sent one, so it may trade twice. Look at them at the broker now." + suspended
	}
	return whatIsOff(d.Kind, symbol, d.Currency)
}

// whatIsOff says the same of the units or the cash.
func whatIsOff(kind, symbol, currency string) string {
	switch kind {
	case "missing_units":
		return "The broker holds fewer units of " + symbol + " than this account's fiefs do. Every fief that holds it is suspended."
	case "missing_cash":
		return "This account has less " + currency + " at the broker than its fiefs may still spend. Every fief with some left to spend is suspended."
	case "other_units":
		return "The broker holds another number of units of " + symbol + " than OpenFief's books, and no order explains it. The fiefs still have all of theirs, so none is suspended."
	case "other_cash":
		return "This account has another amount of " + currency + " at the broker than in OpenFief's books, and no order explains it. The fiefs' money is covered, so none is suspended."
	}
	return "The broker's figures of this account and OpenFief's books differ."
}

func sayKill(k *StandingKill) saying {
	subject, of := "everything", "everything"
	switch {
	case k.Agent != "":
		subject, of = subjectOf("agent", k.Agent), fmt.Sprintf("agent %q", cut(k.Agent, maxNameInText))
	case k.Sleeve != "":
		subject, of = subjectOf("sleeve", k.Sleeve), fmt.Sprintf("sleeve %q", cut(k.Sleeve, maxNameInText))
	}
	how := "Its fiefs are suspended and keep what they hold; nothing was sold. No agent in it is woken or can trade." +
		" To go on, clear the kill, then approve each fief again: clearing starts nothing by itself."
	if !k.Finished {
		how = "It isn't finished: OpenFief is still stopping fiefs, so an order may still trade. If this stays, cancel the open orders at the broker yourself."
	}
	return saying{subject, fmt.Sprintf("A kill of %s stands since %s. %s", of, atText(k.Since), how)}
}

// sayUnstopped says that the agent can't trade meanwhile: its calls are refused.
func sayUnstopped(u *UnstoppedAgent) saying {
	why := ""
	switch u.Why {
	case "":
		why = " because its time was up"
	case "agents_off":
		why = " because agents are switched off"
	case "no_permissions":
		why = " because permissions aren't enforced as agents need them"
	case "kill":
		why = " because it was killed"
	case "fief_over":
		why = " because its fief is revoked or closed"
	case "agent_lost":
		why = " because its plugin was uninstalled or installed again, and the fief is leased to the one before"
	case "not_granted":
		why = " because the permission service (SpiceDB) doesn't let it act on its fief"
	case "core_lost", "core_stopped":
		why = " because the OpenFief process it worked for ended"
	case "agent", "not_started":
		why = " because it failed"
	}
	return saying{hashedIfLong(u.Fief), fmt.Sprintf("The agent of fief %q was told to stop at %s%s, and still runs. OpenFief refuses every call it makes, so it can't trade, and tries to stop it again every minute. "+
		"Check the cluster it runs in and end it there. Until then no agent is woken for this fief.",
		cut(u.Fief, maxNameInText), atText(u.Since), why)}
}

func sayFailing(f *FailingAgent) saying {
	return saying{hashedIfLong(f.Fief), fmt.Sprintf("The agent of fief %q has failed each time it was woken since %s. The fief keeps what it holds, and its orders stay as they are, "+
		"but nobody looks after it. While the fief is active and no kill stands over it, the agent is woken again as planned, and this closes once it works. Find out why it fails, or revoke the fief.",
		cut(f.Fief, maxNameInText), atText(f.Since))}
}

func saySetAside(e *EventsSetAside) saying {
	what := "one thing that happened"
	if e.Events != 1 {
		what = fmt.Sprintf("%d things that happened, the latest", e.Events)
	}
	return saying{hashedIfLong(e.Fief), fmt.Sprintf("The agent of fief %q isn't told any more of %s %s: several of its wakes failed with it. "+
		"The books have all of it, but the agent may decide without knowing. Find out why its wakes failed, and revoke the fief if you don't trust it to go on. Then resolve this.",
		cut(e.Fief, maxNameInText), what, atText(e.Latest))}
}

// sayUnwoken doesn't know what kept the agent asleep, so it names what may have.
func sayUnwoken(u *UnwokenAgent) saying {
	if u.Unreadable {
		return saying{hashedIfLong(u.Fief), fmt.Sprintf("OpenFief can't read its own records of fief %q, so it doesn't wake the fief's agent, and nobody looks after the fief. It keeps what it holds, and its orders stay as they are. "+
			"Check the database's health, and look at the account at the broker meanwhile. This closes once the records can be read and nothing else keeps the agent asleep.", cut(u.Fief, maxNameInText))}
	}
	if u.Unreached {
		return saying{hashedIfLong(u.Fief), fmt.Sprintf("OpenFief can't wake the agent of fief %q: every try since %s failed before the agent answered. The fief keeps what it holds, and its orders stay as they are, "+
			"but nobody looks after it. OpenFief goes on trying at each wake. Check that the agent's plugin is ready and that this version of OpenFief can start agents. This closes once the agent has woken.",
			cut(u.Fief, maxNameInText), atText(u.Since))}
	}
	what := "should have woken at " + atText(u.Planned) + ", and hasn't been reached since"
	if u.Planned.IsZero() {
		what = "hasn't been reached since " + atText(u.Since) + ", though it should have woken or had its next wake planned"
	}
	return saying{hashedIfLong(u.Fief), fmt.Sprintf("The agent of fief %q %s. The fief keeps what it holds, and its orders stay as they are, "+
		"but nobody looks after it. Check that OpenFief's workers run, that it can start agents, and that it can read the trading calendar and its switches. This closes once the agent has woken.",
		cut(u.Fief, maxNameInText), what)}
}

func sayLostAgent(l *LostAgent) saying {
	what, now := "was installed again since you approved the fief", "the agent that is installed now"
	if l.Gone {
		what, now = "isn't installed any more", "an agent you have installed again"
	}
	then := fmt.Sprintf("The fief doesn't start, and closes by itself seven days after you approved it. To let %s have it, end that approval: kill the agent, which suspends its other active fiefs too, and clear the kill, "+
		"or take your approvals back as you sign out everywhere. The fief is then only proposed, and you can approve it again.", now)
	if l.Active {
		then = "It keeps what it holds, and its orders stay as they are, but nobody looks after it. Stop it with a kill of its agent, which suspends its other active fiefs too. Then approve it again for the agent that is installed, or revoke it."
	}
	return saying{subjectOf(l.Account, l.Fief), fmt.Sprintf("The plugin of fief %q's agent, %q, %s, so the fief has no agent now. %s",
		cut(l.Fief, maxNameInText), cut(l.Agent, maxNameInText), what, then)}
}

func sayIdle(f *IdleFief) saying {
	if f.Closed {
		return saying{subjectOf(f.Account, f.Fief), fmt.Sprintf("You approved fief %q, but it couldn't start before its approval ended at %s, so OpenFief closed it. "+
			"It never traded, and its lease is back in the sleeve. Propose a new fief if you still want it.", cut(f.Fief, maxNameInText), atText(f.Until))}
	}
	if f.Kept {
		return saying{subjectOf(f.Account, f.Fief), fmt.Sprintf("You approved fief %q, but it didn't start before its approval ended at %s, and OpenFief couldn't close it. "+
			"It can't start any more, and its lease is still taken from the sleeve. OpenFief goes on trying to close it. "+
			"If this stays, what is stored of the fief may be damaged: OpenFief's log says why it can't be closed.", cut(f.Fief, maxNameInText), atText(f.Until))}
	}
	return saying{subjectOf(f.Account, f.Fief), fmt.Sprintf("You approved fief %q, but it hasn't started yet. "+
		"It starts by itself once agents and trading are switched on and no kill stands over it. "+
		"After %s it can't start any more: OpenFief then closes it, and its lease goes back to the sleeve.", cut(f.Fief, maxNameInText), atText(f.Until))}
}

func sayUnvalued(f *UnvaluedFief) saying {
	return saying{subjectOf(f.Account, f.Fief), fmt.Sprintf("Cash left fief %q at %s, and OpenFief doesn't know what the fief was worth then. "+
		"So its highest value isn't known either: its drawdown limit can't be measured, and nothing suspends it for falling too far. "+
		"Check that prices arrive for everything it holds, and suspend it yourself if you don't want to wait. This closes once its value is known.",
		cut(f.Fief, maxNameInText), atText(f.Since))}
}

func sayUnwatchedFief(f *UnwatchedFief) saying {
	return saying{subjectOf(f.Account, f.Fief), fmt.Sprintf("Fief %q trades while its drawdown limit can't be checked: %s. "+
		"Nothing suspends it for falling too far meanwhile. %s Kill its agent if you don't want to wait. This closes once the limit is checked again.",
		cut(f.Fief, maxNameInText), whyNoValue(f.Why, f.Symbol), afterNoValue(f.Why))}
}

// sayUnjudged names the first day alone: the last one moves on while the gap lasts, and each
// new detail would tell the owner again.
func sayUnjudged(d *UnjudgedDays) saying {
	return saying{subjectOf(d.Account, d.Fief, d.From.String()), fmt.Sprintf("OpenFief doesn't know what fief %q was worth at the end of %s, nor of the days that follow it here without a value: %s. "+
		"OpenFief checked its drawdown limit by the latest prices it had, if at all, so a fall past it then may have gone unseen. %s Look at what it holds and decide whether it goes on. This closes once the days have their values.",
		cut(d.Fief, maxNameInText), d.From, whyNoValue(d.Why, d.Symbol), afterNoValue(d.Why))}
}

// whyNoValue says why a fief's value isn't known.
func whyNoValue(why, symbol string) string {
	of := cut(symbol, maxNameInText)
	said, known := map[string]string{
		"":                  "the check fails",
		"no_price":          "no price of " + of + " is stored",
		"price_too_old":     "the latest price of " + of + " is too old",
		"price_before_buy":  "the latest price of " + of + " is from before the fief last bought it, so it may show a loss there isn't",
		"other_currency":    "the price of " + of + " is in another currency than the fief's lease",
		"no_calendar":       "OpenFief doesn't know the trading days of " + of,
		"price_disputed":    "two sources disagree on the price of " + of,
		"close_unconfirmed": "the latest price of " + of + " may still be corrected, and nothing newer came",
		"close_missing":     "a day's price of " + of + " never came",
		"no_history":        "what the fief held then was never stored",
		"flow_unvalued":     "cash left the fief, and what it was worth then isn't known",
	}[why]
	if !known {
		return "its value can't be worked out"
	}
	return said
}

// afterNoValue says what the owner can do about it.
func afterNoValue(why string) string {
	switch why {
	case "":
		return "Check the database's health."
	case "price_disputed":
		return "Compare the two prices and acknowledge the right one."
	case "no_price", "price_too_old", "price_before_buy", "close_unconfirmed", "close_missing":
		return "Check that prices arrive for everything it holds."
	}
	return "Look at the account at the broker."
}
