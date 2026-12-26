---
title: Given a wake was recorded, when its agent names it, then it is found among the agent's own fief's only
status: active
origin:
  kind: agent
  ref: Author decision D-253 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T21:23:34.000Z'
id: SCEN-orchestration-wake-name
type: scenario
---
Given a wake was recorded, then it has a random name. When the fief's agent asks for it by that name, then it is found. When another fief's agent does, or the name is made up, then both get the same answer.