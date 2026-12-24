---
title: Integration tests of a fief whose account is missing from the trading connections
status: active
sourceFile: cmd/core/gateway_missing_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24
  recorded_at: '2026-12-24T10:59:54.842Z'
id: TEST-core-gateway-missing-account
type: test
---
Takes a fief's account from the trading connections over PostgreSQL and the simulated broker, and submits, withdraws, expires and kills intents whose order was never tried or is at the broker, until the account is back.