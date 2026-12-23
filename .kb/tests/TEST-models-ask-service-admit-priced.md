---
title: AdmitAskQuestion answers FAILED_PRECONDITION for a model the budget can't price
status: active
sourceFile: internal/modelrouter/connectapi/ask_guards_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 3: Admit doesn''t check pricing), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T22:56:00.395Z'
id: TEST-models-ask-service-admit-priced
type: test
---
Over the Connect service on an httptest server with a real router, a budget and a provider whose unpriced model runs in a third party's cloud: AdmitAskQuestion fails with FAILED_PRECONDITION naming ErrNoPrice, and the question store counted nothing and the provider was sent nothing. The companion GenerateAsk case moves the model off the owner's hardware after admission, so the call itself is still refused for its price.