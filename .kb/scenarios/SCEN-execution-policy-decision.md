---
title: Given policy decisions of each outcome, then each carries a version and every deny names its rule
status: active
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:39.025Z'
id: SCEN-execution-policy-decision
type: scenario
---
Given decisions built for allow, deny and needs approval, when one lacks a policy version, a deny or needs-approval names no rule, a rule ID is empty or named twice, or the outcome is unknown, then it is refused with ErrInvalidDecision; and only an allow or a needs-approval takes the lease's reservation ID.

No rules engine exists yet; the decisions are built by hand in the test.