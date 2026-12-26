---
title: The owner is told of an agent that is never woken
status: active
sourceFile: cmd/core/wakeattention_unwoken_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-260, D-272 and D-281 in section 4 of docs/DESIGN.md, with the coordinator session's findings of the second review of agent trading's attention items, 2026-12-25
  recorded_at: '2026-12-25T03:16:02.802Z'
id: TEST-core-wake-attention-unwoken
type: test
---
No worker, a switch and a calendar that can't be read, a runner that starts no agent, a fief no wake could be planned for, and agents that are to sleep, over PostgreSQL.