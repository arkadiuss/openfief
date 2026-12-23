---
title: Given an active fief, when it is revoked or closed, then only the owner, named by their session, may do it
status: active
origin:
  kind: agent
  ref: D-235, D-236, D-239, D-246, D-247, D-249, D-265 and D-267 to D-274 in docs/DESIGN.md as c35f7ad2 adopts them, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T14:16:31.355Z'
id: SCEN-fiefs-ended-by-the-owner
type: scenario
---
Given an active fief with nothing reserved or held, when it is revoked or closed by the owner acting in a session, then it ends, with no passkey approval; when either names no owner, then it is refused with ErrOwnerNeeded and stays active; when an owner is made from no ID, or from one not shaped as a session's, such as agent-1 or fief-1, then that is refused with ErrOwnerNeeded.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.