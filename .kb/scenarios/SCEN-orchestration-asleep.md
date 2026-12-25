---
title: Given agents switched off, a kill or an unknown switch, when a wake is due and events arrive, then nobody is woken
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25
  recorded_at: '2026-12-25T11:52:05.000Z'
id: SCEN-orchestration-asleep
type: scenario
---
Given agents are switched off, a kill stands, the fief is suspended or the core doesn't run on SpiceDB, when a scheduled wake is due and events arrive, then nobody is woken, and once that has passed nobody is woken until the next cause, whose wake takes the events. Given the switch can't be read, when an event arrives, then nobody is woken, and once it can be read the event wakes the agent. Given a recorded wake, when a kill begins before it starts, then it ends as failed and never starts. Given an agent that runs, when agents are switched off or the core no longer runs on SpiceDB, then the next look has it stopped and its wake ends as failed for that. Given a core paused between asking and starting, when the switch went off meanwhile, then no agent starts. Given an event that arrives as the switch is read as off, when the switch is on again, then it wakes the agent.