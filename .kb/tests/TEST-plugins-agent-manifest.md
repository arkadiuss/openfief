---
title: An agent's manifest and workload reach the core alone
status: active
sourceFile: internal/plugins/agent_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T15:38:48.000Z'
id: TEST-plugins-agent-manifest
type: test
---
An agent's manifest with a host, a host from its config, an in-cluster service, a Secret, another capability, a browser path or tier T0 is refused naming the field; one that asks for none compiles to the core alone under a grant that approves everything.