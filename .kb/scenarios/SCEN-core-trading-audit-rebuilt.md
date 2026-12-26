---
title: The audit log alone tells what the agents did
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:17:04.664Z'
id: SCEN-core-trading-audit-rebuilt
type: scenario
---
Given any scenario of the budget ledger and the order gateway, when it is over, then the audit log alone gives each intent, decision, approval, order and fill as they are stored, and its chain verifies.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.