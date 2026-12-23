---
title: Property test of the budget over 300 seeded random sequences of 60 operations
status: active
sourceFile: internal/fiefs/lease_property_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:54.347Z'
id: TEST-fiefs-budget-property
type: test
---
Draws reservations, fills, releases, sales, top-ups and lease changes from a seeded splitmix64 generator, some of them refused, and after every step checks that usage never exceeds the lease, that no part, reservation or available amount is negative, and that usage plus available is the lease. A failure names the seed, case and step.