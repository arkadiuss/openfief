---
title: Given a fief in each state of D-239, when each lifecycle event is applied, then only D-239's edges succeed
status: active
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:14.544Z'
id: SCEN-fiefs-lifecycle
type: scenario
---
Given a fief brought to each of D-239's six states, when each of D-239's ten events is applied through Transition and through the Fief method that takes it, then each of the twelve edges D-239 draws leads to the state it draws, every other pair is refused with a *TransitionError, and closing a fief that still holds a reservation or holdings is refused with ErrNotSettled; a revoked fief cannot reserve a sale but books a buy's and a sale's fill, and the late fill its buy's cancel confirmed, with no breach; it refuses the hand-over while an order is not confirmed cancelled or filled, or a reservation waits for a confirmed fill, or with no time given; then it hands its holdings over, recording the time given as HandedOverAt, takes no fill or release after that, and handing over again returns the first hand-over unchanged.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.