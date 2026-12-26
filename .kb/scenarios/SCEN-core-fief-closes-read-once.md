---
title: Given three fiefs that hold one instrument, when the owner lists them, then its closes and their checks are read once
status: active
origin:
  kind: agent
  ref: Coordinator session's message with a review of the fief's page, whose third point measured the time to list fiefs, under author decisions D-94, D-112 and D-246 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T15:46:13.889Z'
id: SCEN-core-fief-closes-read-once
type: scenario
---
Given three fiefs that hold one instrument, when they are listed or the drawdown watch makes a round, then the instrument's closes and the checks of them are read once, from 31 days before the first moment to value on. Given another source disputes the close afterwards, when the fiefs are listed again, then none has a value, and each has one again once the owner acknowledged it. Given the checks couldn't be read, then no close read with them is used. Given a fief holds an instrument whose only close is 60 days old, when its value is asked for, then it counts at that close, unless another source disputes it or the fief bought more since. Given a source dated its latest price on a day the market didn't trade, when the value is asked for weeks later, then the close of the session before it counts.

Amounts and instruments are synthetic.