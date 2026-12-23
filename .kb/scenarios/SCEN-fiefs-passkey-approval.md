---
title: Given a new fief, a lease change, a raise of the mode or a sell-all, when it carries no passkey approval, then it is refused
status: active
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:06.779Z'
id: SCEN-fiefs-passkey-approval
type: scenario
---
Given a proposed fief, when it is approved without the owner's passkey approval, then it is refused with ErrApprovalNeeded; the same holds for an active fief's lease change, a move to a more autonomous mode, and a sell-all of a suspended fief, which makes no intent.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.