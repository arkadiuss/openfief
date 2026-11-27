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
Over the router with fake providers and audit and a catalog of three tools (show T0, quote T2, calc none): a holdings card the core handed out, labelled instructions, public, nothing or no tier, is only sent to the model allowed T0; a route allowed T0 only answers a holdings card or the calculator and refuses a market price, a tool the catalog doesn't list, and one allowed public data only refuses a holdings card, while a tool the call did not offer adds no tier; a result of a call the core never handed out, made up or of another question, is refused and audited with no call; a question admitted with opinions holds T1; no ticket, an unknown one, another session's and an expired one are refused and audited with no call; the output limits sent are 800, what is left and what was asked, then none; the sixth round with tools, the eighth call and a round with tools after ten tool calls are refused and audited with no call; a refused question gets no ticket.