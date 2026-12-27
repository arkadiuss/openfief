---
title: Given an account kept for agents, when its cash is asked for, then its ledger and the booked fills answer once for each
status: active
origin:
  kind: agent
  ref: Author decisions D-238, D-247, D-280, D-281, D-285, D-290 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T08:48:42.000Z'
id: SCEN-core-fief-account-money
type: scenario
---
Given an account that opened with cash and got a deposit, when a fief buys and sells on it, then its cash is the broker's, and the sleeve's cash is lower by the fees alone. Given a trade in the ledger of such an account that is no booked fill, or fills on an account that lost its connection, then no cash is told. Given a sleeve that isn't offensive, then it has no accounts.