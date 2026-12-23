---
title: Given a new fief, a lease change, a raise of the mode, a loosened setting, a reactivation or a sell-all, when it carries no passkey approval, then it is refused
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:18.717Z'
id: SCEN-fiefs-passkey-approval
type: scenario
---
Given a proposed fief, when it is approved without the owner's passkey approval, then it is refused with ErrApprovalNeeded; the same holds for an active fief's lease change, a move to a more autonomous mode, a loosened setting, a suspended fief's reactivation, and a sell-all of a suspended fief, which makes no intent.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.