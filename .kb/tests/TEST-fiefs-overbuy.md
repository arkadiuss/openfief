---
title: Table tests of the exit-fee reserve of units bought past their reservation
status: active
sourceFile: internal/fiefs/overbuy_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-235, D-236, D-239, D-246, D-247, D-249, D-265 and D-267 to D-274 in docs/DESIGN.md as c35f7ad2 adopts them, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T15:08:11.034Z'
id: TEST-fiefs-overbuy
type: test
---
Books fills past and after their reservation, with and without a fee schedule, and sells every holding of a fief over its lease through the owner's sell-all.