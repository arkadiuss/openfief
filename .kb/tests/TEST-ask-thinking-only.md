---
title: A model that only thinks runs out of tokens and is logged so
status: active
sourceFile: internal/ask/app/structured_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The author's report on the Ask box with a model that thinks, from the first real deployment, 2026-12-29
  recorded_at: '2026-12-29T18:47:59.000Z'
id: TEST-ask-thinking-only
type: test
---
Over a fake router whose replies are empty and cut off: the question ends as out of tokens, in its first reply and in the last retry, and one log line holds the outcome, the calls, the token limit and the cut-off and not the question.