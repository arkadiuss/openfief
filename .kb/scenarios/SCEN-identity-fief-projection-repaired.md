---
title: SpiceDB holds every fief as stored again after an outage
status: active
origin:
  kind: agent
  ref: The coordinator session's brief on wiring the agents' rights, 2026-12-24
  recorded_at: '2026-12-25T15:29:42.630Z'
id: SCEN-identity-fief-projection-repaired
type: scenario
---
Given a fief whose write to SpiceDB was lost and one SpiceDB still holds that isn't stored so, when the core reconciles, then SpiceDB holds exactly the stored fiefs. Until then every check on the missing one is refused.