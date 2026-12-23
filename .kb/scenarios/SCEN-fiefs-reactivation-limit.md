---
title: Given a suspended fief, when the owner reactivates it, then its drawdown limit must be wider than its fall, and than the limit that suspended it
status: active
origin:
  kind: agent
  ref: Rulings P-75, P-76 and P-78 to P-81 in docs/proposals/control-plane.md and D-267 in docs/DESIGN.md, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T11:39:25.539Z'
id: SCEN-fiefs-reactivation-limit
type: scenario
---
Given a fief with a 20% drawdown limit and a 1,000 PLN peak suspended at that limit, when the owner reactivates it at 800 PLN, then 20% and 10% are refused with ErrLimitNotWider and 21% makes it active; at 700 PLN 30% is refused and 31% is not; once its value is back at 1,000 PLN 20% is still refused; suspended at 20% and tightened to 10% since, 15% and 20% are refused and 21% is not; suspended by narrowing its limit to 10%, 10% is refused and 11% is not; a top-up in the step changes nothing about it; and the peak stays 1,000 PLN. Given one suspended by a kill, when it is reactivated at 900 PLN, then its own 20% or a limit of 11% will do, and at 800 PLN 20% is refused.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.