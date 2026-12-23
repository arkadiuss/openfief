---
title: An end commits with what the consumer lets go of, once, over two replicas and against an approval
status: active
sourceFile: internal/identity/postgres/approvalending_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decision D-244, docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T20:00:12.292Z'
id: TEST-identity-approval-ending-postgres
type: test
---
Under task test:pg: a denial and an expiry commit with the consumer's own write, or neither does; two sweeps that read the same eight requests end each once; the sweep and an approval meet at the expiry, each first once, and either the change is made and nothing let go of, or the request ends and no change is made; and a joined taker or ender refuses to act outside the approval's transaction.