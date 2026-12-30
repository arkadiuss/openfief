---
title: The owner reads why an account stays, without the chain
status: active
sourceFile: internal/ingest/connectapi/accountfief_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author's message of 2026-12-29 after the first real deployment, that errors be typed and their messages better everywhere, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T22:24:40.403Z'
id: TEST-ingest-connectapi-account-deletion
type: test
---
Deletes an account over Connect whose deletion fails: for a fief approved for it, for its transactions, wrapped as the use case wraps them, and for a store that is down; and compares the whole answer.