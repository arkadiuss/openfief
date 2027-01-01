// Package postgres keeps the fiefs' schedules, their events and their agents'
// wakes in PostgreSQL, in the orchestration schema that Migrate creates
// (docs/DESIGN.md D-55, D-260).
//
// A fief's row is the lock every decision on its wakes is made under, and an index
// lets a fief have one open wake only, so several replicas never wake an agent twice.
//
// The agents' reviews are only ever added: the database refuses to change or delete one
// (D-298).
package postgres
