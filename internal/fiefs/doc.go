// Package fiefs is the fiefs bounded context: a fief (glossary: Fief), the
// revocable capital lease one agent gets from an offensive sleeve for one
// thesis, its lifecycle, and the arithmetic of its lease (glossary: Lease,
// Reservation, Budget), the one number GR-6 holds.
//
// It follows the decisions of DESIGN.md section 4.2 and 4.3, each cited where
// it is used; the finer points they leave open are exploratory requirements in
// kibi. Nothing outside this package, internal/execution and their tests uses
// it yet:
//
//   - D-239, the fief lifecycle: Transition and the methods of Fief, with a
//     revoked fief's hand-over of its holdings to the owner and a suspended
//     fief's reactivation, each once every one of its orders is confirmed
//     done and no reservation is open, the reactivation refused while a
//     holding lacks its exit-fee reserve (Budget.ExitShortfalls) unless the
//     step restores it (Fief.ReapproveWith).
//   - D-275 and D-276, an approval not yet acted on that a kill or the removal
//     of its passkey voids: an approved fief is proposed again
//     (Fief.VoidApproval). A kill as a state that stands until the owner clears
//     it isn't built.
//   - D-235, the fief's mode (Mode, Fief.ChangeMode, with D-268's effect on
//     open intents), D-269, the modes an account allows (Mode.AllowedOn),
//     D-265, its settings after approval (Settings, Fief.ChangeSettings),
//     D-270, both while the fief is suspended, and D-244, the owner's passkey approval (Approval)
//     a new fief, a lease change, a raise of the mode, a loosened setting, a
//     reactivation and a sell-all need.
//   - D-236 and D-237, the lease accounting basis: Budget, D-241's budget
//     ledger for one fief, with its usage and its available amount, at cost
//     in one currency, losses and fees as one shortfall, and sale proceeds
//     that fill the shortfall first, with whatever passes the lease swept to
//     the sleeve, or for a fief whose gains compound, raising the lease up to
//     its ceiling first (Gains).
//   - D-245, D-246 and D-266, the owner's sell-all of a suspended or revoked
//     fief (Fief.SellAll), priced below the latest quote (SalePrice), and the
//     drawdown limit (Fief.CheckDrawdown), which suspends a fief and asks for
//     an attention item offering one.
//   - D-267, the peak that is never reset (Valuation) and the wider drawdown
//     limit a reactivation needs, and D-272: the fall is
//     measured per unit, so money in or out doesn't move it (Valuation.Flow).
//   - D-241, reserve before approval: Budget.Reserve, Budget.ReserveSale,
//     Budget.Commit, Budget.Sell, Budget.ReleaseUnfilled and Budget.Release,
//     with the round trip reserved: a buy reserves at least a FeeSchedule's
//     fee for its units, whatever the agent estimated, and the exit-fee
//     reserve of its units as the FeeSchedule the caller passes in
//     estimates, which stays
//     with the holding while the fief holds them and pays a sale's fee first,
//     so a sale reserves only what its estimated fee is more than its units'
//     share of it, nothing offset by expected proceeds. A fill is the
//     broker's fact, one record keyed by its execution ID: it is booked once,
//     and one past its reservation, the lease, the fee schedule or the fief's
//     holdings raises a Breach, a closed set, that suspends an active fief for
//     a lease breach or a reconciliation mismatch (SuspensionFor), but for
//     fees of the order that the schedule explains, which suspend nothing
//     (BreachFeePastReservation, D-247); the fief
//     keeps every breach on its history (Fief.Breaches). A release never
//     raises the usage, so a cancel never breaches.
//   - P-26, the control-plane entities, still a proposal: the fields of Fief
//     and Lease.
//
// The package is pure: no I/O, no clock, no logging. Amounts are
// kernel.Money, never float64, and an error never quotes an amount (GR-12).
// The word the brokers use for what a fief holds stays in their adapters: here
// it is the fief's holdings and their lots (ledger.Holding, ledger.Lot).
package fiefs
