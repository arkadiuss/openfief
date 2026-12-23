// Package execution is the execution bounded context: an agent's intent to
// trade (glossary: Intent), the broker order the gateway makes of it
// (glossary: Order), its fills (glossary: Fill) and the policy decision on it
// (glossary: Policy decision).
//
// It follows the decisions of DESIGN.md section 4.3, each cited where it is
// used; the finer points they leave open are exploratory requirements in kibi.
// Nothing outside this package and its tests uses it yet:
//
//   - D-249, the intent, order and fill lifecycle, as two machines linked by
//     the order, the intent's path following the mode its fief has at each
//     step (D-235): the intent's (Transition and the methods of Intent), until
//     it is routed or its reservation released, and the order's
//     (OrderTransition and the methods of Order), from the broker's answer
//     until its fills are reconciled. A fill is the broker's fact, keyed by
//     its execution ID: it is booked once, also before the broker's
//     acceptance or after its rejection (Intent.Fill), and after the order's
//     cancel confirmation, final fill or commit, and one past the limit, the order's
//     remaining units or what the cancel confirmed filled raises a breach for
//     the fief (fiefs.Breach).
//   - P-82, an order the broker over-reports, still a proposal: a later
//     confirmation corrects an earlier one (Order.Correct), and the owner
//     settles an order whose confirmed fills never come at what is booked
//     (Order.SettleAtBooked).
//   - P-85, the rules checked again when the owner approves an intent that
//     waited, still a proposal (Intent.Approve, Policy.EvaluateAtRouting).
//   - P-71, the last close as the price band's quote, still a proposal
//     (BuiltInRules, PolicyDecision.BandQuote; fiefs.Quote says what a price is).
//   - D-268 and D-269: a changed mode's effect on the intents not yet routed,
//     and none waiting when a fief leaves manual (ChangeMode).
//   - P-26, the control-plane entities, still a proposal: the fields of
//     Intent, Order, Fill and PolicyDecision.
//   - D-242, limit orders only: an intent always carries a limit price,
//     so a market order cannot be expressed.
//
// D-242's rules are Rule values a Policy evaluates into a PolicyDecision,
// which names the rules that made it and the rule set's version. NewPolicy
// makes a fief's policy of the six rule types that ship with OpenFief
// (BuiltInRules) and the owner's parameters; minimum liquidity averages 20
// trading days (D-273). SellAll makes the sale intents of the owner's sell-all
// (D-245, D-266), which the fief's mode doesn't apply to (D-271), and UnsoldOf
// says what their orders left unsold.
//
// The package is pure: no I/O, no clock, no logging. Amounts and prices are
// kernel.Money, quantities kernel.Quantity, never float64, and an error never
// quotes an amount (GR-12). A fief's holdings are ledger.Holding and
// ledger.Lot; the brokers' word for them stays in their adapters.
package execution
