---
title: AskModelService answers INTERNAL to an answer that reuses a call ID
status: active
sourceFile: internal/modelrouter/connectapi/ask_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'alpha.2 review finding: a collision in a model''s tool-call IDs lowers a result''s tier (D-231), relayed by the orchestrator, 2026-12-22'
  recorded_at: '2026-12-22T17:01:00.902Z'
id: TEST-models-ask-service-tool-call-ids
type: test
---
Over a Connect server: after the core handed out a market price's call, an answer of the fake model that asks for another tool under the same ID is INTERNAL with ErrAskToolCallID, no response reaches the caller, and the error carries no text of the question or answer.