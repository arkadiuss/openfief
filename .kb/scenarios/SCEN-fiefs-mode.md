---
title: Given a fief, when it is approved and its mode changed, then the owner names the mode and only a move to a more autonomous mode needs the owner's passkey approval
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:14.377Z'
id: SCEN-fiefs-mode
type: scenario
---
Given a proposed fief with a 5,000 PLN lease, when it is approved with no mode, then it is refused with ErrInvalidFief; when it is approved in the suggested mode, then it is in approve_each; when an active fief's mode changes between any two of draft_only, manual, approve_each and autotrade, then a move up without an approval is refused with ErrApprovalNeeded and leaves the fief as it was, and every other change keeps it active in the new mode; a suspended fief's mode is lowered with no approval and stays suspended, its raise is refused with ErrNotActive even with one, and its reactivation, with an approval, sets any mode; a new fief or a mode change to manual on an account with a trading connection, or to approve_each or autotrade on one without, is refused with ErrModeConnection, a reactivation that keeps such a mode too, and draft_only is taken on both; a draft_only fief's reservation is refused with ErrDraftOnly.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.