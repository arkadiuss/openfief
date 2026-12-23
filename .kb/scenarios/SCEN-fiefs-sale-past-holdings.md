---
title: Given a fief holding fewer units than a sale's fill, when the fill is booked, then it raises past_holdings, the fief is suspended for a reconciliation mismatch, holds none, keeps its pro rata share and the whole fee, and the remainder is exact
status: active
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
  recorded_at: '2026-12-23T03:27:03.086Z'
id: SCEN-fiefs-sale-past-holdings
type: scenario
---
Given an active fief with a 5,000 PLN lease holding 10 units bought for 1,000 PLN, with a sale of them reserved, when the broker reports a fill of 12 or 15 units, then the fill is booked with past_holdings (and past_reservation), the fief gives up its 10 units, their lots' cost and the part of the proceeds they brought, the excess units and proceeds are returned as the booking's unattributed remainder, its holdings are none and never negative, and the active fief is suspended for a reconciliation mismatch. Given a fief holding 3 units, when a fill of 7 units brings 1,000.01 PLN, then the fief's share is 1,000.01 x 3 / 7 rounded once, down, to 428.57571428 PLN, it keeps the whole 1 PLN fee, and the unattributed remainder is 571.43428572 PLN and 4 units, which with the share adds up to the fill exactly.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.