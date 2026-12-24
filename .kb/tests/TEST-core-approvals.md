---
title: 'An approval through a running core: asked in its transactions, signed over its plugin port, used once, audited in its outbox'
status: active
sourceFile: cmd/core/approvals_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:35:55.697Z'
id: TEST-core-approvals
type: test
---
Under task test:pg, over the core's own server, store and outbox: a request made through the core's joined pool is listed to the built-in UI, signed by a software authenticator, approved and used once, with its entries in the outbox. Without a database: every call of the ApprovalService by a plugin that doesn't serve browsers is refused.