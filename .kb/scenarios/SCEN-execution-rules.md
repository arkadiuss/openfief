---
title: Given a fief's rules and their parameters, when an intent is evaluated, then a deny beats an allow, each naming its rules, and a failing rule fails closed
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:18.000Z'
id: SCEN-execution-rules
type: scenario
---
Given rules that allow or deny, when an intent is evaluated, then only allows give an allow naming every rule, and any deny gives a deny naming every rule that denied; a rule that fails, decides anything but allow or deny, has no ID or version, or shares an ID, and a policy with no rules, give ErrInvalidDecision; a rule reads the parameters the owner set for it and the fief.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.