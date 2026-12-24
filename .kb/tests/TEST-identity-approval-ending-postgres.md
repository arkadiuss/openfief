---
title: An end is stored and let go of once, over two replicas and against an approval
status: active
sourceFile: internal/identity/postgres/approvalending_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T22:34:27.962Z'
id: TEST-identity-approval-ending-postgres
type: test
---
Under task test:pg: a kill commits with what the consumer lets go of, or neither does; two sweeps that read the same eight requests end each once, and two that have the consumer let go ask it once for each; the sweep and an approval meet at the expiry, each first once, and either the change is made and nothing let go of, or the request ends and no change is made; and a joined taker or ender refuses to act outside the approval's transaction.