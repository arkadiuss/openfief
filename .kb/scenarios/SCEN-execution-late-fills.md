---
title: Given a cancel confirmation that overtakes an execution report, when the late fill arrives, then it is booked against what stays reserved with no breach
status: active
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
  recorded_at: '2026-12-23T03:27:03.756Z'
id: SCEN-execution-late-fills
type: scenario
---
Given a buy of 10 units with 3 reported filled, when the broker's cancel confirmation says 5 are filled, then the order is cancelled with 5 units unfilled to release and 2 pending, the commit is refused until they are booked, the late fill of 2 is booked against the reservation still held with no breach, and then the order commits; an order cancelled with nothing filled is not committed but has its intent and its whole reservation released; a fill beyond the confirmed quantity, or beyond a filled order, committed or reconciled since or not, is booked with past_order, keeps the order's state and marks the order for the reconciler; an order with 6 of its 10 units confirmed filled and 4 reported expects the other 2 in every state after its cancel, booking them with no breach and a third with past_order; a confirmation below the reported fills marks it too; a cancel, kill or expiry confirming 12 of the 10 units is accepted, records 12, marks the order for the reconciler, leaves nothing unfilled and 7 pending, and returns past_order, which suspends an active fief for a reconciliation mismatch; a negative confirmation is refused as invalid input; the simulated broker holds a fill's report back so its cancel confirmation overtakes it, and a revoked fief's buy runs through that to the hand-over.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.