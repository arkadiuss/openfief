---
title: Given a fief whose gains were swept or that was topped up, when its value falls, then its drawdown limit is reached as if no money had moved
status: active
origin:
  kind: agent
  ref: Rulings P-75, P-76 and P-78 to P-81 in docs/proposals/control-plane.md and D-267 in docs/DESIGN.md, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T11:39:24.674Z'
id: SCEN-fiefs-drawdown-per-unit
type: scenario
---
Given a fief with a 5,000 PLN lease and a 20% drawdown limit, when it gained and swept 2,000 PLN five times, then it is suspended at 4,000 PLN, after losing 1,000, and not at 4,000.01; when one worth 5,000 PLN at its peak is topped up by 45,000 PLN, then it is suspended at 40,000 PLN, after losing 10,000; a value of 3 PLN under a peak of 10 PLN with 1 PLN put in gives a peak of 13.333333333334 PLN, rounded up; 10,000 inexact flows in and out leave the peak no lower and less than 0.000001 PLN higher; a fief suspended at its limit and topped up stays suspended with the same fall; a lease change scales the peak by what it adds or takes out; money into a fief worth nothing is refused with ErrNoValue, and as much out as its value or more with ErrInvalidAmount.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.