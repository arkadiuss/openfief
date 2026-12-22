---
title: The chat client gives each tool call of an answer an ID of its own, as table tests
status: active
sourceFile: plugins/model-openai/openaichat/chat_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'alpha.2 review finding: a local OpenAI-compatible server''s empty or repeated tool-call IDs fail every tool-using Ask question since ErrAskToolCallID, relayed by the orchestrator, 2026-12-22'
  recorded_at: '2026-12-22T20:48:28.550Z'
id: TEST-plugins-model-openai-tool-call-ids
type: test
---
Table tests of Client.Complete against an httptest OpenAI-compatible server: an empty ID gets one; a second call under the answer's ID gets another; an ID an earlier answer of the conversation holds (call_0 both times) gets another, as does one only a tool result holds; a new ID skips the generated ones the conversation and the answer already hold; and a good unique ID is kept as is. Every row but the last failed on main, which passed the provider's IDs through.