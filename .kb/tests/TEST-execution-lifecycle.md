---
title: Table tests of execution.Transition, OrderTransition and OrderStart over every pair of P-25's states and events
status: active
sourceFile: internal/execution/lifecycle_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:37.097Z'
id: TEST-execution-lifecycle
type: test
---
Checks every pair of an intent state and an event against the intent machine's eleven edges, every pair of an order state and an event against the order machine's thirteen edges, and every event against the three edges from a routed intent to its order, all written out in the test, and that every other pair is refused with a *TransitionError or *OrderTransitionError naming it; counts the edges and checks the final states have none out.