---
title: A provider that gives empty or repeated tool-call IDs still answers a tool-using Ask question
status: active
origin:
  kind: agent
  ref: 'alpha.2 review finding: a local OpenAI-compatible server''s empty or repeated tool-call IDs fail every tool-using Ask question since ErrAskToolCallID, relayed by the orchestrator, 2026-12-22'
  recorded_at: '2026-12-22T20:48:30.414Z'
id: SCEN-models-openai-tool-call-ids-own
type: scenario
---
Given an OpenAI-compatible server, such as a local one on the owner's hardware, that gives a tool call no ID or the same ID in every answer (call_0), when the model-openai plugin reads an answer, then each tool call gets an ID that is not empty and that no other call of the answer and no tool call or tool result of the request's conversation holds: the provider's own ID when it is such, else ofc and six digits; the conversation carries those IDs back, so every tool result the provider is sent follows the assistant message holding its call, and the core's check (ErrAskToolCallID) passes over a two-round question. A provider that gives good unique IDs, as OpenAI, OpenRouter and the demo's route do, gets its own IDs back and a request that is byte for byte what it was.