---
title: Given an agent that is awake, when the owner turns agents off, then its next intent is refused
status: active
origin:
  kind: agent
  ref: Author decisions D-212 and D-301 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:24:20.000Z'
id: SCEN-execution-global-pause
type: scenario
---
Given an active fief, when agents are off or nobody can tell, then no intent is taken and nothing is reserved, also when they go off while the intent is judged. When they are on again, then the same intent is taken with no new approval.