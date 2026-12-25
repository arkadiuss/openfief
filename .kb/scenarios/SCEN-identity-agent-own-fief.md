---
title: An agent reaches its own fief and the version it follows only
status: active
origin:
  kind: agent
  ref: The coordinator session's brief on a fief's thesis versions, 2026-12-24
  recorded_at: '2026-12-25T12:14:21.052Z'
id: SCEN-identity-agent-own-fief
type: scenario
---
Given two agents with a fief each, also for one thesis, when either acts on a fief, a thesis or a version of one, then SpiceDB allows only its own fief and the version that fief follows now, and never the thesis as a whole. Given its fief is leased to another agent or is over, then it acts on nothing. Given any account, the household or a fief's change, then an agent has none of it, and no person, token, plugin or demo session acts as an agent.