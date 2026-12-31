---
title: The owner's Agents toggle
status: active
sourceFile: internal/modelrouter/app/settings_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-212, D-256, D-261, D-300 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's brief on releasing the agents, 2026-12-31, and the author's answer of 2026-12-31 that the demo's played history may turn on the switch and the Ask box's toggle stays the owner's
  recorded_at: '2026-12-31T19:36:13.000Z'
id: TEST-models-agents-toggle
type: test
---
Over in-memory fakes: the owner's session turns the Agents toggle on and off, and each is stored.