---
title: A broker whose lists are never behind
status: active
origin:
  kind: agent
  ref: Coordinator session's findings from the review of the order gateway's audit and bounds, 2026-12-25
  recorded_at: '2026-12-25T17:00:45.732Z'
id: SCEN-execution-lag-of-zero
type: scenario
---
Given a broker connection that states a lag of 0
When the gateway fits its durations together
Then it works with a lag of one second
And no setting conflicts.