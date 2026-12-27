---
title: Given an agent that runs, when a kill comes or agents are switched off, then its wake is stopped and its calls are refused
status: active
origin:
  kind: agent
  ref: Author decisions D-239 and D-260 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T01:21:26.000Z'
id: SCEN-orchestration-stopping
type: scenario
---
Given two agents that run and a core that restarts, when one is killed meanwhile, then the first look stops its wake alone and the other's calls are still made. Given an agent just being started, when a kill comes after the last question, then it never starts. Given a call on its way, when a kill comes, then the agent gets nothing of it, and a later call isn't made. Given a kill cleared at once, then the wake it met is stopped. Given a suspension, then the agent isn't stopped and each of its calls is refused. Given a wake 30 minutes old, then its calls are refused.