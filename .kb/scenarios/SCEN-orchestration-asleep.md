---
title: Given agents switched off, a kill or an unknown switch, when a wake is due and events arrive, then nobody is woken
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:44:53.787Z'
id: SCEN-orchestration-asleep
type: scenario
---
Given agents are switched off, a kill stands, the fief is suspended or the core doesn't run on SpiceDB, when a scheduled wake is due and events arrive, then nobody is woken, and once that has passed nobody is woken until the next cause, whose wake takes the events. Given the switch can't be read, when an event arrives, then nobody is woken, and once it can be read the event wakes the agent. Given a recorded wake, when a kill begins before it starts, then it ends as failed and never starts.