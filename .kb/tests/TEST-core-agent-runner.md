---
title: The core wakes an agent that the SDK serves
status: active
sourceFile: cmd/core/agentrunner_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-27T05:05:09.000Z'
id: TEST-core-agent-runner
type: test
---
Over PostgreSQL and the simulated broker: an agent built with the SDK is woken over the contract, reads its fief and buys, and starts nothing when it is called again; one that is awake is killed and stops. Over a fake cluster: where an agent's plugin is. And the shortest time a core that trades may have to shut down.