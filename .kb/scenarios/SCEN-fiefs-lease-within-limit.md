---
title: Given a 5,000 PLN lease, when intents reserve, fill, cancel and sell, then usage never exceeds the lease
status: active
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:26.404Z'
id: SCEN-fiefs-lease-within-limit
type: scenario
---
Given a fief's budget of a 5,000 PLN lease, when intents reserve notional, fills commit their cost and fee, cancellations release the unfilled remainder, holdings are sold and the lease is changed, then the usage stays the reserved notional plus the holdings' lots cost plus fees and losses, a reservation above what is available is refused, and over 300 seeded random sequences of 60 steps the usage never exceeds the lease and nothing is negative.

Amounts are synthetic, in PLN, with no FX: every amount is in the lease's currency.