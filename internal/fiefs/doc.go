// Package fiefs is the fiefs bounded context: a fief (glossary: Fief), the
// revocable capital lease one agent gets from an offensive sleeve for one
// thesis, its lifecycle, and the arithmetic of its lease (glossary: Lease,
// Reservation, Budget), the one number GR-6 holds.
//
// None of this is decided. It follows proposals of
// docs/proposals/control-plane.md, each cited where it is used, and waits for
// the author's decision on them; until then nothing outside this package and
// its tests uses it:
//
//   - P-24, the fief lifecycle: Transition and the methods of Fief, with a
//     revoked fief's hand-over of its holdings to the owner.
//   - P-12, the lease accounting basis: Budget, P-11 (c)'s budget ledger for
//     one fief, with its usage and its available amount, gains that add no
//     buying power, losses and fees as one shortfall, and sale proceeds that
//     fill the shortfall first with whatever passes the lease swept to the
//     sleeve.
//   - P-13, reserve before approval: Budget.Reserve, Budget.ReserveSale,
//     Budget.Commit, Budget.Sell and Budget.Release. A fill is the broker's
//     fact: it is always booked, and one past its reservation or the lease
//     raises a Breach that suspends an active fief.
//   - P-26, the control-plane entities: the fields of Fief and Lease.
//
// The package is pure: no I/O, no clock, no logging. Amounts are
// kernel.Money, never float64, and an error never quotes an amount (GR-12).
// The word the brokers use for what a fief holds stays in their adapters: here
// it is the fief's holdings and their lots (ledger.Holding, ledger.Lot).
package fiefs
