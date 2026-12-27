---
title: Given a wake that starts, when the core calls the agent, then the agent hears the wake's name alone
status: active
origin:
  kind: agent
  ref: Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-27T05:05:09.000Z'
id: SCEN-orchestration-agent-reached
type: scenario
---
Given an agent, when the core wakes it, then it is given the wake's name and the core's own token, and reads the rest from the core. When it says that it is awake and ends its call, then the wake is done. When it says nothing within a minute, then it wasn't started. When it fails, then the core keeps the code and none of its text. When it is called again after its wake ended, then it starts nothing.