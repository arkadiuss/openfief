---
title: Given a 5,000 PLN lease, when a fief reserves, fills, sells and changes its lease, then no request passes the lease and a fill that does raises a breach
status: active
origin:
  kind: agent
  ref: The sentence added to D-247 of docs/DESIGN.md on 2026-12-26 on fees that pass their reservation, and the coordinator session's rulings on its bound
  recorded_at: '2026-12-26T08:35:00.764Z'
id: SCEN-fiefs-lease-within-limit
type: scenario
---
Given a fief's budget of a 5,000 PLN lease, when intents reserve notional, fills commit their cost and fee, cancellations release the unfilled remainder, holdings are sold and the lease is changed, then a reservation above what is available and a lease lowered below the usage are refused; a fill whose cost and fee pass its reservation, or that takes the usage past the lease, is booked with the breach that says so; and over 300 seeded random sequences of 60 steps nothing is negative, no request takes the usage past the lease, and every fill that takes it there, or further, reports a past-lease breach or fees past its reservation.

Amounts and instruments are synthetic.