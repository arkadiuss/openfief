---
title: Integration tests of the budget ledger over PostgreSQL and the outbox
status: active
sourceFile: cmd/core/budgetledger_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-24T00:17:08.100Z'
id: TEST-core-budget-ledger
type: test
---
Drives fiefs from proposal to hand-over, sales, rejections, breaches, reactivations and settings over both contexts' stores, the core's joined pool and River's tables; makes every source and the outbox fail in turn and compares all rows; damages a row; checks the reservation's update guard by guard; reports a fill at each moment it isn't expected (budgetledger_fills_test.go) and with each kind of row it needs damaged (budgetledger_unreadable_test.go), or with what it names or charges wrong (budgetledger_refused_test.go); corrects confirmed cancels, settles orders at what is booked and approves intents the rules check again (budgetledger_corrections_test.go); holds each change that gives authority open against a kill of each scope and tries it once the kill is recorded (budgetledger_kills_test.go), or past the kill's patience, with a fief held or its caller gone (budgetledger_killsteps_test.go); uses each approval twice (budgetledger_approvals_test.go); changes rules, quotes, clocks and leases between the reading and the transaction and stops fiefs with damaged intents (budgetledger_recheck_test.go); and tries what the schemas' constraints must refuse.