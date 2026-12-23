---
title: An answer whose tool call has no ID, or one the question already holds, is withheld and can't rename a call's tool
status: active
origin:
  kind: agent
  ref: 'alpha.2 review finding: a collision in a model''s tool-call IDs lowers a result''s tier (D-231), relayed by the orchestrator, 2026-12-22'
  recorded_at: '2026-12-22T17:00:31.505Z'
id: SCEN-models-ask-tool-call-ids-unique
type: scenario
---
Given a question whose model asked for a market price under a call ID, when a later answer of the same question asks for the calculator or a tool the call did not offer under the same ID, or one answer holds two tool calls under one ID, or a tool call has no ID, then the answer is withheld from the caller with ErrAskToolCallID and audited as a refusal, it stays counted against the question's caps (its model call, tool calls and output tokens), and none of its tool calls is kept, in the process's tickets and in PostgreSQL's alike; the market price's result still holds T2, so a route allowed T0 only refuses it and no model is called. Over Connect the door answers INTERNAL, naming the error and no text of the question or answer.