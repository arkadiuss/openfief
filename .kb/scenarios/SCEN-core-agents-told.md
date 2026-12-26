---
title: Given a fief, when it becomes active, then its agent's wakes have an event with the approval that did it
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-244, D-260 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on what agents are told of, 2026-12-26
  recorded_at: '2026-12-26T03:42:10.000Z'
id: SCEN-core-agents-told
type: scenario
---
Given a fief, when it is activated, filled, breached or killed, when a rule denies its agent's intent or the owner answers one, then the wakes have an event of it, stored with the change. Given a lower mode that ends an intent, then there is none for the intent. Given the event can't be stored, then the change isn't made. Given it can't be told, then the change is made and the log says so.