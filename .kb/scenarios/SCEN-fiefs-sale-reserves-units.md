---
title: Given a fief holding 10 units, when sales reserve them, then no two sales reserve the same units and a fee its proceeds and what is available cannot pay is refused
status: active
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:15.300Z'
id: SCEN-fiefs-sale-reserves-units
type: scenario
---
Given a fief with a 5,000 PLN lease holding 10 units, when one sale reserves 6 units and another 5, then the second is refused with ErrUnitsNotAvailable; a sale of units the fief does not hold is refused the same way; given a fief that used its whole lease on 50 units, a sale of them whose fee its proceeds at the limit pay is reserved, and a sale of one unit at a 1 PLN limit with a 1.01 PLN fee is refused with ErrNotAvailable; a sale's reservation uses only the part of its fee its units at the limit would not bring.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session answered them, which the author has not decided.