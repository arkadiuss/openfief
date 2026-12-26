---
title: The operator waits for the approval of what fiefs may trade
status: active
sourceFile: internal/plugins/operator/marketdata_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25
  recorded_at: '2026-12-25T19:29:05.303Z'
id: TEST-operator-fief-instruments
type: test
---
Upgrades a market-data connector on a test API server to a version that also asks for what fiefs may trade, under a grant from before that part, then approves it.