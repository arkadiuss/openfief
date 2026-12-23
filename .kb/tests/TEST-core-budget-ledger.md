---
title: Integration tests of the budget ledger over PostgreSQL and the outbox
status: active
sourceFile: cmd/core/budgetledger_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T18:37:34.526Z'
id: TEST-core-budget-ledger
type: test
---
Drives fiefs from proposal to hand-over, sales, rejections, breaches, reactivations and settings over both contexts' stores, the core's joined pool and River's tables; makes every source and the outbox fail in turn and compares all rows; damages a row; checks the reservation's update guard by guard; reports a fill at each moment it isn't expected (budgetledger_fills_test.go) and with each kind of row it needs damaged (budgetledger_unreadable_test.go), or with what it names wrong (budgetledger_refused_test.go); corrects confirmed cancels, settles orders at what is booked and approves intents the rules check again (budgetledger_corrections_test.go); holds a kill of each scope against each change that gives authority (budgetledger_kills_test.go); and tries what the schemas' constraints must refuse.