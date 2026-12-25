---
title: Given a price of Friday, when it is read on Monday by the simulated venue's calendar, then it is one trading day old
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-248, D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:26:58.626Z'
id: SCEN-execution-simulated-calendar
type: scenario
---
Given a price of Friday, when it is read on the weekend, on Monday and a week later by the simulated venue's calendar, then it is none, one and five trading days old. Given an instrument the simulated broker doesn't trade, when its market data is asked for, then it fails and tells no quote.

Amounts and instruments are synthetic.