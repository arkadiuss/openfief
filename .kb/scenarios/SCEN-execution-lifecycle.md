---
title: Given an intent or an order in each state of P-25's two machines, when each event is applied, then only their edges succeed
status: active
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:12.204Z'
id: SCEN-execution-lifecycle
type: scenario
---
Given an intent brought to each of the six states of P-25's intent machine and an order brought to each of the six states of its order machine, when each of the sixteen events is applied through Transition, OrderTransition and OrderStart and through the Intent and Order method that takes it, then each of the eleven intent edges, the fifteen order edges, a late fill in cancelled and in filled among them, and the three edges from a routed intent to its order (accepted, or killed or expired before the broker accepted it) leads to the state it draws, and every other pair is refused with a *TransitionError or an *OrderTransitionError; a kill or expiry of a reserved intent releases it, a rejection with an allow, a reservation with a deny or without a reservation, and an auto-approval of a needs-approval intent are refused.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session answered them, which the author has not decided.