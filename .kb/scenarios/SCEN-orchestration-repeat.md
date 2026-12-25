---
title: Given a wake that reached no agent, when nothing known was in its way, then it is tried again within its day
status: active
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the wakes and the design session's reading of a kill's events, 2026-12-25
  recorded_at: '2026-12-25T06:32:00.000Z'
id: SCEN-orchestration-repeat
type: scenario
---
Given a weekly wake whose core is replaced before the agent is awake, then it starts again after five minutes, and after fifteen more if no agent starts, with its events and what happened since. Given three tries that reached nobody, then no other follows, the fief is named for the owner, and its events go with the next wake. Given a kill, a switch that is off or a cap of none in the pause, then there is no other try, also once that is over. Given the next close, then its wake takes the place of the try. Given a wake whose agent was awake when its core crashed, then it is not tried again.