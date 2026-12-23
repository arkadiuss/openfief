---
title: Given a cancelled order whose confirmed fills never come, when the owner settles it at what is booked, then its reservation ends and a fill that turns up later is still booked
status: active
origin:
  kind: agent
  ref: Proposal P-82 in docs/proposals/control-plane.md (commit 1801253c), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:04:42.672Z'
id: SCEN-execution-owner-settles
type: scenario
---
Given a suspended fief whose order of 10 units is cancelled with 6 confirmed filled, and 4 or none booked, when it is reactivated, handed over or closed, then its open reservation refuses it; when the owner settles the order, then 6 confirmed, what is booked and the difference are returned, the order commits, or its intent is released with nothing booked, its reservation is released, and the fief can be reactivated, handed over, or closed when it holds nothing, as it can after a correction to what is booked; settling without the owner, or an order with nothing missing, settled already, working or committed is refused; a fill of the missing 2 that turns up after the fief is active again is booked with past_reservation and no past_order, and suspends the fief, and the same execution ID again changes nothing; and a later correction of the settled order is recorded, releases nothing and awaits nothing.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.