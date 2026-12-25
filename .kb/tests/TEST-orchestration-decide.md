---
title: Table tests of the decision on a wake
status: active
sourceFile: internal/orchestration/decide_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:44:52.867Z'
id: TEST-orchestration-decide
type: test
---
What keeps an agent asleep, with every state of a fief; what starts, waits or is held in each situation; events and wake transitions that are refused; and a wake's limits.