---
title: Given three accounts without data, when the owner opens the overview, then it lists each with its next step in place of the total
status: active
origin:
  kind: agent
  ref: Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T18:24:29.148Z'
id: SCEN-ui-first-data-steps
type: scenario
---
Given three accounts without data, then the overview names the step of each and marks the first the owner has to take. Given one of them has data, then the usual cards show. Given a viewer, then the accounts they may see show without a step, also when an account they may not see has data. Given the wizard, then its last step ticks the account with data. Given an account that has data, then the overview reads no further account to tell.

Amounts and instruments are synthetic.