---
title: Given a suspended fief, when it is reapproved, then it is refused until every order is confirmed done and no reservation is open, and while a holding lacks its exit-fee reserve unless the step restores it from what is available or a top-up the owner approved
status: active
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:19:12.202Z'
id: SCEN-fiefs-reactivation-needs-exit-reserve
type: scenario
---
Given a fief with a 5,000 PLN lease whose 996-unit holding, bought with the schedule's 10 PLN fee, had its 10 PLN exit-fee reserve pay the whole fee of a 1-unit fill, then as soon as the fill is booked its one exit-fee reserve shortfall is 9.98995984 PLN, the 10 PLN spent less the sold unit's share, and restoring it while the sale is still reserved is refused with ErrNotSettled; once the sale's 995 unfilled units went back and the sale is released, the shortfall is of 995 units of TESTA, none held and 9.98995984 PLN lacking, and restoring it from the 5 PLN available is refused with ErrNotAvailable, while after a lease change to 5,010 PLN it is restored whole; when the fief is suspended by a kill and its order is confirmed done, a bare reapproval is refused with ErrExitUncovered, a reapproval that restores the reserve from what is available is refused with ErrNotAvailable, neither changes the fief, and a reapproval with a 22 PLN top-up the owner approved fills the 20 PLN shortfall, restores the reserve, returns the 2 PLN rest and makes the fief active; given a fief suspended by the drawdown breaker whose 20-unit holding's reserve lacks 5 PLN, a bare reapproval is refused and one that restores the reserve from what is available makes it active; a fief whose holdings lack nothing is reapproved with no other step; a holding whose sales paid no fee from its reserve lacks nothing, however its shares were rounded. Given a suspended fief with a sale reservation open, or one of whose orders is not confirmed done, a bare reapproval, one that restores the exit-fee reserve and one with a 100 PLN top-up are each refused with ErrNotSettled and change nothing; given every order confirmed done and no reservation open, the reapproval makes it active.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.
