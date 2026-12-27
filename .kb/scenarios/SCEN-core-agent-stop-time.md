---
title: Given a core that trades, when its shutdown is shorter than a stop, then it doesn't start
status: active
origin:
  kind: agent
  ref: Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-27T05:05:09.000Z'
id: SCEN-core-agent-stop-time
type: scenario
---
Given --trading=simulated, when --shutdown-timeout is less than the time to stop an agent and to store how its wake ended, then the core doesn't start and says how long it has to be. Given the default or trading off, then it starts.