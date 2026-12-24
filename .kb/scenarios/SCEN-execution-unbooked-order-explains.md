---
title: Cash leaves while nobody knows what became of a buy
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to fix four findings of a review of the order gateway on accounts kept for agents (F1 to F4), under decisions D-279, D-281 and D-292, docs/DESIGN.md at f398d0ac, 2026-12-24
  recorded_at: '2026-12-24T17:07:07.154Z'
id: SCEN-execution-unbooked-order-explains
type: scenario
---
Nobody can account for a buy of fief-1. Cash then leaves the account, and no units come. fief-2, which has cash left to spend, is suspended. So is a fief that holds units when some leave and no cash comes, while nobody can account for a sale.