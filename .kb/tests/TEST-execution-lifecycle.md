---
title: Table tests of execution.Transition over every pair of P-25's states and events
status: active
sourceFile: internal/execution/lifecycle_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:56.400Z'
id: TEST-execution-lifecycle
type: test
---
Checks every pair of an intent state and an event against P-25's twenty-three edges, written out in the test, and that every other pair is refused with a *TransitionError naming it; counts the edges and checks the final states have none out.