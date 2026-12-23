// Package fiefs is the fiefs bounded context: a fief (glossary: Fief), the
// revocable capital lease one agent gets from the offensive sleeve for one
// thesis, its lifecycle, and the arithmetic of its lease (glossary: Lease,
// Reservation, Budget), the one number GR-6 holds.
//
// None of this is decided. It follows proposals of
// docs/proposals/control-plane.md, each cited where it is used, and waits for
// the author's decision on them; until then nothing outside this package and
// its tests uses it:
//
//   - P-24, the fief lifecycle: Transition and the methods of Fief.
//   - P-12, the lease accounting basis: Budget, P-11 (c)'s budget ledger for
//     one fief, with its usage and its available amount, gains that add no
//     buying power, and proceeds returned up to the lease with the excess
//     swept to the sleeve.
//   - P-13, reserve before approval: Budget.Reserve, Budget.Commit and
//     Budget.Release.
//   - P-26, the control-plane entities: the fields of Fief and Lease.
//
// The package is pure: no I/O, no clock, no logging. Amounts are
// kernel.Money, never float64, and an error never quotes an amount (GR-12).
// The word the brokers use for what a fief holds stays in their adapters: here
// it is the fief's holdings and their lots (ledger.Holding, ledger.Lot).
package fiefs
