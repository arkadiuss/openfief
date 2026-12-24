---
title: An agent withdraws an intent at each point before a fill
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, by which a kill spares the owner's open sales, and an agent withdraws its intent before a fill, after decisions D-245, D-249 and D-271, docs/DESIGN.md at 1cd2d440, 2026-12-24
  recorded_at: '2026-12-24T07:13:18.601Z'
id: SCEN-execution-agent-withdraws-before-fill
type: scenario
---
Given an intent of an agent's that is reserved, waits for the owner, is routed, has a call to the broker unanswered or an order working, when the agent withdraws it, then no order of it stays open and its unfilled part is released, but nothing is released while the call is unanswered.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.