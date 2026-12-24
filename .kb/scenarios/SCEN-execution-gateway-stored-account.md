---
title: Given a fief that trades and whose account is missing from the trading connections, when an intent is submitted and an untried one withdrawn, then the first is refused and the second released
status: active
origin:
  kind: agent
  ref: Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24
  recorded_at: '2026-12-24T10:59:55.750Z'
id: SCEN-execution-gateway-stored-account
type: scenario
---
Given fiefs on two accounts with a trading connection, when the gateway asks for each one's account, then it gets the one stored with it, also when its connection is missing; for a manual fief on an account without one it is told that there is no connection, for a proposed fief that its account is missing, and an unknown fief is an error. Given a fief whose account goes missing, when an intent is submitted at once or a day after the last comparison, then it is refused, while a fief of another account trades on; an untried order is held, and released when it is withdrawn, expires or is killed; a withdrawal of an order at the broker is kept, and cancels it once the account is back. Given an intent of a manual fief that waits for the owner, when its agent withdraws it, then it is released.

Amounts and instruments are synthetic.