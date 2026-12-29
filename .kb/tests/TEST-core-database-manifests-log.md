---
title: Every database cluster we ship logs no failed statement and still logs what the server says of itself
status: active
sourceFile: cmd/core/approvals_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-309 in section 3.5 of docs/DESIGN.md, from the author's answer about the database's log of 2026-12-29
  recorded_at: '2026-12-29T18:43:10.000Z'
id: TEST-core-database-manifests-log
type: test
---
Reads deploy/database/openfief-db.yaml and deploy/demo/database/cluster.yaml and checks that both set log_min_messages to log and log_min_error_statement to panic.