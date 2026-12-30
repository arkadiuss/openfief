---
title: A mistyped bond lot does not keep its account
status: active
sourceFile: cmd/core/mistypedlot_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:05.564Z'
id: TEST-core-mistyped-lot
type: test
---
Runs the real services on PostgreSQL with a fixed clock: creates a bond account, books a lot, is refused the deletion, deletes the lot and then the account, creates an account with the same name, books the same lot there, and reads accounts and lots through the read API, which show only the new one. Synthetic bond series and dates.