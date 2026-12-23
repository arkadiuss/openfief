---
title: The model sees only what the person who asks may read
status: active
origin:
  kind: agent
  ref: 'Task A1 brief from the orchestrator: the Ask box''s conversation moves into the core, as D-231 decides, 2026-12-23'
  recorded_at: '2026-12-23T10:11:27.788Z'
id: SCEN-ask-tools-read-under-the-askers-grants
type: scenario
---
Given a viewer granted one of the owner's two accounts, when the viewer asks a question and the model calls the box's tools, then each tool reads the core's read API with the viewer's own session, the model is sent the granted account and nothing of the other, and the owner's same question reads both.