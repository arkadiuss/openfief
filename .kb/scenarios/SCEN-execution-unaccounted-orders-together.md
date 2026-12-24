---
title: Given a buy and a sale nobody can account for, when the owner settles one, then it is refused and names the other
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T13:39:31.716Z'
id: SCEN-execution-unaccounted-orders-together
type: scenario
---
Given a buy and a sale of one instrument on one account that nobody can account for, when the owner settles one of them, then it is refused and names the other; when they settle both and the account is what its ledger says, then both are released in one step; when the end of either can't be stored, then neither is.