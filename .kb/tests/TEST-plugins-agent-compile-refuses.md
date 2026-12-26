---
title: Compile refuses an agent with a way out
status: active
sourceFile: internal/plugins/agent_compile_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T15:38:48.000Z'
id: TEST-plugins-agent-compile-refuses
type: test
---
Effective permissions of an agent with another capability, a host, an in-cluster service, a Secret or tier T0, which no valid manifest gives, don't compile.