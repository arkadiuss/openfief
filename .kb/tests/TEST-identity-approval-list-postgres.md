---
title: The store's lists, and taking back approvals against a use and an approval being finished
status: active
sourceFile: internal/identity/postgres/approvallist_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T20:29:50.605Z'
id: TEST-identity-approval-list-postgres
type: test
---
Under task test:pg: the pages, the count and the approved approvals up to the expiry; signing out everywhere waits for an approval about to commit and takes it back too; and it meets a consumer that uses the approval, each first once, so either the change is made and the approval stands or it is withdrawn and no change is made.