---
title: Given a cancelled order the broker confirmed too much filled for, when the broker sends a later confirmation, then the order takes it within its bounds and releases each unit once
status: active
origin:
  kind: agent
  ref: Proposal P-82 in docs/proposals/control-plane.md (commit 1801253c), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:04:42.007Z'
id: SCEN-execution-corrections
type: scenario
---
Given an order of 10 units cancelled with 6 confirmed filled and 4 booked, when the broker confirms 4, then the correction from 6 to 4 is recorded with its time and reference, 2 units are to release and nothing is awaited; one from 12, more than the order, to 6 releases 4; one up to 10 releases nothing and marks the order for the reconciler, as does one up on a committed or reconciled order, which keeps its state; the current figure under any reference, and a recorded correction delivered again, change nothing, while the first confirmation delivered again after a correction is refused as older; a figure below what is booked, above the order, negative, or without a reference or a time is refused, and so is any for a working or filled order; and corrections from 6 to 5, 6, 5 and 4 release one unit, none, none and one, after which the last fill is booked with no breach.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.