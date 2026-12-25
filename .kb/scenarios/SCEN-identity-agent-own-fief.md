---
title: An agent reaches its own fief and thesis only
status: active
origin:
  kind: agent
  ref: The coordinator session's brief on an agent's rights, 2026-12-24
  recorded_at: '2026-12-24T16:53:22.033Z'
id: SCEN-identity-agent-own-fief
type: scenario
---
Given two agents with a fief each, when either acts on a fief or a thesis, then SpiceDB allows only its own fief and the thesis that fief is for. Given its fief is leased to another agent or is over, then it acts on nothing. Given any account, the household or a fief's change, then an agent has none of it, and no person, token, plugin or demo session acts as an agent.