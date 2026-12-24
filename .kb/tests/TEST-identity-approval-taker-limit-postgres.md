---
title: A hanging taker doesn't keep the passkey that signed
status: active
sourceFile: internal/identity/postgres/approvaltakerlimit_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T23:41:44.173Z'
id: TEST-identity-approval-taker-limit-postgres
type: test
---
Under task test:pg: a consumer that approved and applied its change and then hangs, idle or in a statement, ignoring its context, while the passkey that signed is removed: the removal goes through within five seconds with a limit of a fifth of one, the approval isn't taken, nothing the consumer wrote stays, also when it returns after all, and its record is free for a kill.