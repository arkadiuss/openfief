---
title: Table tests of the decision on a wake
status: active
sourceFile: internal/orchestration/decide_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on a fief that isn't its agent's, 2026-12-26
  recorded_at: '2026-12-26T14:32:16.000Z'
id: TEST-orchestration-decide
type: test
---
What keeps an agent asleep, with every state of a fief and whether it is the agent's; what starts, waits or is held in each situation; which waiting events a block holds; events and wake transitions that are refused; and a wake's limits.