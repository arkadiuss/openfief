---
title: Which items of agent trading the facts of the contexts come to
status: active
sourceFile: internal/attention/app/tradingfacts_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/dev/code-organization.md, "The composition root", with D-238 and D-285
  recorded_at: '2027-01-02T09:52:03.000Z'
id: TEST-attention-trading-facts
type: test
---
Table tests over fake facts: late comparisons, idle and lost fiefs with the time a started core has to read the plugins, what a core without trading can't say, unwatched orders, events set aside, unvalued flows and unsold sales.