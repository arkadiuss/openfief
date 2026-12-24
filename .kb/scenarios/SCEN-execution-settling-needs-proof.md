---
title: The owner settles an order that may be open or filled
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, second round, after decisions D-245, D-247, D-249, D-275 and D-279, docs/DESIGN.md at 8521efa8, 2026-12-24
  recorded_at: '2026-12-24T01:31:37.092Z'
id: SCEN-execution-settling-needs-proof
type: scenario
---
Given an order the broker's list doesn't show yet, one whose fills nobody reported, and one the broker forgot with the units adding up, when the owner settles each, then the first is refused as it may be open, the second as a fill may be missing, and only the third gives its money back.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.