---
title: Given an intent or an order in each state of D-249's two machines, when each event is applied, then only their edges succeed
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:16.575Z'
id: SCEN-execution-lifecycle
type: scenario
---
Given an intent brought to each state of D-249's intent machine under each mode and an order brought to each of the six states of its order machine, when each event is applied through Transition, OrderTransition and OrderStart and through the Intent and Order method that takes it, then each edge the mode draws, the seventeen order edges, a late fill in cancelled, filled, committed and reconciled among them, and the three edges from a routed intent to its order leads to the state it draws, and every other one is refused with a *TransitionError or an *OrderTransitionError; an order cancelled with nothing filled, working or not yet accepted, is refused a commit with ErrNothingFilled and releases its intent, while another intent's order, a working one, one filled in part or one with a confirmed fill still to report releases none; a fill the broker reports for it after all is booked past the order, and the order then commits; a kill or expiry of a reserved intent releases it, and a rejection with an allow and a reservation with a deny or without a reservation are refused.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.