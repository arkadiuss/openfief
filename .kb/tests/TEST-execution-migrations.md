---
title: Test that the execution context's embedded migrations are numbered without a gap
status: active
sourceFile: internal/execution/postgres/migrations_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:42.967Z'
id: TEST-execution-migrations
type: test
---
Loads the embedded migrations without a database and checks that their versions run from 1 with no gap, so a merge that adds a taken number fails before the core starts.