---
title: Given a 5,000 PLN lease, when a fief reserves, fills, sells and changes its lease, then no request passes the lease and a fill that does raises a breach
status: active
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:13.766Z'
id: SCEN-fiefs-lease-within-limit
type: scenario
---
Given a fief's budget of a 5,000 PLN lease, when intents reserve notional, fills commit their cost and fee, cancellations release the unfilled remainder, holdings are sold and the lease is changed, then a reservation above what is available and a lease lowered below the usage are refused; a fill whose cost and fee pass its reservation, or that takes the usage past the lease, is booked with a past-reservation or past-lease breach; and over 300 seeded random sequences of 60 steps nothing is negative, no request takes the usage past the lease, and every fill that does reports a past-lease breach.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session answered them, which the author has not decided.