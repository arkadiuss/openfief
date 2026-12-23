---
title: AskTicket.Settle refuses a tool call ID it can't keep, as table tests
status: active
sourceFile: internal/modelrouter/askticket_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'alpha.2 review finding: a collision in a model''s tool-call IDs lowers a result''s tier (D-231), relayed by the orchestrator, 2026-12-22'
  recorded_at: '2026-12-22T17:00:57.970Z'
id: TEST-models-ask-ticket-tool-call-ids
type: test
---
Table tests of modelrouter.AskTicket.Settle: an empty ID, alone or after a good one; a market price then the calculator, or a tool not offered, under one ID in one answer; the calculator or a tool not offered under the ID of an earlier answer's market price; and the ID of an earlier answer's tool that was not offered each return ErrAskToolCallID, leave the calls handed out as they were and still count the answer's tool calls and output tokens. It would pass falsely if Settle kept the good calls of a refused answer, which the row with a good call before the empty ID catches.