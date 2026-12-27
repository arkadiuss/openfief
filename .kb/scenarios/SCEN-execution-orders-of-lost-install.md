---
title: Given an agent's order that no broker has, when the agent is installed again, then the order ends and its reservation is released
status: active
origin:
  kind: agent
  ref: Author decision D-307 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T01:31:50.000Z'
id: SCEN-execution-orders-of-lost-install
type: scenario
---
Given orders of an agent in each state, when its plugin is installed again, then those that no broker has are refused and what they held is free, also once the fief is leased to the new install. Orders at the broker, those placed by hand and the owner's own sale stay. Given that nobody can tell which agents are installed, then nothing is sent and nothing released.