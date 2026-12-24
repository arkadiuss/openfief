---
title: Property and table tests of recording and restoring a budget
status: active
sourceFile: internal/fiefs/record_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:42.613Z'
id: TEST-fiefs-budget-record
type: test
---
Records and restores the budget after every step of 300 seeded random sequences, carries on with the restored one and checks the invariants and that the records are the same; and refuses twelve damaged records.