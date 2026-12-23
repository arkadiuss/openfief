---
title: 'AskModelService over HTTP: a question in, an answer out, and no field for anything the model is told'
status: active
sourceFile: internal/ask/connectapi/ask_test.go
verification_scope: integration
origin:
  kind: agent
  ref: M2 brief (the Ask box's model, D-203) on the model router, 2026-11-13
  recorded_at: '2026-11-13T18:11:30.863Z'
id: TEST-models-connectapi-ask
type: test
---
Through the generated Connect client over a fake loop: GetAskModel by session; AskQuestion carries the question, the address and the earlier turns and returns every part of an answer; every outcome, kind, opinions state and page has its own name; errors are codes and quote nothing of the question; a request too large is refused; only the plugin the interceptor admits is answered. The tampered client: a raw request with messages, tool results, instructions, tiers and limits of its own reaches the loop as its question alone, and the contract's descriptors have no field for any of them, nor the three procedures it had before.