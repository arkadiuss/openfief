---
title: Given a fief, when it becomes active, then its agent's wakes have an event with the approval that did it
status: active
origin:
  kind: agent
  ref: Author decisions D-239 and D-260 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T01:21:26.000Z'
id: SCEN-core-agents-told
type: scenario
---
Given a fief, when it is activated, filled, breached or killed, when a rule denies its agent's intent or the owner answers one, then the wakes have an event of it, stored with the change. Given a lower mode that ends an intent, then there is none for the intent. Given the event can't be stored, then the change isn't made. Given it can't be told, then the change is made and the log says so.