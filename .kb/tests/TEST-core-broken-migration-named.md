---
title: A migration the database refuses is named, in every schema
status: active
sourceFile: cmd/core/failedmigration_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Ground rule GR-12 and author decision D-161 in section 4 of docs/DESIGN.md, with the review of the core's start, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T23:04:29.000Z'
id: TEST-core-broken-migration-named
type: test
---
Over PostgreSQL: in each of the eleven schemas the first migration is forgotten, so that applying it again fails. The core names its schema and file, and PostgreSQL's code. Another failure that has a file's name in its text names none.