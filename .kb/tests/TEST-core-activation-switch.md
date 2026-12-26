---
title: No fief becomes active while agents are off, by either way
status: active
sourceFile: cmd/core/agents_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The coordinator session's brief on wiring the agents' rights, 2026-12-24
  recorded_at: '2026-12-25T13:28:26.084Z'
id: TEST-core-activation-switch
type: test
---
Under task test:pg, over the real stores: the first activation and the owner's reactivation are refused with the switch off, the toggle off, a setting that can't be read and no switch wired, and pass with both on, asking SpiceDB nothing; an active fief keeps its state when the toggle goes off.