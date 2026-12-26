---
title: Given an account kept for agents, when its cash is asked for, then its ledger and the booked fills answer once for each
status: active
origin:
  kind: agent
  ref: Author decisions D-238, D-243, D-248, D-280 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T06:48:52.000Z'
id: SCEN-core-fief-account-money
type: scenario
---
Given an account that opened with cash and got a deposit, when a fief buys and sells on it, then its cash is the broker's, and the sleeve's cash is lower by the fees alone. Given a trade in the ledger of such an account, or fills on an account that lost its connection, then no cash is told. Given a sleeve that isn't offensive, then it has no accounts.