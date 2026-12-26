---
title: Given an acknowledged item about missing prices, when more are missing, then it opens again
status: active
origin:
  kind: agent
  ref: Coordinator session's approved plan for missing prices, 2026-12-25
  recorded_at: '2026-12-25T06:06:47.894Z'
id: SCEN-attention-missing-prices
type: scenario
---
Given syncs that keep missing prices for one reason, when the checks run after each, then one item stands. Given the owner acknowledged it, when as many or fewer are missing, then it stays acknowledged; when more are missing, then it opens again. Given a day of syncs without the reason, when the checks run, then the item clears, and it is news when the reason comes back.

Instruments and prices are synthetic.