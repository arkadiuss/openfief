---
title: The audit table refuses UPDATE, DELETE and TRUNCATE, takes no free text, and commits with its change
status: active
sourceFile: internal/identity/postgres/audit_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'The failed trial of 2027-01-02: foreign keys on append-only tables passed the tests, which ran as a superuser'
  recorded_at: '2027-01-02T07:55:46.000Z'
id: TEST-identity-audit-postgres
type: test
---
Under task test:pg on a disposable PostgreSQL. TestAuditLogIsAppendOnly runs UPDATE, DELETE and TRUNCATE as an ordinary role that owns the database, which fails with insufficient privilege, and with these rights taken back, which the trigger refuses, including statements that match no row. TestAuditLogRefusesFreeText inserts around the domain and checks the table's CHECKs. TestAtomicallyRollsBackStateAndEntry and TestAuditFailsClosed check that a change and its entry roll back together. TestAuditTrailOfOwnerActions runs the use cases over the real store and checks the entries and that no secret is in the log. TestAuditEntriesFilterAndPage checks filters and cursor paging.