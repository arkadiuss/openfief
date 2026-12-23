---
title: A question to the Ask box's model is one call to the core, which runs the whole conversation
status: active
origin:
  kind: agent
  ref: 'Task A1 brief from the orchestrator: the Ask box''s conversation moves into the core, as D-231 decides, 2026-12-23'
  recorded_at: '2026-12-23T10:11:27.488Z'
id: SCEN-ask-core-runs-the-conversation
type: scenario
---
Given the built-in UI and a model on the Ask box's route, when a person asks a question that is no command, then the UI makes one call to the core with the question, the session, the browser's address and the tab's earlier turns; the core admits the question, writes the role's instructions, asks the model router, runs the tools the model calls and returns the answer with the cards it used, and the UI draws them; a UI newer than the core says that the core is older, and sends nothing else.