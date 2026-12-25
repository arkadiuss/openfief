---
title: The grant of a sleeve deleted while SpiceDB failed is ended and not given back
status: active
sourceFile: cmd/core/grants_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The security review's findings I-1 to I-4, 2026-12-25
  recorded_at: '2026-12-25T05:10:20.423Z'
id: TEST-core-deleted-sleeve-grant
type: test
---
Under task test:pg, over the real grants table and a recording SpiceDB whose write lands and is reported as failed: the sleeve is gone, and its grant is ended in the table at once; the repair writes no relationship of the sleeve.