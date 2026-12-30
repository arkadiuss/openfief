---
title: Given a past that is played, when the simulated broker is asked, then it answers by that past's clock
status: active
origin:
  kind: agent
  ref: Author decisions D-68 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T11:08:22.000Z'
id: SCEN-core-demo-past-clock
type: scenario
---
Given the trading made with a clock of its own, when the broker opens an account, then it is open from that clock's time; when a fief changes, an agent is woken or a kill is recorded, then that clock dates it. Given none, as serve makes it, then the database's clock counts.