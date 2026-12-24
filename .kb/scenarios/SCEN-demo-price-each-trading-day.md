---
title: Given a demo loaded two trading days ago, when its core starts, then it stores the prices of those days
status: active
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T14:21:51.679Z'
id: SCEN-demo-price-each-trading-day
type: scenario
---
Given a database whose demo marker names a day two trading days ago, when a core started with demo sessions runs, then it stores the prices a dataset made today has for those days. Given a weekend, the day of the load itself or a database without the marker, then it stores none. Given a core without demo sessions, then it has no such job.

Amounts and instruments are synthetic.