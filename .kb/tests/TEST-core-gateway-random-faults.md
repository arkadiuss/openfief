---
title: Random histories of the order gateway with faults
status: active
sourceFile: cmd/core/gateway_model_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:13.111Z'
id: TEST-core-gateway-random-faults
type: test
---
Seeded histories of two fiefs' intents, fills, faults, kills, reapprovals and the owner's trades: never two orders for an intent, never usage past a lease, and at the end the ledger and the broker agree or the fief is suspended. OPENFIEF_GATEWAY_RUNS and OPENFIEF_GATEWAY_STEPS make it longer.