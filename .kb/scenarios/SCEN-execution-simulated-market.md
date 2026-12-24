---
title: Given orders waiting at the simulated market, when days pass, then each fills on the first day whose price reaches its limit
status: active
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T14:21:54.889Z'
id: SCEN-execution-simulated-market
type: scenario
---
Given a week of prices, when a buy over the price, one under it, a sale over it and a buy no day reaches are placed, then the first fills at once, the next two on the first day that reaches them, at that day's price and whole, and the last stays open, whether the market is asked every hour, once a day or only at the week's end. Given an order placed on a weekend, then it fills on Monday at the earliest. Given prices that can't be read, then calls fail, nothing fills, and the days are made up for once they can.

Amounts and instruments are synthetic.