---
title: A stopped audit log stops new orders alone
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:17:07.555Z'
id: SCEN-core-audit-log-stopped
type: scenario
---
Given an audit log that is gone, locked or whose worker is stopped, when an agent sends an intent, an order waits to be sent and an open one is withdrawn, then the intent is refused, the order waits and the withdrawal reaches the broker and is booked; and once the log is back, trading goes on and every entry is written.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.