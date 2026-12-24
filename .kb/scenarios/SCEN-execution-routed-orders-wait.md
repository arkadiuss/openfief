---
title: A routed order waits for the audit log
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T08:18:53.565Z'
id: SCEN-execution-routed-orders-wait
type: scenario
---
Given a routed order that isn't sent yet and an audit log that takes no entry
When the gateway runs
Then the order isn't sent, and it is sent once the audit log is back, unless its intent has expired, was withdrawn or was killed.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.