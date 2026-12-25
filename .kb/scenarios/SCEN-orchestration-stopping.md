---
title: Given an agent that runs, when a kill comes or agents are switched off, then its wake is stopped and its calls are refused
status: active
origin:
  kind: agent
  ref: The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24
  recorded_at: '2026-12-24T21:17:38.706Z'
id: SCEN-orchestration-stopping
type: scenario
---
Given two agents that run and a core that restarts, when one is killed meanwhile, then the first look stops its wake alone and the other's calls are still made. Given an agent just being started, when a kill comes after the last question, then it never starts. Given a call on its way, when a kill comes, then the agent gets nothing of it, and a later call isn't made. Given a kill cleared at once, then the wake it met is stopped. Given a suspension, then the agent goes on and calls. Given a wake 30 minutes old, then its calls are refused.