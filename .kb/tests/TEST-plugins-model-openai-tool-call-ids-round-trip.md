---
title: A two-round tool-using question completes on a server that gives every call the same ID
status: active
sourceFile: plugins/model-openai/callids_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'alpha.2 review finding: a local OpenAI-compatible server''s empty or repeated tool-call IDs fail every tool-using Ask question since ErrAskToolCallID, relayed by the orchestrator, 2026-12-22'
  recorded_at: '2026-12-22T20:48:29.466Z'
id: TEST-plugins-model-openai-tool-call-ids-round-trip
type: test
---
Drives the plugin's Generate over a fake OpenAI-compatible server that answers each call with one tool call under the same ID (call_0, 0, or none), then text, feeding each answer's calls back as the assistant's message and their results as tool messages, as the core's Ask door does. Every answer passes the core's check (no empty ID, none the question already holds), the question ends in text after two tool rounds, and every tool result the server is sent follows the assistant message holding its call. On main the second answer reused call_0 and the empty ID failed at once. The core's Ask door itself can't drive the plugin in a test: the plugin is a main package and plugins never import internal/.