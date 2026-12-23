---
title: The Ask door gives back a call the router never sent
status: active
sourceFile: internal/modelrouter/app/askticket_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 2: a refused call still spends a slot), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T23:13:08.094Z'
id: TEST-models-ask-door-unsent-given-back
type: test
---
Through app.Ask with a budget: with the switch off, no model for the data, the day's budget spent or the model unpriceable, eight calls with tools are each refused and none reaches a provider; once the refusal is undone the same ticket still makes five rounds with tools and two without, and the eighth is refused for model calls. A provider that fails seven calls leaves the eighth refused for model calls, so a sent call stays counted. Without the release the first case fails at the eighth refusal.