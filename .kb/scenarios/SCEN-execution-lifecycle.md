---
title: Given an intent in each state of P-25, when each lifecycle event is applied, then only P-25's edges succeed
status: active
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:32.715Z'
id: SCEN-execution-lifecycle
type: scenario
---
Given an intent brought to each of P-25's twelve states, when each of its sixteen events is applied through Transition and through the Intent method that takes it, then each of the twenty-three edges P-25 draws leads to the state it draws and every other pair is refused with a *TransitionError; a rejection with an allow, a reservation with a deny or without a reservation, and an auto-approval of a needs-approval intent are refused.

It assumes the diagram in docs/proposals/control-plane.md as it stands, which the author has not decided.