---
title: Given a fief whose gains compound to a ceiling, when sales realize gains, then the lease rises to the ceiling and the rest is swept, after the shortfall is filled
status: active
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:07.491Z'
id: SCEN-fiefs-gains-compound
type: scenario
---
Given a fief with a 5,000 PLN lease whose gains compound to a 5,500 PLN ceiling, when a sale realizes a 300 PLN gain, then the lease is 5,300 PLN and nothing is swept; when the next realizes 400 PLN, the lease is 5,500 PLN and 200 PLN is swept; a lease change to 5,500.01 PLN is refused with ErrAboveCeiling; given a shortfall of fees, a gain fills it before it raises the lease; a fief approved with a ceiling while sweeping, a ceiling below the lease or in USD is refused.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.