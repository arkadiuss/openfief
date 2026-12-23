---
title: Random histories of the order gateway with faults
status: active
sourceFile: cmd/core/gateway_model_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:34:50.464Z'
id: TEST-core-gateway-random-faults
type: test
---
Seeded histories of two fiefs' intents, fills, faults, outages longer than the broker's memory, kills, reapprovals and the owner's trades, by two replicas whose clocks differ, one at a time or both at once: never two orders for an intent, never one open whose intent is released, never usage past a lease, and at the end the ledger and the broker agree or the fief is suspended. OPENFIEF_GATEWAY_RUNS and OPENFIEF_GATEWAY_STEPS make it longer.