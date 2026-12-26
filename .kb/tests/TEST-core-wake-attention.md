---
title: The attention items of agents' wakes over what orchestration stores
status: active
sourceFile: cmd/core/wakeattention_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, the design session's readings of it, and the coordinator session's brief for the attention items of agent trading, 2026-12-24
  recorded_at: '2026-12-24T22:30:32.321Z'
id: TEST-core-wake-attention
type: test
---
An agent that is not stopped for five minutes, one that fails three wakes in a row, and what it is no longer told of once it works again.