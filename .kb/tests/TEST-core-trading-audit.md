---
title: 'Core: the audit entries of the agents'' trading'
status: active
sourceFile: cmd/core/tradingaudit_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:17:00.761Z'
id: TEST-core-trading-audit
type: test
---
Go tests over PostgreSQL and the simulated broker: every kind of event has its entry, a change whose entry can't be queued is rolled back, a kill and a cancel still reach the broker, and a stopped audit log stops new orders alone.