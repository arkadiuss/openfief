---
title: Given a holding whose price is late, when another one falls past the limit, then the fief is suspended
status: active
origin:
  kind: agent
  ref: The author's decision of 2026-12-25 on D-246, to judge a fief's fall also by the latest prices there are, with D-267 and D-272 in section 4 of docs/DESIGN.md and the coordinator session's brief on it
  recorded_at: '2026-12-26T03:44:48.731Z'
id: SCEN-execution-drawdown-latest-prices
type: scenario
---
Given a fief with two holdings and one price a day or more than five trading days late, when the other holding falls past the limit, then the next check suspends the fief. Given the late price then comes in higher, so that the fief hadn't fallen that far, then the fief stays suspended until the owner approves it again. Given a price more than five trading days old, when the fief buys more of that instrument, then the owner is told that the limit isn't checked and why, and nothing is suspended. Given a disputed price, then the owner is told of that instead.

Amounts and instruments are synthetic.