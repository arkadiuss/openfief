---
title: A consumer's rollback and a kill at the same moment leave no approval half taken
status: active
sourceFile: internal/identity/postgres/approvaltaking_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Proposals P-85 and P-86, docs/proposals/control-plane.md (commit 40fc4243, not decided), with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:18:41.748Z'
id: TEST-identity-approval-taking-postgres
type: test
---
Under task test:pg, with a taker joined to the approval's transaction: a consumer that fails after its change, or can't check a rule, leaves the request open with no signature, its ceremony spent, and the owner approves again; a refusal by a rule is stored with what the consumer wrote; a kill and an approval being finished, each first once, with a taker and without, end with either the change made and nothing voided or the request voided and no change (it fails when the kill reads the request without locking it).