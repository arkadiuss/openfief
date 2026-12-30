---
title: In PostgreSQL, a deletion keeps the log, and races with a booking lose or hide nothing
status: active
sourceFile: internal/ledger/postgres/deletions_test.go
verification_scope: integration
origin:
  kind: agent
  recorded_at: '2026-10-31T14:35:05.426Z'
id: TEST-ledger-pg-deletions
type: test
---
Runs the ledger's Postgres store on a fresh database: the account holding a deposit is refused and an empty one goes; one whose transactions were all deleted, or that only balance assertion checks name, leaves the accounts while its versions and checks stay, and a later booking or check is refused; a deletion and a booking are interleaved in both orders with a wait on the row's lock seen in pg_locks, not a sleep; HasTransactionsFrom matches by source prefix.