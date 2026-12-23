---
title: Given a fief, when bookings raise breaches, then it is suspended for a lease breach or a reconciliation mismatch, the mismatch the headline, and every breach is kept on its history
status: active
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:32:08.978Z'
id: SCEN-fiefs-suspension-causes
type: scenario
---
Given an active fief, when a fill passes its reservation or the lease it is suspended for lease_breach; when a fill is past its limit, past its order, past the fief's holdings or past the fee schedule, or a cancel confirms more units than its order had, it is suspended for reconciliation_mismatch; when both kinds are raised, the mismatch is the headline; a fief suspended for lease_breach whose later fill is past its limit takes reconciliation_mismatch, and every breach, with its kind, cause and fill, is appended to its history, a breach raised with no fill included; a killed fief keeps its cause and still records the breach; raising an unknown breach kind is refused, every kind in the closed set has a cause, and only a stored kind that is unknown is read as reconciliation_mismatch.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.