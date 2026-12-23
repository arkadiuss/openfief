---
title: Given a working limit order for 10 units, when fills arrive, then only fills within its limit and remaining units count
status: active
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:35.869Z'
id: SCEN-execution-fills-within-order
type: scenario
---
Given a working buy of 10 units at a 100 PLN limit, when fills of 3, 3 and 4 units arrive at or below the limit, then the first two are partial fills and the third is the final fill; a fill above the limit, a sale's fill below its limit, a fill of 11 units, of no units, at no price, with a negative fee or in another currency is refused with ErrInvalidFill.

The instrument and prices are synthetic.