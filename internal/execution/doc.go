// Package execution is the execution bounded context: an agent's intent to
// trade (glossary: Intent), the broker order the gateway makes of it
// (glossary: Order), its fills (glossary: Fill) and the policy decision on it
// (glossary: Policy decision).
//
// None of this is decided. It follows proposals of
// docs/proposals/control-plane.md, each cited where it is used, and waits for
// the author's decision on them; until then nothing outside this package and
// its tests uses it:
//
//   - P-25, the intent, order and fill lifecycle, as two machines linked by
//     the order: the intent's (Transition and the methods of Intent), until
//     it is routed or its reservation released, and the order's
//     (OrderTransition and the methods of Order), from the broker's answer
//     until its fills are reconciled. A fill is the broker's fact, keyed by
//     its execution ID: it is booked once, also after the order's cancel
//     confirmation or final fill, and one past the limit, the order's
//     remaining units or what the cancel confirmed filled raises a breach for
//     the fief (fiefs.Breach).
//   - P-26, the control-plane entities: the fields of Intent, Order, Fill and
//     PolicyDecision.
//   - P-11 (d), limit orders only: an intent always carries a limit price,
//     so a market order cannot be expressed.
//
// PolicyDecision is only the value the policy engine returns, with its rule
// IDs and policy version; the engine itself (P-11 (d)) is not built.
//
// The package is pure: no I/O, no clock, no logging. Amounts and prices are
// kernel.Money, quantities kernel.Quantity, never float64, and an error never
// quotes an amount (GR-12). A fief's holdings are ledger.Holding and
// ledger.Lot; the brokers' word for them stays in their adapters.
package execution
