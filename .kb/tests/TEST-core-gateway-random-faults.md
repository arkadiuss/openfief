---
title: Random histories of the order gateway with faults
status: active
sourceFile: cmd/core/gateway_model_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief to fix four findings of a review of the order gateway on accounts kept for agents (F1 to F4), under decisions D-279, D-281 and D-292, docs/DESIGN.md at f398d0ac, 2026-12-24
  recorded_at: '2026-12-24T17:07:05.428Z'
id: TEST-core-gateway-random-faults
type: test
---
Seeded histories of two fiefs' intents, fills, faults, outages longer than the broker's memory, kills, reapprovals, the owner's trades, settling and answers, cash that comes and leaves unreported and is imported later, and suspensions that fail, by two replicas whose clocks differ, one at a time or both at once: never two orders for an intent, never one open whose intent is released, never usage past a lease, never a fief suspended for cash the account has nor active with an order settled on the owner's word unnamed, and at the end the ledger and the broker agree or the fief is suspended, as is each that the account is short for. OPENFIEF_GATEWAY_RUNS and OPENFIEF_GATEWAY_STEPS make it longer.