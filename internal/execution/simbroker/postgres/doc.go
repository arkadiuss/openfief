// Package postgres keeps the simulated broker's accounts (simbroker.Store) in
// PostgreSQL, in a schema of its own, simbroker, so that a restart or a second
// replica changes nothing of what the broker says.
//
// It works only in a database that carries the demo's marker (D-68). Every
// transaction, the migrations' included, looks for the marker first and keeps it
// from being removed until it ends, so the simulated broker never writes to an
// owner's own database. An account's transactions also need the marker to name the
// seed that the broker's prices are made with.
package postgres
