---
title: Comparisons further apart than one may be old
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T08:06:04.954Z'
id: SCEN-execution-gateway-durations
type: scenario
---
Given a limit of 15 minutes on the age of a comparison
When the gateway is set up to compare every 16 minutes
Then it is refused.