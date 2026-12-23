---
title: Table tests of NewPolicyDecision, WithReservation and Policy.Evaluate
status: active
sourceFile: internal/execution/policy_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:09.906Z'
id: TEST-execution-policy
type: test
---
Builds decisions of every outcome with and without rules, version and duplicate or empty rule IDs and checks which are refused with ErrInvalidDecision, an outcome that asks for the owner's approval among them; checks that a reservation is named only by an allow and that the original decision is left unchanged. Evaluates policies whose rules allow, deny, fail, decide outside the set, lack an ID or version or share an ID, and checks the outcome, the rules it names and that a rule reads its own parameters and the fief.