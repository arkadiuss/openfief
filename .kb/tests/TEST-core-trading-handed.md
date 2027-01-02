---
title: newTrading trades at the broker it is handed
status: active
sourceFile: cmd/core/trading_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T20:15:13.000Z'
id: TEST-core-trading-handed
type: test
---
On a disposable PostgreSQL, newTrading is handed the demo's market with another broker in place of the simulated connection, and the order gateway's comparison of the account asks that broker.