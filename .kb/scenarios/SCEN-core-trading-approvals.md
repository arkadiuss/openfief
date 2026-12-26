---
title: Given trading is on, when an agent's order waits for the owner, then they are asked and their signature sends it
status: active
origin:
  kind: agent
  ref: Author decisions D-244, D-276 and D-277 in section 4 of docs/DESIGN.md, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-26T16:26:29.000Z'
id: SCEN-core-trading-approvals
type: scenario
---
Given a core that trades and a fief in approve-each mode the owner signed for, when its agent sends an intent, then the core asks the owner for it within seconds, nothing reaches the broker before they sign, and the order does after. Given trading is off, then there is no kind of approval and no service for one. Given trading without approvals, then the core doesn't start.