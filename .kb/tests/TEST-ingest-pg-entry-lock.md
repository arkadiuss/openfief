---
title: One entry of bond lots at a time decides what it replaces
status: active
sourceFile: internal/ingest/postgres/entrylock_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-315 and D-98 in section 4 of docs/DESIGN.md, and the coordinator session's brief on the review of lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:50:11.726Z'
id: TEST-ingest-pg-entry-lock
type: test
---
On a disposable PostgreSQL, a second transaction does not get the lock of the bond lot entries until the first ends.