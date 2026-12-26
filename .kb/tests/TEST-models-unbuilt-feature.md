---
title: A feature nothing runs can't be turned on
status: active
sourceFile: internal/modelrouter/app/settings_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The security review's note on the Agents toggle, 2026-12-24
  recorded_at: '2026-12-25T15:37:27.332Z'
id: TEST-models-unbuilt-feature
type: test
---
Over in-memory fakes: turning the agents on is refused with a reason of its own and stores nothing, and turning them off works; over Connect the refusal is a failed precondition.