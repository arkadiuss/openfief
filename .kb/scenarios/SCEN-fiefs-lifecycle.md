---
title: Given a fief in each state of P-24, when each lifecycle event is applied, then only P-24's edges succeed
status: active
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:14.544Z'
id: SCEN-fiefs-lifecycle
type: scenario
---
Given a fief brought to each of P-24's six states, when each of P-24's ten events is applied through Transition and through the Fief method that takes it, then each of the twelve edges P-24 draws leads to the state it draws, every other pair is refused with a *TransitionError, and closing a fief that still holds a reservation or holdings is refused with ErrNotSettled; a revoked fief cannot reserve a sale but books a buy's and a sale's fill, and the late fill its buy's cancel confirmed, with no breach; it refuses the hand-over while an order is not confirmed cancelled or filled, or a reservation waits for a confirmed fill, or with no time given; then it hands its holdings over, recording the time given as HandedOverAt, books nothing after that, and handing over again returns the first hand-over unchanged.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session answered them, which the author has not decided.