---
title: Table tests of NewPolicyDecision, WithReservation and Policy.Evaluate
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
Builds decisions of every outcome with and without rules, version and duplicate or empty rule IDs and checks which are refused with ErrInvalidDecision; checks that a reservation is named only by an allow or needs-approval and that the original decision is left unchanged. Evaluates policies whose rules allow, need the owner, deny, fail, decide outside the set, lack an ID or version or share an ID, and checks the outcome, the rules it names and that a rule reads its own parameters and the fief.