---
title: Given an active fief, when one booking raises breaches, then it is suspended for a lease breach or a reconciliation mismatch, the mismatch taking precedence
status: active
origin:
  kind: agent
  ref: Proposal P-24 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
  recorded_at: '2026-12-23T03:27:02.409Z'
id: SCEN-fiefs-suspension-causes
type: scenario
---
Given an active fief, when a fill passes its reservation or the lease it is suspended for lease_breach; when a fill is past its limit, past its order or past the fief's holdings, or a cancel confirms more units than its order had, it is suspended for reconciliation_mismatch; when one booking raises both kinds, such as a sale past the holdings that also passes its reservation or a fill past its limit and its reservation, it is suspended for reconciliation_mismatch and the booking still lists the lease breaches; a fief that is not active stays as it is.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.