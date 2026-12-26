---
title: The owner is told of an agent that is never woken
status: active
sourceFile: cmd/core/wakeattention_unwoken_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on a fief that isn't its agent's, 2026-12-26
  recorded_at: '2026-12-26T14:32:16.000Z'
id: TEST-core-wake-attention-unwoken
type: test
---
No worker, a switch and a calendar that can't be read, a runner that starts no agent, a fief no wake could be planned for, one whose records make no sense and then can't be read at all, one whose agent was replaced, and agents that are to sleep, over PostgreSQL.