---
title: A deposit is spent before it is imported
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to fix four findings of a review of the order gateway on accounts kept for agents (F1 to F4), under decisions D-279, D-281 and D-292, docs/DESIGN.md at f398d0ac, 2026-12-24
  recorded_at: '2026-12-24T17:07:08.896Z'
id: SCEN-execution-unimported-cash-suspends-none
type: scenario
---
The owner deposits cash, which the ledger lacks, and buys directly with it, so that by the ledger the account has less than its fiefs still have to spend. The broker has enough, and no fief is suspended. Once the deposit is imported and as much cash leaves, they are.