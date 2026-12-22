---
title: The Ask box's door withholds an answer that reuses a call ID, and the market price stays T2
status: active
sourceFile: internal/modelrouter/app/askticket_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'alpha.2 review finding: a collision in a model''s tool-call IDs lowers a result''s tier (D-231), relayed by the orchestrator, 2026-12-22'
  recorded_at: '2026-12-22T17:00:59.448Z'
id: TEST-models-ask-door-tool-call-ids
type: test
---
Over the router with fake providers and audit and the catalog (quote T2, calc none): once the model asked for a market price under an ID, an answer that asks for the calculator, or for a tool the call did not offer, under the same ID is withheld with ErrAskToolCallID and its refusal audited; the price's result then still holds T2, so a route allowed T0 only refuses it and calls no model; an answer with a tool call without an ID is withheld too. On main the second answer went through and the price's result was tiered as the calculator's.