---
title: An upload, a lot and a ticker of an account deleted meanwhile
status: active
sourceFile: internal/ingest/connectapi/deletedaccount_internal_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Review findings of 2026-12-29 on the deletion and error text changes, handed over by the coordinator session
  recorded_at: '2026-12-29T23:31:29.784Z'
id: TEST-ingest-connectapi-deleted-meanwhile
type: test
---
Checks that the services answer NOT_FOUND with a text that says the account is gone, not an internal fault.