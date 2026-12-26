---
title: Missing prices on the contract, with an older connector and an older core
status: active
sourceFile: internal/ingest/connectrpc/missingprices_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's approved plan for missing prices, 2026-12-25
  recorded_at: '2026-12-25T06:06:28.663Z'
id: TEST-ingest-connectrpc-missing-prices
type: test
---
Maps every kind of the contract, and syncs over HTTP with a connector and with a core that don't know the field.