---
title: Given policy decisions of each outcome, then each carries a version and every deny names its rule
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:17.297Z'
id: SCEN-execution-policy-decision
type: scenario
---
Given decisions built for allow and deny, when one lacks a policy version, a deny names no rule, a rule ID is empty or named twice, or the outcome is neither, asking for the owner's approval included, then it is refused with ErrInvalidDecision; and only an allow takes the lease's reservation ID.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.