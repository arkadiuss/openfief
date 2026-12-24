---
title: A fill can be neither booked nor kept for now
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to merge the budget ledger's follow-ups into the order gateway, under decisions D-245, D-247, D-249 and D-275, docs/DESIGN.md at 8521efa8, 2026-12-24
  recorded_at: '2026-12-24T02:39:07.925Z'
id: SCEN-execution-fill-not-lost
type: scenario
---
Given a report of a fill that names another order than the intent's, while the ledger can store no kept fill, when the gateway books what the broker reported, then the report waits and is announced as nothing refused, and the next run keeps the fill once. When the broker reports a kept fill again as it was, the fill is booked.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.