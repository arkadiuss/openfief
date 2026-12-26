---
title: Given code that makes an order gateway outside cmd/core's newTrading, when the architecture tests run, then they fail
status: active
origin:
  kind: agent
  ref: Author decisions D-248 and D-250 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26
  recorded_at: '2026-12-26T01:46:37.000Z'
id: SCEN-tooling-archtest-trading
type: scenario
---
Given a function other than cmd/core's newTrading that calls the constructor of the budget ledger or the order gateway, or writes a literal of either, when the architecture tests run, then they name it. Given newTrading itself or the package that declares them, then they pass.