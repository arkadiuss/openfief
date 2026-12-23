---
title: No contract lets a plugin call the model router
status: active
origin:
  kind: agent
  ref: 'Task A1 brief from the orchestrator: the Ask box''s conversation moves into the core, as D-231 decides, 2026-12-23'
  recorded_at: '2026-12-23T10:11:28.036Z'
id: SCEN-ask-no-plugin-reaches-the-router
type: scenario
---
Given the core's services for plugins, when a plugin looks for a way to send a model a message, then there is none: AskModelService says whether there is a model and answers a question, the calls that admitted a question, checked tiers and generated text are gone, and only the plugin that serves browsers may ask the question.