---
title: A kill spares the owner's sale
status: active
origin:
  kind: agent
  ref: 'Coordinator session''s brief for the order gateway: a kill spares the owner''s open sales, and an agent withdraws its intent before a fill, after decisions D-245, D-249 and D-271, docs/DESIGN.md at 1cd2d440, 2026-12-24'
  recorded_at: '2026-12-24T06:47:14.115Z'
id: SCEN-execution-kill-spares-sales
type: scenario
---
Given agents' orders and a sale of the owner's, when a kill is given before, while or after the owner confirms the sale, and whatever of the kill fails or is gone on with by another core, then the agents' orders are cancelled, the sale stays open and the kill returns it.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.