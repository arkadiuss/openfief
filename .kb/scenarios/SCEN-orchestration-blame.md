---
title: Given wakes no agent was reached in, when three failed, then no event is set aside and no agent is said to fail
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25
  recorded_at: '2026-12-25T11:52:05.000Z'
id: SCEN-orchestration-blame
type: scenario
---
Given three wakes in a row for which the runner starts no agent, or whose core crashes first, when the next one starts, then it tells the agent of every event and the agent isn't named as failing.