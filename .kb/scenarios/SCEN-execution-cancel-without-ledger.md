---
title: Given an open order and a database that is down, when the owner kills, then the order is cancelled
status: active
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:34:55.993Z'
id: SCEN-execution-cancel-without-ledger
type: scenario
---
Given an open order of a fief and one of the owner's own, when the owner kills while the outbox, the rules, a fief's rows, the gateway's tables or the whole database fail or hang, then the fief's order is cancelled at the broker, the owner's isn't, and the kill says what failed. Given another account whose broker hangs, then the order is cancelled all the same. Given a sale the owner confirms after the kill, then it isn't cancelled.