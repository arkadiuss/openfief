---
title: Waking and stopping an agent over the contract
status: active
sourceFile: internal/orchestration/connectrpc/runner_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-27T05:05:09.000Z'
id: TEST-orchestration-agent-runner
type: test
---
An agent's service that ends its wake in each way, says too much, says nothing or goes on; one that fails its first stops or all; and one whose plugin is gone or can't be found. No error has the agent's text.