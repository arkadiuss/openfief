---
title: 'Core: the trading rebuilt from the audit log alone'
status: active
sourceFile: cmd/core/tradingaudit_rebuild_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:17:01.573Z'
id: TEST-core-trading-audit-rebuild
type: test
---
After every test of the budget ledger and the gateway, the random faults included, the entries alone give each intent, decision, approval, order, fill, fief and kill as they are stored, and the chain verifies.