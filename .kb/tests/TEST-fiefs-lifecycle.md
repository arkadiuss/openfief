---
title: Table tests of fiefs.Transition over every pair of P-24's states and events
status: active
sourceFile: internal/fiefs/lifecycle_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:45.216Z'
id: TEST-fiefs-lifecycle
type: test
---
Checks every pair of a fief state and an event against P-24's twelve edges, written out in the test so it does not read the table it checks, and that every other pair, including unknown states and events, is refused with a *TransitionError; also counts the edges and checks final states have none out. A false pass would need the test's own copy of the diagram to drift from P-24 together with the code.