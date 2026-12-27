---
title: Given two installs or two fiefs, when each sends an intent under the same ID, then both are taken
status: active
origin:
  kind: agent
  ref: Author decision D-307 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T01:31:50.000Z'
id: SCEN-execution-sent-name-scoped
type: scenario
---
Given an agent's intent, when another install of the agent or the agent of another fief sends one under the same ID, then it is taken as a new one. When the same install sends it again for the same fief, then its ID is taken.