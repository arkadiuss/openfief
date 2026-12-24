---
title: Given an order filled whole by a fill with a rebate and its cancel confirmed, when the owner settles it at what is booked, then it is refused
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the budget ledger, 2026-12-24
  recorded_at: '2026-12-24T01:25:17.083Z'
id: SCEN-execution-kept-fill-holds-back
type: scenario
---
Given an order of 10 units filled whole by a fill with a rebate, with no time or under the execution ID of another order's, and its cancel confirmed, when the owner settles it at what is booked or approves the fief again, then it is refused and no row changes, while another order of the fief is settled; when the fill is reported in order, then it is booked, the order settled and the fief approved again. Given a kept fill of an order settled before, when the fief is approved again, or revoked and handed over, then it is refused until the fill is booked, and a hand-over made before is repeated all the same. Given a fill reported for the wrong intent, when either order is settled, then it is refused until the fill is booked to the right one. Given a kept fill, when its execution ID is then booked to an order it didn't name, then it still holds its own back.

Amounts and instruments are synthetic.