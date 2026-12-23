---
title: Given a fief's six rules, when an intent is evaluated at and just past each limit, then the edge is allowed and what is past it is denied
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-243 and D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the rule types and its ruling that a price band with no current quote denies (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T10:25:50.296Z'
id: SCEN-execution-rule-types
type: scenario
---
Given a buy of 10 TESTA at 100 PLN on an unused 5,000 PLN lease, with a quote of 100 PLN, a 5% band, two intents an hour and a minimum turnover of 50,000 PLN, when its limit is 95 or 105 PLN, then the band allows it, and at 94.9999 or 105.0001 PLN denies it; a limit of 500 PLN uses all the lease has and is allowed, 500.0001 PLN is denied; a second intent in the hour is allowed and a third denied, one exactly an hour old still counting; an average turnover of 50,000 PLN over 20 trading days is allowed, one of 49,999.99 PLN and 19 or 21 days are denied, and with a minimum of zero no turnover at all is allowed; an average of 49,999.99 PLN on a sale, an ISIN off the list, an intent with no limit and a sale of more units than are held and not reserved are denied.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.