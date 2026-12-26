---
title: The scripted agent's wakes
status: active
sourceFile: plugins/agent-scripted/agent_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-48, D-233, D-240, D-256, D-263 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the scripted agent, 2026-12-26
  recorded_at: '2026-12-26T21:21:57.000Z'
id: TEST-plugins-agent-scripted-wakes
type: test
---
Each script woken over HTTP by the stand-in core; a second wake of a day; wakes that only an event caused; every refusal of an intent and of a call; a lost answer; 50 intents none of which is answered before all are sent; and a stop.