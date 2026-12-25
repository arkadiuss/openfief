---
title: Given an order that waits, when the day's price comes only in the afternoon, then the order fills at that price once
status: active
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25
  recorded_at: '2026-12-25T00:58:08.347Z'
id: SCEN-execution-simulated-broker-days
type: scenario
---
Given an order from two days before and one placed that morning, when the day's price comes at three, then both fill at it, in the order they were placed. Given the prices of days before an order, then it doesn't fill at them. Given two instruments with one price each at different times, then the day is done with once both came or it is over. Given prices that can't be read, when a kill cancels an order, then it is cancelled, and the other order fills on the day missed once they can be read. Given a broker with the database's time, then every time it keeps is that one's.

Amounts and instruments are synthetic.