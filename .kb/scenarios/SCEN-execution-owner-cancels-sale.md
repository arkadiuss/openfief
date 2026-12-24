---
title: The owner cancels a sale under a kill
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T07:54:44.842Z'
id: SCEN-execution-owner-cancels-sale
type: scenario
---
Given a kill that stands and a sale of the owner's that it left open
When the owner cancels that sale
Then the broker is asked to cancel it, what is unsold stays with the fief, and the kill stands as before.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.