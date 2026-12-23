---
title: Admission refuses, uncounted, a question the budget couldn't count
status: active
sourceFile: internal/modelrouter/app/guards_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 3: Admit doesn''t check pricing), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T22:55:59.237Z'
id: TEST-models-ask-admit-priced
type: test
---
A table over the router fixture with fake providers, a fake usage store and a fake question store, asking as a viewer: under a budget, an empty catalog, a provider that can't list its models and an unpriced model in a third party's cloud each refuse the question with ErrNoPrice, no ticket and nothing counted; a free model on the owner's hardware and an unpriced cloud model the question's T0 may not reach admit it, counted once; with no budget an empty catalog admits it. No case calls a provider or writes an audit entry. It would pass falsely if Admit checked prices after counting, which the counted questions catch.