---
title: Given an intent that was stored and whose answer got lost, when the agent sends it again, then it learns that the first was taken
status: active
origin:
  kind: agent
  ref: Author decisions D-240 and D-242 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's fixes after the review of the agent's service, 2026-12-27
  recorded_at: '2026-12-27T08:35:12.000Z'
id: SCEN-orchestration-agent-lost-answer
type: scenario
---
Given an awake agent, when the database stores its intent and the core never hears of it, then the agent's call fails with UNAVAILABLE and names no refusal; when it sends the same intent again, then the answer is that the ID is taken, and there is one order. When taking an intent fails for a reason without a code of its own, then the call fails with UNAVAILABLE too; when a check can't be made, then the intent is refused.