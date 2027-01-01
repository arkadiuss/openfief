---
title: The valuation migration gives stored rows the bond registry's new ID
status: active
sourceFile: internal/valuation/postgres/bondinstitution_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-318
  recorded_at: '2027-01-01T11:04:48.000Z'
id: TEST-valuation-postgres-bond-institution
type: test
---
On a disposable PostgreSQL, market-data sources stored at treasury-bonds read pl-treasury-bonds after the migration, and every other row is as it was.