---
title: Each piece of an Ask box call is placed in its tier by where it came from
status: active
sourceFile: internal/modelrouter/asktiers_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-231 per-piece tiers, the author's decision relayed by the orchestrator, 2026-11-27
  recorded_at: '2026-11-27T09:51:14.862Z'
id: TEST-models-ask-tiers-placed
type: test
---
Table tests of modelrouter.AskRequestTiers over a ticket's handed-out calls, each message labelled as a caller may: the question alone is T0 though labelled public; a holdings card labelled instructions is T0; a market price labelled T0 is T2; the calculator adds none; a tool the catalog doesn't list adds T2; a tool its call did not offer adds none; opinions add T1; a result of a call never handed out is ErrUnknownAskToolCall; with no catalog a tool result fails closed to T2. It would pass falsely if a label were read, which the rows that label each piece otherwise catch.