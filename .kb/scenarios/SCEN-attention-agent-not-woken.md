---
title: Given an active fief whose planned wake reached no agent, when a wake would long have ended, then the owner is told once
status: active
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, the design session's readings of it, and the coordinator session's brief and findings for the attention items of agent trading, 2026-12-25
  recorded_at: '2026-12-25T07:31:16.000Z'
id: SCEN-attention-agent-not-woken
type: scenario
---
Given an active fief, when its planned wake is later than a wake may be and no agent was reached, whatever the reason is, then it has one item until an agent is reached. Given a fief no wake could be planned for, then the same holds from when it became active. Given three wakes in a row that no agent could be started for, planned or for events, then it has that one item at once, and no second one when a planned wake is late too. Given agents that are switched off, or a fief that is killed, then there is none.