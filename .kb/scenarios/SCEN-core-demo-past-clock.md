---
title: Given a past that is played, when the simulated broker is asked, then it answers by that past's clock
status: active
origin:
  kind: agent
  ref: Author decisions D-68 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's request for the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T05:33:38.000Z'
id: SCEN-core-demo-past-clock
type: scenario
---
Given the trading made with a clock of its own, when the broker opens an account, then it is open from that clock's time. Given none, as serve makes it, then the database's clock counts.