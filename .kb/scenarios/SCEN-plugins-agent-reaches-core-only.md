---
title: Given an agent plugin, when it asks for a way out other than the core, then it is refused
status: active
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T15:38:48.000Z'
id: SCEN-plugins-agent-reaches-core-only
type: scenario
---
Given a plugin whose manifest has the agent capability, when the manifest also asks for a host, an in-cluster service, a Secret, another capability or tier T0, then it is refused and nothing is deployed. Given a manifest that asks for none of them, when its grant approves all of them, then its pod reaches the core's plugin port alone and holds no Secret.