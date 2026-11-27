---
title: The Ask box's door decides the tiers, needs the question's ticket and counts its caps
status: active
sourceFile: internal/modelrouter/app/askticket_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-231 hardening brief from the orchestrator (findings S2 of the reviews of main 0bfeb62), 2026-11-27
  recorded_at: '2026-11-27T07:42:47.078Z'
id: TEST-models-ask-door-tiers-and-tickets
type: test
---
Over the router with fake providers and audit: holdings labelled instructions, public, nothing or no tier are only sent to the model allowed T0; a route without T0 and T2 together refuses; a question admitted with opinions holds T1; no ticket, an unknown one, another session's and an expired one are refused and audited with no call; the output limits sent are 800, what is left and what was asked, then none; the sixth round with tools, the eighth call and a round with tools after ten tool calls are refused and audited with no call; a refused question gets no ticket.