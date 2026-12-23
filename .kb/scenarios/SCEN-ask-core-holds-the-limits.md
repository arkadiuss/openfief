---
title: The core ends a question at its limits, whatever the page asks
status: active
origin:
  kind: agent
  ref: 'Task A1 brief from the orchestrator: the Ask box''s conversation moves into the core, as D-231 decides, 2026-12-23'
  recorded_at: '2026-12-23T10:11:27.882Z'
id: SCEN-ask-core-holds-the-limits
type: scenario
---
Given a model that keeps calling tools or writing, when one question runs, then the core offers tools for five rounds and once more none, runs ten tool calls and refuses those beyond, gives each model call only the output tokens the question has left, makes no call once the 800 are spent, and ends the question after two minutes, each with an outcome that says so; no field of the request sets a limit, and only the core's own flags do.