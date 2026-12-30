---
title: Given a booked part, when the import brings its unit back in one transaction with a new one, then only the new one is booked
status: active
origin:
  kind: agent
  ref: D-291 and D-305 of docs/DESIGN.md, with the coordinator session's brief of 2026-12-30 on imports that regroup an order's lost parts
  recorded_at: '2026-12-30T17:16:27.909Z'
id: SCEN-execution-hand-regrouped
type: scenario
---
Given an order of three units of which one is booked, when the import loses that transaction and brings one of two units, with the booked unit in it, beside one of one unit, then the owner is asked about both as the lost part, and once they answered truthfully three units are booked, at what the import says they cost. Given the fee of the merged one is in another currency than the lost one's, then a yes is refused, nothing is booked and the owner reads that they can cancel what is left of the order.