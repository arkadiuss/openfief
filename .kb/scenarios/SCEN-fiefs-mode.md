---
title: Given a fief, when it is approved and its mode changed, then approve_each is the default and only a move to a more autonomous mode needs the owner's passkey approval
status: active
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:06.038Z'
id: SCEN-fiefs-mode
type: scenario
---
Given a proposed fief with a 5,000 PLN lease, when it is approved with no mode, then it is in approve_each; when an active fief's mode changes between any two of draft_only, manual, approve_each and autotrade, then a move up without an approval is refused with ErrApprovalNeeded and leaves the fief as it was, and every other change keeps it active in the new mode; a suspended fief's mode change is refused with a transition error; a draft_only fief's reservation is refused with ErrDraftOnly.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.