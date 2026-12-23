---
title: A passkey goes whatever the consumer's part does to its transaction
status: active
sourceFile: internal/identity/postgres/approvalcontainment_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T23:16:35.148Z'
id: TEST-identity-approval-containment-postgres
type: test
---
Under task test:pg: a consumer that wrote and then fails, panics, waits too long, never returns, meets a deadlock or breaks its transaction, and a kind nobody serves, against removing the passkey: it is gone, the approval can't be used, nothing the consumer wrote stays, also when it returns after all, what it locked is soon free for a kill, and it lets go once, after pauses that grow; and a new request against the job settles the old end once.