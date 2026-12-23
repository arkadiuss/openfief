---
title: Given a fief holding 10 units, when a sale's fill is for more units than that, then it is booked with past_holdings, the fief is suspended and holds none
status: active
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23
  recorded_at: '2026-12-23T02:37:49.000Z'
id: SCEN-fiefs-sale-past-holdings
type: scenario
---
Given an active fief with a 5,000 PLN lease holding 10 units bought for 1,000 PLN, with a sale of them reserved, when the broker reports a fill of 12 or 15 units, then the fill is booked with past_holdings (and past_reservation), the fief gives up its 10 units, their lots' cost and the part of the proceeds they brought, the excess stays unattributed, its holdings are none and never negative, and the active fief is suspended for a lease breach.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.