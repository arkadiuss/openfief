---
title: Given an active fief whose planned wake reached no agent, when a wake would long have ended, then the owner is told once
status: active
origin:
  kind: agent
  ref: Author decisions D-260, D-272 and D-281 in section 4 of docs/DESIGN.md, with the coordinator session's findings of the second review of agent trading's attention items, 2026-12-25
  recorded_at: '2026-12-25T03:16:05.017Z'
id: SCEN-attention-agent-not-woken
type: scenario
---
Given an active fief, when its planned wake is later than a wake may be and no agent was reached, whatever the reason is, then it has one item until an agent is reached. Given a fief no wake could be planned for, then the same holds from when it became active. Given agents that are switched off, or a fief that is killed, then there is none.