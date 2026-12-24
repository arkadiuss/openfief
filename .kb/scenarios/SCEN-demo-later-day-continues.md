---
title: Given a demo loaded on one day, when it is loaded again on a later day, then the prices since are added and the load succeeds
status: active
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T14:21:53.146Z'
id: SCEN-demo-later-day-continues
type: scenario
---
Given a demo loaded for one day, when the same day is loaded again, then nothing changes. Given a load of a later day of the same seed by the same build, then the prices of the trading days since are added, inputs an older loader left out are recorded, the ledger and the marker stay as they are and the load succeeds. Given a load of another seed or of an earlier day, then it fails asking for --reset-demo and adds no price.

Amounts and instruments are synthetic.