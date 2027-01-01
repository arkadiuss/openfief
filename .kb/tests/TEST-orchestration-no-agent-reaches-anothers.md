---
title: No agent reaches another's fief, intents or wakes
status: active
sourceFile: cmd/core/agentsweep_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The review of alpha.4 asked that no agent reaches another's fief, intents or wakes, for every agent RPC
  recorded_at: '2027-01-01T21:03:41.000Z'
id: TEST-orchestration-no-agent-reaches-anothers
type: test
---
Another agent, and another install of the same one, call every RPC of AgentToolsService naming the agent's wake: each is refused. From a wake of its own, on a fief of its own, another agent finds the first's intent to be one there isn't and lists none of it, and what it sends by the same ID is its own: the first's intents stay as they were. An RPC without a call fails the test.