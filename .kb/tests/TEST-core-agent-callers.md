---
title: Which install of an agent calls
status: active
sourceFile: cmd/core/agentcallers_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:58:11.000Z'
id: TEST-core-agent-callers
type: test
---
Over a fake cluster: the token of an agent, of an earlier install, a view, a plugin granted nothing, one being uninstalled, one that isn't there, the core, nobody and a script token; and an install the watch doesn't know yet. The codes of a refused intent, and what each state of an intent and its order is told as.