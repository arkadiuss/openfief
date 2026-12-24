---
title: Given fiefs on two accounts, one without a connection and one only proposed, when the gateway asks for their accounts, then it gets the stored ones and none for the last two
status: active
origin:
  kind: agent
  ref: Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24
  recorded_at: '2026-12-24T08:57:56.295Z'
id: SCEN-execution-gateway-stored-account
type: scenario
---
Given fiefs on two accounts with a trading connection, when the gateway asks for each one's account, then it gets the one stored with it; for a fief on an account without a connection and for a proposed one it is told that there is no connection, and an unknown fief is an error.

Amounts and instruments are synthetic.