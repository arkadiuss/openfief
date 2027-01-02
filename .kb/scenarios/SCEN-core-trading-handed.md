---
title: Given another broker handed to the trading, when the gateway compares the account, then it asks that broker
status: active
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T20:15:13.000Z'
id: SCEN-core-trading-handed
type: scenario
---
Given the demo's market with another broker in place of its own, when newTrading makes the trading over it and the order gateway runs, then the gateway asks the handed broker for the account's open orders.