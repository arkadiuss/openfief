// Package postgres keeps the fiefs and the budget ledger of their leases in
// PostgreSQL, in the fiefs schema that Migrate creates (docs/DESIGN.md D-55,
// D-241).
//
// The fief's row is its lock and its total: Store.Lock holds it for every
// change, and Store.Reserve, a reservation, is one conditional update of it.
// What the domain keeps in a budget is spread over the tables, and reading it
// back checks that the parts still add up, so a fief that was damaged refuses
// everything rather than reserving from wrong figures (D-248).
package postgres
