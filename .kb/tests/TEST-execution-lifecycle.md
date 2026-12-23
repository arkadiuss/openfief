---
title: Table tests of execution.Transition, OrderTransition and OrderStart over every pair of D-249's states and events
status: active
sourceFile: internal/execution/lifecycle_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:10.622Z'
id: TEST-execution-lifecycle
type: test
---
Checks every triple of a mode, an intent state and an event against the edges each mode draws, every pair of an order state and an event against the order machine's fifteen edges, and every pair of a route and an event against the three edges from a routed intent to its order, all written out in the test, and that every other one is refused with a *TransitionError or *OrderTransitionError naming it; counts the edges and checks the final states have none out.