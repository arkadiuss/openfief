---
title: Unit tests of what lets the owner settle orders
status: active
sourceFile: internal/execution/settlement_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T13:39:23.262Z'
id: TEST-execution-settlement
type: test
---
Units and cash that match the ledger or not, what could hide a fill, and which other orders have to be settled in the same step.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.