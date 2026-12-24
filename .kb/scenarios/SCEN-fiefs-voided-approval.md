---
title: Given an approved fief that isn't active, when a kill covers it or the passkey that approved it is removed, then it is proposed again
status: active
origin:
  kind: agent
  ref: D-239, D-275 and D-276 in docs/DESIGN.md as 8b73b36e adopts them, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T20:23:53.235Z'
id: SCEN-fiefs-voided-approval
type: scenario
---
Given a fief approved with autotrade, compound with a ceiling and a 50% drawdown limit, and not active yet, when a kill covers it, or the passkey that approved it is removed, then it is proposed again with the lease it asked for, with no mode, gains setting, ceiling or drawdown limit, and it says which of the two it was; it can't be activated until the owner approves it again, with new terms, which are then the only ones it has, and it no longer says why it was voided; an active, suspended, revoked, closed or proposed fief is refused with a *TransitionError and an unknown reason with ErrInvalidFief. Given an intent reserved or awaiting the owner, when a kill covers it, then it is released.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.