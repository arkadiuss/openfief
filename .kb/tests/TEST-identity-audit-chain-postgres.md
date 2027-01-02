---
title: Writers at once keep one audit chain, the upgrade chains stored entries, and tampering is found
status: active
sourceFile: internal/identity/postgres/auditchain_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'The failed trial of 2027-01-02: foreign keys on append-only tables passed the tests, which ran as a superuser'
  recorded_at: '2027-01-02T07:55:46.000Z'
id: TEST-identity-audit-chain-postgres
type: test
---
Under task test:pg, over the real store and migrations: writers over two connection pools, direct, in changes and through the outbox, leave one chain that verifies (it fails without the lock); a change takes the chain's lock last; a rolled-back change leaves the chain whole; the table refuses a fork; the migration chains an older install's entries and keeps every field, as the app role, and refuses a change even with the rights taken back; tampering with every column and with whole rows is found; and a log longer than one fetch is read.