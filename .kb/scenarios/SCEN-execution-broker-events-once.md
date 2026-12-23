---
title: Given events that come twice and backwards, when a crash interrupts their booking, then each is booked once
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:29.844Z'
id: SCEN-execution-broker-events-once
type: scenario
---
Given an order filled twice and cancelled, whose events come in reverse order and twice, when the process ends between booking them and recording it and another replica goes on, then the ledger has both fills once and the order is settled.