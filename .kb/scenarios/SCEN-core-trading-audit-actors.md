---
title: An entry says who made the change
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:17:05.627Z'
id: SCEN-core-trading-audit-actors
type: scenario
---
Given changes made by the owner in a session, by an agent, by what the broker reported and by the core's rules, when they are entered, then each entry names the one who made it, and one made on an approval names the core and the approval.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.