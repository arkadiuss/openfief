---
title: Release gives back what Take counted
status: active
sourceFile: internal/modelrouter/askticket_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 2: a refused call still spends a slot), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T23:13:06.532Z'
id: TEST-models-ask-ticket-release
type: test
---
For a round with tools and a call without, Take then Release leaves the ticket equal to before, and the call records whether it offered tools; a release of an empty ticket takes nothing below zero.