---
title: Tests of the job that adds the demo's daily prices, alone and in a running core
status: active
sourceFile: cmd/core/demoprices_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T14:21:48.794Z'
id: TEST-core-demo-prices
type: test
---
Works the job on made-up markers and days, reads the marker from PostgreSQL, and starts a demo's core on a database whose demo was loaded two trading days earlier.