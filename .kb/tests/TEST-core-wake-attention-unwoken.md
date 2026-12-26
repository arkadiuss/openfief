---
title: The owner is told of an agent that is never woken
status: active
sourceFile: cmd/core/wakeattention_unwoken_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on fiefs whose records can't be read, 2026-12-25
  recorded_at: '2026-12-26T00:48:57.000Z'
id: TEST-core-wake-attention-unwoken
type: test
---
No worker, a switch and a calendar that can't be read, a runner that starts no agent, a fief no wake could be planned for, one whose records make no sense and then can't be read at all, and agents that are to sleep, over PostgreSQL.