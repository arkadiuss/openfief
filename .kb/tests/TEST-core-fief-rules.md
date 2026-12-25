---
title: Fiefs judged by their stored rule sets on PostgreSQL
status: active
sourceFile: cmd/core/fiefrules_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-161, D-239, D-240, D-244, D-265, D-275, D-276 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:47:14.784Z'
id: TEST-core-fief-rules
type: test
---
Approves, activates, tightens and loosens fiefs over both stores on PostgreSQL and submits intents under each rule set, at its expiry, without a quote and without a readable one, and checks that no stored version can be changed or deleted.