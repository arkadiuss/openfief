---
title: Given a fief that has fallen from its highest close, when the core restarts, then its peak is still that close's
status: active
origin:
  kind: agent
  ref: Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25
  recorded_at: '2026-12-25T01:45:51.684Z'
id: SCEN-fiefs-peak-history
type: scenario
---
Given closes of 150, 130 and 120 PLN, when the core restarts, then the fief's peak is its value at 150. Given a sale whose gain is swept while no close is known, when it is valued days later, then the peak is as if it had been valued at once. Given a fief stored without what it held, when it is valued, then its value is unknown.

Amounts and instruments are synthetic.