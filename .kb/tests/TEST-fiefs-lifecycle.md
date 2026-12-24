---
title: Table tests of fiefs.Transition over every pair of D-239's states and events
status: active
sourceFile: internal/fiefs/lifecycle_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:11.345Z'
id: TEST-fiefs-lifecycle
type: test
---
Checks every pair of a fief state and an event against D-239's edges and a suspended fief's lowered mode and tightened setting, seventeen in all, written out in the test so it does not read the table it checks, and that every other pair, including unknown states and events, is refused with a *TransitionError; also counts the edges and checks final states have none out. A false pass would need the test's own copy of the diagram to drift together with the code.