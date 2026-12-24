---
title: A cancel without the database
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T08:18:54.261Z'
id: SCEN-execution-every-cancel-goes-out
type: scenario
---
Given an agent's order open at the broker and a database that is gone
When the agent withdraws the intent
Then the broker is asked to cancel that order and no other, and the agent is told what failed.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.