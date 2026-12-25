---
title: The grant of a sleeve deleted while SpiceDB failed is ended and not given back
status: active
sourceFile: cmd/core/grants_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The security review's findings H-1 to H-4, 2026-12-25
  recorded_at: '2026-12-25T04:20:41.219Z'
id: TEST-core-deleted-sleeve-grant
type: test
---
Under task test:pg, over the real grants table and a recording SpiceDB whose write lands and is reported as failed: the sleeve is gone, its grant still in force; the repair ends the grant and writes no relationship of the sleeve.