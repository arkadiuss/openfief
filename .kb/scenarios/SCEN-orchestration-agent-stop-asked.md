---
title: Given an agent that is awake, when its fief's agent is killed, then it is asked to stop until it has
status: active
origin:
  kind: agent
  ref: Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-27T05:05:09.000Z'
id: SCEN-orchestration-agent-stop-asked
type: scenario
---
Given an agent that is awake, when the owner kills it, then its calls are refused and the core asks it to stop. When it doesn't answer, as while its process starts again, then it is asked again each second for as long as a stop may take. When its plugin is uninstalled, then there is nothing to stop. When it can't be found for another reason, then it counts as running.