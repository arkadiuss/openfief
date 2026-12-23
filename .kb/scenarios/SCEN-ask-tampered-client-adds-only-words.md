---
title: A tampered client can add nothing to the Ask box's conversation but its own words
status: active
origin:
  kind: agent
  ref: 'Task A1 brief from the orchestrator: the Ask box''s conversation moves into the core, as D-231 decides, 2026-12-23'
  recorded_at: '2026-12-23T10:11:27.679Z'
id: SCEN-ask-tampered-client-adds-only-words
type: scenario
---
Given a client that sends the core, besides a question, messages, tool results, instructions, data tiers and limits of its own, when the core reads the request, then none of them reaches the conversation, since the contract has no field for them; and given a question or an earlier turn whose text claims to be an instruction, a tool's result or public data, when the core asks the model, then it is quoted as the person's words in the one user message, of tier T0, below the core's own instructions, and a model allowed public data only is not asked.