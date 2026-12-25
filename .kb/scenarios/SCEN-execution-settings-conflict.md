---
title: A core starts with settings that conflict while an order is open
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway's settings and the bounds on what an agent and a broker name, 2026-12-25
  recorded_at: '2026-12-25T02:23:37.934Z'
id: SCEN-execution-settings-conflict
type: scenario
---
Given an agent's order open at the broker and another routed and not sent
When the core starts with a comparison less often than the owner's limit allows
Then no new intent is taken and the routed order waits
And a fill of the open order is booked and the account compared
And a kill cancels the open order.