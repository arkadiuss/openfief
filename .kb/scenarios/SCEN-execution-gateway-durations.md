---
title: Comparisons further apart than one may be old
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway's settings and the bounds on what an agent and a broker name, 2026-12-25
  recorded_at: '2026-12-25T02:23:29.909Z'
id: SCEN-execution-gateway-durations
type: scenario
---
Given a limit of 15 minutes on the age of a comparison
When the gateway is set up to compare every 20 minutes
Then it works with a limit of 20 minutes, and says that the two conflict.