---
title: Given a suspended fief whose holding lacks its exit-fee reserve, when it is reapproved, then it is refused unless the step restores the reserve from what is available or a top-up the owner approved
status: active
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:19:12.202Z'
id: SCEN-fiefs-reactivation-needs-exit-reserve
type: scenario
---
Given a fief with a 5,000 PLN lease whose 998-unit holding's 10 PLN exit-fee reserve paid the whole fee of a 1-unit fill and whose sale's 997 unfilled units went back, then its one exit-fee reserve shortfall is of 997 units of TESTA, none held and 9.98997996 PLN lacking, the 10 PLN spent less the sold unit's share, as soon as the fill is booked, and restoring it from the 5 PLN available is refused with ErrNotAvailable, while after a lease change to 5,010 PLN it is restored whole; when the fief is suspended by a kill, a bare reapproval is refused with ErrExitUncovered, a reapproval that restores the reserve from what is available is refused with ErrNotAvailable, neither changes the fief, and a reapproval with a 12 PLN top-up the owner approved fills the 10 PLN shortfall, restores the reserve, returns the 2 PLN rest and makes the fief active; given a fief suspended by the drawdown breaker whose 20-unit holding's reserve lacks 5 PLN, a bare reapproval is refused and one that restores the reserve from what is available makes it active; a fief whose holdings lack nothing is reapproved with no other step; a holding whose sales paid no fee from its reserve lacks nothing, however its shares were rounded; restoring while a sale is still reserved gives the sale back what it spent past its sold units' share, so the holding lacks nothing once the sale is released.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.