---
title: Property test of an order that later imports have in other parts
status: active
sourceFile: internal/execution/app/handregroup_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-291 and D-305 of docs/DESIGN.md, with the coordinator session's brief of 2026-12-30 on imports that regroup an order's lost parts
  recorded_at: '2026-12-30T17:16:23.260Z'
id: TEST-execution-hand-regrouped
type: test
---
Brings an order of two to four units in every grouping of its units, and then in every other one, lost and new units in one transaction among them, has the owner answer every question truthfully in every order, and checks that no unit is booked twice and that the units, totals and fees booked are the import's. Runs of three to five imports are sampled, also with questions still open as the next one comes. The three smallest cases that once booked a unit twice are named.