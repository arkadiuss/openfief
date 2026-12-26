---
title: Given an agent in a wake, when it calls the core, then the core gets the wake and the agent gets what the core says
status: active
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253, D-260 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T18:01:34.000Z'
id: SCEN-agent-contract-messages
type: scenario
---
Given an agent in a wake, when it reads its fief, its thesis and prices and sends, reads, lists and withdraws an intent, then each call names the wake, the fief comes with every limit, and what either side wrote arrives unchanged.