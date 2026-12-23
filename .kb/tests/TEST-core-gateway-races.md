---
title: Integration tests of the order gateway between two of its steps
status: active
sourceFile: cmd/core/gateway_races_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:34:49.795Z'
id: TEST-core-gateway-races
type: test
---
A halt, an expiry or another replica between the attempt and the call; an order still on its way when it is looked up; an order placed between a kill's sweeps; an older reading of the events stored last; an event during and after the matching; a comparison during a call; cancelling while an order is placed; the owner's settling of an order nobody knows.