---
title: Given a fief that holds 10 units, when the account has 6, then the fief is suspended once that has stayed
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:39.685Z'
id: SCEN-execution-reconciled-with-broker
type: scenario
---
Given a fief that holds 10 units in an account, when the owner sells 4 of them by hand, then two comparisons over the time set find them missing, the fief is suspended for a reconciliation mismatch, its orders are cancelled, and one event names the record with both numbers; when the owner buys or sells units of their own instead, when a fill is late, or when the units are missing for one comparison only, then no fief is suspended.