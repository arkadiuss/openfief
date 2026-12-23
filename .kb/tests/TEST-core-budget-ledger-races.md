---
title: Concurrency tests of the budget ledger over PostgreSQL
status: active
sourceFile: cmd/core/budgetledger_race_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T13:26:38.199Z'
id: TEST-core-budget-ledger-races
type: test
---
Races 50 buys for a 5,000 PLN lease, sales of the same units, intents under a rate limit, a kill and a lowered mode against reservations, a global kill against activations and reapprovals, a fill against a cancel, and approvals for the same sleeve's cash, each over several runs, on real PostgreSQL connections.