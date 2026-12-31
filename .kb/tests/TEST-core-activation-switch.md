---
title: No fief becomes active while agents are off, by either way
status: active
sourceFile: cmd/core/agents_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-261 in section 4 of docs/DESIGN.md, with the coordinator session's brief on walking the path of the agent's end-to-end test, 2026-12-31
  recorded_at: '2026-12-31T18:25:17.000Z'
id: TEST-core-activation-switch
type: test
---
Under task test:pg, over the real stores: the first activation and the owner's reactivation are refused with the switch off, the toggle off, a setting that can't be read and no switch wired, and pass with both on, asking SpiceDB nothing, whichever way the core wraps it: watched, waiting for its key, and both at once, as serve has it; an active fief keeps its state when the toggle goes off.