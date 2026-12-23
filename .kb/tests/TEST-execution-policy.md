---
title: Table tests of NewPolicyDecision and WithReservation
status: active
sourceFile: internal/execution/policy_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:13:02.052Z'
id: TEST-execution-policy
type: test
---
Builds decisions of every outcome with and without rules, version and duplicate or empty rule IDs and checks which are refused with ErrInvalidDecision; checks that a reservation is named only by an allow or needs-approval and that the original decision is left unchanged.