---
title: Integration tests of the owner's answer to a kept fill
status: active
sourceFile: cmd/core/budgetledger_answers_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T14:45:01.511Z'
id: TEST-core-kept-fill-answers
type: test
---
On PostgreSQL: each kind of kept fill that the owner says isn't the fief's, booked outside any fief or on none, one that may be of two fiefs, answers that come together, the approval that names it, and the same fill reported again afterwards.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.