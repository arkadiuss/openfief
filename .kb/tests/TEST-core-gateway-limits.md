---
title: What the gateway does at its limits
status: active
sourceFile: cmd/core/gateway_limits_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway after its third review, decisions D-245, D-247 and D-248, docs/DESIGN.md at bef2ffa5, 2026-12-24
  recorded_at: '2026-12-24T04:57:06.100Z'
id: TEST-core-gateway-limits
type: test
---
Two orders under one reference, odd times and numbers, expired intents, and a broker that never answers, against PostgreSQL and the simulated broker.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.