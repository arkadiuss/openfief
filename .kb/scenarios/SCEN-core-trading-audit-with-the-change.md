---
title: A change and its audit entry are made together
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:17:03.720Z'
id: SCEN-core-trading-audit-with-the-change
type: scenario
---
Given a fief and an outbox that takes no audit entry, when each kind of change of the fief, an intent or an order is made, then it fails and every table stays as it was; and when the outbox takes entries again, the same change is made with its entry.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.