---
title: Table tests of Valuation, and of the drawdown limit a fief's reactivation needs
status: active
sourceFile: internal/fiefs/valuation_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Rulings P-75, P-76 and P-78 to P-81 in docs/proposals/control-plane.md and D-267 in docs/DESIGN.md, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T11:39:42.746Z'
id: TEST-fiefs-valuation
type: test
---
Checks that money moving in or out of a fief leaves its fall in percent as it was (D-272), with the brief's worked amounts, the rounding and the drift over many flows, and that a suspended fief's reactivation needs a wide enough drawdown limit (D-267) and carries its mode and settings (D-270). Asked for in the coordinator session's brief of 2026-12-23. Unit tests over synthetic amounts; no broker or database.