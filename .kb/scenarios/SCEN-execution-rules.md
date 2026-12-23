---
title: Given a fief's rules and their parameters, when an intent is evaluated, then a deny beats a needs-approval, which beats an allow, each naming its rules, and a failing rule fails closed
status: active
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:10.353Z'
id: SCEN-execution-rules
type: scenario
---
Given rules that allow, need the owner or deny, when an intent is evaluated, then no rule or only allows give an allow naming every rule, a needs-approval among allows gives a needs-approval naming it, and any deny gives a deny naming every rule that denied; a rule that fails, decides outside the three outcomes, has no ID or version, or shares an ID gives ErrInvalidDecision; a rule reads the parameters the owner set for it and the fief.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.