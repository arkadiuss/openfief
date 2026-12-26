---
title: A fill on its way isn't taken for a loss
status: active
origin:
  kind: agent
  ref: Coordinator session's brief with five follow-ups of the review of the order gateway's comparison with the broker (N1 to N5), under decisions D-247 and D-281, 2026-12-24
  recorded_at: '2026-12-24T21:36:40.387Z'
id: SCEN-execution-open-fill
type: scenario
---
Given a ledger that lacks a deposit and has booked a direct buy, when the broker's units and cash show a fill of an open buy that its list doesn't show yet, then the fiefs' shortage isn't known at once; and it is when the units didn't come or no order is open.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.