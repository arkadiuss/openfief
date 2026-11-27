---
title: Every call of a question needs its ticket and is held to the question's caps
status: active
origin:
  kind: agent
  ref: D-231 hardening brief from the orchestrator (findings S2 of the reviews of main 0bfeb62), 2026-11-27
  recorded_at: '2026-11-27T07:42:44.075Z'
id: SCEN-models-ask-question-ticket-and-caps
type: scenario
---
Given a question the core admitted, when the plugin calls without its ticket, with another session's, with one never issued or with one that expired, then the call is refused, audited and no model is called; when it asks for no output limit or more than is left, the model gets what the question has left of its 800 tokens; when it offers tools a sixth time, or after the model asked for ten tool calls, or makes an eighth call, or has no tokens left, the call is refused with the cap it reached and nothing is called, while a last call without tools still goes; the counts hold across the core's replicas and twenty calls at once pass exactly seven.