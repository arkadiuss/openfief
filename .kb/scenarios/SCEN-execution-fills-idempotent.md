---
title: Given a fill already booked, when the broker reports it again, then nothing changes
status: active
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23
  recorded_at: '2026-12-23T02:37:50.373Z'
id: SCEN-execution-fills-idempotent
type: scenario
---
Given a buy's and a sale's fill booked to a fief's budget and to their orders, when the same fills, under the same execution IDs, are booked again, even after their reservations were released or the fief handed its holdings over, then they come back Repeated, raise no breach, and change neither the budget, the order's fills nor the holdings; a fill without an execution ID is refused.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.