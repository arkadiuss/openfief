---
title: The tickets in PostgreSQL keep nothing of an answer that reuses a call ID
status: active
sourceFile: internal/modelrouter/postgres/asktickets_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'alpha.2 review finding: a collision in a model''s tool-call IDs lowers a result''s tier (D-231), relayed by the orchestrator, 2026-12-22'
  recorded_at: '2026-12-22T17:01:02.338Z'
id: TEST-models-ask-tickets-pg-tool-call-ids
type: test
---
Against PostgreSQL (task test:pg): after an answer handed out a market price's call, an answer that asks for the calculator under a new ID and under the price's ID returns ErrAskToolCallID; read back, handed_calls still names only the price's call as quote, and the ticket counts both model calls, all three tool calls and both answers' output tokens, as the process's tickets do.