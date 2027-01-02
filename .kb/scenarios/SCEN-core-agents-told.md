---
title: Given a fief, when it becomes active, then its agent's wakes have an event with the approval that did it
status: active
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the wake events are orchestration''s'
  recorded_at: '2027-01-02T00:39:08.000Z'
id: SCEN-core-agents-told
type: scenario
---
Given a fief, when it is activated, filled, breached or killed, when a rule denies its agent's intent or the owner answers one, then the wakes have an event of it, stored with the change. Given a lower mode that ends an intent, then there is none for the intent. Given the event can't be stored, then the change isn't made. Given it can't be told, then the change is made and the log says so.