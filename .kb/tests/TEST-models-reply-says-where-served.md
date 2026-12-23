---
title: A provider plugin's reply says where it served the model, and the core passes it on to the Ask box
status: active
sourceFile: plugins/model-openai/provider_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Host-keyed eval labels (D-222, D-225), coordinator brief 2026-12-22, rebuilt on D-231 2026-12-23
  recorded_at: '2026-12-23T15:38:40.700Z'
id: TEST-models-reply-says-where-served
type: test
---
TestSayServedSaysWhereTheModelWasServed: the OpenAI-compatible plugin's reply carries its base URL with no credentials, query or trailing slash, and the OpenRouter hosts the entry is pinned to, in order; none for an unpinned entry; nothing for a base URL that names no host. TestGenerate: a Generate reply carries the base URL. TestGenerateTranslatesBothWays: the core's plugin client reads both into the router's result. TestTheAnswerSaysWhereTheModelThatWroteItWasServed: the core's loop keeps those of the reply it read the answer from. TestAnAnswerKeepsEveryPart: AskQuestion passes them on to the page.