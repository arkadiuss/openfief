---
title: The objects of an agent
status: active
sourceFile: internal/plugins/operator/agent_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T15:38:48.000Z'
id: TEST-operator-agent-objects
type: test
---
An agent's NetworkPolicy has one egress rule, to the core's plugin port, and its pod mounts no Secret, no Kubernetes API token and no token but the core's, and isn't told of the egress proxy.