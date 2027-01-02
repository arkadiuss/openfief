---
title: On PostgreSQL
status: active
sourceFile: internal/thesis/postgres/store_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-301, with the coordinator session's brief on proposed theses, 2027-01-02
  recorded_at: '2027-01-02T12:38:20.000Z'
id: TEST-thesis-store
type: test
---
On PostgreSQL: versions kept in order, stale and missing saves store nothing, a failing hook rolls back, the list is the latest versions newest first, a saved version is never changed or removed, the table refuses what the domain refuses. A wake is accepted once, on the latest version alone, and the table takes no second version from one wake. A wake is accepted once, on the latest version alone, and the table takes no second version from one wake. A wake is accepted once, on the latest version alone, and the table takes no second version from one wake.