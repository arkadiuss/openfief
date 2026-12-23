---
title: Given an intent with no order, when the broker reports a fill of it, then the fill starts the order it proves, or comes back unexplained for an intent never routed
status: active
origin:
  kind: agent
  ref: D-235, D-236, D-239, D-246, D-247, D-249, D-265 and D-267 to D-274 in docs/DESIGN.md as c35f7ad2 adopts them, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T14:02:13.436Z'
id: SCEN-execution-fill-before-order
type: scenario
---
Given a routed intent for 10 units, when the broker reports a fill of 3 before it accepts the order, or before the owner hands in the order they placed by hand, then the order starts, is partially filled and raises no breach; when it reports the fill after it rejected the order, then the order is cancelled with the fill booked, past_order raised and the order marked for the reconciler. Given an intent submitted, rejected, reserved, or released before it was routed, when a fill names it, then the fill comes back unexplained with no order and no error. A fill with no execution ID is refused with ErrInvalidFill, and one of an order for another quantity with ErrInvalidOrder.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.