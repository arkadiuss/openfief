---
title: Given 20 stored days, when one day's volume is missing, then the turnover has 19 days however many earlier ones are stored
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-248, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:26:53.355Z'
id: SCEN-execution-stored-turnover
type: scenario
---
Given the demo's stored prices, when the turnover of one of its instruments is asked for, then it has the 20 trading days up to yesterday. Given one day's volume missing, when it is asked for again, then it has 19. Given an instrument the simulated broker doesn't trade, when it is asked for, then it fails.

Amounts and instruments are synthetic.