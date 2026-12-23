---
title: Given a fief in each state of P-24, when each lifecycle event is applied, then only P-24's edges succeed
status: active
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:23.225Z'
id: SCEN-fiefs-lifecycle
type: scenario
---
Given a fief brought to each of P-24's six states, when each of P-24's ten events is applied through Transition and through the Fief method that takes it, then each of the twelve edges P-24 draws leads to the state it draws, every other pair is refused with a *TransitionError, and closing a fief that still holds a reservation or holdings is refused with ErrNotSettled.

It assumes the diagram in docs/proposals/control-plane.md as it stands, which the author has not decided.