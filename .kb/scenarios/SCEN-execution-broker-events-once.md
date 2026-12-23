---
title: Given events that come twice and backwards, when a crash interrupts their booking, then each is booked once
status: active
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:34:59.488Z'
id: SCEN-execution-broker-events-once
type: scenario
---
Given an order filled twice and cancelled, whose events come in reverse order and twice, when the process ends between booking them and recording it and another replica goes on, then the ledger has both fills once and the order is settled. An event that can't be booked, as a fill of no units, is kept and announced, and holds up no other.