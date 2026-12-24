---
title: An order whose end nobody reported
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, sixth round, after the fifth review and D-293, 2026-12-24
  recorded_at: '2026-12-24T09:52:39.003Z'
id: SCEN-execution-lost-end
type: scenario
---
Given an order that an agent withdraws and the broker cancels
When the event of it is lost, and the broker's list has shown the order done for as long as an event may take
Then the order is ended from the list, its money is free, and the fief goes on
And units the list counts as filled that never came stay reserved, and suspend the fief when they stay away.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.