---
title: Given wakes no agent was reached in, when three failed, then no event is set aside and no agent is said to fail
status: active
origin:
  kind: agent
  ref: Author decisions D-211, D-212 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's answers on how long events and wakes are kept, 2026-12-25
  recorded_at: '2026-12-25T01:27:13.147Z'
id: SCEN-orchestration-blame
type: scenario
---
Given three wakes in a row for which the runner starts no agent, or whose core crashes first, when the next one starts, then it tells the agent of every event and the agent isn't named as failing. Given an agent that fails with the owner's feedback, then every next wake has it until one is done.