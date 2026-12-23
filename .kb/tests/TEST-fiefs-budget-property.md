---
title: Property test of the budget over 300 seeded random sequences of 60 operations
status: active
sourceFile: internal/fiefs/lease_property_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:37.897Z'
id: TEST-fiefs-budget-property
type: test
---
Draws reservations, sale reservations, fills, sales (some past the holdings), repeated fills, releases, releases of an unfilled part, top-ups and lease changes from a seeded splitmix64 generator, some of them refused and some fills breaching, and after every step checks that no part, reservation or holding is negative, that no request takes the usage past the lease, that a fill's booking reports a past-lease breach exactly when the usage passes the lease, that a release reports one exactly when it raises the usage past the lease, that a repeated fill changes nothing, and that within the lease usage plus available is the lease. A failure names the seed, case and step.