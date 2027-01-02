package views

import (
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// FiefRules bound what a fief's agent may do (docs/DESIGN.md D-240, D-242). What each may be is
// the fiefs context's to check.
type FiefRules struct {
	// Instruments are the ones it may buy.
	Instruments     []ledger.Instrument
	MayBuy, MaySell bool
	// LargestBuy is the most one buy may be worth.
	LargestBuy kernel.Money
	// Expires is the first moment its orders are no longer taken.
	Expires time.Time
	// BandPercent is how far from the latest quote a limit price may be, in percent of it.
	BandPercent kernel.Decimal
	// MaxOrders is how many orders it may send in Window.
	MaxOrders int
	Window    time.Duration
	// MinTurnover is the lowest average daily turnover of an instrument, zero for no such rule.
	MinTurnover kernel.Money
}

// FiefSettings are a fief's settings beside its rules (D-265). Ceiling is set only when the gains
// compound.
type FiefSettings struct {
	Gains         string
	Ceiling       kernel.Money
	DrawdownLimit kernel.Decimal
}

// FiefConditions are the owner's terms for a fief. Account may be empty when the fief names one, or
// its sleeve has only one that takes the mode.
type FiefConditions struct {
	Account  ledger.AccountID
	Mode     string
	Rules    FiefRules
	Settings FiefSettings
}

// FiefProposal is a fief the owner proposes with their terms. Its ID is made up by whoever sends it.
type FiefProposal struct {
	ID, Agent, Sleeve, Thesis string
	Lease                     kernel.Money
	Conditions                FiefConditions
}

// FiefReapproval is what a suspended fief goes on with (D-270). Restore adds to its lease just what
// losses and fees took from it.
type FiefReapproval struct {
	Mode          string
	DrawdownLimit kernel.Decimal
	Restore       bool
}

// FiefWakeSchedule is when a fief's agent wakes on its schedule: Cadence is "weekly", on
// Weekday, or "trading_day".
type FiefWakeSchedule struct {
	Cadence string
	Weekday time.Weekday
}

// FiefWakeSettings are what wakes a fief's agent (D-260, D-304).
type FiefWakeSettings struct {
	Schedule FiefWakeSchedule
	// OwnerSet says that the owner set the schedule, and Default is the one there is
	// without.
	OwnerSet bool
	Default  FiefWakeSchedule
	// EventWakes is how many wakes a day events may cause.
	EventWakes, DefaultEventWakes int
	// PriceMovePercent is how far a close has to move to wake the agent, nil for not at
	// all, which is the default, and SuggestedPriceMovePercent what a form suggests.
	PriceMovePercent          *kernel.Decimal
	SuggestedPriceMovePercent int
}

// FiefWakeChange is what the owner sets of the wake settings. A part that is nil stays.
type FiefWakeChange struct {
	Schedule   *FiefWakeSchedule
	EventWakes *int
	PriceMove  *FiefPriceMove
}

// FiefPriceMove is a price move to set: a percentage, or nil for none.
type FiefPriceMove struct{ Percent *kernel.Decimal }

// FiefChanged is what became of a change that may hold at once: it holds, or Approval is the request
// that waits for the owner.
type FiefChanged struct {
	Approval string
	// EndedOrders is how many waiting orders the change ended.
	EndedOrders int
	// Suspended says that the change suspended the fief.
	Suspended bool
}

// FiefChoices are what a new fief can be made of.
type FiefChoices struct {
	Theses []FiefChoiceThesis
	// Agents are the instances of the installed agents. AgentsUnknown says that nobody can say
	// which are.
	Agents        []string
	AgentsUnknown bool
	Sleeves       []FiefChoiceSleeve
	// SuggestedDrawdownLimit is the limit the form starts with, in percent.
	SuggestedDrawdownLimit kernel.Decimal
}

// FiefChoiceThesis is a thesis of the owner's.
type FiefChoiceThesis struct{ ID, Statement string }

// FiefChoiceSleeve is an offensive sleeve with its accounts.
type FiefChoiceSleeve struct {
	ID, Name string
	Accounts []FiefChoiceAccount
}

// FiefChoiceAccount is an account a fief can trade in.
type FiefChoiceAccount struct {
	ID, Name string
	// Connected is whether it has a trading connection.
	Connected bool
	// Free is the most a new lease can be in each currency with any. FreeUnknown says that it
	// can't be told now.
	Free        []kernel.Money
	FreeUnknown bool
}
