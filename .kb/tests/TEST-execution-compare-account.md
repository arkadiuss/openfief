---
title: Unit tests of the exact comparison of an account
status: active
sourceFile: internal/execution/account_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T12:54:47.993Z'
id: TEST-execution-compare-account
type: test
---
Units and cash more and fewer than the ledger has, with and without the fiefs whole; what an order or a trade that one side alone has explains; an account that is short by the ledger itself; a direct order; and what of an account is a fief's.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.