---
title: What the simulated broker leaves to PostgreSQL
status: active
sourceFile: cmd/core/simbrokerdatabase_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25
  recorded_at: '2026-12-25T00:58:00.769Z'
id: TEST-core-simulated-broker-database
type: test
---
The database's time in all the broker keeps, a demo loaded with another seed, a marker that can't be removed while an account changes, a debt that the database refuses, and replicas that migrate at once.